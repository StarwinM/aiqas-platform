# 11 Supervisor feedback

Supervisor: Sadirmekova Zhanna Bakirbayevna.

Stage 1 (probationary period 1) was submitted at tag `prob-period-1`. The supervisor's feedback is in GitHub issues [#1](https://github.com/StarwinM/aiqas-platform/issues/1) (November 7, 2026) and [#2](https://github.com/StarwinM/aiqas-platform/issues/2) (November 9, 2026). Both ask for the same deliverables by the next meeting. Each point and our response are recorded below. A status is "done" only where evidence is linked.

| # | Feedback (summary) | Response | Status / evidence |
|---|---|---|---|
| 1 | Confirm organizer needs: walk through one recent event with a club representative. Record how requests, attendance and reporting were handled, where errors happened and how long each step took. Issue #2 asks for the time of three processes as the baseline for comparison with AIQAS. | Plan for 3–5 interviews, guides for organizers and the administration, and a recording template prepared. | **Open.** Guide: [12-organizer-process-interview.md](12-organizer-process-interview.md). Results to be added after the interview. |
| 2 | Show the core scenario in a working prototype: organizer publishes, student registers and gets a QR ticket, organizer confirms attendance, the record appears in the report. On the same example, show two students competing for the last seat and a repeated scan of one QR ticket. Save the check results with the application version. | Working prototype (Go API, PostgreSQL, Next.js) with automated tests V-01–V-06 and an end-to-end HTTP test of exactly this scenario. `make verify` saves the results with version, commit and environment. | **Done.** Reviewed by the second member after the merge; the follow-ups on time rules are fixed in DEMO-40. Code: `backend/`, `frontend/`. Results: [`verification/results/`](../verification/results/). |
| 3 | Check the AI-assistant decision against the approved topic. If AI is mandatory, describe one function and its acceptance criterion. Report the AITU SSO status separately. | AI assistant is not part of the mandatory scope and stays in P1. SSO is reported separately as not integrated, depending on university access. | **Done** in the README ("Scope: v1 and later stages"). |
| 4 | Move stage materials from `DEMO-38-prob-period-1` into `main` through a pull request. Record each participant's contribution. Update the README with the survey results. | Pull request from a branch based on `DEMO-38-prob-period-1`, with the prototype added. README rewritten: stage 1 materials, implemented features, v1 vs later stages, survey results, contributions table. | **Done** in [pull request 3](https://github.com/StarwinM/aiqas-platform/pull/3), merged on December 3, 2026. The review came after the merge. |
| 5 | (Issue #2) README: link the stage 1 materials, state what is implemented, separate v1 from later stages. | See point 4. | **Done** in the README. |

## Assessment against the 11 pre-defense criteria

Result: 3 criteria met (project proposal, technology comparison, requirements), 6 partly met, 2 not met (evidence of relevance, supervisor feedback). State of the requested changes on December 27, 2026:

| Requested change | Response | Status |
|---|---|---|
| Hold 3–5 interviews with club organizers and the administration; record the current process and baseline | Plan, guides, invitation text and template: [12-organizer-process-interview.md](12-organizer-process-interview.md) | **Open.** 0 interviews held; working deadline January 29, 2027 |
| Turemuratov G. shows a personal contribution in Git: own commits, pull requests and reviews | Own commits and [pull request 3](https://github.com/StarwinM/aiqas-platform/pull/3) with the core-flow prototype; review comments on [pull requests 11](https://github.com/StarwinM/aiqas-platform/pull/11)–[17](https://github.com/StarwinM/aiqas-platform/pull/17) | **Done**, but the comments on pull requests 11–17 were written after the merge (December 27–28, 2026). From now on a pull request is merged only after an approval |
| Move the work to main through DEMO-n branches and pull requests; update the README | Pull request 3; later changes use one branch and pull request per task | **Done**, continues for every change |
| Extend the literature to at least 12 sources on the P0 core | 12 publications on event management, attendance and concurrent registration: [3-literature-review.md](3-literature-review.md), [L9–L20] | **Done** |
| Align the high-fidelity mockups with P0 (remove XP and rewards) | New mockups and the list of removed features: [8-ux-and-prototype.md](8-ux-and-prototype.md) | **Done.** Review with the three roles is still planned |
| Add an ER diagram | [aiqas-er.png](../diagrams/exports/aiqas-er.png), section 7.3.4 | **Done** |
| Get the supervisor's feedback | Issues #1 and #2 and the answers above | **Received.** Both issues stay open until the interviews are held |
| Resolve the SSO question | Request text, fallback and decision date: [aitu-sso.md](../project-management/aitu-sso.md) | **Open.** Request not sent; the fallback needs the supervisor's agreement |
| Prepare a milestone plan with dates | [Section 10.2](10-project-management-and-risks.md) | **Done** with working dates; official defense dates to be added |
