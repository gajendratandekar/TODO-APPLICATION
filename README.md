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
│   ├── github-issues-plan.md   # GitHub Issues tracking plan
│   └── decisions.md            # Agreed decisions
├── features/
│   ├── auth.feature            # Gherkin specs for auth service
│   └── todo.feature            # Gherkin specs for todo service
├── services/                   # (Upcoming) auth & todo Go services
├── k8s/                        # (Upcoming) Kubernetes manifests for k3d/kind
└── loadtest/                   # (Upcoming) k6 load test scripts
```

---

## Git & Commit Convention

All work is tracked in GitHub Issues and commits follow **Conventional Commits**:
- `feat(scope): ...` — new feature
- `fix(scope): ...` — bug fix
- `docs: ...` — documentation, user stories, Gherkin, DBML
- `test: ...` — unit, E2E, or load tests
- `chore: ...` — setup, tooling, Docker, Kubernetes configs
