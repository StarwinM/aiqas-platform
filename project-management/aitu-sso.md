# AITU SSO: status, decision and request

Task: DEMO-33. Requirement: FR-01. Risk: "No access to SSO" in [section 10.3](../research/10-project-management-and-risks.md).

## Status on December 27, 2026

Not integrated. The team does not have the identity-provider parameters or the university's permission to use them. The prototype uses a demo login with synthetic accounts.

| Field | Value |
|---|---|
| Contact at the university | Not known yet |
| Request sent on | Not sent yet |
| Answer received on | — |
| Answer | — |

## Decision

**Proposed by the team; to be confirmed with the supervisor.**

1. The mandatory scope (P0) does not depend on SSO. The defense can be passed with the system's own login.
2. The decision date is **February 5, 2027**. If working test parameters are available by then, SSO is integrated as one more way to log in. If not, v1 uses its own login, SSO moves to P1, and the thesis states this as an external limitation.
3. Roles are stored and checked in AIQAS in both cases. SSO only confirms who the user is. A university email address never grants the organizer or administrator role by itself.
4. Before any use with real students, demo login (`DEMO_MODE`) is switched off.

| | With SSO | Own login (fallback) |
|---|---|---|
| Who confirms identity | University identity provider | AIQAS: invitation or email confirmation, password stored as a hash |
| Needed from the university | Test client, permission, contact | Nothing technical; permission is still needed for a pilot with real students |
| Data received | Identifier, name, email | Name and email entered by the user |
| Change in the code | New login endpoint that creates the same session | New login endpoint that creates the same session |

## What to ask the university

- Which protocol is available (OpenID Connect, OAuth 2.0 or SAML 2.0), and is there a test environment?
- Can a diploma project get a test client, and who approves it?
- Which user attributes can be shared (identifier, name, email, group, status)?
- Which redirect addresses are allowed? Is `localhost` allowed for development?
- What are the rules for storing and deleting this data?

## Request text (in Russian)

> Здравствуйте!
>
> Мы, Dzhanin Miras (SE-2429) и Turemuratov Galymzhan (SE-2418), делаем дипломный проект AIQAS: платформу для организации студенческих мероприятий. Руководитель: Sadirmekova Zhanna Bakirbayevna.
>
> Мы хотели бы, чтобы студенты входили через учётную запись AITU. Подскажите, пожалуйста:
>
> 1. Какой протокол поддерживает единый вход университета (OpenID Connect, OAuth 2.0, SAML) и есть ли тестовая среда?
> 2. Можно ли получить тестовые параметры для дипломного проекта и кто это согласует?
> 3. Какие данные пользователя можно передавать приложению и какие есть требования к их хранению?
>
> На этапе разработки реальные данные студентов не используются. Будем благодарны за ответ до 29 января 2027 года. Если это вопрос не к вам, подскажите, пожалуйста, к кому обратиться.

After sending, fill in the status table above. Do not store client secrets in the repository.
