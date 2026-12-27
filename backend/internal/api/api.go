// Package api exposes the core flow over HTTP/JSON.
package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/StarwinM/aiqas-platform/backend/internal/core"
)

// BuildInfo is reported by GET /api/version and saved with verification results.
type BuildInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
	GoVersion string `json:"go_version"`
}

// Server wires HTTP handlers to the core service.
type Server struct {
	svc      *core.Service
	build    BuildInfo
	demoMode bool
	log      *slog.Logger
}

// New returns the HTTP handler. demoMode enables password-less login with
// the seeded synthetic accounts; it must stay off outside local demos.
func New(svc *core.Service, build BuildInfo, demoMode bool, log *slog.Logger) http.Handler {
	s := &Server{svc: svc, build: build, demoMode: demoMode, log: log}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.build) })

	mux.HandleFunc("GET /api/demo/users", s.demoUsers)
	mux.HandleFunc("POST /api/auth/demo-login", s.demoLogin)
	mux.HandleFunc("POST /api/auth/logout", s.auth(s.logout))
	mux.HandleFunc("GET /api/me", s.auth(func(w http.ResponseWriter, r *http.Request, u core.User) { writeJSON(w, 200, u) }))

	mux.HandleFunc("GET /api/events", s.auth(s.listPublished))
	mux.HandleFunc("GET /api/events/{id}", s.auth(s.getEvent))
	mux.HandleFunc("POST /api/events", s.auth(s.createEvent))
	mux.HandleFunc("POST /api/events/{id}/publish", s.auth(s.publishEvent))
	mux.HandleFunc("GET /api/organizer/events", s.auth(s.managedEvents))
	mux.HandleFunc("GET /api/organizer/clubs", s.auth(s.organizerClubs))

	mux.HandleFunc("POST /api/events/{id}/registrations", s.auth(s.register))
	mux.HandleFunc("GET /api/me/tickets", s.auth(s.myTickets))
	mux.HandleFunc("POST /api/registrations/{id}/cancel", s.auth(s.cancel))

	mux.HandleFunc("POST /api/events/{id}/check-ins", s.auth(s.checkIn))
	mux.HandleFunc("GET /api/events/{id}/report", s.auth(s.report))
	mux.HandleFunc("GET /api/events/{id}/report.csv", s.auth(s.reportCSV))

	return s.logRequests(mux)
}

// ---------------------------------------------------------------- helpers

type handler func(http.ResponseWriter, *http.Request, core.User)

func (s *Server) auth(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		u, err := s.svc.UserBySession(r.Context(), token)
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "session expired or invalid")
			return
		}
		if err != nil {
			s.internal(w, r, err)
			return
		}
		h(w, r, u)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

type errorBody struct {
	Error   string            `json:"error"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorBody{Error: code, Message: msg})
}

func (s *Server) internal(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("internal error", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}

// fail maps business errors to HTTP responses.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ve *core.ValidationError
	switch {
	case errors.As(err, &ve):
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: "validation", Message: "invalid input", Fields: ve.Fields})
	case errors.Is(err, core.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "not found")
	case errors.Is(err, core.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "not allowed for this account")
	case errors.Is(err, core.ErrEventFull):
		writeError(w, http.StatusConflict, "event_full", "no seats left")
	case errors.Is(err, core.ErrEventNotOpen):
		writeError(w, http.StatusConflict, "event_not_open", "event is not open for registration")
	case errors.Is(err, core.ErrAlreadyMarked):
		writeError(w, http.StatusConflict, "already_checked_in", err.Error())
	case errors.Is(err, core.ErrEventStarted):
		writeError(w, http.StatusConflict, "event_started", err.Error())
	default:
		s.internal(w, r, err)
	}
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) { r.status = code; r.ResponseWriter.WriteHeader(code) }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		s.log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status,
			"duration_ms", time.Since(start).Milliseconds())
	})
}

// ---------------------------------------------------------------- auth

func (s *Server) demoUsers(w http.ResponseWriter, r *http.Request) {
	if !s.demoMode {
		writeError(w, http.StatusNotFound, "not_found", "demo mode is off")
		return
	}
	users, err := s.svc.ListUsers(r.Context())
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, 200, users)
}

func (s *Server) demoLogin(w http.ResponseWriter, r *http.Request) {
	if !s.demoMode {
		writeError(w, http.StatusNotFound, "not_found", "demo mode is off")
		return
	}
	var in struct {
		Email string `json:"email"`
	}
	if err := decode(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON")
		return
	}
	u, err := s.svc.UserByEmail(r.Context(), in.Email)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	token, err := s.svc.CreateSession(r.Context(), u.ID, 12*time.Hour)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"token": token, "user": u})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, _ core.User) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err := s.svc.DeleteSession(r.Context(), token); err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- events

func (s *Server) listPublished(w http.ResponseWriter, r *http.Request, _ core.User) {
	events, err := s.svc.PublishedEvents(r.Context())
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, 200, events)
}

func (s *Server) getEvent(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	e, err := s.svc.GetVisibleEvent(r.Context(), u, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, e)
}

func (s *Server) createEvent(w http.ResponseWriter, r *http.Request, u core.User) {
	var in core.CreateEventInput
	if err := decode(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON: "+err.Error())
		return
	}
	e, err := s.svc.CreateEvent(r.Context(), u, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) publishEvent(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	e, err := s.svc.PublishEvent(r.Context(), u, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, e)
}

func (s *Server) managedEvents(w http.ResponseWriter, r *http.Request, u core.User) {
	events, err := s.svc.ManagedEvents(r.Context(), u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, events)
}

func (s *Server) organizerClubs(w http.ResponseWriter, r *http.Request, u core.User) {
	clubs, err := s.svc.OrganizerClubs(r.Context(), u.ID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, 200, clubs)
}

// ---------------------------------------------------------------- registration

func (s *Server) register(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	reg, created, err := s.svc.Register(r.Context(), u, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusOK // repeated request: existing registration returned
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"registration": reg, "created": created})
}

func (s *Server) myTickets(w http.ResponseWriter, r *http.Request, u core.User) {
	tickets, err := s.svc.MyTickets(r.Context(), u)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, 200, tickets)
}

func (s *Server) cancel(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	reg, err := s.svc.CancelRegistration(r.Context(), u, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, reg)
}

// ---------------------------------------------------------------- attendance and report

func (s *Server) checkIn(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	var in struct {
		TicketCode string `json:"ticket_code"`
	}
	if err := decode(r, &in); err != nil || strings.TrimSpace(in.TicketCode) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "ticket_code is required")
		return
	}
	res, err := s.svc.CheckIn(r.Context(), u, id, in.TicketCode)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// The scan itself always succeeds; the outcome is in "result".
	writeJSON(w, 200, res)
}

func (s *Server) report(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	rep, err := s.svc.EventReport(r.Context(), u, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, 200, rep)
}

func (s *Server) reportCSV(w http.ResponseWriter, r *http.Request, u core.User) {
	id, ok := pathID(r)
	if !ok {
		s.fail(w, r, core.ErrNotFound)
		return
	}
	rep, err := s.svc.EventReport(r.Context(), u, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="aiqas-event-%d-report.csv"`, id))
	w.Write([]byte("\xEF\xBB\xBF")) //nolint:errcheck // BOM so Excel opens UTF-8 correctly
	cw := csv.NewWriter(w)
	cw.Write([]string{"registration_id", "student_name", "student_email", "status", "registered_at", "cancelled_at", "checked_in_at"}) //nolint:errcheck
	for _, row := range rep.Rows {
		cw.Write([]string{ //nolint:errcheck
			strconv.FormatInt(row.RegistrationID, 10), csvSafe(row.StudentName), csvSafe(row.StudentEmail), row.Status,
			row.RegisteredAt.UTC().Format(time.RFC3339), fmtTime(row.CancelledAt), fmtTime(row.CheckedInAt),
		})
	}
	cw.Flush()
}

func fmtTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// csvSafe prevents spreadsheet formula injection from user-supplied names.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
