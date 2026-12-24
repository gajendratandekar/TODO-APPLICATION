# 24. Every technology, explained deeply

For each technology you will find:

- **What it is:** the general definition.
- **In this project:** its exact job here.
- **Why:** the problem it solves.
- **How it works:** what happens inside.
- **See it:** the file to open.

Most tools came with the project plan, which does not record why they were picked. The "why" parts explain what each one does for this app. Other options named here were not tried.

## Contents

1. [Go](#1-go)
2. [HTTP, REST and JSON](#2-http-rest-and-json)
3. [go-kit](#3-go-kit)
4. [SQLite](#4-sqlite)
5. [golang-migrate](#5-golang-migrate)
6. [bcrypt](#6-bcrypt)
7. [JWT](#7-jwt)
8. [UUID](#8-uuid)
9. [Valkey](#9-valkey)
10. [OpenAPI, oapi-codegen and Swagger UI](#10-openapi-oapi-codegen-and-swagger-ui)
11. [Docker](#11-docker)
12. [Kubernetes](#12-kubernetes)
13. [k3d and kubectl](#13-k3d-and-kubectl)
14. [Prometheus](#14-prometheus)
15. [Grafana](#15-grafana)
16. [OpenTelemetry and Jaeger](#16-opentelemetry-and-jaeger)
17. [k6](#17-k6)
18. [Testing tools](#18-testing-tools)
19. [Git and GitHub](#19-git-and-github)
20. [Claude Code and agents](#20-claude-code-and-agents)

## How they fit together

```mermaid
flowchart TB
    subgraph BUILD["Building"]
        CC["Claude Code and agents"] --> CODE["Go code with go-kit"]
        CODE --> GIT["Git and GitHub"]
    end
    subgraph RUN["Running"]
        CODE --> IMG["Docker images"] --> K8S["Kubernetes, made by k3d"]
        K8S --> APP["auth and todo"]
        APP --> SQL["SQLite"]
        APP --> VK["Valkey"]
    end
    subgraph CHECK["Checking"]
        K6["k6"] --> APP
        APP --> PR["Prometheus"] --> GR["Grafana"]
        APP --> JA["Jaeger"]
    end
```

**What it means:** one group writes the code, one runs it, one watches and tests it.

---

## 1. Go

**What it is:** a programming language made at Google. It is **compiled**: the code is turned into a program file before it runs.

**In this project:** both services and all Go tests. Version 1.27.5.

**Why:** a server needs to handle many requests and be easy to deploy. Go gives:

- One program file, with nothing else to install.
- A web server in its standard library (`net/http`).
- **Goroutines**: very light workers. Go's web server gives each connection its own goroutine, so one slow user does not stop the others.
- **Types**: mistakes such as giving a number where text is needed are found before running.

**How it works:**

```mermaid
flowchart LR
    S["your .go files"] --> C["go build"] --> P["one program file"] --> R["it runs and listens on a port"]
```

A **package** is a folder of Go files. A **module** is a project with a `go.mod` file, which lists the libraries it needs. This project has three modules: `auth`, `todo` and `tests`.

**See it:** `services/todo/cmd/todo/main.go`.

**Without it:** you would pick another language, such as Java, Python or Node.js.

---

## 2. HTTP, REST and JSON

**What they are:**

- **HTTP:** the rules for sending a request and getting an answer.
- **REST:** a style of API where the address names a thing and the method names the action.
- **JSON:** data written as text, such as `{"title": "Buy milk"}`.

**In this project:** every conversation with the services.

**Why:** every language and browser understands them.

**How it works:**

| Method | Address | Means |
| :--- | :--- | :--- |
| `POST` | `/v1/todos` | make a task |
| `GET` | `/v1/todos` | list tasks |
| `PATCH` | `/v1/todos/{id}` | change one |
| `DELETE` | `/v1/todos/{id}` | remove one |

The answer has a **status code**: 2xx is success, 4xx is your mistake, 5xx is the server's.

**See it:** `services/todo/transport/http.go`.

---

## 3. go-kit

**What it is:** a Go toolkit that gives a shape for building services.

**In this project:** version 0.13.0. It provides the **endpoint** type, **middleware** and the HTTP server wrapper.

**Why:** without a shape, web code, rules and database code get mixed in one place. Then one change breaks three things.

**How it works:** four layers.

| Layer | Question it answers | Example |
| :--- | :--- | :--- |
| transport | How did the request arrive? | read JSON, pick the status code |
| endpoint | Which action, and who may do it? | check token, check limit |
| service | What are the rules? | title is 1 to 200 characters |
| store | How is it saved? | SQL |

An **endpoint** is simply `func(context, request) (response, error)`. Because every action has this one shape, a **middleware** can wrap any of them:

```go
endpoint.Chain(logErrors(logger, name), authenticate(secret), rateLimit(limiter, logger), rejectUnreadable)(e)
```

Read it left to right: log, check token, check limit, check input, then do the action `e`.

**See it:** `services/todo/endpoint/endpoint.go`.

**Without it:** plain `net/http` would work and be shorter for an app this small. go-kit is mainly practice with a real layered design.

---

## 4. SQLite

**What it is:** a database that lives in **one file** and runs inside your program. There is no database server.

**In this project:** `auth.db` holds users; `todos.db` holds tasks. The library `modernc.org/sqlite` is SQLite written for Go, so no C compiler is needed.

**Why:** data must survive a restart, and there is nothing to install or manage.

**How it works:**

- Data is kept in **tables** of rows and columns.
- You ask with **SQL**: `SELECT ... FROM todos WHERE id = ? AND user_id = ?`.
- A `?` is filled safely by the library, so typed text can never become a command.
- An **index** on `(user_id, created_at)` finds your tasks quickly.
- Only one writer at a time. The code opens one connection, so requests wait in line.

**See it:** `services/todo/store/store.go`.

**Limit:** only one copy of each service can run. A larger system would use a database server such as PostgreSQL.

---

## 5. golang-migrate

**What it is:** a tool that changes a database structure in numbered steps.

**In this project:** creates the `users` and `todos` tables when a service starts. Version 4.20.1.

**Why:** you never create tables by hand, and every computer gets the same structure.

**How it works:**

```mermaid
flowchart TD
    A["service starts"] --> B{"is step 1 already applied?"}
    B -->|no| C["run 000001 up.sql"] --> D["remember it in schema_migrations"]
    B -->|yes| E["do nothing"]
```

**What it means:** each step runs only once. `down.sql` undoes a step; only tests use it.

**See it:** `services/todo/migrations/`.

---

## 6. bcrypt

**What it is:** a method that turns a password into a **hash**, a fingerprint that cannot be turned back.

**In this project:** `auth` saves only the hash, never the password.

**Why:** if someone steals the database, they still do not have the passwords.

**How it works:**

1. A random extra value (a **salt**) is mixed in, so two people with the same password get different hashes.
2. The calculation is repeated many times on purpose, so guessing is slow.
3. At login, the typed password is hashed the same way and compared.

bcrypt reads only the first 72 bytes, so the app refuses longer passwords.

**See it:** `Register` and `Login` in `services/auth/service/service.go`.

---

## 7. JWT

**What it is:** JSON Web Token: a small signed pass.

**In this project:** `auth` makes it at login; `todo` checks it on every task request. Library `golang-jwt/jwt` 5.4.0.

**Why:** `todo` must know who you are without asking `auth` and without you sending your password again.

**How it works:** three parts joined with dots.

```text
header . content . signature
```

- **Header:** says the signing method, HS256.
- **Content:** `sub` (your id), `iat` (made at), `exp` (ends at).
- **Signature:** calculated from the first two parts **and the secret key**.

If someone changes your id inside the token, the signature no longer matches. The content is **not hidden**, only protected from change.

**See it:** `services/todo/endpoint/auth.go`.

**Limit:** a token cannot be cancelled. It works until it expires, 1 hour later.

---

## 8. UUID

**What it is:** a long id such as `0192f3a1-...`, practically never repeated.

**In this project:** the id of every user (random kind) and task (version 7, which grows with time, so newer tasks sort later).

**Why:** ids like 1, 2, 3 let people guess others. A UUID is very hard to guess. (The real protection is still the `user_id` check.)

---

## 9. Valkey

**What it is:** a very fast store that keeps data **in memory**. It is an open-source project that grew out of Redis and speaks the same language.

**In this project:** only for the request limit: 60 per minute per user on `todo`.

**Why:** the app must count quickly on every request, and the count should disappear by itself after a minute.

**How it works:**

```mermaid
sequenceDiagram
    participant T as todo
    participant V as Valkey
    T->>V: INCR key (add 1)
    T->>V: EXPIRE key 60 NX (start the minute once)
    T->>V: PTTL key (time left)
    V-->>T: count and time left
    T->>T: count over 60 means answer 429
```

The key is `todo:ratelimit:<your id>`. The three commands go together as one **transaction**.

If Valkey is down, the app lets requests through and writes a warning (decision D15). Working without a limit was judged better than not working.

**See it:** `services/todo/store/ratelimit.go`.

**Without it:** you could count in the Go program's memory, but the count would reset on restart and not be shared between copies.

---

## 10. OpenAPI, oapi-codegen and Swagger UI

**What they are:**

- **OpenAPI:** a standard way to write down an API.
- **oapi-codegen:** makes Go types from that description.
- **Swagger UI:** turns the description into a web page you can click.

**In this project:** `openapi.yaml` (version 3.0.3) in each service; `api/types.gen.go`; the `/docs` page.

**Why:** the app has no screen of its own, and code and documentation should agree.

**How it works:**

```mermaid
flowchart LR
    Y["openapi.yaml"] --> G["oapi-codegen"] --> T["Go types"]
    Y --> S["Swagger UI at /docs"]
```

**What it means:** one file feeds both the code and the test page. The routes themselves are written by hand, and tests check that the file lists the expected requests.

---

## 11. Docker

**What it is:** a tool that packs a program and what it needs into an **image**. A running image is a **container**.

**In this project:** one image for `auth`, one for `todo`. Valkey and the monitoring tools use ready-made images.

**Why:** the program behaves the same on any computer.

**How it works:** the `Dockerfile` is a recipe with two stages.

```mermaid
flowchart LR
    A["stage 1: golang image builds the program"] --> B["stage 2: tiny distroless image gets only the program"]
```

**What it means:** the final image has no compiler and no shell, and runs as a non-administrator user. That is smaller and safer.

**See it:** `services/todo/Dockerfile`.

**Words:** an image is like a recipe's frozen meal; a container is the meal being eaten.

---

## 12. Kubernetes

**What it is:** a manager for containers. You describe what you **want**, and it keeps reality that way.

**In this project:** runs `auth`, `todo`, Valkey and the monitoring tools.

**Why:** programs crash and get replaced. Someone must restart them, connect them and keep their data.

**How it works:** you write YAML files; Kubernetes compares them with what is running and fixes differences.

| Object | Meaning | Here |
| :--- | :--- | :--- |
| Pod | one running copy | one per program |
| Deployment | "keep this many copies" | 1 each |
| Service | a fixed name for pods | `todo` finds `valkey` by name |
| PersistentVolumeClaim | disk that survives | the two databases |
| Secret | private values | `JWT_SECRET` |
| ConfigMap | settings files | Prometheus and Grafana |
| Namespace | a named area | `todo` |
| Probe | a health question | ready? alive? |

**Example:** delete the `todo` pod. Kubernetes sees zero copies instead of one, and starts a new one. Your tasks are still there, because they are on the volume.

**See it:** `k8s/app.yaml`.

**Is it needed?** No, not for an app this small. It is here to learn.

---

## 13. k3d and kubectl

**What they are:** **k3d** runs a small Kubernetes (called k3s) inside Docker. **kubectl** is the command to talk to any Kubernetes.

**In this project:** a cluster named `todo` with one node (machine), reachable only from your laptop (D53).

**Why:** to learn Kubernetes without paying for a cloud.

```text
your laptop → Docker → k3d node → Kubernetes → pods
```

**See it:** `k8s/README.md`.

---

## 14. Prometheus

**What it is:** a collector of numbers over time.

**In this project:** every 5 seconds it reads `/metrics` from both services.

**Why:** logs show single events. Numbers show the trend: more requests, more errors, slower answers.

**How it works:** the service keeps counts in memory, and Prometheus **pulls** them.

| Metric | Type | Meaning |
| :--- | :--- | :--- |
| `http_requests_total` | counter (only goes up) | how many requests |
| `http_request_duration_seconds` | histogram (sorted into buckets) | how long they took |

`rate(...[1m])` means "how fast did this grow per second, over the last minute".

**See it:** `services/todo/transport/observe.go`, `k8s/monitoring.yaml`.

---

## 15. Grafana

**What it is:** a tool that draws charts.

**In this project:** one dashboard, "FDE Todo App", with three charts: requests per second, errors per second, and the time under which 95% of requests finish.

**Why:** a picture is easier than thousands of numbers.

**How it works:** Grafana stores no measurements. It asks Prometheus and draws the answer. It is view-only, with no password, which is acceptable only because just your computer can reach it (D61).

---

## 16. OpenTelemetry and Jaeger

**What they are:** **OpenTelemetry** is a standard way to record what a program did. **Jaeger** stores and shows those records.

**In this project:** each request becomes a **span** (one timed step). In `todo`, the limit check is a second span inside it.

**Why:** when a request is slow, you can see which step took the time.

**How it works:**

```mermaid
flowchart LR
    R["request"] --> S["span: POST /v1/todos"] --> C["child span: rate limit check"]
    S --> E["sent in the background by OTLP, port 4318"] --> J["Jaeger, page on port 16686"]
```

**What it means:** the user never waits for Jaeger. If `OTEL_EXPORTER_OTLP_ENDPOINT` is not set, tracing is off.

**Prometheus or Jaeger?** Prometheus answers "how many?". Jaeger answers "what happened in this one?".

---

## 17. k6

**What it is:** a load testing tool. A **load test** sends many requests and watches the behaviour.

**In this project:** three scripts, written in JavaScript (the only exception to Go, D49). Version 2.4.0.

**Why:** clicking by hand cannot show what happens with several users, or prove that request 61 is blocked.

**How it works:**

| Word | Meaning |
| :--- | :--- |
| virtual user | a pretend user |
| `setup` | runs once: make users and log in |
| `default` | what each user repeats |
| check | one question, such as "is it 201?" |
| threshold | the pass or fail rule for the whole run |

| Script | What it proves |
| :--- | :--- |
| `crud.js` | normal use works; 95% of todo requests under 500 ms |
| `errors.js` | mistakes get the right error |
| `ratelimit.js` | 60 pass, 10 are blocked |

**See it:** `loadtest/`.

**Limit:** the load is very small. It shows correctness, not how many users the app can take.

---

## 18. Testing tools

| Tool | What it does here |
| :--- | :--- |
| `go test` | Runs all Go tests |
| `httptest` | Starts a temporary web server inside a test |
| `miniredis` | A pretend Valkey, so tests need no server |
| `kin-openapi` | Checks that `openapi.yaml` is valid |
| `go vet`, `gofmt` | Find suspicious code; check layout |

**Why:** after every change you can prove old behaviour still works.

**See it:** [20_TESTING_DOCUMENTATION.md](20_TESTING_DOCUMENTATION.md).

---

## 19. Git and GitHub

**What they are:** **Git** saves the history of your files. **GitHub** keeps a copy online. **`gh`** controls GitHub from the command line.

**In this project:** the private repository `gajendratandekar/TODO-APPLICATION`, with nine issues.

**Why:** you can see what changed and why, and go back.

| Word | Meaning |
| :--- | :--- |
| commit | a saved step with a message |
| push | upload |
| issue | a numbered piece of work |
| Conventional Commits | message style such as `feat(todo): ...` |

---

## 20. Claude Code and agents

**What it is:** Claude Code is Claude working in your terminal: it can read files, edit them and run commands, with your permission.

**In this project:** the team that **built** the app. It is **not inside** the app.

**Why:** to learn your mentor's way of working: one supervisor, several specialists, and a separate reviewer and tester.

**How it works:** `CLAUDE.md` gives the rules; `.claude/agents/` gives each worker a job; **skills** give working methods. See [05_MULTI_AGENT_ARCHITECTURE.md](05_MULTI_AGENT_ARCHITECTURE.md).

---

## Short answers for an interview

| Question | Answer |
| :--- | :--- |
| Why Go? | One small program, built-in web server, handles many requests |
| Why go-kit? | Clear layers that can be tested and changed separately |
| Why SQLite? | Simple and enough for one copy; I would move to PostgreSQL to grow |
| Why Valkey? | Fast counting with automatic expiry, for the rate limit |
| Why JWT? | `todo` can check the user without calling `auth` |
| Why bcrypt? | Stolen data does not reveal passwords |
| Why Docker? | Same behaviour on every machine |
| Why Kubernetes? | Restarts and connects containers. Honestly, here it is for learning |
| Why k6? | To check behaviour with several users and prove the limit works |
| Prometheus, Grafana, Jaeger? | Numbers, charts, and the story of one request |
