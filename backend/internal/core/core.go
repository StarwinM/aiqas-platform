// Package core holds the AIQAS business rules for the main flow:
// publish an event -> register -> receive a ticket -> confirm attendance -> report.
//
// Correctness rules from the requirements:
//   - concurrent requests for the last seat confirm exactly one registration;
//   - repeated registration, cancellation or QR scans never create duplicate
//     records and never change the seat count twice;
//   - the report agrees with the saved registrations and attendance records.
package core

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Business errors. The HTTP layer maps them to status codes.
var (
	ErrNotFound      = errors.New("not found")
	ErrForbidden     = errors.New("forbidden")
	ErrValidation    = errors.New("validation failed")
	ErrEventFull     = errors.New("no seats left")
	ErrEventNotOpen  = errors.New("event is not open for registration")
	ErrAlreadyMarked = errors.New("attendance already confirmed; registration cannot be cancelled")
	ErrEventStarted  = errors.New("event has already started; registration cannot be cancelled")
)

// Roles.
const (
	RoleStudent   = "student"
	RoleOrganizer = "organizer"
	RoleAdmin     = "admin"
)

// Service is the entry point to the business rules.
type Service struct {
	db  *pgxpool.Pool
	now func() time.Time
}

// New creates a Service.
func New(db *pgxpool.Pool) *Service {
	return &Service{db: db, now: time.Now}
}

// User is an authenticated account.
type User struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

// Event as returned to clients. SeatsLeft is derived from the stored count.
type Event struct {
	ID                   int64      `json:"id"`
	ClubID               int64      `json:"club_id"`
	ClubName             string     `json:"club_name"`
	Title                string     `json:"title"`
	Description          string     `json:"description"`
	Location             string     `json:"location"`
	StartsAt             time.Time  `json:"starts_at"`
	EndsAt               time.Time  `json:"ends_at"`
	RegistrationDeadline time.Time  `json:"registration_deadline"`
	Capacity             int        `json:"capacity"`
	RegisteredCount      int        `json:"registered_count"`
	SeatsLeft            int        `json:"seats_left"`
	Status               string     `json:"status"`
	PublishedAt          *time.Time `json:"published_at,omitempty"`
}

// Registration is a student's place at an event; TicketCode is encoded in the QR.
type Registration struct {
	ID          int64      `json:"id"`
	EventID     int64      `json:"event_id"`
	UserID      int64      `json:"user_id"`
	Status      string     `json:"status"`
	TicketCode  string     `json:"ticket_code"`
	CreatedAt   time.Time  `json:"created_at"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
}

func newTicketCode() (string, error) {
	b := make([]byte, 15) // 120 bits, unguessable
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		(constraint == "" || pgErr.ConstraintName == constraint)
}

// ---------------------------------------------------------------- auth

// UserByEmail is used by the demo login.
func (s *Service) UserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.db.QueryRow(ctx,
		`SELECT id, email, full_name, role FROM users WHERE email = $1`,
		strings.ToLower(strings.TrimSpace(email)),
	).Scan(&u.ID, &u.Email, &u.FullName, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// ListUsers returns all accounts (used by the demo login page).
func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.Query(ctx, `SELECT id, email, full_name, role FROM users ORDER BY role, email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName, &u.Role); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CreateSession issues a random bearer token valid for ttl.
func (s *Service) CreateSession(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	_, err := s.db.Exec(ctx,
		`INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`,
		token, userID, s.now().Add(ttl))
	return token, err
}

// UserBySession resolves a bearer token.
func (s *Service) UserBySession(ctx context.Context, token string) (User, error) {
	var u User
	err := s.db.QueryRow(ctx,
		`SELECT u.id, u.email, u.full_name, u.role
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.token = $1 AND s.expires_at > now()`, token,
	).Scan(&u.ID, &u.Email, &u.FullName, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// DeleteSession logs out.
func (s *Service) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE token = $1`, token)
	return err
}

// ---------------------------------------------------------------- events

const eventColumns = `e.id, e.club_id, c.name, e.title, e.description, e.location, e.starts_at,
	e.ends_at, e.registration_deadline, e.capacity, e.registered_count, e.status, e.published_at`

func scanEvent(row pgx.Row) (Event, error) {
	var e Event
	err := row.Scan(&e.ID, &e.ClubID, &e.ClubName, &e.Title, &e.Description, &e.Location,
		&e.StartsAt, &e.EndsAt, &e.RegistrationDeadline, &e.Capacity, &e.RegisteredCount, &e.Status, &e.PublishedAt)
	e.SeatsLeft = e.Capacity - e.RegisteredCount
	return e, err
}

func (s *Service) queryEvents(ctx context.Context, sql string, args ...any) ([]Event, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// OrganizerClubs lists the clubs an organizer may manage.
func (s *Service) OrganizerClubs(ctx context.Context, userID int64) ([]struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}, error) {
	rows, err := s.db.Query(ctx,
		`SELECT c.id, c.name FROM clubs c JOIN club_organizers co ON co.club_id = c.id
		  WHERE co.user_id = $1 ORDER BY c.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}{}
	for rows.Next() {
		var c struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateEventInput is what an organizer submits. The event starts as a draft.
type CreateEventInput struct {
	ClubID               int64     `json:"club_id"`
	Title                string    `json:"title"`
	Description          string    `json:"description"`
	Location             string    `json:"location"`
	StartsAt             time.Time `json:"starts_at"`
	EndsAt               time.Time `json:"ends_at"`
	RegistrationDeadline time.Time `json:"registration_deadline"`
	Capacity             int       `json:"capacity"`
}

// ValidationError lists invalid fields.
type ValidationError struct{ Fields map[string]string }

func (e *ValidationError) Error() string { return ErrValidation.Error() }
func (e *ValidationError) Unwrap() error { return ErrValidation }

func (in CreateEventInput) validate(now time.Time) error {
	f := map[string]string{}
	if strings.TrimSpace(in.Title) == "" {
		f["title"] = "required"
	}
	if strings.TrimSpace(in.Location) == "" {
		f["location"] = "required"
	}
	if in.StartsAt.IsZero() {
		f["starts_at"] = "required"
	} else if !in.StartsAt.After(now) {
		f["starts_at"] = "must be in the future"
	}
	if in.EndsAt.IsZero() {
		f["ends_at"] = "required"
	} else if !in.EndsAt.After(in.StartsAt) {
		f["ends_at"] = "must be after the start"
	}
	if in.RegistrationDeadline.IsZero() {
		f["registration_deadline"] = "required"
	} else if in.RegistrationDeadline.After(in.StartsAt) {
		f["registration_deadline"] = "must not be after the start"
	} else if !in.RegistrationDeadline.After(now) {
		f["registration_deadline"] = "must be in the future"
	}
	if in.Capacity <= 0 {
		f["capacity"] = "must be greater than 0"
	} else if in.Capacity > 100000 {
		f["capacity"] = "too large"
	}
	if len(f) > 0 {
		return &ValidationError{Fields: f}
	}
	return nil
}

func (s *Service) canManageClub(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, user User, clubID int64) (bool, error) {
	if user.Role == RoleAdmin {
		return true, nil
	}
	if user.Role != RoleOrganizer {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM club_organizers WHERE club_id = $1 AND user_id = $2)`,
		clubID, user.ID).Scan(&ok)
	return ok, err
}

// CreateEvent stores a draft event for a club the organizer manages.
func (s *Service) CreateEvent(ctx context.Context, user User, in CreateEventInput) (Event, error) {
	if err := in.validate(s.now()); err != nil {
		return Event{}, err
	}
	ok, err := s.canManageClub(ctx, s.db, user, in.ClubID)
	if err != nil {
		return Event{}, err
	}
	if !ok {
		return Event{}, ErrForbidden
	}
	var id int64
	err = s.db.QueryRow(ctx,
		`INSERT INTO events (club_id, title, description, location, starts_at, ends_at, registration_deadline, capacity, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		in.ClubID, strings.TrimSpace(in.Title), strings.TrimSpace(in.Description),
		strings.TrimSpace(in.Location), in.StartsAt, in.EndsAt, in.RegistrationDeadline, in.Capacity, user.ID).Scan(&id)
	if err != nil {
		return Event{}, err
	}
	return s.GetEvent(ctx, id)
}

// GetEvent returns one event regardless of status.
func (s *Service) GetEvent(ctx context.Context, id int64) (Event, error) {
	e, err := scanEvent(s.db.QueryRow(ctx,
		`SELECT `+eventColumns+` FROM events e JOIN clubs c ON c.id = e.club_id WHERE e.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Event{}, ErrNotFound
	}
	return e, err
}

// GetVisibleEvent returns an event if the user may see it: published events
// are public; drafts are visible to the club's organizers only.
func (s *Service) GetVisibleEvent(ctx context.Context, user User, id int64) (Event, error) {
	e, err := s.GetEvent(ctx, id)
	if err != nil {
		return Event{}, err
	}
	if e.Status == "published" {
		return e, nil
	}
	ok, err := s.canManageClub(ctx, s.db, user, e.ClubID)
	if err != nil {
		return Event{}, err
	}
	if !ok {
		return Event{}, ErrNotFound
	}
	return e, nil
}

// PublishEvent makes a draft visible in the catalog. Publishing twice is a no-op.
// A draft whose registration deadline has passed cannot be published, because
// students would see free seats they cannot take.
func (s *Service) PublishEvent(ctx context.Context, user User, id int64) (Event, error) {
	e, err := s.GetEvent(ctx, id)
	if err != nil {
		return Event{}, err
	}
	ok, err := s.canManageClub(ctx, s.db, user, e.ClubID)
	if err != nil {
		return Event{}, err
	}
	if !ok {
		return Event{}, ErrForbidden
	}
	switch e.Status {
	case "published":
		return e, nil
	case "cancelled":
		return Event{}, ErrEventNotOpen
	}
	if !e.RegistrationDeadline.After(s.now()) {
		return Event{}, &ValidationError{Fields: map[string]string{"registration_deadline": "must be in the future"}}
	}
	if _, err := s.db.Exec(ctx,
		`UPDATE events SET status = 'published', published_at = now()
		  WHERE id = $1 AND status = 'draft'`, id); err != nil {
		return Event{}, err
	}
	return s.GetEvent(ctx, id)
}

// PublishedEvents is the student catalog: published, not yet started.
func (s *Service) PublishedEvents(ctx context.Context) ([]Event, error) {
	return s.queryEvents(ctx,
		`SELECT `+eventColumns+` FROM events e JOIN clubs c ON c.id = e.club_id
		  WHERE e.status = 'published' AND e.starts_at > now()
		  ORDER BY e.starts_at, e.id`)
}

// ManagedEvents lists every event of the clubs the user manages.
func (s *Service) ManagedEvents(ctx context.Context, user User) ([]Event, error) {
	if user.Role == RoleAdmin {
		return s.queryEvents(ctx,
			`SELECT `+eventColumns+` FROM events e JOIN clubs c ON c.id = e.club_id
			  ORDER BY e.starts_at DESC, e.id DESC`)
	}
	if user.Role != RoleOrganizer {
		return nil, ErrForbidden
	}
	return s.queryEvents(ctx,
		`SELECT `+eventColumns+` FROM events e JOIN clubs c ON c.id = e.club_id
		  WHERE e.club_id IN (SELECT club_id FROM club_organizers WHERE user_id = $1)
		  ORDER BY e.starts_at DESC, e.id DESC`, user.ID)
}

// ---------------------------------------------------------------- registration

// Register gives the student a seat and a ticket.
//
// Concurrency: the seat is taken by one conditional UPDATE
// (registered_count < capacity). PostgreSQL row locking serialises concurrent
// UPDATEs on the same event, and each re-checks the condition against the
// latest committed row, so N concurrent requests for the last seat let exactly
// one through. The seat increment and the registration row are written in the
// same transaction, so the count cannot drift from the rows.
//
// Idempotency: a repeated request from the same student returns the existing
// registration (created=false) without touching the count. Two simultaneous
// requests from one student both pass the "existing?" check; the partial
// unique index rejects the second insert, its transaction rolls back
// (releasing the seat it took), and the retry returns the first registration.
func (s *Service) Register(ctx context.Context, user User, eventID int64) (reg Registration, created bool, err error) {
	if user.Role != RoleStudent {
		return Registration{}, false, ErrForbidden
	}
	for attempt := 0; attempt < 3; attempt++ {
		reg, created, err = s.registerOnce(ctx, user.ID, eventID)
		if isUniqueViolation(err, "registrations_one_active_per_student") {
			continue
		}
		return reg, created, err
	}
	return Registration{}, false, err
}

func (s *Service) registerOnce(ctx context.Context, userID, eventID int64) (Registration, bool, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Registration{}, false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	existing, err := scanRegistration(tx.QueryRow(ctx,
		`SELECT `+registrationColumns+` FROM registrations
		  WHERE event_id = $1 AND user_id = $2 AND status = 'active'`, eventID, userID))
	if err == nil {
		return existing, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Registration{}, false, err
	}

	tag, err := tx.Exec(ctx,
		`UPDATE events SET registered_count = registered_count + 1
		  WHERE id = $1 AND status = 'published' AND registration_deadline > now()
		    AND registered_count < capacity`, eventID)
	if err != nil {
		return Registration{}, false, err
	}
	if tag.RowsAffected() == 0 {
		return Registration{}, false, s.whyClosed(ctx, tx, eventID)
	}

	code, err := newTicketCode()
	if err != nil {
		return Registration{}, false, err
	}
	reg, err := scanRegistration(tx.QueryRow(ctx,
		`INSERT INTO registrations (event_id, user_id, ticket_code) VALUES ($1, $2, $3)
		 RETURNING `+registrationColumns, eventID, userID, code))
	if err != nil {
		return Registration{}, false, err
	}
	return reg, true, tx.Commit(ctx)
}

func (s *Service) whyClosed(ctx context.Context, tx pgx.Tx, eventID int64) error {
	var status string
	var full, closed bool
	err := tx.QueryRow(ctx,
		`SELECT status, registered_count >= capacity, registration_deadline <= now() FROM events WHERE id = $1`,
		eventID).Scan(&status, &full, &closed)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case err != nil:
		return err
	case status == "draft":
		return ErrNotFound // drafts are invisible to students
	case status != "published" || closed:
		return ErrEventNotOpen
	case full:
		return ErrEventFull
	default:
		return ErrEventNotOpen
	}
}

const registrationColumns = `id, event_id, user_id, status, ticket_code, created_at, cancelled_at`

func scanRegistration(row pgx.Row) (Registration, error) {
	var r Registration
	err := row.Scan(&r.ID, &r.EventID, &r.UserID, &r.Status, &r.TicketCode, &r.CreatedAt, &r.CancelledAt)
	return r, err
}

// CancelRegistration releases the student's seat. Cancelling twice is a no-op
// and releases the seat only once. A ticket that was already used for check-in
// cannot be cancelled, and neither can any ticket once the event has started.
func (s *Service) CancelRegistration(ctx context.Context, user User, registrationID int64) (Registration, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Registration{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Lock the row: serialises with check-in of the same ticket.
	reg, err := scanRegistration(tx.QueryRow(ctx,
		`SELECT `+registrationColumns+` FROM registrations WHERE id = $1 FOR UPDATE`, registrationID))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && reg.UserID != user.ID) {
		return Registration{}, ErrNotFound
	}
	if err != nil {
		return Registration{}, err
	}
	if reg.Status == "cancelled" {
		return reg, tx.Commit(ctx)
	}
	var attended bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM attendance WHERE registration_id = $1)`, reg.ID).Scan(&attended); err != nil {
		return Registration{}, err
	}
	if attended {
		return Registration{}, ErrAlreadyMarked
	}
	var started bool
	if err := tx.QueryRow(ctx,
		`SELECT starts_at <= now() FROM events WHERE id = $1`, reg.EventID).Scan(&started); err != nil {
		return Registration{}, err
	}
	if started {
		return Registration{}, ErrEventStarted
	}
	reg, err = scanRegistration(tx.QueryRow(ctx,
		`UPDATE registrations SET status = 'cancelled', cancelled_at = now()
		  WHERE id = $1 RETURNING `+registrationColumns, reg.ID))
	if err != nil {
		return Registration{}, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE events SET registered_count = registered_count - 1 WHERE id = $1`, reg.EventID); err != nil {
		return Registration{}, err
	}
	return reg, tx.Commit(ctx)
}

// Ticket is a registration with its event and attendance, for "My tickets".
type Ticket struct {
	Registration
	Event       Event      `json:"event"`
	CheckedInAt *time.Time `json:"checked_in_at,omitempty"`
}

// MyTickets lists the student's registrations, newest first.
func (s *Service) MyTickets(ctx context.Context, user User) ([]Ticket, error) {
	rows, err := s.db.Query(ctx,
		`SELECT r.id, r.event_id, r.user_id, r.status, r.ticket_code, r.created_at, r.cancelled_at,
		        `+eventColumns+`, a.checked_in_at
		   FROM registrations r
		   JOIN events e ON e.id = r.event_id
		   JOIN clubs c ON c.id = e.club_id
		   LEFT JOIN attendance a ON a.registration_id = r.id
		  WHERE r.user_id = $1
		  ORDER BY r.created_at DESC, r.id DESC`, user.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Ticket{}
	for rows.Next() {
		var t Ticket
		e := &t.Event
		if err := rows.Scan(&t.ID, &t.EventID, &t.UserID, &t.Status, &t.TicketCode, &t.CreatedAt, &t.CancelledAt,
			&e.ID, &e.ClubID, &e.ClubName, &e.Title, &e.Description, &e.Location, &e.StartsAt,
			&e.EndsAt, &e.RegistrationDeadline, &e.Capacity, &e.RegisteredCount, &e.Status, &e.PublishedAt, &t.CheckedInAt); err != nil {
			return nil, err
		}
		e.SeatsLeft = e.Capacity - e.RegisteredCount
		out = append(out, t)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------- attendance

// Check-in outcomes. Only CheckInOK creates an attendance record.
const (
	CheckInOK              = "checked_in"
	CheckInAlready         = "already_checked_in"
	CheckInUnknownTicket   = "unknown_ticket"
	CheckInWrongEvent      = "wrong_event"
	CheckInCancelledTicket = "cancelled_ticket"
	CheckInTooEarly        = "too_early"
	CheckInEventEnded      = "event_ended"
)

// CheckInOpensBefore is how long before the start tickets can be scanned.
// Check-in closes when the event ends.
const CheckInOpensBefore = 2 * time.Hour

// CheckInResult describes one scan.
type CheckInResult struct {
	Result         string     `json:"result"`
	RegistrationID int64      `json:"registration_id,omitempty"`
	StudentName    string     `json:"student_name,omitempty"`
	CheckedInAt    *time.Time `json:"checked_in_at,omitempty"`
}

// CheckIn confirms attendance by ticket code. The attendance table has the
// registration as primary key and the insert uses ON CONFLICT DO NOTHING, so
// any number of repeated or simultaneous scans yields one record. Every scan
// attempt is written to scan_log. Tickets are accepted from CheckInOpensBefore
// before the start until the end of the event.
func (s *Service) CheckIn(ctx context.Context, user User, eventID int64, ticketCode string) (CheckInResult, error) {
	ticketCode = strings.ToUpper(strings.TrimSpace(ticketCode))

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return CheckInResult{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var clubID int64
	var tooEarly, ended bool
	if err := tx.QueryRow(ctx,
		`SELECT club_id, now() < starts_at - make_interval(secs => $2), now() >= ends_at
		   FROM events WHERE id = $1`,
		eventID, CheckInOpensBefore.Seconds()).Scan(&clubID, &tooEarly, &ended); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CheckInResult{}, ErrNotFound
		}
		return CheckInResult{}, err
	}
	ok, err := s.canManageClub(ctx, tx, user, clubID)
	if err != nil {
		return CheckInResult{}, err
	}
	if !ok {
		return CheckInResult{}, ErrForbidden
	}

	res := CheckInResult{}
	var regEventID int64
	var status string
	err = tx.QueryRow(ctx,
		`SELECT r.id, r.event_id, r.status, u.full_name
		   FROM registrations r JOIN users u ON u.id = r.user_id
		  WHERE r.ticket_code = $1
		  FOR UPDATE OF r`, ticketCode).Scan(&res.RegistrationID, &regEventID, &status, &res.StudentName)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		res = CheckInResult{Result: CheckInUnknownTicket}
	case err != nil:
		return CheckInResult{}, err
	case regEventID != eventID:
		res = CheckInResult{Result: CheckInWrongEvent}
	case status != "active":
		res.Result = CheckInCancelledTicket
	case tooEarly:
		res.Result = CheckInTooEarly
	case ended:
		res.Result = CheckInEventEnded
	default:
		var at time.Time
		err = tx.QueryRow(ctx,
			`INSERT INTO attendance (registration_id, event_id, checked_in_by) VALUES ($1, $2, $3)
			 ON CONFLICT (registration_id) DO NOTHING RETURNING checked_in_at`,
			res.RegistrationID, eventID, user.ID).Scan(&at)
		if errors.Is(err, pgx.ErrNoRows) {
			res.Result = CheckInAlready
			if err := tx.QueryRow(ctx,
				`SELECT checked_in_at FROM attendance WHERE registration_id = $1`,
				res.RegistrationID).Scan(&at); err != nil {
				return CheckInResult{}, err
			}
		} else if err != nil {
			return CheckInResult{}, err
		} else {
			res.Result = CheckInOK
		}
		res.CheckedInAt = &at
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO scan_log (event_id, ticket_code, result, scanned_by) VALUES ($1, $2, $3, $4)`,
		eventID, ticketCode, res.Result, user.ID); err != nil {
		return CheckInResult{}, err
	}
	return res, tx.Commit(ctx)
}

// ---------------------------------------------------------------- report

// ReportRow is one participant line.
type ReportRow struct {
	RegistrationID int64      `json:"registration_id"`
	StudentName    string     `json:"student_name"`
	StudentEmail   string     `json:"student_email"`
	Status         string     `json:"status"`
	RegisteredAt   time.Time  `json:"registered_at"`
	CancelledAt    *time.Time `json:"cancelled_at,omitempty"`
	CheckedInAt    *time.Time `json:"checked_in_at,omitempty"`
}

// ReportTotals are computed from the stored rows, not from client data.
type ReportTotals struct {
	Capacity               int `json:"capacity"`
	ActiveRegistrations    int `json:"active_registrations"`
	CancelledRegistrations int `json:"cancelled_registrations"`
	Attended               int `json:"attended"`
	NoShow                 int `json:"no_show"`
	SeatsLeft              int `json:"seats_left"`
	ScanAttempts           int `json:"scan_attempts"`
	RepeatedScans          int `json:"repeated_scans"`
	RejectedScans          int `json:"rejected_scans"`
}

// Report for one event.
type Report struct {
	Event       Event        `json:"event"`
	GeneratedAt time.Time    `json:"generated_at"`
	Totals      ReportTotals `json:"totals"`
	// Consistent is true when the stored seat counter equals the number of
	// active registration rows and attendance only references active rows.
	Consistent bool        `json:"consistent"`
	Rows       []ReportRow `json:"rows"`
}

// EventReport builds the report in one repeatable-read snapshot so all numbers agree.
func (s *Service) EventReport(ctx context.Context, user User, eventID int64) (Report, error) {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Report{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	ev, err := scanEvent(tx.QueryRow(ctx,
		`SELECT `+eventColumns+` FROM events e JOIN clubs c ON c.id = e.club_id WHERE e.id = $1`, eventID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Report{}, ErrNotFound
	}
	if err != nil {
		return Report{}, err
	}
	ok, err := s.canManageClub(ctx, tx, user, ev.ClubID)
	if err != nil {
		return Report{}, err
	}
	if !ok {
		return Report{}, ErrForbidden
	}

	rows, err := tx.Query(ctx,
		`SELECT r.id, u.full_name, u.email, r.status, r.created_at, r.cancelled_at, a.checked_in_at
		   FROM registrations r
		   JOIN users u ON u.id = r.user_id
		   LEFT JOIN attendance a ON a.registration_id = r.id
		  WHERE r.event_id = $1
		  ORDER BY r.created_at, r.id`, eventID)
	if err != nil {
		return Report{}, err
	}
	rep := Report{Event: ev, GeneratedAt: s.now().UTC(), Rows: []ReportRow{}}
	t := &rep.Totals
	attendedInactive := 0
	for rows.Next() {
		var r ReportRow
		if err := rows.Scan(&r.RegistrationID, &r.StudentName, &r.StudentEmail, &r.Status,
			&r.RegisteredAt, &r.CancelledAt, &r.CheckedInAt); err != nil {
			rows.Close()
			return Report{}, err
		}
		if r.Status == "active" {
			t.ActiveRegistrations++
			if r.CheckedInAt != nil {
				t.Attended++
			}
		} else {
			t.CancelledRegistrations++
			if r.CheckedInAt != nil {
				attendedInactive++
			}
		}
		rep.Rows = append(rep.Rows, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Report{}, err
	}

	if err := tx.QueryRow(ctx,
		`SELECT count(*),
		        count(*) FILTER (WHERE result = $2),
		        count(*) FILTER (WHERE result NOT IN ($2, $3))
		   FROM scan_log WHERE event_id = $1`, eventID, CheckInAlready, CheckInOK,
	).Scan(&t.ScanAttempts, &t.RepeatedScans, &t.RejectedScans); err != nil {
		return Report{}, err
	}

	t.Capacity = ev.Capacity
	t.NoShow = t.ActiveRegistrations - t.Attended
	t.SeatsLeft = ev.Capacity - ev.RegisteredCount
	rep.Consistent = ev.RegisteredCount == t.ActiveRegistrations &&
		ev.RegisteredCount <= ev.Capacity && attendedInactive == 0
	return rep, tx.Commit(ctx)
}
