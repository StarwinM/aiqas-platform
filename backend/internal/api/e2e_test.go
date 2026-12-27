package api_test

// End-to-end check of the scenario requested in issues #1 and #2, through the
// real HTTP API and a real PostgreSQL:
//
//	organizer publishes an event -> students register and get QR tickets ->
//	two students compete for the last seat -> organizer scans tickets, one of
//	them twice -> the report shows the stored result.
//
// Runs only when AIQAS_TEST_DATABASE_URL is set.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/StarwinM/aiqas-platform/backend/internal/api"
	"github.com/StarwinM/aiqas-platform/backend/internal/core"
	"github.com/StarwinM/aiqas-platform/backend/internal/db"
)

type client struct {
	t     *testing.T
	base  string
	token string
}

func (c *client) do(method, path string, body any, out any) int {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s: decode %q: %v", method, path, data, err)
		}
	}
	return resp.StatusCode
}

func login(t *testing.T, base, email string) *client {
	t.Helper()
	c := &client{t: t, base: base}
	var out struct {
		Token string `json:"token"`
	}
	if code := c.do("POST", "/api/auth/demo-login", map[string]string{"email": email}, &out); code != 200 {
		t.Fatalf("login %s: HTTP %d", email, code)
	}
	c.token = out.Token
	return c
}

func TestE2E_CoreFlow_PublishRegisterLastSeatScanReport(t *testing.T) {
	url := os.Getenv("AIQAS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("AIQAS_TEST_DATABASE_URL not set; skipping database test")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	// Isolated synthetic club, organizer and three students.
	tag := fmt.Sprintf("e2e%d", time.Now().UnixNano())
	var clubID, orgID int64
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(pool.QueryRow(ctx, `INSERT INTO clubs (name) VALUES ($1) RETURNING id`, "club-"+tag).Scan(&clubID))
	must(pool.QueryRow(ctx, `INSERT INTO users (email, full_name, role) VALUES ($1, 'E2E Organizer', 'organizer') RETURNING id`,
		"org-"+tag+"@test.local").Scan(&orgID))
	_, err = pool.Exec(ctx, `INSERT INTO club_organizers VALUES ($1, $2)`, clubID, orgID)
	must(err)
	students := []string{"a-" + tag + "@test.local", "b-" + tag + "@test.local", "c-" + tag + "@test.local"}
	for i, email := range students {
		_, err := pool.Exec(ctx, `INSERT INTO users (email, full_name, role) VALUES ($1, $2, 'student')`,
			email, fmt.Sprintf("E2E Student %c", 'A'+i))
		must(err)
	}

	srv := httptest.NewServer(api.New(core.New(pool), api.BuildInfo{Version: "test"}, true,
		slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()

	var log strings.Builder
	step := func(format string, a ...any) { fmt.Fprintf(&log, format+"\n", a...) }

	// 1. Organizer creates and publishes an event with 2 seats.
	org := login(t, srv.URL, "org-"+tag+"@test.local")
	var ev core.Event
	code := org.do("POST", "/api/events", map[string]any{
		"club_id": clubID, "title": "AIQAS demo meetup", "location": "C1.2.240",
		"starts_at":             time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		"ends_at":               time.Now().Add(3 * time.Hour).UTC().Format(time.RFC3339),
		"registration_deadline": time.Now().Add(30 * time.Minute).UTC().Format(time.RFC3339),
		"capacity":              2,
	}, &ev)
	if code != 201 || ev.Status != "draft" {
		t.Fatalf("create: HTTP %d %+v", code, ev)
	}
	if code = org.do("POST", fmt.Sprintf("/api/events/%d/publish", ev.ID), nil, &ev); code != 200 || ev.Status != "published" {
		t.Fatalf("publish: HTTP %d %+v", code, ev)
	}
	step("1. organizer published event #%d, capacity %d -> status=%s", ev.ID, ev.Capacity, ev.Status)

	// 2. Student A registers and receives a ticket; a repeated click returns the same ticket.
	a := login(t, srv.URL, students[0])
	var regA struct {
		Registration core.Registration `json:"registration"`
		Created      bool              `json:"created"`
	}
	if code = a.do("POST", fmt.Sprintf("/api/events/%d/registrations", ev.ID), nil, &regA); code != 201 {
		t.Fatalf("register A: HTTP %d", code)
	}
	var again struct {
		Registration core.Registration `json:"registration"`
	}
	if code = a.do("POST", fmt.Sprintf("/api/events/%d/registrations", ev.ID), nil, &again); code != 200 ||
		again.Registration.TicketCode != regA.Registration.TicketCode {
		t.Fatalf("repeat register A: HTTP %d", code)
	}
	step("2. student A registered (HTTP 201), ticket issued; repeated request -> HTTP 200, same ticket")

	// 3. Students B and C request the last seat at the same moment.
	b, c := login(t, srv.URL, students[1]), login(t, srv.URL, students[2])
	codes := make([]int, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, cl := range []*client{b, c} {
		wg.Add(1)
		go func(i int, cl *client) {
			defer wg.Done()
			<-start
			codes[i] = cl.do("POST", fmt.Sprintf("/api/events/%d/registrations", ev.ID), nil, nil)
		}(i, cl)
	}
	close(start)
	wg.Wait()
	won, lost := 0, 0
	for _, cd := range codes {
		switch cd {
		case 201:
			won++
		case 409:
			lost++
		}
	}
	if won != 1 || lost != 1 {
		t.Fatalf("last seat: HTTP codes %v, want one 201 and one 409", codes)
	}
	winner := b
	if codes[1] == 201 {
		winner = c
	}
	step("3. B and C requested the last seat simultaneously -> HTTP %v: exactly one confirmed, one rejected (event_full)", codes)

	// 4. Organizer scans A's QR twice, then the winner's.
	var s1, s2 core.CheckInResult
	org.do("POST", fmt.Sprintf("/api/events/%d/check-ins", ev.ID), map[string]string{"ticket_code": regA.Registration.TicketCode}, &s1)
	org.do("POST", fmt.Sprintf("/api/events/%d/check-ins", ev.ID), map[string]string{"ticket_code": regA.Registration.TicketCode}, &s2)
	if s1.Result != core.CheckInOK || s2.Result != core.CheckInAlready {
		t.Fatalf("scans of A: %s, %s", s1.Result, s2.Result)
	}
	var tickets []core.Ticket
	winner.do("GET", "/api/me/tickets", nil, &tickets)
	if len(tickets) != 1 {
		t.Fatalf("winner tickets: %d", len(tickets))
	}
	var s3 core.CheckInResult
	org.do("POST", fmt.Sprintf("/api/events/%d/check-ins", ev.ID), map[string]string{"ticket_code": tickets[0].TicketCode}, &s3)
	if s3.Result != core.CheckInOK {
		t.Fatalf("scan of winner: %s", s3.Result)
	}
	step("4. A's QR scanned twice -> %s, then %s (no second record); winner's QR -> %s", s1.Result, s2.Result, s3.Result)

	// 5. A student cannot read the report; the organizer's report matches the scenario.
	if code = a.do("GET", fmt.Sprintf("/api/events/%d/report", ev.ID), nil, nil); code != 403 {
		t.Fatalf("student report access: HTTP %d, want 403", code)
	}
	var rep core.Report
	if code = org.do("GET", fmt.Sprintf("/api/events/%d/report", ev.ID), nil, &rep); code != 200 {
		t.Fatalf("report: HTTP %d", code)
	}
	tot := rep.Totals
	if tot.ActiveRegistrations != 2 || tot.Attended != 2 || tot.NoShow != 0 || tot.SeatsLeft != 0 ||
		tot.ScanAttempts != 3 || tot.RepeatedScans != 1 || !rep.Consistent {
		t.Fatalf("report: %+v consistent=%v", tot, rep.Consistent)
	}
	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/events/%d/report.csv", srv.URL, ev.ID), nil)
	req.Header.Set("Authorization", "Bearer "+org.token)
	resp, err := http.DefaultClient.Do(req)
	must(err)
	csvBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if lines := strings.Count(strings.TrimSpace(string(csvBody)), "\n"); lines != 2 {
		t.Fatalf("csv has %d data lines, want 2:\n%s", lines, csvBody)
	}
	step("5. student -> report HTTP 403; organizer report: registered=%d attended=%d no_show=%d seats_left=%d scans=%d repeated=%d consistent=%v; CSV has 2 participant rows",
		tot.ActiveRegistrations, tot.Attended, tot.NoShow, tot.SeatsLeft, tot.ScanAttempts, tot.RepeatedScans, rep.Consistent)

	t.Logf("RESULT E2E core flow:\n%s", log.String())
}
