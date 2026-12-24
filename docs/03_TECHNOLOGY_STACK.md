# 3. Technology stack

A **library** is code written by someone else that we use. A **tool** is a program we run.

Versions come from `go.mod`, the Kubernetes files and `docs/decisions.md`.

## Language

| Name | Version | What it is | Why and where |
| :--- | :--- | :--- | :--- |
| Go | 1.27.5 | A programming language that builds one program file | Both services and all Go tests |
| SQL | | The language of databases | `store/` and `migrations/` |
| JavaScript | | Another language | Only the k6 load tests (decision D49) |
| YAML | | A file format with indented lists | `openapi.yaml`, Kubernetes files |

## Libraries used by the services

| Library | Version | What it does, simply | Where | Services |
| :--- | :--- | :--- | :--- | :--- |
| `github.com/go-kit/kit` | 0.13.0 | Gives the pattern of *transport* and *endpoint*, and "middleware" (checks placed in front of an action) | `transport/`, `endpoint/` | both |
| Go's own `net/http` | with Go | Web server and address matching | `main.go`, `transport/` | both |
| `modernc.org/sqlite` | 1.64.0 | SQLite written in Go, so no C compiler is needed | `store/`, `migrations/` | both |
| `github.com/golang-migrate/migrate/v4` | 4.20.1 | Creates tables in numbered steps | `migrations/`, `main.go` | both |
| `github.com/golang-jwt/jwt/v5` | 5.4.0 | Makes and checks tokens | `auth/service`, `todo/endpoint/auth.go` | both |
| `golang.org/x/crypto/bcrypt` | 0.62.0 | Turns a password into a safe fingerprint | `auth/service` | auth |
| `github.com/google/uuid` | 1.6.0 | Makes long unique ids | `service/` | both |
| `github.com/redis/go-redis/v9` | 9.24.1 | Talks to Valkey (Valkey understands the Redis language) | `todo/store/ratelimit.go` | todo |
| `github.com/swaggest/swgui` | 1.8.9 | The `/docs` page, packed inside the program so it works offline | `transport/` | both |
| `github.com/prometheus/client_golang` | 1.25.0 | Keeps counts and timings and shows them at `/metrics` | `transport/observe.go` | both |
| `go.opentelemetry.io/otel`, `sdk`, `trace`, `otlptracehttp` | 1.48.0 | Records how long each request took and sends it to Jaeger | `cmd/*/tracing.go`, `observe.go`, `ratelimit.go` | both |

`go.mod` also lists many **indirect** libraries: ones that our libraries need. We never call them ourselves.

## Libraries used only for testing

| Library | Version | Purpose |
| :--- | :--- | :--- |
| `github.com/getkin/kin-openapi` | 0.154.0 | Checks the `openapi.yaml` files are valid |
| `github.com/alicebob/miniredis/v2` | 2.41.0 | A pretend Valkey inside the test (todo only) |

## Code generator

| Name | Version | Purpose |
| :--- | :--- | :--- |
| `oapi-codegen` | 2.9.0 | Reads `openapi.yaml` and writes Go types into `api/types.gen.go`. It makes types only, not server code (decision D26) |

## Storage

| Name | Version | What it is | Why |
| :--- | :--- | :--- | :--- |
| SQLite | inside the Go library | A database kept in one file | Simple. No database server to run |
| Valkey | image `valkey/valkey:latest` | A very fast store kept in memory | Counting requests per user. `latest` means the version is **not fixed** |

## Running and watching

| Name | Version | What it is |
| :--- | :--- | :--- |
| Docker Desktop | Docker Engine 29.10.2 inside it, on this computer | Builds and runs containers. A **container** is a program packed with what it needs |
| `golang:1.27.5` image | | Used to build the programs |
| `gcr.io/distroless/static-debian12:nonroot` | | A tiny base image with no shell, run by a non-administrator user |
| k3d | 5.9.0 | Runs a small Kubernetes inside Docker |
| Kubernetes (k3s) | 1.35.5 on this computer | Keeps containers running and restarts them |
| kubectl | 1.36 | The command that talks to Kubernetes |
| Prometheus | 3.17.0 | Collects the numbers |
| Grafana | 13.4.1 | Draws charts |
| Jaeger | 2.23.0 | Shows request timings |
| k6 | 2.4.0 | Load testing |
| Git and GitHub | | Saves history; holds the issues |
| `gh` | | GitHub from the command line, used by the team |

## AI technology

| What | Where it is used |
| :--- | :--- |
| Claude Code | The tool used to build the project |
| Claude models | `sonnet` for both developers, the reviewer and the tester. `haiku` (smaller, cheaper) for the issue creator. The supervisor uses whatever model the session runs |
| Plugins `mattpocock-skills` and `andrej-karpathy-skills` | Instruction packs the agents load |

The **app itself** uses no AI model, no AI API, no agent framework and no vector database.

## Why each technology? The reasons

**An honest note first.** Go, go-kit, SQLite, Valkey, Kubernetes, k6 and the monitoring tools were part of the project plan from the start. The plan does not record *why* they were picked. The reasons below explain what each one does for this project. Where a choice was written down, the decision number is shown.

| Technology | The problem | Why this one helps | Without it | Another option |
| :--- | :--- | :--- | :--- | :--- |
| **Go** | We need a language for two server programs | Builds one small program file, has a web server built in, easy to read | | Java, Python, Node.js |
| **go-kit** | Code gets mixed up as it grows | Forces clear layers, so each file has one job | One big file that is hard to test | Plain `net/http` (shorter for an app this small) |
| **SQLite** | Accounts and tasks must survive a restart | The database is one file; no server to install | Data would vanish | PostgreSQL (needed for many copies of the app) |
| **Valkey** | Count each user's requests quickly | Kept in memory, can add 1 and set an end time in one step, open source | Counts would live inside one program and reset with it | Redis, or counting in Go memory |
| **JWT token** | `todo` must know who you are | `todo` can check it alone, without asking `auth` | `todo` would call `auth` on every request | Session stored on the server |
| **bcrypt** | A stolen database must not reveal passwords | Deliberately slow, so guessing is expensive | Passwords readable | Argon2 |
| **OpenAPI and Swagger UI** (D25, D27) | We have no screen, and need a clear list of requests | The description also becomes a try-it page | You would type requests by hand | Postman |
| **Docker** | "It works on my computer" | Packs the program with what it needs, so it runs the same elsewhere | Install and set up by hand on each machine | Podman |
| **Kubernetes** | Programs crash, and several must run together | Restarts them, connects them by name, keeps disks and secrets | You watch and restart them yourself | Docker Compose (simpler, and enough for this size) |
| **k3d** (D53) | A real Kubernetes is big and often costs money | A small one on your laptop, inside Docker | | kind, minikube |
| **k6** (D49) | One person clicking cannot show behaviour under many requests | Acts as several users at once and checks every answer | You would not know whether the limit really blocks | JMeter |
| **Prometheus** (D58) | "How many requests? How many errors?" | Collects these numbers every few seconds | Only log lines to read | |
| **Grafana** (D61) | Raw numbers are hard to read | Draws charts from them | | |
| **OpenTelemetry and Jaeger** (D59) | "Where did this request spend its time?" | Shows each step with its duration | Guesswork | Zipkin |
| **GitHub issues** | Work must be split and tracked | Each piece has a number that commits can point to | Easy to forget what is left | |

### If someone asks "was all this needed?"

No. For a to-do list used by a few people, Go and SQLite would be enough. Kubernetes, Valkey and the monitoring tools are here mainly **to learn** how larger systems are run (decision D1). Saying this openly is a good answer in an interview.

The other options in the table were not tried or compared in this project.
