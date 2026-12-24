# 18. Configuration

**Configuration** means settings you can change without changing code. An **environment variable** is a named setting given to a program when it starts.

## 18.1 Environment variables

| Name | Used by | Meaning | Default | In Kubernetes |
| :--- | :--- | :--- | :--- | :--- |
| `JWT_SECRET` | both | Key that signs and checks tokens | none (required) | from Secret `jwt` |
| `AUTH_ADDR` | auth | Address to listen on | `:8081` | default |
| `AUTH_DB` | auth | Database file | `auth.db` | `/data/auth.db` |
| `TODO_ADDR` | todo | Address to listen on | `:8082` | default |
| `TODO_DB` | todo | Database file | `todos.db` | `/data/todos.db` |
| `VALKEY_ADDR` | todo | Where Valkey is | `localhost:6379` | `valkey:6379` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | both | Where to send traces | not set (tracing off) | `http://jaeger:4318` |
| `E2E_VALKEY_ADDR` | tests only | Valkey for the limit test | not set (test skipped) | |

Only `JWT_SECRET` can also come from the `.env` file. Other lines in `.env` are ignored by the services.

**Warning:** `:8081` means "listen on every network connection of the computer". When running with `go run`, others on your network might reach the service, depending on your firewall. To limit it: `$env:AUTH_ADDR = "127.0.0.1:8081"`.

## 18.2 Settings fixed in the code

| Setting | Value | File |
| :--- | :--- | :--- |
| Token life | 1 hour | `auth/service/service.go` |
| Password length | 8 characters to 72 bytes | same |
| Email length | 254 | same |
| Title / description | 200 / 2000 | `todo/service/service.go` |
| Page size | default 20, max 100 | same |
| Request limit | 60 per minute | `todo/endpoint/ratelimit.go`, `store/ratelimit.go` |
| Valkey timeouts | 200 ms, 500 ms | `todo/store/ratelimit.go` |
| Body size | 1 MB | `transport/` |
| Read timeouts | 5 s, 10 s | `main.go` |

## 18.3 Kubernetes and monitoring

| Setting | Value |
| :--- | :--- |
| Namespace | `todo` |
| Copies of each service | 1 (SQLite) |
| Disk per database | 100 MB |
| Ports on your computer | 8081, 8082 |
| Prometheus reads every | 5 s |
| Dashboard time range | last 15 minutes |

## 18.4 Claude settings

| File | Content |
| :--- | :--- |
| `.claude/settings.json` (shared) | Turns on the two plugins |
| `.claude/settings.local.json` (yours) | Turns off 28 AWS skills for this project |
| `.claude/agents/*.md` | Model, tools and skills of each worker |

## 18.5 Outside services to set up

Only **GitHub** (for issues and history), used by the team, not by the app.
