# 19. Features

In every feature: **frontend** = Swagger UI (or any client), and **agents = none at run time**. The "built by" line says who made it.

## 19.1 Register

- **What / why:** create an account, so tasks can belong to someone.
- **Use:** `auth` → `POST /v1/auth/register`.
- **Flow:** transport → `register` → `Service.Register` → `Store.CreateUser` → `auth.db`.
- **Output:** 201 with id, email, time.
- **Edge cases:** used email in any capitals → 409. Bad email or password → 400. Two people registering the same email at the same moment: the database lets one win.
- **Built by:** `auth-developer` (issue #4).

## 19.2 Log in

- **What / why:** get a token, so the password is sent only once an hour.
- **Use:** `POST /v1/auth/login`.
- **Flow:** `login` → `Service.Login` → `Store.UserByEmail` → bcrypt → sign.
- **Output:** 200 with token.
- **Edge cases:** unknown email and wrong password give the same 401. Missing field → 400. No limit on attempts.
- **Built by:** `auth-developer` (#4).

## 19.3 Create a task

- **Use:** `POST /v1/todos` with a token.
- **Flow:** see [07_EXECUTION_FLOW.md](07_EXECUTION_FLOW.md) 7.2.
- **Output:** 201 with the task.
- **Edge cases:** title of spaces → 400. `status: completed` on create → 400.
- **Built by:** `todo-developer` (#5).

## 19.4 List tasks

- **Use:** `GET /v1/todos?status=pending&limit=10&offset=0`.
- **Output:** newest first; `[]` if none.
- **Edge cases:** `limit=0` or `101`, negative offset, unknown status, `limit=abc` → 400. `?status=` (empty) → 400.
- **Built by:** `todo-developer` (#5).

## 19.5 Read, change, delete one task

- **Use:** `GET`, `PATCH`, `DELETE /v1/todos/{id}`.
- **Output:** 200, 200, 204.
- **Edge cases:** not yours or not existing → 404. `PATCH {}` → 400. Delete cannot be undone. Deleting twice → 404 the second time.
- **Built by:** `todo-developer` (#5).

## 19.6 Request limit

- **Why:** one noisy user cannot overload `todo`.
- **Flow:** `rateLimit` → Valkey.
- **Output:** 429 `rate_limited` with `Retry-After`.
- **Edge cases:** Valkey down → no limit. Invalid tokens are not counted; invalid input is. The window is fixed, so short bursts can reach 120.
- **Try:** `k6 run loadtest/ratelimit.js`.
- **Built by:** `todo-developer` (#5).

## 19.7 Health check

- **Why:** people and Kubernetes can see if the parts work.
- **Use:** `GET /health`.
- **Output:** 200 or 503 with details.
- **Built by:** `auth-developer` (#4) and `todo-developer` (#5).

## 19.8 API pages

- **Use:** `/docs`. See [10_FRONTEND_DOCUMENTATION.md](10_FRONTEND_DOCUMENTATION.md).
- **Built by:** both developers (#3).

## 19.9 Monitoring

- **Why:** know how many requests, how many errors, how fast.
- **Use:** Grafana, Jaeger, Prometheus through port-forwards.
- **Flow:** `observe` → `/metrics` → Prometheus → Grafana; spans → Jaeger.
- **Charts:** requests per second; error answers per second; time under which 95% of requests finish.
- **Edge cases:** data is lost on restart; health checks by Kubernetes appear in charts and traces; a trace does not show the status code.
- **Built by:** both developers and the supervisor (#9).
