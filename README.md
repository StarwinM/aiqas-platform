# AIQAS

Development of a Unified Digital Platform for Organizing and Managing Student Events.
Diploma project by **Dzhanin Miras** and **Turemuratov Galymzhan**. Supervisor: **Sadirmekova Zhanna Bakirbayevna**.
Intended pilot: Astana IT University (participation of the university and its clubs is not yet agreed).

AIQAS connects one flow that is currently split across separate tools:

**publish an event → register → receive a QR ticket → confirm attendance → produce a report.**

## Current status

**Updated December 27, 2026, after supervisor feedback on the first stage (issues [#1](https://github.com/StarwinM/aiqas-platform/issues/1) and [#2](https://github.com/StarwinM/aiqas-platform/issues/2)) and the assessment against the 11 pre-defense criteria.**

| Area | Status |
|---|---|
| Analysis and design (stage 1) | Done and submitted at tag [`prob-period-1`](https://github.com/StarwinM/aiqas-platform/tree/prob-period-1). Materials are listed below. |
| Working prototype of the core flow | **Implemented:** publish → register → QR ticket → check-in → report, as a local demo. See [What is implemented](#what-is-implemented). |
| Last-seat race and repeated QR scans | **Checked by automated tests against PostgreSQL.** The results are saved with the application version in [`verification/results/`](verification/results/). |
| Organizer workflow baseline | **Not yet collected: 0 of 3–5 interviews held.** Plan and guide: [`research/12-organizer-process-interview.md`](research/12-organizer-process-interview.md). |
| Literature | 20 scientific publications, 12 of them on the P0 core: [`research/3-literature-review.md`](research/3-literature-review.md). |
| Mockups and database diagram | [High-fidelity mockups](prototype/exports/) limited to P0; [ER diagram](diagrams/exports/aiqas-er.png) of the implemented schema. |
| Milestones | Working dates from January 2027 in [section 10.2](research/10-project-management-and-risks.md). Official defense dates are not known yet. |
| Supervisor feedback | Recorded with the response to each point in [`research/11-supervisor-feedback.md`](research/11-supervisor-feedback.md). |
| AITU SSO | **Not integrated.** Depends on access to the university's integration parameters. The prototype uses demo login. Request, fallback and decision date (February 5, 2027): [`project-management/aitu-sso.md`](project-management/aitu-sso.md). |
| AI assistant | **Not part of the mandatory diploma scope.** It remains a P1 feature (see [Scope](#scope-v1-and-later-stages)). |

### What is implemented

The prototype runs locally with Docker Compose and uses synthetic demo accounts only.

| Step | What works | Correctness guarantee |
|---|---|---|
| Publish | An organizer creates a draft for their club (start, end, registration deadline, seats) and publishes it. Students cannot see drafts. | Organizer scope is checked on the server, with field validation. The end must be after the start and the deadline not after the start. A draft whose deadline has passed cannot be published. |
| Register | A student sees the free seats and the deadline and registers. After the deadline registration is closed. | One conditional `UPDATE` takes the seat in the same transaction as the registration row. A partial unique index allows at most one active registration per student. A repeated request returns the same ticket. |
| Ticket | Each registration has a random ticket code shown as a QR code in "My tickets". | 120-bit random code, unique in the database. |
| Cancel | A student cancels and the seat is released. | Releasing the seat twice is impossible. A ticket cannot be cancelled after check-in or after the event has started. |
| Check-in | An organizer scans the QR with the laptop/phone camera or types the code, from 2 hours before the start until the end of the event. | The attendance primary key is the registration, and the insert uses `ON CONFLICT DO NOTHING`, so a repeated scan reports "already checked in". Unknown, cancelled and wrong-event tickets and scans outside the check-in window are rejected. Every scan is logged. |
| Report | Totals, a participant table and a CSV export. | Built from one database snapshot. A consistency check compares the seat counter with the stored registrations and attendance. |

**Not implemented yet:** notifications and the background worker (River), SSE live updates (pages poll every 5 s), the event catalog filters, PDF export of the report (CSV only), event editing and cancellation by organizers, the administrator role UI, real authentication (AITU SSO), PWA/offline mode, OpenAPI description, CI, load testing (V-08) and backup recovery (V-09).

### Verification results

Run `make verify`. It starts PostgreSQL, recreates a test database, runs `go vet` and all tests, and writes `verification/results/<UTC time>_<commit>.md` and `.log`. The results file records the application version, the Git commit, the Go and PostgreSQL versions and the machine. Test IDs follow the [verification plan](verification/verification-and-evaluation-plan.md):

| Test | Scenario | Expected |
|---|---|---|
| V-03a | 2 students request the last seat at once, repeated in 50 independent events | Exactly 1 confirmed and 1 "event full" in every round |
| V-03b | 1,000 simultaneous attempts for 100 seats (the example from issue #1) | Exactly 100 confirmed, 900 rejected, counter = 100 |
| V-03c | 20 simultaneous requests from one student | 1 registration, the same ticket in every response |
| V-03d | Registration after the deadline with free seats left | Rejected; earlier tickets stay valid |
| V-04 | 10 simultaneous cancellations of one registration | Seat released once |
| V-04b | Cancellation after the event has started | Rejected; seat count unchanged |
| V-05a | 20 scans of one QR ticket (10 simultaneous + 10 sequential) | 1 attendance record; 19 scans "already checked in" |
| V-05b/c | Unknown, wrong-event and cancelled tickets; cancelling after check-in | Rejected; no records created |
| V-05d | Scans more than 2 hours before the start, inside the window and after the end | Accepted only inside the window |
| V-01, V-02 | Wrong role or another club's organizer; invalid event data; drafts | Rejected on the server |
| V-06 | Report on a known data set | Totals equal the stored rows; consistency check passes |
| V-02b | Publishing a draft after its registration deadline | Rejected; the draft stays hidden |
| E2E | The full flow over HTTP: publish, register, last-seat race, double scan, report, CSV | As above, through the real API |

These are functional and concurrency checks on a developer machine. They are not the load test (V-08) or a field pilot, and they do not measure organizer time savings.

## Scope: v1 and later stages

| Stage | Features |
|---|---|
| **v1 (P0, diploma core)** | Login and server-side roles (student, organizer, administrator), event catalog and filters, event creation, publishing, editing and cancellation, capacity-limited registration with duplicate protection, cancellation, personal QR tickets, attendance confirmation, participant lists, notifications about important changes, event reports. |
| **Next stage (P1)** | Waitlist, participation history and achievements, student initiatives, AI assistant for event drafts. |
| **Later (P2)** | Personalized recommendations, team matching, additional universities, payments, extended gamification. |

**AI assistant.** The AI assistant is not part of the mandatory diploma scope. If it is added in P1, it will only prepare an event draft from a short description. The organizer reviews and publishes it manually. Its evaluation is planned separately (drafting time, share of corrected fields). A model failure must not block manual event creation.

**AITU SSO.** The current state is demo login only. Integration needs the university's identity-provider parameters and permission to use them. If they are not available by February 5, 2027, v1 uses its own login with the same server-side role checks and SSO moves to P1. This proposal is to be confirmed with the supervisor: [`project-management/aitu-sso.md`](project-management/aitu-sso.md).

## Problem and evidence

Our starting assumption is that event announcements, registration forms, participant lists and attendance records are spread across separate tools (Telegram, Google Forms, spreadsheets). This leads to repeated data entry, unclear registration status and manual reporting.

**Student survey (October 22–23, 2026, n = 5, all third-year; a questionnaire, not interviews).** Respondents could select several answers:

| Finding | Count | Requirement |
|---|---|---|
| Missing information about free seats | 5 / 5 | FR-04, FR-05: show seats left. *Implemented in the prototype.* |
| Topic/date filters would help | 3 / 5 | FR-03 |
| Found out about an event too late | 2 / 5 | FR-03, FR-11 |
| Unclear whether registration succeeded | 2 / 5 | FR-05, FR-08: explicit confirmation and ticket. *Implemented.* |
| Unclear cancellation process | 2 / 5 | FR-07: self-service cancellation. *Implemented.* |
| Information differed across sources | 2 / 5 | FR-04, FR-11 |

Three respondents register through Google Forms; discovery is mostly through Telegram and friends. The sample is small and self-selected, so it supports student-side requirements only. It does not cover the organizer's workload or give baseline timings. That is the next step (issue #1, point 1): 3–5 interviews, with at least two club organizers and one administration representative. Each organizer walks through one recent event, and we record how requests, attendance and reporting were handled, where errors happened and how long each step took. The guide and recording template are in [`research/12-organizer-process-interview.md`](research/12-organizer-process-interview.md). No organizer data is claimed until it is collected.

Aggregate survey data: [`research/survey-summary.csv`](research/survey-summary.csv). Full analysis: [`research/2-evidence-of-relevance.md`](research/2-evidence-of-relevance.md).

## Stage 1 materials (probationary period 1)

Submitted at tag [`prob-period-1`](https://github.com/StarwinM/aiqas-platform/tree/prob-period-1). The checksums in [`MANIFEST.sha256`](MANIFEST.sha256) refer to the files at that tag. The links below open the current versions; sections changed after the submission differ from the PDF report.

- [Consolidated PDF report](docs/SE-2429_Dzhanin_ProbPeriod1.pdf) and [editable version](docs/SE-2429_Dzhanin_ProbPeriod1.docx)
- [Report sections](research/): proposal, evidence, literature review (8 scientific publications at the tag, 20 now), comparison of 4 existing systems, 3 technology decisions, 14 FR and 9 NFR, architecture, UX, verification plan, risks
- Architecture diagrams (Winter): [editable sources](diagrams/src/) and [exports](diagrams/exports/) for System Context, Use Case and Components
- [UX mockups](prototype/exports/): 3 high-fidelity screens, revised in December 2026 to match P0 ([HTML source](prototype/src/hifi/)), and 5 P0 scenario sheets ([editable SVG](prototype/src/)). The first Paper screens remain [at the tag](https://github.com/StarwinM/aiqas-platform/tree/prob-period-1/prototype/exports)
- [Verification and evaluation plan](verification/verification-and-evaluation-plan.md)
- [Submission checklist](project-management/submission-checklist.md) and [source index](SOURCE_INDEX.md)

## Team and contributions

| Member | Group and GitHub | Stage 1 (analysis and design) | Stage 2 (after supervisor feedback) |
|---|---|---|---|
| Dzhanin Miras | SE-2429, [StarwinM](https://github.com/StarwinM) | Proposal, existing-system comparison, requirements, Use Case diagram, UX mockups, responsibilities and risks, packaging of the stage 1 submission (DEMO-38) | Review of the prototype PR (after the merge). *Planned:* organizer and administration interviews, baseline (issue #1 p. 1) |
| Turemuratov Galymzhan | SE-2418, [bananapie228](https://github.com/bananapie228) | Literature review, technology decisions, System Context and Component diagrams, baseline and evaluation method, test plan, README | Core-flow prototype (backend, frontend, tests), verification results, README update (issues #1 p. 2–4, #2) |

Task ownership is tracked in [YouTrack](https://aiqas.youtrack.cloud/agiles/204-0/current) and Git authorship in the commit history. Stage 1 packaging commits made under StarwinM belong to Miras. Each member commits from their own account, and the other member reviews significant changes before they are merged into `main`.

## Technologies

| Area | Choice | In the prototype |
|---|---|---|
| Frontend | Next.js, React, TypeScript; planned PWA | Next.js 16, React 19 |
| Backend | Go modular monolith | Go 1.24, `net/http`, packages `core` (business rules) and `api` (HTTP) |
| Database | PostgreSQL, pgx, sqlc | PostgreSQL 16, pgx v5, embedded SQL migrations (sqlc planned) |
| Background jobs | Go worker with River | not yet |
| API and live updates | HTTP API with OpenAPI; SSE with polling fallback | HTTP/JSON; polling every 5 s |
| Deployment | Docker Compose and CI | Docker Compose |

## Running the prototype

Requirements: Docker Desktop, Go 1.24+ and Node 20+ (Go and Node only for tests and local development).

```bash
make up        # db + api + web, then open http://localhost:3000
make verify    # automated checks; results go to verification/results/
make down
```

**Demo script (about 3 minutes):**

1. Log in as **Demo Organizer**, create an event with 2 seats and publish it. The form suggests a start in one hour, so check-in is already open. For an event that starts later, check-in opens 2 hours before the start.
2. In a second browser window (or a private window), log in as **Demo Student 01** and register. The ticket with its QR code appears in "My tickets".
3. Log in as Student 02 and Student 03 in two more windows, then press "Register" in both. Only one gets the last seat; the other sees "no seats left". The automated test V-03a covers the truly simultaneous case.
4. As the organizer, open "Отметка QR" and scan Student 01's QR with the camera, or paste the code. Scan it again: the result is "already checked in" and no second record is created.
5. Open "Отчёт": registered 2, attended 1–2, the consistency check passes, and the CSV can be downloaded.

The API alone is available at `http://localhost:8080` (`GET /api/version` shows the build). Demo login is enabled only with `DEMO_MODE=true`.

## Repository structure

```text
backend/        Go API: cmd/api (entry point), internal/core (business rules + tests),
                internal/api (HTTP + end-to-end test), internal/db (migrations, demo seed)
frontend/       Next.js interface (student catalog and tickets, organizer events, QR scanner, report)
scripts/        verify.sh: runs the checks and saves results with the version
verification/   Verification plan and saved results
research/       Report sections, survey summary, supervisor feedback, interview guide
docs/           Stage 1 report (PDF, DOCX)
diagrams/       Editable diagram sources and exports
prototype/      UX mockups and scenario sheets
```

## Working with Git and YouTrack

Each meaningful work item has a YouTrack task. Its ID goes into the branch name and the commit message. Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/) with the task ID as the scope, for example branch `DEMO-26-requirements` and commit `docs(DEMO-26): clarify registration acceptance criteria`. Commits before December 27, 2026 use the older form `DEMO-26: Clarify …`. Changes go through a pull request that links the task and describes how the work was checked. The other member reviews it before merging into `main`. Passwords, tokens and real student data are never committed; the demo uses synthetic data only. Submission versions are tagged (`prob-period-1`, then `pre-defense-2`, `final-pre-defense`), and submitted tags are never moved.
