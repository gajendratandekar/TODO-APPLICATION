# GitHub Issues Tracking Plan

Before building each part, create these Issues in your **private GitHub repository** and reference their `#number` in your commits (e.g. `feat(auth): implement register endpoint (#4)`).

| Issue # | Title | Scope / Done Criteria |
| :--- | :--- | :--- |
| **#1** | `docs: user stories, acceptance criteria, and gherkin features` | `docs/user-stories.md`, `features/auth.feature`, `features/todo.feature` |
| **#2** | `docs: DBML schema and SQLite migrations` | `docs/schema.dbml` + `.up.sql`/`.down.sql` migrations for `auth` and `todo` |
| **#3** | `feat(api): OpenAPI specs, Swagger UI, and oapi-codegen` | `openapi.yaml` for both services, codegen types, `/docs` Swagger UI |
| **#4** | `feat(auth): implement auth service using go-kit and SQLite` | Register, Login, bcrypt, JWT signing, `/health`, unit tests |
| **#5** | `feat(todo): implement todo CRUD and Valkey rate limiting` | CRUD endpoints, JWT middleware, SQLite store, Valkey 429 rate limiter, unit tests |
| **#6** | `test: add E2E tests covering full API and Gherkin features` | Automated E2E test suite verifying `auth` + `todo` + `Valkey` |
| **#7** | `perf: add k6 load test scripts for all scenarios` | `loadtest/` scripts (CRUD, errors, 429 burst) + results summary |
| **#8** | `chore(k8s): containerize and deploy locally on k3d/kind` | Dockerfiles + `k8s/` manifests verified running on local cluster |
| **#9** | `feat(obs): add OpenTelemetry, Prometheus, Jaeger, and Grafana` | `/metrics`, Jaeger traces, Grafana dashboard |
