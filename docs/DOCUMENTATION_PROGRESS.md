# Documentation progress

Started 2026-12-24, from commit `7e28452`.

## Read

- All Go source in `services/auth/` and `services/todo/` (not `go.sum`; generated `types.gen.go` skimmed).
- Both `openapi.yaml` files, migrations, Dockerfiles, `go.mod` files.
- `k8s/`, `loadtest/`, `tests/`, `features/`, root `README.md`, `.gitignore`.
- `CLAUDE.md`, `.claude/agents/`, `.claude/settings.json`.
- `docs/decisions.md`, `user-stories.md`, `github-issues-plan.md`, `schema.dbml`.
- Session history: the list of agent calls, and sample task messages.
- Unit test files: test names, and the setup code of the two main HTTP test files.

## Deliberately not read

- `.env` (holds the real secret).
- `docs/fde-notes.md` (the owner's private notes, see decision D16).

## Run

- Unit tests, `go vet`, coverage and end-to-end tests on 2026-12-24.

## To do

- [x] Documents 01 to 23
- [x] `docs/diagrams/`
- [x] `docs/README.md`
- [x] Independent audit and `DOCUMENTATION_AUDIT.md`

Finished 2026-12-24. See DOCUMENTATION_AUDIT.md for what is not verified.
