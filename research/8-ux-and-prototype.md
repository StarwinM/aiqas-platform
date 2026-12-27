# 8 UX and prototype

8 UX and prototype

Design source: HTML files in [prototype/src/hifi](../prototype/src/hifi/) with matching PNG exports in [prototype/exports](../prototype/exports/). Open the HTML files in a browser at a width of 1440 px.

Three high-fidelity desktop mockups appear below, followed by five low-fidelity scenario drawings in Section 8.4. Together they show the interface direction and the main P0 interactions. They are static designs, not a user-tested app. Names, dates and counts are illustrative. Related task: DEMO-30.

Revision of December 2026. The first version of the high-fidelity mockups (AIQAS 0.1 in Paper, submitted at tag [prob-period-1](https://github.com/StarwinM/aiqas-platform/tree/prob-period-1/prototype/exports)) showed features outside P0. After feedback the mockups were aligned with the P0 scope:

| Removed from the mockups | Reason |
|---|---|
| Level, XP, badges, streak, "My rewards", "Hall of fame" | Achievements and gamification are P1/P2 (FR-13) |
| "Loyalty points" and "Gold badge" target | The same; also not supported by the survey (Section 2) |
| "Create your own event" proposal card | Student initiatives are P1 (FR-13) |
| Certificate step and home dashboard | Not in the requirements |
| Student access to "Admin panel" | Roles are separated (FR-02): students and organizers have different menus |

| Added to the mockups | Requirement |
|---|---|
| Free seats out of the total, full and closed states, registration deadline | FR-04, FR-05 |
| "You are registered" status and a link to the ticket | FR-06, FR-08 |
| Ticket cancellation, cancelled and changed events | FR-07, FR-08, FR-11 |
| Date and "with free seats" filters | FR-03 |
| Check-in time, cancelled registrations, CSV/PDF export and data check | FR-09, FR-10 |

The prototype implements the main flow but does not follow this visual style yet. Topic, date and seat filters, search, notifications, event editing and cancellation, and PDF export are shown in the mockups but not implemented; the README lists the current state.

8.1 Events discovery and registration

The student searches/filters the catalog, reviews event summaries, the registration deadline and remaining places, and chooses Register. This supports FR-03 and entry to FR-05. Section 8.4 supplies event details, registration confirmation, full-capacity and unknown-result states.



Figure 4. Event catalog. Source: [events.html](../prototype/src/hifi/events.html).

![Event catalog](../prototype/exports/hifi-events.png)

8.2 Personal tickets

The student sees the entry QR code, ticket status and cancellation, illustrating FR-07 and FR-08. Section 8.4 adds ticket status, cancellation, and invalid-ticket behavior. Verified attendance does not automatically constitute a verified skill.



Figure 5. Personal tickets. Source: [ticket.html](../prototype/src/hifi/ticket.html).

![Personal tickets](../prototype/exports/hifi-ticket.png)

8.3 Participant management

The panel shows registration/check-in summaries, participants, attendance statuses, event creation, and export, illustrating FR-04/09/10. Organizers manage only their authorized clubs/events; administrators receive separately granted permissions. Section 8.4 adds publication, validation, QR verification, access rejection, and report output.



Figure 6. Organizer event page. Source: [organizer.html](../prototype/src/hifi/organizer.html). Displayed figures are sample design data.

![Organizer event page](../prototype/exports/hifi-organizer.png)

The added drawings cover student/organizer P0 flows, key success/failure states, and a mobile sequence. Next, review them with the three roles and record revisions, followed by implementation/device testing. Static mockups do not establish usability or complete the implementation/testing parts of DEMO-30.

8.4 P0 scenario mockups and states

Student registration

Open an event with program, location, time zone, deadline, and current seat availability. Successful registration displays explicit confirmation and the owner’s ticket link. A repeated action returns the same booking. This addresses missing availability and unclear registration status in the questionnaire.



Figure 7. Event details and registration confirmation. FR-03, FR-05, FR-06.

Ticket cancellation and exceptions

The owner views a confirmed ticket and confirms cancellation. A cancelled ticket stays visible as “Cancelled — not valid for entry”. A full event reserves no seat. After a connection failure following submission, check server-side booking status before retrying. An empty catalog explains that no events match and offers Clear filters; loading shows progress without implying registration success.



Figure 8. Ticket, cancellation, full event, and unknown request status. FR-05–FR-08.

Organizer publication

Select an authorized club; enter title, start/end time, location, capacity, and deadline. Invalid or missing fields block publication while retaining entered values. The deadline precedes the start. Successful publication opens the event; later cancellation/time changes create notification jobs.



Figure 9. Creation, validation, and publication. FR-02, FR-04, FR-11.

Attendance and reporting

Select the target event, scan a ticket or enter its code. Distinguish saved attendance, already checked in, wrong event, cancelled ticket, and access denied. CSV/PDF separates active registrations, unique attendances, and cancellations. An empty participant list explains that no registrations exist; export failure retains the list and offers retry.



Figure 10. Verification, participant statuses, and reporting. FR-02, FR-09, FR-10.

Mobile scope and administration

Mobile P0 covers discovery, details, registration status, owner ticket, and cancellation. Organizer check-in must also work on a phone; dense reports may use a scrollable table/export. An administrator grants a named user an explicit club/university scope, reviews the change, and receives confirmation. Unauthorized users see access denied without participant data. Role changes are audited.



Figure 11. Mobile event-to-ticket sequence; planned reference viewport 360 px.

Editable SVGs and matching PNGs for Figures 7–11 are in [E3]. Prototype review follows Section 9.4.