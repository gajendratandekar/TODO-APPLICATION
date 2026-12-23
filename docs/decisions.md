# Decisions

Agreed with the project owner on 2026-12-23. If another document disagrees, this file wins.

## How we work

| # | Decision |
| :--- | :--- |
| D1 | The main goal is learning. Build one small step at a time and explain it in simple English. For issues #3 to #6, D24 replaces waiting for the owner to check each step. |
| D2 | Build issues #2 to #6 first (a working app). Decide about #7 to #9 after that. |
| D3 | No web page. The app is used through Swagger UI. |
| D4 | Install Go first. Add Docker Desktop (for Valkey) when work on the todo service starts, after checking company licence rules. |
| D5 | The GitHub repository is private: `gajendratandekar/fde-todo-app`. |
| D6 | Learn the multi-agent way. The main Claude session is the supervisor and is the only one the owner talks to. Workers: `issue-creator`, `auth-developer`, `todo-developer`, `code-reviewer` (read-only), `tester`. The supervisor explains each step. Changed on 2026-12-23; before this, the plan was one Claude only. |
| D22 | When `code-reviewer` finds nothing blocking and `tester` passes, the supervisor commits, pushes and closes the issue without asking. |
| D23 | The supervisor asks the owner before deleting data, rewriting Git history or installing tools. (Its earlier "ask about design choices and tests" part was replaced by D24.) |
| D24 | The supervisor works through issues #3 to #6 without waiting, and picks the recommended option for design choices and test lists, recording them here and reporting after each issue. It stops and asks only if something needs installing, would delete data or rewrite Git history, keeps failing after 3 tries, or would change what the app does for the user. |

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

## API description (issue #3), chosen by the supervisor under D24

| # | Decision |
| :--- | :--- |
| D25 | The API files use OpenAPI 3.0.3, at `services/<name>/openapi.yaml`. |
| D26 | `oapi-codegen` v2.9.0 makes Go types only (no server code, because go-kit does that), into `services/<name>/api/types.gen.go`. It is a `tool` line in `go.mod`, not a program installed on the computer. |
| D27 | Swagger UI is built into each service (`swgui` v5emb v1.8.9), so it works offline. `/docs` shows it and `/openapi.yaml` returns the API file. |
| D28 | Every error looks like `{"error": {"code": "...", "message": "..."}}`. Unexpected failures return `500` with `internal_error`. |
| D29 | Unknown JSON fields are ignored. These return `400 validation_error`: `limit` outside 1 to 100, a negative `offset`, and an update with no fields. |
| D30 | Each service starts from `services/<name>/cmd/<name>/main.go`. |
| D31 | Tests: the API file is valid; `/docs` and `/openapi.yaml` answer; the file lists every request and status code from the user stories. |
| D32 | `/health` answers `200` or `503` with `{"status": "ok" or "unavailable", "checks": {...}}`, naming each part it checks (`sqlite`, and for `todo` also `valkey`). This is not the error shape of D28. |

## Auth service (issue #4), chosen by the supervisor under D24

| # | Decision |
| :--- | :--- |
| D33 | The token is signed with HS256 using `github.com/golang-jwt/jwt/v5`. It holds the user id (`sub`), the time it was made (`iat`) and the expiry (`exp`). |
| D34 | The shared secret is `JWT_SECRET`, at least 32 characters, with no spaces or `#`. It is read from the environment, or else from `.env` in the project root (the folder that contains `.git`, found by looking upwards). No other `.env` is read. The service refuses to start without a valid secret. Both services do this the same way. |
| D35 | Spaces around an email are removed and it is saved in lower case. It must be a plain address such as `name@example.com`. Request bodies over 1 MB are refused with `400`. An email is at most 254 characters. |
| D36 | Passwords use `bcrypt` with its default strength. Login takes about the same time for an unknown email as for a wrong password. |
| D37 | The database file is `auth.db` in the folder the service is started from; `AUTH_DB` changes it. The log shows method, path and status, never bodies or tokens. |
| D38 | Tests: every scenario in `features/auth.feature` and every point of US-01 and US-02 is tested through HTTP with a real temporary database, plus `/health` answering `200` and `503`, and no password or hash in any response or log. |
| D39 | The 72-byte limit gives `400` at registration; at login a longer password gives `401 invalid_credentials`. An unknown address or wrong method gets the plain `404` or `405`, and only API requests are logged. |

## Todo service (issue #5), chosen by the supervisor under D24

| # | Decision |
| :--- | :--- |
| D40 | `todo` talks to Valkey with the `github.com/redis/go-redis/v9` library, which also starts when Valkey is off. Unit tests use `miniredis`, a pretend Valkey written in Go. |
| D41 | The limit counts in one-minute windows per user, starting at the first request, so up to 120 requests can pass in a short burst across two windows. `Retry-After` is the number of seconds left in the window. `/health` and `/docs` are not limited. As in D39, an unknown address or wrong method gets the plain `404` or `405`. |
| D42 | Only HS256 tokens with an expiry and a user id are accepted. |
| D43 | Times have six decimal places, so the newest-first order works within one second. Ties are ordered by `id`. |
| D44 | Title and description lengths are counted in characters. In an update, a missing or `null` field stays as it is. |
| D45 | Settings: `TODO_DB` (default `todos.db`) and `VALKEY_ADDR` (default `localhost:6379`). |
| D46 | Tests: every scenario in `features/todo.feature` and every point of US-03 to US-08, through HTTP with a real temporary database and `miniredis`, including Valkey being down. |

## End-to-end tests (issue #6), chosen by the supervisor under D24

| # | Decision |
| :--- | :--- |
| D47 | The tests are written in Go, in `tests/` with its own `go.mod`. They build and start both services with a temporary secret and temporary databases. No Gherkin library: each test is named after its scenario. |
| D48 | Tests: every scenario in both `.feature` files. The rate limit scenario needs a real Valkey at `E2E_VALKEY_ADDR`; without it, that test is reported as skipped. |

## Load tests (issue #7), chosen by the supervisor

The owner asked to start issue #7, to use the recommended options, and agreed to install `k6`.

| # | Decision |
| :--- | :--- |
| D49 | Load tests use `k6` 2.4.0. `k6` scripts are JavaScript, the one exception to "Go is the project language". |
| D50 | Three scripts in `loadtest/`: `crud.js` (create, list, read, update, delete), `errors.js` (wrong requests get the right error) and `ratelimit.js` (too many requests get `429`). The load is small: at most 5 virtual users for at most 30 seconds. |
| D51 | A run passes only if every check succeeds and, in `crud.js`, 95% of `todo` requests finish within 500 ms. Each user stays under the rate limit except in `ratelimit.js`. |
| D52 | Tests run against local services with temporary databases, with a real Valkey. How to run them, and the results, are in `loadtest/README.md`. |

## Kubernetes (issue #8), chosen by the supervisor

The owner asked to start issue #8 and agreed to install `k3d` 5.9.0 and download the container images it needs.

| # | Decision |
| :--- | :--- |
| D53 | A local `k3d` cluster named `todo`, with one node. It is reachable only from this computer: `auth` on http://localhost:8081 and `todo` on http://localhost:8082. The Traefik and load balancer extras are left out. |
| D54 | Each service has a `Dockerfile` in its folder: built with the official `golang` image, run on `gcr.io/distroless/static-debian12` as a non-root user. |
| D55 | The Kubernetes files are in `k8s/`. Each service runs one copy, because SQLite allows one writer, and keeps its database on a persistent volume, so data survives a restart. |
| D56 | `JWT_SECRET` is given to Kubernetes as a Secret made from the local `.env` file. It is never written into a file in Git. |
| D57 | This settles D15: the `todo` readiness check uses `/openapi.yaml`, not `/health`, so `todo` keeps receiving requests while Valkey is down. |

## Monitoring (issue #9), chosen by the supervisor

The owner asked to start issue #9 and agreed to download Prometheus, Grafana, Jaeger and the Go libraries for them.

| # | Decision |
| :--- | :--- |
| D58 | Each service has `GET /metrics` (no token, not rate limited), made with `github.com/prometheus/client_golang`: `http_requests_total` and the histogram `http_request_duration_seconds`, with labels `method`, `route` and `status`. `route` is the pattern, such as `/v1/todos/{id}`, never a real id. Unknown addresses use `other`. Made-up HTTP methods show as `other`. Calls to `/metrics` are not counted. |
| D59 | Traces use OpenTelemetry and are sent by OTLP over HTTP only when `OTEL_EXPORTER_OTLP_ENDPOINT` is set; otherwise tracing is off. Each request is one span named like `GET /v1/todos/{id}`. In `todo`, the rate limit check is a child span. Spans never hold headers, bodies, emails or tokens. A tracing problem never fails a request. Calls to `/metrics` are not traced. |
| D60 | Prometheus, Grafana and Jaeger run in the same cluster, from `k8s/monitoring.yaml`, with fixed image versions. They are reached with `kubectl port-forward`, so the cluster does not need to be made again. Their data is not kept after a restart. |
| D61 | Grafana opens without a password, view only, with one ready-made dashboard. This is safe only because it is reached from this computer alone. |
| D62 | Tests: `/metrics` counts a request under its route pattern and holds no ids; it needs no token; a request makes a span with the right name; with no endpoint set, the service works with tracing off. |
