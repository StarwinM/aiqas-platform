# 3 Literature review

3 Literature review

3.1 Selection Principle

The review includes 20 scientific publications and related official sources on systems and technologies. Twelve of them [L9–L20] cover the mandatory P0 core: event management systems, attendance confirmation, and correct concurrent registration. The other eight [L1–L8] cover achievements and gamification, which are P1. Selection is thematic: this is not a claimed exhaustive systematic review.

P0 publications were searched in December 2026 in OpenAlex and Crossref with queries on university event management systems, QR attendance, ticket booking and overselling, and concurrency control in database-backed web applications. DOI, authors, venue and pages were checked against these registries. Eight of the twelve P0 works were published in 2021–2026. Four older works are kept because they are the primary sources for the mechanisms used in the project: [L20] describes the serializable isolation level of PostgreSQL, [L15, L16] established the study of concurrency errors in web applications, and [L12] is a direct analogue of QR check-in at university events. P0 works are summarized from their abstracts; the full text was used for [L12] and consulted for [L20].

P1 searches covered gamification in higher education, digital badges, micro-credentials, and extracurricular activities. Their core pertains to 2023–2026; the work of Sailer and Homner (2020) is retained as a baseline meta-analysis. Publisher pages and available texts were used. For each source, the approach, findings, transfer limitations to AIQAS, and corresponding design decision are highlighted.

Reviews, meta-analyses, and studies allowing justification of AIQAS functions or constraints were included. Promotional forecasts and materials without a clear source were excluded. Technical documentation is considered separately and does not replace scientific publications. Findings from academic learning research are transferred to extracurricular activities only as hypotheses for testing.


3.2 P0 core: event management and attendance

| Source and method | Main finding | Limitation for AIQAS | Project decision |
|---|---|---|---|
| [L9] Blancaflor et al., 2021. Web prototype for student organizations of Mapúa University, usability test planned with the student affairs office and organizations | One platform for event application, implementation and post-activity evaluation is proposed to reduce the organizers' workload and automate documents. | Built for the shift to online events during COVID-19; the abstract gives no measured time savings. | Cover the full cycle up to the report, and measure organizer time against a baseline instead of assuming savings (Section 9.2). |
| [L10] Hadiwiyanti et al., 2022. System Usability Scale evaluation of a campus event management system | The average SUS score is 70.80 ("OK/fair"); some users had difficulty navigating the system. | One system at one university; SUS does not show which step fails. | Record unassisted task success by step, not only a questionnaire (Section 9.4). Keep the P0 navigation short. |
| [L11] Mohd Akin et al., 2024. Mobile application for attendance at residential college events, end-user evaluation | Paper sign-in causes queues, and paper records are easily lost and hard to analyse. The application stores registration, sign-in and attendance history. | Describes one college; the abstract reports high satisfaction but no time measurement. | Ask organizers about queues, lost records and report preparation in the interviews (Section 12). Store attendance as structured records (FR-09, FR-10). |
| [L12] Ayop et al., 2018. University event attendance with QR code and GPS, survey of 20 students | Attendance is accepted only in a time window around the event (from 15 minutes before the start). Users reported faster registration; slow GPS on some phones lowered the scores. | Small sample from one university; GPS adds location data and depends on the phone. | Accept tickets only in a check-in window. Do not collect location: the organizer scans the student's ticket on site. |
| [L13] Liew and Tan, 2021. QR attendance system tested by students of Sunway University | To prevent attendance cheating, the system checks class time, registered device and location in addition to the QR code. | Lectures, where students scan a shared code. In AIQAS the organizer scans a personal ticket. | Use a random personal ticket code, check it on the server for the target event, and log each scan (FR-08, FR-09). |
| [L14] Abdul Aziz and Ismail, 2026. Questionnaire of 30 users of the eCONDEV+ event system, based on TAM and usability heuristics | The system supported 260 participants, 75 jurors and 20 administrators; mean usability score 4.79 of 5. | One annual competition with a small, self-reported sample. | Treat satisfaction as a supplementary metric. Use task time, errors and data consistency as the main ones. |

3.3 P0 core: concurrent registration and data integrity

| Source and method | Main finding | Limitation for AIQAS | Project decision |
|---|---|---|---|
| [L15] Bailis et al., 2015. Study of open-source Ruby on Rails applications | Integrity rules are mostly checked in application code (over 37 times more often than transactions are used). Up to 86.9% of these checks by usage are safe; the rest may corrupt data under concurrency. | Rails applications; the share does not transfer to a Go service. | Do not rely on "read the free seats, then insert". Take the seat in one conditional UPDATE and enforce uniqueness with an index (FR-05, FR-06). |
| [L16] Warszawski and Bailis, 2017. Analysis of 12 self-hosted e-commerce applications | Concurrent API calls can be used on purpose to break rules under weak isolation (ACIDRain attacks). | E-commerce, not event registration; the seat limit is similar to a stock limit. | Treat parallel requests as a normal and also hostile case. Test 1,000 attempts for 100 seats and repeated requests from one student (V-03). |
| [L17] Tang et al., 2022. Study of 91 ad hoc transactions in 8 web applications | Coordination written by hand in application code is error-prone: 53 of 91 cases had correctness issues. | Such transactions can also be faster under contention, so they are not always wrong. | Avoid application-level locks. Keep the seat count and the registration row in one database transaction. |
| [L18] Huang et al., 2023. Tool that infers missing constraints, tested on 8 web applications | Applications often omit database constraints and add them only after incidents; 210 missing constraints were found. | Constraints cover only rules that can be expressed in the schema. | Duplicate P0 rules in the schema: CHECK on the seat counter, partial unique index for active registrations, primary key for attendance. |
| [L19] Qiu et al., 2021. Study of 49 deadlocks in real web applications | Deadlocks arise both from explicit locks and from locks the database takes implicitly, within one or several HTTP requests. | Classification only; it gives no failure rate for a new system. | Keep transactions short and watch for deadlocks and lock waits in the load test (V-08). |
| [L20] Ports and Grittner, 2012. Implementation of serializable snapshot isolation in PostgreSQL | Serializable isolation costs slightly more than snapshot isolation and outperforms two-phase locking on read-intensive workloads; conflicting transactions are aborted and must be retried. | Benchmarks of PostgreSQL of that time; retries are costly when many students want one event. | Use the default isolation level with a conditional UPDATE for the single "hot" event row. Keep serializable isolation as an alternative for rules that span several rows. |

3.4 P1: achievements and participation history

Source and Method | Main Finding | Limitation for AIQAS | Project Decision

[L1] Khaldi et al., 2023. Review of 90 studies | Examines game elements and design approaches for gamification. | E-learning context; presence of points does not prove increased event participation. | Justify each mechanics by purpose and evaluate repeat usage.

[L2] Almeida et al., 2023. Mapping 87 papers and focus group | Describes unwanted effects of points, badges, leaderboards, and competitions. | Mapping does not provide a unified risk size for our campus. | Do not introduce a mandatory public ranking; check for duplicates and cheating.

[L3] Ahsan et al., 2023. Review of 56 publications | Systematizes implementation of micro-credentials and digital badges in universities. | Micro-credential is tied to an assessed learning outcome; a ticket itself is not such an outcome. | Separate participation, role, and verified skill.

[L4] Varadarajan et al., 2023. Review of stakeholder interests | Describes expectations of students, universities, employers, and government, trust issues. | Conclusions on micro-credentials do not confirm the value of any attendance badge. | For achievements, record author, criteria, and issuance rationale.

[L5] Zeng et al., 2024. Meta-analysis of 22 experiments | Identifies a positive cumulative effect of gamification on academic performance. | Academic performance differs from attendance; effect size cannot be transferred to AIQAS. | Evaluate own participation metrics, do not promise academic performance growth.

[L6] Rohozneanu et al., 2025. Review of 21 articles | Summarizes positive associations of extracurricular participation with student development metrics. | Correlations and varied contexts do not prove a causal effect of our platform. | Record verified participation; do not evaluate competencies by attendance count.

[L7] Gyedu et al., 2026. Meta-analysis of 22 studies | Reveals positive cumulative effect on motivation and deep learning. | High study heterogeneity and limited longitudinal observations; results are not universal. | Do not promise effect without a pilot; separately measure repeat usage and satisfaction.

[L8] Sailer & Homner, 2020. Baseline meta-analysis | Separates cognitive, motivational, and behavioral outcomes of gamification. | Earlier work; effects depend on design and context. | Separately measure behavior and satisfaction; do not count XP as proof of learning.



3.5 Synthesis and Research Question

Event management. Published university systems solve parts of the same cycle: event approval [L9], registration and sign-in [L11], attendance control [L12, L13]. Their evaluation is mostly based on satisfaction and usability questionnaires [L10, L11, L12, L14]. In the reviewed abstracts we found neither measured organizer time against the previous process nor tests of simultaneous registration. This is a gap in the reviewed set, not proof that no such studies exist. AIQAS addresses both: it plans a paired time study (Section 9.2) and tests registration under concurrency (Section 9.1).

Concurrent registration. Studies of real applications agree that checks in application code alone are unreliable under parallel requests [L15, L16, L17] and that missing database constraints lead to corrupted data [L18]. For this reason AIQAS keeps the seat limit, the single active registration and the single attendance record in the database. Serializable isolation [L20] is a valid alternative, but registration for one popular event is contention for a single row, and a conditional UPDATE handles it without retries caused by serialization failures. The official PostgreSQL documentation [T4, T5] describes the constraints and row locks used.

Achievements (P1). Literature allows considering gamification and digital achievements as potential means to support participation, but not as a guaranteed effect [L1, L2, L5, L7, L8]. For AIQAS, a transparent core scenario and verifiable data are primary; reward mechanics should be evaluated separately from eliminating manual operations.

Publications on micro-credentials emphasize the importance of criteria and trust [L3, L4]. Therefore, the record "attended event" must differ from "confirmed skill according to criteria". Open Badges [T10] is considered as possible future development, without claiming already implemented compatibility.

Thesis research question: to what extent does a single digital event cycle reduce organizer workload and accounting errors compared to the current process, while maintaining access control and registration correctness? Additional question for P1: is verified participation history useful for students and does it lead to repeat usage?