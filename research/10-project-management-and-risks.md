# 10 Project management and risks

10 Project management and risks

10.1 Distribution of responsibility

Responsibility is assigned in YouTrack: 20 tasks, with 10 owned by Dzhanin Miras and 10 by Turemuratov Galymzhan. The implementation directions below are retained, while research, technical design, and preparation tasks are shared. Each member works under their own account, understands the core event cycle, and reviews the other member's significant changes.

Frontend and UX direction: interface, prototype, student interviews, and user scenario testing. Responsible: Turemuratov Galymzhan.

Backend and data direction: API, data model, integrations, concurrency tests, and deployment. Responsible: Dzhanin Miras.

Jointly: organizer and administration interviews, literature and analog review, requirements and architecture approval, final evaluation, and defense preparation. Each reviews significant changes by the other.

State on December 27, 2026: the core-flow prototype, both backend and frontend, was committed by Galymzhan (DEMO-40, pull request 3). The next P0 work therefore follows the directions above again: Miras takes the backend part of each feature, Galymzhan the frontend part, and each reviews the other's pull requests before merging.

10.2 Milestones and task ownership

10.2.1 Plan from January 2027

These are the team's working dates, proposed on December 27, 2026. The official dates of the second pre-defense and the defense are not recorded here yet. Once the department announces them, M5, M8 and M9 move to one week before the official date. A milestone is closed only when the result in the third column is linked in the repository.

| Milestone | Working date | Result | Responsible | Tasks |
|---|---|---|---|---|
| M1. Feedback corrections | January 15, 2027 | Literature on the P0 core, ER diagram, P0 mockups, milestone plan and registration deadline merged through reviewed pull requests; interview and SSO contacts named | Both | DEMO-23, 29, 30, 33, 37, 40 |
| M2. Organizer evidence | January 29, 2027 | 3–5 interviews recorded (at least two club organizers and one administration representative); current process and baseline times filled in; requirements revised | Miras; Galymzhan takes notes and joins the analysis | DEMO-21, 22, 26, 31 |
| M3. SSO decision | February 5, 2027 | University's answer recorded, or the fallback in [aitu-sso.md](../project-management/aitu-sso.md) applied | Galymzhan | DEMO-33 |
| M4. Remaining P0 features | February 26, 2027 | Catalog filters, event editing and cancellation, notifications with a worker, administrator role, PDF report; tests for each | Miras (backend), Galymzhan (frontend) | New tasks to be created in YouTrack |
| M5. Second pre-defense package | March 5, 2027 | Tag pre-defense-2, updated report and presentation, rehearsed demo | Both | DEMO-35, 39 |
| M6. Technical evaluation | March 26, 2027 | CI, load test V-08, recovery V-09, access and privacy checks V-01 and V-11 with saved results | Miras (load, recovery), Galymzhan (access, privacy) | DEMO-32 |
| M7. User evaluation | April 23, 2027 | UX sessions with six participants and the paired organizer-time study; field pilot only if a club and the university agree | Galymzhan (UX sessions), Miras (time study) | DEMO-31 |
| M8. Final text | May 14, 2027 | Complete thesis text with measured results and limitations; tag final-pre-defense | Both | New tasks to be created in YouTrack |
| M9. Defense | Official date to be announced | Presentation and demo on the tagged version | Both | — |

If M2 slips by more than a week, M4 starts with the features that do not depend on the interviews (catalog filters, event editing and cancellation). If M4 slips, the PDF report is reduced to a printable page first; the core cycle and its tests are not reduced.

10.2.2 First pre-defense plan (October 2026, archived)

The deadlines below match the current YouTrack plan for the October 24 pre-defense. They are planned checkpoints, not evidence that interviews, approvals, or tests have happened.

October 13: proposal and interview preparation; responsibilities, risks, repository basics, and access (DEMO-20, DEMO-21, DEMO-33, DEMO-34).

October 16–17: actual relevance evidence, literature review, analog comparison, and technology decisions (DEMO-22–DEMO-25). Prepared reviews still need peer review and Git traceability.

October 19–20: refine requirements after interviews; review the three diagrams; complete UX scenarios and the evaluation/test plan (DEMO-26–DEMO-32).

October 21–22: obtain substantive feedback from Zhanna Sadirmekova and record resulting decisions and revisions (DEMO-36, DEMO-37).

October 23: verify progressive contributions and reviews, package the exact submission under pre-defense-1, and rehearse the presentation (DEMO-35, DEMO-38, DEMO-39).

Miras owns DEMO-20, 21, 22, 24, 26, 28, 30, 33, 37, and 39: proposal, relevance, analogs, requirements, use cases, UX, coordination, revisions, and presentation.

Galymzhan owns DEMO-23, 25, 27, 29, 31, 32, 34, 35, 36, and 38: literature, technology decisions, context/components, evaluation/testing, repository work, supervisor review, and submission.

Dependency follow-up: Miras coordinates the client/club contacts and confirms baseline and data requirements by October 16 (contact names pending). Galymzhan follows up with the supervisor by October 21 and identifies the university SSO contact by October 13 (name and protocol pending). A delayed external dependency must be recorded in YouTrack and reflected in the scope.

10.3 Risks and dependencies



Risk | Probability / Impact | Mitigation | Trigger and Action

No access to SSO | High / Medium | P0 does not depend on SSO; request and fallback are described in [aitu-sso.md](../project-management/aitu-sso.md). | No parameters by February 5, 2027 — v1 uses its own login, SSO moves to P1.

Demand not confirmed | Medium / High | 3–5 interviews; align pilot and baseline. | No recurring problem — clarify goal and P0.

Scope creep | High / High | Core cycle first; separate P1/P2. | P0 falls behind — defer achievements, AI, and 2nd university.

Seat and QR errors | Medium / High | Transactions, uniqueness, and concurrency tests. | Duplicate or overbooking exists — pause registration pilot until fixed.

Data not aligned | Medium / High | Align composition, roles, storage, and retention; demo on synthetic data. | No resolution — do not use real profiles.

Environment unavailability | Medium / Medium | Backups, recovery, monitoring, and assigned lead. | Outage before event — agreed fallback process and incident log.



Probabilities are preliminary qualitative team estimates. External dependencies: advisor, client representative, SSO parameters, data alignment, pilot clubs, and infrastructure. Assign a contact person and response date for each dependency.

10.4 Git and YouTrack traceability

The AIQAS board contains DEMO-20–DEMO-40, covering proposal, interviews, literature, analogs, technologies, requirements, diagrams, UX, evaluation, repository work, supervisor review, submission, and the core-flow prototype. Tasks have assignees, priorities, acceptance criteria, dependencies, and deadlines in their descriptions. Prepared deliverables are recorded separately from remaining approval, review, and Git publication steps.

YouTrack: https://aiqas.youtrack.cloud/agiles/204-0/current

Repository [E2]: https://github.com/StarwinM/aiqas-platform

Initial Git evidence: README commit 18e9190ba0622230cfba0bb7f3b57dc45aa5d8d5 by Miras / StarwinM. This publication remains part of the history. The current packaging work adds the consolidated report and supporting sources under DEMO-38; the commit/PR and tag are traceable through the repository history.

Commit evidence: https://github.com/StarwinM/aiqas-platform/commit/18e9190ba0622230cfba0bb7f3b57dc45aa5d8d5

Task ownership and Git authorship are distinct. DEMO-34 is assigned to Galymzhan, while the initial README commit was published by Miras. Materials attributed in YouTrack retain their task ownership; packaging commits made through StarwinM belong to Miras. Galymzhan’s own commits start with the core-flow prototype (commits 8923dbd and 4e7f932, pull request 3, December 3, 2026). Miras reviewed that pull request after it was merged. Galymzhan merged pull requests 11–17 on December 27, 2026 and commented on them afterwards; the problems found are corrected in follow-up pull requests. From now on a pull request is merged only after the other member approves it.

Use personal identifiable accounts, task branches, descriptive commits with DEMO IDs, and pull requests explaining changes and checks. The other member performs real review before merge; record revisions and link the PR/commit back to YouTrack. Mark Done only when acceptance criteria are met.

10.5 Submission version and materials manifest

This section describes the package submitted on October 23, 2026 at tag prob-period-1. The current state of the project is in the README.

Submission identifier: prob-period-1. The consolidated PDF and accompanying source materials form one versioned package. The first README-only preparation commit remains available in Git history; the release candidate adds the research, requirements, original Winter diagrams, UX materials, and evaluation plan. The final submitted tag must resolve to this complete package.

Submission snapshot https://github.com/StarwinM/aiqas-platform/tree/prob-period-1

Package content: docs/SE-2429_Dzhanin_ProbPeriod1.pdf; docs/SE-2429_Dzhanin_ProbPeriod1.docx; diagrams/src/*.excalidraw; diagrams/exports/*; prototype/src/*.svg and prototype/exports/*.png; research/survey-summary.csv; verification/verification-and-evaluation-plan.md; project-management/submission-checklist.md; and the supporting materials index.

Known limitations: no executable application or measured outcomes; organizer/client validation and baseline confirmation remain open; peer review and progressive contributions by both personal accounts must be evidenced separately. Publishing this package under Miras’s account is not a claim that Galymzhan authored its Git commits. Supervisor feedback status is stated in Section 11.