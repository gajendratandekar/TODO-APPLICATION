# 2. Project structure: every folder and file

## The big picture

```text
FDE TODO application/
├── services/
│   ├── auth/          the login program
│   └── todo/          the tasks program
├── tests/             tests that use the whole app like a user
├── loadtest/          tests that send many requests
├── k8s/               instructions for Kubernetes
├── features/          examples of how the app must behave
├── docs/              documents (you are here)
├── .claude/           the agent team
├── CLAUDE.md          rules for Claude
├── README.md          quick start
└── .gitignore         files Git must never save
```

## Inside one service

Both services have the same shape. Think of a restaurant:

| Folder | Restaurant role | Job |
| :--- | :--- | :--- |
| `cmd/<name>/` | The manager who opens up in the morning | Starts the program and connects the parts |
| `transport/` | The waiter | Reads the HTTP request, writes the HTTP answer |
| `endpoint/` | The order slip | Turns a request into one action, and adds checks |
| `service/` | The chef | Applies the rules |
| `store/` | The pantry keeper | Reads and writes the database |
| `migrations/` | The builder of the shelves | Creates the tables |
| `api/` | Printed forms | Go types made from `openapi.yaml` |

A request travels `transport → endpoint → service → store`, and the answer travels back. Only `health` and the rate limit take small shortcuts, explained in [07_EXECUTION_FLOW.md](07_EXECUTION_FLOW.md).

## `services/auth/`

| File | What it is and why it exists | Works with |
| :--- | :--- | :--- |
| `cmd/auth/main.go` | The starting point. Finds the secret key, creates the tables, builds all layers, then waits for requests | every layer |
| `cmd/auth/tracing.go` | Switches on request timing records, only if an address for them is given | `main.go` |
| `transport/handler.go` | Lists the web addresses, reads JSON, writes JSON and error messages, writes a log line | `endpoint`, `openapi.go` |
| `transport/observe.go` | Wraps every request to count it, time it and trace it. Adds `/metrics` | `handler.go` |
| `endpoint/endpoint.go` | Three actions: register, login, health. Logs failures | `service` |
| `service/service.go` | The rules: what a valid email and password are, hashing, making tokens | `store` |
| `store/store.go` | The only file that talks to `auth.db` | SQLite |
| `migrations/000001_create_users.up.sql` | Creates the `users` table | `migrations.go` |
| `migrations/000001_create_users.down.sql` | Removes it | `migrations.go` |
| `migrations/migrations.go` | Runs those SQL files. They are packed inside the program | `main.go` |
| `openapi.yaml` | Written description of the API | `/docs` page |
| `openapi.go` | Packs `openapi.yaml` inside the program | `handler.go` |
| `api/api.go` | Holds the command that regenerates the types | `oapi-codegen` |
| `api/cfg.yaml` | Settings for that command | |
| `api/types.gen.go` | **Generated. Do not edit.** Go shapes for requests and answers | transport, endpoint |
| `go.mod`, `go.sum` | List of outside libraries, and their fingerprints | Go |
| `Dockerfile` | Recipe to pack the program into a container | Docker |
| `.dockerignore` | Keeps `.env`, databases and `.exe` files out of the container | Docker |

## `services/todo/`

| File | What it is and why it exists | Works with |
| :--- | :--- | :--- |
| `cmd/todo/main.go` | Starting point. Same steps as `auth`, plus it connects to Valkey | every layer |
| `cmd/todo/tracing.go` | Same job as in `auth`, with the name `todo` | `main.go` |
| `transport/http.go` | Web addresses, reading requests, writing answers and errors | `endpoint` |
| `transport/observe.go` | Counting, timing, tracing, `/metrics` | `http.go` |
| `endpoint/endpoint.go` | Six actions and the order of the checks | `service` |
| `endpoint/auth.go` | The **security guard**: checks the token | |
| `endpoint/ratelimit.go` | The **queue keeper**: stops a user after 60 requests a minute | `store/ratelimit.go` |
| `service/service.go` | Task rules: title length, allowed statuses, page size | `store` |
| `store/store.go` | The only file that talks to `todos.db` | SQLite |
| `store/ratelimit.go` | The only file that talks to Valkey | Valkey |
| `migrations/...` | Creates and removes the `todos` table | |
| `openapi.yaml`, `openapi.go`, `api/...` | Same jobs as in `auth` (here the command file is `api/generate.go`) | |
| `go.mod`, `go.sum`, `Dockerfile`, `.dockerignore` | Same jobs as in `auth` | |

## Test files inside the services

A file ending in `_test.go` is only used when testing. It is not part of the program.

| File | What it checks |
| :--- | :--- |
| `auth/cmd/auth/main_test.go` | Starting up: secret, database file |
| `auth/cmd/auth/tracing_test.go` | Tracing on and off |
| `auth/transport/auth_test.go` | Register, login, health, logs |
| `auth/transport/handler_test.go` | `/docs` and `/openapi.yaml` |
| `auth/transport/observe_test.go`, `trace_test.go` | Numbers and traces |
| `auth/openapi_test.go` | The API file is correct |
| `auth/migrations/migrations_test.go` | Tables, unique email |
| `todo/cmd/todo/main_test.go`, `tracing_test.go` | Starting up and tracing |
| `todo/transport/todo_test.go` | All task behaviour, token, limit |
| `todo/transport/observe_test.go` | Numbers and traces |
| `todo/transport/http_test.go` | `/docs` and `/openapi.yaml` |
| `todo/openapi_test.go`, `spec_test.go` | The API file is correct and complete |
| `todo/migrations/migrations_test.go` | Tables, allowed statuses |

## Other folders

| File | What it is |
| :--- | :--- |
| `tests/main_test.go` | Builds and starts both services for testing, then stops them |
| `tests/helpers_test.go` | Small tools: send a request, check an answer, register a user |
| `tests/auth_test.go`, `tests/todo_test.go` | One test per example in `features/` |
| `tests/go.mod`, `tests/README.md` | Settings and instructions |
| `loadtest/lib.js` | Shared code of the load tests |
| `loadtest/crud.js`, `errors.js`, `ratelimit.js` | Normal use, wrong use, too much use |
| `loadtest/README.md` | Instructions and results |
| `k8s/app.yaml` | The app: two services, Valkey, disk space, network names |
| `k8s/monitoring.yaml` | Prometheus, Jaeger, Grafana and its dashboard |
| `k8s/README.md` | Step-by-step commands |
| `features/auth.feature`, `todo.feature` | Examples in near-English ("When I send... Then...") |

## `.claude/` and `CLAUDE.md`

| File | What it is |
| :--- | :--- |
| `CLAUDE.md` | The rulebook. It tells the main Claude session how to be the supervisor |
| `.claude/agents/*.md` | One job description per worker agent |
| `.claude/settings.json` | Turns on two plugins (extra instruction packs) for this project |
| `.claude/settings.local.json` | Your personal settings. Not uploaded to GitHub |

## Documents that existed before this set

| File | What it is |
| :--- | :--- |
| `docs/decisions.md` | Every agreed choice (D1 to D62). **It wins if another document disagrees** |
| `docs/user-stories.md` | What the app must do |
| `docs/github-issues-plan.md` | The nine issues |
| `docs/schema.dbml` | A picture-like description of the database |

## Files that exist only on your computer

| File | Why it is not on GitHub |
| :--- | :--- |
| `.env` | Holds the real secret key |
| `docs/fde-notes.md` | Your private notes |
| `.claude/settings.local.json` | Personal settings |
| `*.db` | Your data, if you run the services without Kubernetes |
