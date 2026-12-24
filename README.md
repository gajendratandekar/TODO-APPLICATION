# FDE Todo Application (`go-kit`, `SQLite`, `Valkey`, `k3d`)

A two-service Todo application built in **Go** using **`go-kit`** architecture, **SQLite** for persistence, **Valkey** for distributed rate limiting, and deployed locally on **Kubernetes (`k3d` / `kind`)**.

---

## Architecture Overview

```text
Client / Swagger UI / k6
   |
   +--> auth service (:8081) ---> SQLite (auth.db)
   |       - POST /v1/auth/register
   |       - POST /v1/auth/login (returns JWT)
   |       - GET  /health, /docs
   |
   +--> todo service (:8082) ---> SQLite (todos.db)
           |                 \--> Valkey (:6379) [Rate Limiting]
           - POST   /v1/todos
           - GET    /v1/todos
           - GET    /v1/todos/{id}
           - PATCH  /v1/todos/{id}
           - DELETE /v1/todos/{id}
           - GET    /health, /docs
```

---

## Project Structure

```text
.
├── docs/
│   ├── user-stories.md         # User stories & acceptance criteria
│   ├── schema.dbml             # Database design
│   ├── github-issues-plan.md   # GitHub Issues tracking plan
│   └── decisions.md            # Agreed decisions
├── features/
│   ├── auth.feature            # Gherkin specs for auth service
│   └── todo.feature            # Gherkin specs for todo service
├── services/                   # The auth and todo Go services
├── tests/                      # End-to-end tests (see tests/README.md)
├── k8s/                        # Kubernetes files (see k8s/README.md)
└── loadtest/                   # k6 load tests (see loadtest/README.md)
```

---

## Git & Commit Convention

All work is tracked in GitHub Issues and commits follow **Conventional Commits**:
- `feat(scope): ...` — new feature
- `fix(scope): ...` — bug fix
- `docs: ...` — documentation, user stories, Gherkin, DBML
- `test: ...` — unit, E2E, or load tests
- `chore: ...` — setup, tooling, Docker, Kubernetes configs

---

## Run it

Full step-by-step instructions, from installing the software: [SETUP.md](SETUP.md). The short version:

Create a file named `.env` in the project root with one line. Use your own random text of at least 32 characters, without spaces or `#`. Git ignores this file.

```text
JWT_SECRET=replace-this-with-your-own-long-random-text
```

Start each service in its own terminal, from the project root:

```powershell
cd services/auth
go run ./cmd/auth
```

```powershell
cd services/todo
go run ./cmd/todo
```

Then open http://localhost:8081/docs (register and log in) and http://localhost:8082/docs. In the second page, press **Authorize** and paste the `access_token`.

Without Valkey the `todo` service still works, but it has no request limit and `/health` reports `503`.
