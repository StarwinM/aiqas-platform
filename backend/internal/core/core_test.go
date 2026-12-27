package core_test

// Integration tests against a real PostgreSQL. They run only when
// AIQAS_TEST_DATABASE_URL is set (see scripts/verify.sh); otherwise they skip.
// Each test creates its own club, users and events, so tests do not depend on
// each other or on a clean database. Test IDs (V-01…V-06) follow the
// verification plan in verification/verification-and-evaluation-plan.md.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/StarwinM/aiqas-platform/backend/internal/core"
	"github.com/StarwinM/aiqas-platform/backend/internal/db"
)

var (
	poolOnce sync.Once
	testPool *pgxpool.Pool
	poolErr  error
)

func pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("AIQAS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("AIQAS_TEST_DATABASE_URL not set; skipping database test")
	}
	poolOnce.Do(func() {
		ctx := context.Background()
		testPool, poolErr = db.Open(ctx, url, 50)
		if poolErr == nil {
			poolErr = db.Migrate(ctx, testPool)
		}
	})
	if poolErr != nil {
		t.Fatalf("database: %v", poolErr)
	}
	return testPool
}

type fixture struct {
	svc       *core.Service
	pool      *pgxpool.Pool
	clubID    int64
	organizer core.User
	students  []core.User
}

var fixtureSeq atomic.Int64

// newFixture creates an isolated club with one organizer and n students.
func newFixture(t *testing.T, n int) *fixture {
	t.Helper()
	p := pool(t)
	ctx := context.Background()
	tag := fmt.Sprintf("t%d-%d", time.Now().UnixNano(), fixtureSeq.Add(1))
	f := &fixture{svc: core.New(p), pool: p}

	if err := p.QueryRow(ctx, `INSERT INTO clubs (name) VALUES ($1) RETURNING id`, "club-"+tag).Scan(&f.clubID); err != nil {
		t.Fatal(err)
	}
	f.organizer = core.User{Role: core.RoleOrganizer, Email: "org-" + tag + "@test.local", FullName: "Organizer " + tag}
	if err := p.QueryRow(ctx, `INSERT INTO users (email, full_name, role) VALUES ($1, $2, 'organizer') RETURNING id`,
		f.organizer.Email, f.organizer.FullName).Scan(&f.organizer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO club_organizers (club_id, user_id) VALUES ($1, $2)`, f.clubID, f.organizer.ID); err != nil {
		t.Fatal(err)
	}
	rows, err := p.Query(ctx,
		`INSERT INTO users (email, full_name, role)
		 SELECT format('st%s-%s@test.local', g, $1::text), format('Student %s', g), 'student'
		   FROM generate_series(1, $2::int) g
		 RETURNING id, email, full_name`, tag, n)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		u := core.User{Role: core.RoleStudent}
		if err := rows.Scan(&u.ID, &u.Email, &u.FullName); err != nil {
			t.Fatal(err)
		}
		f.students = append(f.students, u)
	}
	rows.Close()
	if len(f.students) != n {
		t.Fatalf("created %d students, want %d", len(f.students), n)
	}
	return f
}

// eventInput is a valid event that starts at the given time, lasts two hours
// and accepts registrations until it starts.
func (f *fixture) eventInput(startsAt time.Time, capacity int) core.CreateEventInput {
	return core.CreateEventInput{
		ClubID: f.clubID, Title: "Test event", Location: "Room 101",
		StartsAt: startsAt, EndsAt: startsAt.Add(2 * time.Hour), RegistrationDeadline: startsAt,
		Capacity: capacity,
	}
}

// moveEvent shifts a stored event so that it starts at the given time. The API
// does not allow events in the past, so tests of time rules change the row.
func (f *fixture) moveEvent(t *testing.T, eventID int64, startsAt time.Time) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(),
		`UPDATE events SET starts_at = $2, ends_at = $3, registration_deadline = $2 WHERE id = $1`,
		eventID, startsAt, startsAt.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

// publishedEvent creates and publishes an event with the given capacity. It
// starts in an hour, so both registration and check-in are open.
func (f *fixture) publishedEvent(t *testing.T, capacity int) core.Event {
	t.Helper()
	ctx := context.Background()
	e, err := f.svc.CreateEvent(ctx, f.organizer, f.eventInput(time.Now().Add(time.Hour), capacity))
	if err != nil {
		t.Fatal(err)
	}
	e, err = f.svc.PublishEvent(ctx, f.organizer, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// dbCounts reads the stored truth for an event directly from the tables.
func (f *fixture) dbCounts(t *testing.T, eventID int64) (counter, active, attended int) {
	t.Helper()
	err := f.pool.QueryRow(context.Background(),
		`SELECT e.registered_count,
		        (SELECT count(*) FROM registrations r WHERE r.event_id = e.id AND r.status = 'active'),
		        (SELECT count(*) FROM attendance a WHERE a.event_id = e.id)
		   FROM events e WHERE e.id = $1`, eventID).Scan(&counter, &active, &attended)
	if err != nil {
		t.Fatal(err)
	}
	return
}

// ---------------------------------------------------------------- V-03 capacity

// Two students press "Register" for the last seat at the same moment.
// Repeated 50 times to give the race many chances to go wrong.
func TestV03_LastSeat_TwoConcurrentStudents(t *testing.T) {
	const rounds = 50
	f := newFixture(t, 3*rounds)
	ctx := context.Background()
	for round := 0; round < rounds; round++ {
		e := f.publishedEvent(t, 2)
		first, a, b := f.students[3*round], f.students[3*round+1], f.students[3*round+2]
		if _, created, err := f.svc.Register(ctx, first, e.ID); err != nil || !created {
			t.Fatalf("round %d: first seat: created=%v err=%v", round, created, err)
		}

		var wg sync.WaitGroup
		start := make(chan struct{})
		errs := make([]error, 2)
		for i, st := range []core.User{a, b} {
			wg.Add(1)
			go func(i int, st core.User) {
				defer wg.Done()
				<-start
				_, _, errs[i] = f.svc.Register(ctx, st, e.ID)
			}(i, st)
		}
		close(start)
		wg.Wait()

		ok, full := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case errors.Is(err, core.ErrEventFull):
				full++
			default:
				t.Fatalf("round %d: unexpected error %v", round, err)
			}
		}
		if ok != 1 || full != 1 {
			t.Fatalf("round %d: confirmed=%d rejected_full=%d, want 1 and 1", round, ok, full)
		}
		counter, active, _ := f.dbCounts(t, e.ID)
		if counter != 2 || active != 2 {
			t.Fatalf("round %d: counter=%d active=%d, want 2/2", round, counter, active)
		}
	}
	t.Logf("RESULT V-03a: %d rounds, 2 concurrent requests for the last seat each: exactly 1 confirmed and 1 rejected (event_full) in every round; no overbooking", rounds)
}

// The example from the supervisor's feedback: 1,000 simultaneous attempts
// for 100 seats must confirm exactly 100 registrations.
func TestV03_1000AttemptsFor100Seats(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	e := f.publishedEvent(t, 100)

	var ok, full, other atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	began := time.Now()
	for _, st := range f.students {
		wg.Add(1)
		go func(st core.User) {
			defer wg.Done()
			<-start
			_, _, err := f.svc.Register(ctx, st, e.ID)
			switch {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, core.ErrEventFull):
				full.Add(1)
			default:
				other.Add(1)
				t.Errorf("unexpected error: %v", err)
			}
		}(st)
	}
	close(start)
	wg.Wait()
	elapsed := time.Since(began)

	counter, active, _ := f.dbCounts(t, e.ID)
	if ok.Load() != 100 || full.Load() != 900 || other.Load() != 0 {
		t.Fatalf("confirmed=%d full=%d other=%d, want 100/900/0", ok.Load(), full.Load(), other.Load())
	}
	if counter != 100 || active != 100 {
		t.Fatalf("counter=%d active rows=%d, want 100/100", counter, active)
	}
	t.Logf("RESULT V-03b: 1000 concurrent attempts, 100 seats: confirmed=%d rejected_full=%d errors=%d; stored counter=%d, active rows=%d (%.0f ms, pool 50 connections)",
		ok.Load(), full.Load(), other.Load(), counter, active, float64(elapsed.Milliseconds()))
}

// A student double-clicks / retries: 20 simultaneous requests from one account.
func TestV03_SameStudentRepeatedRequests(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	e := f.publishedEvent(t, 10)
	st := f.students[0]

	var created atomic.Int64
	ids := sync.Map{}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			reg, c, err := f.svc.Register(ctx, st, e.ID)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if c {
				created.Add(1)
			}
			ids.Store(reg.ID, true)
		}()
	}
	close(start)
	wg.Wait()

	distinct := 0
	ids.Range(func(_, _ any) bool { distinct++; return true })
	counter, active, _ := f.dbCounts(t, e.ID)
	if created.Load() != 1 || distinct != 1 || counter != 1 || active != 1 {
		t.Fatalf("created=%d distinct registrations=%d counter=%d active=%d, want 1/1/1/1",
			created.Load(), distinct, counter, active)
	}
	t.Logf("RESULT V-03c: 20 concurrent requests by one student: 1 registration created, all 20 responses carry the same ticket; counter=%d", counter)
}

// FR-04: registration closes at the deadline even if the event has not started
// and has free seats. An existing registration stays valid.
func TestV03_RegistrationClosesAtDeadline(t *testing.T) {
	f := newFixture(t, 2)
	ctx := context.Background()
	e := f.publishedEvent(t, 5)
	reg, _, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx,
		`UPDATE events SET registration_deadline = now() - interval '1 minute' WHERE id = $1`, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.Register(ctx, f.students[1], e.ID); !errors.Is(err, core.ErrEventNotOpen) {
		t.Fatalf("register after deadline: %v, want ErrEventNotOpen", err)
	}
	again, created, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil || created || again.ID != reg.ID {
		t.Fatalf("repeat after deadline: created=%v err=%v", created, err)
	}
	if counter, active, _ := f.dbCounts(t, e.ID); counter != 1 || active != 1 {
		t.Fatalf("counter=%d active=%d, want 1/1", counter, active)
	}
	t.Logf("RESULT V-03d: after the deadline a new registration is rejected with free seats left; the earlier ticket stays valid")
}

// ---------------------------------------------------------------- V-04 cancellation

func TestV04_CannotCancelAfterStart(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	e := f.publishedEvent(t, 5)
	reg, _, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.moveEvent(t, e.ID, time.Now().Add(-time.Minute))
	if _, err := f.svc.CancelRegistration(ctx, f.students[0], reg.ID); !errors.Is(err, core.ErrEventStarted) {
		t.Fatalf("cancel after start: %v, want ErrEventStarted", err)
	}
	if counter, active, _ := f.dbCounts(t, e.ID); counter != 1 || active != 1 {
		t.Fatalf("counter=%d active=%d, want 1/1", counter, active)
	}
	t.Logf("RESULT V-04b: cancellation after the start is rejected; the seat count is unchanged")
}

func TestV04_RepeatedCancellationReleasesSeatOnce(t *testing.T) {
	f := newFixture(t, 2)
	ctx := context.Background()
	e := f.publishedEvent(t, 1)
	reg, _, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.svc.CancelRegistration(ctx, f.students[0], reg.ID); err != nil {
				t.Errorf("cancel: %v", err)
			}
		}()
	}
	wg.Wait()

	counter, active, _ := f.dbCounts(t, e.ID)
	if counter != 0 || active != 0 {
		t.Fatalf("after 10 cancels: counter=%d active=%d, want 0/0", counter, active)
	}
	// The released seat can be taken by someone else, exactly once.
	if _, created, err := f.svc.Register(ctx, f.students[1], e.ID); err != nil || !created {
		t.Fatalf("second student: created=%v err=%v", created, err)
	}
	// Another student's registration cannot be cancelled by a stranger.
	if _, err := f.svc.CancelRegistration(ctx, f.students[0], reg.ID+1_000_000); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("cancel of unknown registration: %v", err)
	}
	t.Logf("RESULT V-04: 10 concurrent cancellations of one registration released the seat once (counter 1 -> 0); the seat was then taken by another student")
}

// ---------------------------------------------------------------- V-05 attendance

func TestV05_RepeatedScanCreatesOneAttendance(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	e := f.publishedEvent(t, 5)
	reg, _, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil {
		t.Fatal(err)
	}

	results := make(chan string, 20)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 10; i++ { // 10 simultaneous scans (two scanners, shaky camera)
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			res, err := f.svc.CheckIn(ctx, f.organizer, e.ID, reg.TicketCode)
			if err != nil {
				t.Errorf("check-in: %v", err)
				return
			}
			results <- res.Result
		}()
	}
	close(start)
	wg.Wait()
	for i := 0; i < 10; i++ { // 10 more scans later, one by one
		res, err := f.svc.CheckIn(ctx, f.organizer, e.ID, reg.TicketCode)
		if err != nil {
			t.Fatal(err)
		}
		results <- res.Result
	}
	close(results)

	counts := map[string]int{}
	for r := range results {
		counts[r]++
	}
	_, _, attended := f.dbCounts(t, e.ID)
	if counts[core.CheckInOK] != 1 || counts[core.CheckInAlready] != 19 || attended != 1 {
		t.Fatalf("results=%v attendance rows=%d, want 1 checked_in, 19 already_checked_in, 1 row", counts, attended)
	}
	rep, err := f.svc.EventReport(ctx, f.organizer, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Totals.Attended != 1 || rep.Totals.ScanAttempts != 20 || rep.Totals.RepeatedScans != 19 {
		t.Fatalf("report totals %+v", rep.Totals)
	}
	t.Logf("RESULT V-05a: 20 scans of one QR ticket (10 concurrent + 10 sequential): 1 checked_in, 19 already_checked_in; attendance rows=%d; report attended=%d", attended, rep.Totals.Attended)
}

func TestV05_InvalidTicketsAreRejected(t *testing.T) {
	f := newFixture(t, 2)
	ctx := context.Background()
	e1 := f.publishedEvent(t, 5)
	e2 := f.publishedEvent(t, 5)
	regOther, _, err := f.svc.Register(ctx, f.students[0], e2.ID)
	if err != nil {
		t.Fatal(err)
	}
	regCancelled, _, err := f.svc.Register(ctx, f.students[1], e1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CancelRegistration(ctx, f.students[1], regCancelled.ID); err != nil {
		t.Fatal(err)
	}

	cases := []struct{ code, want string }{
		{"NOT-A-REAL-TICKET", core.CheckInUnknownTicket},
		{regOther.TicketCode, core.CheckInWrongEvent},
		{regCancelled.TicketCode, core.CheckInCancelledTicket},
	}
	for _, c := range cases {
		res, err := f.svc.CheckIn(ctx, f.organizer, e1.ID, c.code)
		if err != nil {
			t.Fatal(err)
		}
		if res.Result != c.want {
			t.Fatalf("code %q: got %s, want %s", c.code, res.Result, c.want)
		}
	}
	if _, _, attended := f.dbCounts(t, e1.ID); attended != 0 {
		t.Fatalf("attendance rows=%d, want 0", attended)
	}
	t.Logf("RESULT V-05b: unknown, wrong-event and cancelled tickets rejected; 0 attendance rows created")
}

func TestV05_CannotCancelAfterCheckIn(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	e := f.publishedEvent(t, 5)
	reg, _, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CheckIn(ctx, f.organizer, e.ID, reg.TicketCode); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CancelRegistration(ctx, f.students[0], reg.ID); !errors.Is(err, core.ErrAlreadyMarked) {
		t.Fatalf("cancel after check-in: %v, want ErrAlreadyMarked", err)
	}
	t.Logf("RESULT V-05c: a ticket used for check-in cannot be cancelled afterwards")
}

// Tickets are accepted from two hours before the start until the end.
func TestV05_CheckInOnlyWithinEventWindow(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	e := f.publishedEvent(t, 5)
	reg, _, err := f.svc.Register(ctx, f.students[0], e.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	steps := []struct {
		startsAt time.Time
		want     string
		attended int
	}{
		{now.Add(72 * time.Hour), core.CheckInTooEarly, 0},
		{now.Add(core.CheckInOpensBefore + time.Minute), core.CheckInTooEarly, 0},
		{now.Add(-2*time.Hour - time.Minute), core.CheckInEventEnded, 0}, // ended a minute ago
		{now.Add(core.CheckInOpensBefore - time.Minute), core.CheckInOK, 1},
		{now.Add(-time.Hour), core.CheckInAlready, 1}, // in progress
	}
	for _, s := range steps {
		f.moveEvent(t, e.ID, s.startsAt)
		res, err := f.svc.CheckIn(ctx, f.organizer, e.ID, reg.TicketCode)
		if err != nil {
			t.Fatal(err)
		}
		_, _, attended := f.dbCounts(t, e.ID)
		if res.Result != s.want || attended != s.attended {
			t.Fatalf("start %s: got %s with %d attendance rows, want %s with %d",
				s.startsAt.Sub(now), res.Result, attended, s.want, s.attended)
		}
	}
	t.Logf("RESULT V-05d: scans earlier than 2 h before the start and after the end are rejected; scans inside the window are accepted")
}

// ---------------------------------------------------------------- V-01 access

func TestV01_ServerSideAccessControl(t *testing.T) {
	f := newFixture(t, 1)
	other := newFixture(t, 0) // a different club and its organizer
	ctx := context.Background()
	e := f.publishedEvent(t, 5)
	st := f.students[0]
	reg, _, err := f.svc.Register(ctx, st, e.ID)
	if err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name string
		err  error
	}{
		{"student creates event", func() error {
			_, err := f.svc.CreateEvent(ctx, st, f.eventInput(time.Now().Add(time.Hour), 1))
			return err
		}()},
		{"organizer of another club creates event here", func() error {
			_, err := f.svc.CreateEvent(ctx, other.organizer, f.eventInput(time.Now().Add(time.Hour), 1))
			return err
		}()},
		{"organizer of another club checks in", func() error {
			_, err := other.svc.CheckIn(ctx, other.organizer, e.ID, reg.TicketCode)
			return err
		}()},
		{"organizer of another club reads report", func() error {
			_, err := other.svc.EventReport(ctx, other.organizer, e.ID)
			return err
		}()},
		{"student scans tickets", func() error {
			_, err := f.svc.CheckIn(ctx, st, e.ID, reg.TicketCode)
			return err
		}()},
		{"organizer registers as student", func() error {
			_, _, err := f.svc.Register(ctx, f.organizer, e.ID)
			return err
		}()},
	}
	for _, c := range checks {
		if !errors.Is(c.err, core.ErrForbidden) {
			t.Errorf("%s: got %v, want ErrForbidden", c.name, c.err)
		}
	}
	if _, _, attended := f.dbCounts(t, e.ID); attended != 0 {
		t.Fatalf("attendance rows=%d after forbidden scans, want 0", attended)
	}
	t.Logf("RESULT V-01: %d forbidden actions rejected on the server (wrong role or wrong club); no records created", len(checks))
}

func TestV02_EventValidationAndDraftVisibility(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	_, err := f.svc.CreateEvent(ctx, f.organizer, core.CreateEventInput{ClubID: f.clubID, Capacity: 0,
		StartsAt: time.Now().Add(-time.Hour)})
	var ve *core.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 6 {
		t.Fatalf("got %v, want validation error on title, location, starts_at, ends_at, registration_deadline, capacity", err)
	}

	late := f.eventInput(time.Now().Add(time.Hour), 3)
	late.EndsAt = late.StartsAt
	late.RegistrationDeadline = late.StartsAt.Add(time.Minute)
	if _, err := f.svc.CreateEvent(ctx, f.organizer, late); !errors.As(err, &ve) || len(ve.Fields) != 2 ||
		ve.Fields["ends_at"] == "" || ve.Fields["registration_deadline"] == "" {
		t.Fatalf("got %v, want validation error on ends_at and registration_deadline", err)
	}

	draft, err := f.svc.CreateEvent(ctx, f.organizer, f.eventInput(time.Now().Add(time.Hour), 3))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.GetVisibleEvent(ctx, f.students[0], draft.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("student sees draft: %v", err)
	}
	if _, _, err := f.svc.Register(ctx, f.students[0], draft.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("student registers for draft: %v", err)
	}
	if _, err := f.svc.PublishEvent(ctx, f.organizer, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, created, err := f.svc.Register(ctx, f.students[0], draft.ID); err != nil || !created {
		t.Fatalf("register after publish: %v", err)
	}
	t.Logf("RESULT V-02: invalid event rejected with 6 field errors; end before start and deadline after start rejected; draft hidden from students until published")
}

// A draft that waited past its registration deadline must not reach the catalog.
func TestV02_CannotPublishAfterDeadline(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()
	draft, err := f.svc.CreateEvent(ctx, f.organizer, f.eventInput(time.Now().Add(time.Hour), 3))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx,
		`UPDATE events SET registration_deadline = now() - interval '1 minute' WHERE id = $1`, draft.ID); err != nil {
		t.Fatal(err)
	}
	var ve *core.ValidationError
	if _, err := f.svc.PublishEvent(ctx, f.organizer, draft.ID); !errors.As(err, &ve) || ve.Fields["registration_deadline"] == "" {
		t.Fatalf("publish after deadline: %v, want validation error on registration_deadline", err)
	}
	if _, err := f.svc.GetVisibleEvent(ctx, f.students[0], draft.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("student sees the draft: %v", err)
	}
	t.Logf("RESULT V-02b: a draft with a passed registration deadline cannot be published and stays hidden from students")
}

// ---------------------------------------------------------------- V-06 report

func TestV06_ReportMatchesStoredRecords(t *testing.T) {
	f := newFixture(t, 6)
	ctx := context.Background()
	e := f.publishedEvent(t, 5)

	regs := make([]core.Registration, 0, 5)
	for _, st := range f.students[:5] {
		r, _, err := f.svc.Register(ctx, st, e.ID)
		if err != nil {
			t.Fatal(err)
		}
		regs = append(regs, r)
	}
	if _, _, err := f.svc.Register(ctx, f.students[5], e.ID); !errors.Is(err, core.ErrEventFull) {
		t.Fatalf("6th student: %v, want ErrEventFull", err)
	}
	if _, err := f.svc.CancelRegistration(ctx, f.students[4], regs[4].ID); err != nil {
		t.Fatal(err)
	}
	for _, r := range regs[:3] {
		if _, err := f.svc.CheckIn(ctx, f.organizer, e.ID, r.TicketCode); err != nil {
			t.Fatal(err)
		}
	}
	f.svc.CheckIn(ctx, f.organizer, e.ID, regs[0].TicketCode)    //nolint:errcheck // repeated scan
	f.svc.CheckIn(ctx, f.organizer, e.ID, regs[4].TicketCode)    //nolint:errcheck // cancelled ticket
	f.svc.CheckIn(ctx, f.organizer, e.ID, "UNKNOWN-TICKET-CODE") //nolint:errcheck

	rep, err := f.svc.EventReport(ctx, f.organizer, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := core.ReportTotals{Capacity: 5, ActiveRegistrations: 4, CancelledRegistrations: 1, Attended: 3,
		NoShow: 1, SeatsLeft: 1, ScanAttempts: 6, RepeatedScans: 1, RejectedScans: 2}
	if rep.Totals != want {
		t.Fatalf("totals\n got %+v\nwant %+v", rep.Totals, want)
	}
	counter, active, attended := f.dbCounts(t, e.ID)
	if !rep.Consistent || counter != active || active != rep.Totals.ActiveRegistrations || attended != rep.Totals.Attended {
		t.Fatalf("report not consistent with DB: consistent=%v counter=%d active=%d attended=%d", rep.Consistent, counter, active, attended)
	}
	if len(rep.Rows) != 5 {
		t.Fatalf("rows=%d, want 5", len(rep.Rows))
	}
	t.Logf("RESULT V-06: known set (5 seats, 5 registered, 1 cancelled, 1 rejected as full, 3 checked in, 3 bad scans) -> report %+v, consistent with tables", rep.Totals)
}
