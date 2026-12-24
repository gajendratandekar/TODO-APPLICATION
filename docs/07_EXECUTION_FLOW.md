# 7. Execution flow: what happens, step by step

No agent takes part in any flow on this page. It is all ordinary Go code.

## 7.1 Starting a service

What happens when `auth` or `todo` starts (`cmd/<name>/main.go`):

| Step | Function | What it does | If it fails |
| :--- | :--- | :--- | :--- |
| 1 | `main` | Reads the address (`AUTH_ADDR` or `TODO_ADDR`, else `:8081` / `:8082`) | |
| 2 | `setup` → `loadSecret` | Takes `JWT_SECRET` from the environment, else from `.env` | Stops with a clear message |
| 3 | `setup` → `migrateUp` | Creates the tables if missing | Stops |
| 4 | `store.Open` | Opens the database file | Stops |
| 5 | `service.New` | `auth` also prepares a dummy password fingerprint | Stops |
| 6 | `store.NewLimiter` (todo) | Prepares the Valkey client. It does **not** connect yet | Cannot fail here |
| 7 | `startTracing` | Turns tracing on only if `OTEL_EXPORTER_OTLP_ENDPOINT` is set | Logs, continues without |
| 8 | `endpoint.New`, `transport.NewHandler` | Connects the layers and the web addresses | |
| 9 | `server.ListenAndServe` | Waits for requests | Stops |

The order of steps 6 to 8 differs slightly. `todo` builds the limiter and endpoints, then starts tracing, then builds the handler. `auth` starts tracing, then builds the endpoints and handler. For `auth` this matters, because its handler fetches the tracer at that moment.

## 7.2 The full journey of "create a task"

You send: `POST /v1/todos` with `{"title": "Buy milk"}` and your token.

```mermaid
sequenceDiagram
    participant U as You
    participant O as transport observe
    participant H as go-kit server
    participant M as endpoint middleware
    participant S as service
    participant D as todos.db
    participant V as Valkey
    U->>O: POST /v1/todos with token
    O->>O: find route, start span, start timer
    O->>H: pass the request on
    H->>H: copy headers into context
    H->>H: decodeJSON reads the body
    H->>M: call the create endpoint
    M->>M: authenticate checks the token
    M->>V: INCR, EXPIRE NX, PTTL
    V-->>M: count and time left
    M->>M: rejectUnreadable
    M->>S: Create(userID, title, description, status)
    S->>S: clean title, check rules, make id
    S->>D: INSERT
    D-->>S: done
    S-->>M: the new todo
    M-->>H: api.Todo
    H-->>O: status 201 and JSON
    H->>H: logRequest writes one log line
    O->>O: count, time, end span
    O-->>U: 201 Created
```

The same steps as a table:

| # | File and function | Receives | Does | Gives | Next |
| :-- | :--- | :--- | :--- | :--- | :--- |
| 1 | You / Swagger UI | Your typing | Builds the HTTP request | Request | Network |
| 2 | `transport/observe.go` `observe` | Request | Finds the pattern `/v1/todos`, starts a span and timer | Request with span | Router |
| 3 | `transport/http.go`, the `mux` | Request | Matches method and address | The go-kit server for Create | go-kit |
| 4 | go-kit `PopulateRequestContext` | Request | Copies the `Authorization` header and more into the **context** (a bag carried along with the request) | Context | Decode |
| 5 | `decodeJSON[api.CreateTodoRequest]` | Body | Reads at most 1 MB, turns JSON into a Go value | The value, or an error passed along as the value | Endpoint |
| 6 | `endpoint.go` `logErrors` | | Will log the error if any step below fails | | authenticate |
| 7 | `auth.go` `authenticate` | Header | Checks `Bearer`, signature, method HS256, expiry, user id | Context with the user id, or 401 | rateLimit |
| 8 | `ratelimit.go` `rateLimit` → `Limiter.Count` | User id | Counts this request | Continue, or 429 | rejectUnreadable |
| 9 | `rejectUnreadable` | The value | If step 5 failed, returns that error now | Error 400, or continue | create |
| 10 | `endpoint.go` `create` | Request value | Takes the user id from the context | Calls the service | Service |
| 11 | `service.go` `Create` | user id, title, description, status | Trims the title, checks lengths and status, makes a version 7 UUID and the time | A `store.Todo` | Store |
| 12 | `store.go` `Create` | Todo | `INSERT INTO todos` | Saved, or error | Back up |
| 13 | `toAPI` | Todo | Changes it into the answer shape | `api.Todo` | Encode |
| 14 | `encode(201)` | Value | Writes JSON | Response | Finalizer |
| 15 | `logRequest` | Status | Logs `method=POST path=/v1/todos status=201` | A log line | observe |
| 16 | `observe` | Status | Adds to the counter and timing, ends the span | Numbers | You |

**Why is the token checked before the body error is reported?** So that a stranger with no token always gets 401 and learns nothing about your rules.

## 7.3 Register

`observe` → `decode[api.RegisterRequest]` → `logErrors` → `register` → `Service.Register`:

1. Lower-case and trim the email.
2. Check: at most 254 characters, a plain address.
3. Check the password: at least 8 characters, at most 72 bytes.
4. Make a bcrypt fingerprint.
5. Make a UUID and the time.
6. `Store.CreateUser`. If the email exists, the database refuses → `409`.

Answer: `201` with `id`, `email`, `created_at`.

In `auth`, a body that is not valid JSON is refused in `decode` itself, so the endpoint never runs.

## 7.4 Log in

`Service.Login`: clean the email → look the user up → compare the password with bcrypt → sign a token.

If the email is unknown, the code still compares against a **dummy fingerprint**. This makes a wrong email take about as long as a wrong password, so nobody can tell which emails exist by timing.

## 7.5 The other task requests

| Request | Decoder | Endpoint | Service | Store SQL | Success |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `GET /v1/todos` | `decodeList` | `list` | `List` | `SELECT ... WHERE user_id = ? ... ORDER BY ... LIMIT ? OFFSET ?` | 200 |
| `GET /v1/todos/{id}` | `decodeID` | `get` | `Get` | `SELECT ... WHERE id = ? AND user_id = ?` | 200 |
| `PATCH /v1/todos/{id}` | `decodeUpdate` | `update` | `Update` | `UPDATE ... RETURNING` | 200 |
| `DELETE /v1/todos/{id}` | `decodeID` | `remove` | `Delete` | `DELETE ...` | 204 |

All pass through the same four middleware steps.

## 7.6 Health

`GET /health` skips the token check and the limit. `auth` checks SQLite. `todo` checks SQLite and Valkey. All fine → `200`; otherwise → `503` with the failing part named.

## 7.7 The request's life, including mistakes

```mermaid
flowchart TD
    A["Request arrives"] --> B{"Known address and method?"}
    B -->|no| N["404 or 405, plain text"]
    B -->|yes| C{"Task request?"}
    C -->|no| R["register, login, health or docs"]
    C -->|yes| D{"Good token?"}
    D -->|no| E["401"]
    D -->|yes| F{"Over 60 this minute?"}
    F -->|yes| G["429 with Retry-After"]
    F -->|no| H{"Input readable and valid?"}
    H -->|no| I["400"]
    H -->|yes| J{"Task found, if one is named?"}
    J -->|no| K["404"]
    J -->|yes| L["200, 201 or 204"]
```

**What it means:** each diamond is a question. The first "bad" answer ends the request. A database failure at the end gives `500`.

Note: a request with invalid input still counts towards your 60, because the limit is checked first.
