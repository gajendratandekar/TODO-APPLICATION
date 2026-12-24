# 9. Backend

The **backend** is the part that runs on the server. In this project it is the whole app.

## 9.1 go-kit in simple words

go-kit splits handling into small pieces:

1. **Decode:** HTTP request → Go value.
2. **Endpoint:** a function `(context, request) → (response, error)`. One endpoint = one action.
3. **Encode:** Go value → HTTP response.
4. **Error encoder:** used instead of step 3 when something failed.
5. **Finalizer:** always runs at the end. Here it writes the log line.

## 9.2 Middleware

**Middleware** is a wrapper around an action, like guards at doors you must pass one by one.

In `todo` (`endpoint/endpoint.go`, `protect`):

```mermaid
flowchart LR
    R["request"] --> L["logErrors"] --> A["authenticate"] --> RL["rateLimit"] --> RU["rejectUnreadable"] --> E["action"]
```

**What it means:** the request passes left to right. The answer comes back right to left, so `logErrors`, being outermost, sees every error from the others.

The order matters:

- `authenticate` before `rateLimit`, because the limit is per user.
- A request with a bad token is **not counted**, so a stranger cannot use up your limit.
- `rejectUnreadable` last, so the token is checked before input errors are shown.

In `auth` there is one middleware, `logErrors`, on register and login.

## 9.3 Router

Both services use Go's `http.ServeMux` with patterns such as `"PATCH /v1/todos/{id}"`. An unknown address gives a plain `404`; a wrong method gives `405`.

## 9.4 Server settings

| Setting | Value | Why |
| :--- | :--- | :--- |
| `ReadHeaderTimeout` | 5 s | A slow client cannot hold a connection forever |
| `ReadTimeout` | 10 s | Same for the body |
| Body size limit | 1 MB | A giant body cannot fill memory |
| Database connections | 1 | SQLite allows one writer; requests queue instead of failing |

There is no write timeout and no graceful shutdown (finishing current requests before stopping).

## 9.5 Logging

Plain text lines on the screen. Examples of the shape:

```text
method=POST path=/v1/todos status=201
endpoint=get error="you have no todo with this id"
warning="rate limit skipped, Valkey is unavailable" error="..."
```

Bodies, headers, passwords and tokens are never logged.

## 9.6 Numbers and traces

- `observe` wraps the whole router. `/metrics` itself is excluded.
- Metrics: `http_requests_total` (a counter) and `http_request_duration_seconds` (a histogram: it sorts times into buckets so you can ask "how slow are the slowest 5%?").
- Labels: `method`, `route` (the pattern, never a real id), `status`. Unknown values become `other`, so a stranger cannot create endless new lines.
- A **span** is one timed step. Each request is one span; in `todo` the limit check is a child span inside it.

The two `observe.go` files do the same job slightly differently (for example, `auth` labels `CONNECT` and `TRACE` by name, `todo` as `other`).

## 9.7 Why is code repeated between the services?

`loadSecret`, `secretFrom` and others appear twice. Each service is a separate Go module with its own `go.mod`, so that each developer agent owned separate files. The price: a fix must be made twice.
