# Decisions

Agreed with the project owner on 2026-12-23. If another document disagrees, this file wins.

## How we work

| # | Decision |
| :--- | :--- |
| D1 | The main goal is learning. Build one small step at a time, explain it in simple English, and let the owner run and check it before continuing. |
| D2 | Build issues #2 to #6 first (a working app). Decide about #7 to #9 after that. |
| D3 | No web page. The app is used through Swagger UI. |
| D4 | Install Go first. Add Docker Desktop (for Valkey) when work on the todo service starts, after checking company licence rules. |
| D5 | The GitHub repository is private: `gajendratandekar/fde-todo-app`. |
| D6 | Learn the multi-agent way. The main Claude session is the supervisor and is the only one the owner talks to. Workers: `issue-creator`, `auth-developer`, `todo-developer`, `code-reviewer` (read-only), `tester`. The supervisor explains each step. Changed on 2026-12-23; before this, the plan was one Claude only. |
| D22 | When `code-reviewer` finds nothing blocking and `tester` passes, the supervisor commits, pushes and closes the issue without asking. |
| D23 | The supervisor still asks the owner about design choices and what to test, and before deleting data, rewriting Git history or installing tools. |

## How the app behaves

| # | Decision |
| :--- | :--- |
| D7 | The login token (JWT) expires after 1 hour. |
| D8 | `auth` and `todo` share one secret to sign and check tokens. It is kept in a local file that is never uploaded. |
| D9 | Emails are not case sensitive. Passwords are at least 8 characters and at most 72 bytes; otherwise `400 validation_error`. |
| D10 | Spaces at the start and end of a title are removed. A description is at most 2,000 characters. |
| D11 | A task can move between any statuses. A new task cannot start as `completed`. |
| D12 | Delete is permanent. |
| D13 | The task list shows newest first, using `limit` (default 20, maximum 100) and `offset`. |
| D14 | Rate limit: 60 requests per minute per logged-in user, on `todo` only. There is no login limit yet; add one before the app is put online. |
| D15 | If Valkey is down, `todo` keeps working without the limit and records a warning. `/health` reports that Valkey is down. Look at this again in issue #8, because a Kubernetes readiness probe could then stop traffic. |
| D16 | `docs/fde-notes.md` stays on the owner's computer only. `.claude/settings.json` is uploaded, so the plugins are set up with the project. |

## Database (issue #2)

| # | Decision |
| :--- | :--- |
| D17 | Every `id` is a UUID stored as text. |
| D18 | The database also refuses bad data: a repeated email or an unknown status. |
| D19 | Each service creates its own tables when it starts. |
| D20 | Use `golang-migrate` with its `sqlite` driver, which uses `modernc.org/sqlite` (no C compiler needed). |
| D21 | Database tests: `up`, `down`, then `up` again works; a repeated email is refused; an unknown status is refused. |

## Notes for later issues (found while doing #2)

- **#4 (auth):** lower-case the email before saving and looking it up. The database only ignores capitals for English letters A to Z.
- **#4 and #5:** at startup, `Up()` returns `migrate.ErrNoChange` when the tables already exist. Treat that as success.
- **#5 (todo):** two todos can be saved in the same second. Decide how to keep the newest-first order stable.
