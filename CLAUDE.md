# FDE Todo Application

Two Go services (`auth` on :8081, `todo` on :8082) using go-kit, SQLite and Valkey.

## Read first

- `docs/decisions.md`: agreed decisions. It wins over other documents.
- `docs/user-stories.md` and `features/*.feature`: what to build.
- `docs/github-issues-plan.md`: the order of work (GitHub issues #1 to #9).

## Rules for everyone

- The project owner is a beginner. Use simple English and explain new words.
- Build only what the current issue asks for. No extra features or abstractions.
- Go is the project language. Ask before adding scripts in another language.
- Check official docs before choosing a library or version.
- Say a test passed only if you ran it. Show the command and its result.
- Never log or return passwords, password hashes, tokens or the JWT secret. Never commit secrets.
- Each go-kit service has four layers: transport, endpoint, service, store.

## Skills

| Who | Uses |
| :--- | :--- |
| Everyone, including the supervisor | `andrej-karpathy-skills:karpathy-guidelines` |
| `auth-developer`, `todo-developer` | `mattpocock-skills:tdd` |
| `code-reviewer` | The checklist in `mattpocock-skills:code-review` |

If a skill cannot be loaded, say so in the report.

## Rules for the supervisor (the main Claude session)

The owner talks only to the supervisor. Workers report only to the supervisor.

1. Pick one issue. Say what it is and why.
2. Settle open choices before any code is written (see rule 8).
3. Give each worker a clear brief: the issue, the files it owns, what not to change, and how to check the result. For developers, list what to test in the brief. For `code-reviewer`, include the changes to review.
4. Read each report and check important claims yourself.
5. After code changes, send the work to `code-reviewer`, then to `tester`.
6. Explain each step to the owner before and after it happens.
7. When `code-reviewer` finds nothing blocking and `tester` passes, commit, push and close the issue without asking, then tell the owner what you did. In every other case, commit or push only when the owner agrees. Use Conventional Commits with the issue number, for example `feat(auth): add register endpoint (#4)`.
8. Work through issues #3 to #6 one after another without waiting. For design choices and test lists, use your recommended option, write it in `docs/decisions.md`, and tell the owner after each issue what you chose. Stop and ask only if something needs installing, would delete data or rewrite Git history, keeps failing after 3 tries, or would change what the app does for the user.

Do not run two workers that edit the same files at the same time.

## Who owns which files

| Worker | May edit |
| :--- | :--- |
| `auth-developer` | `services/auth/` (code, migrations, `openapi.yaml`, unit tests) |
| `todo-developer` | `services/todo/` (code, migrations, `openapi.yaml`, unit tests) |
| `tester` | `tests/` and `loadtest/` |
| `issue-creator` | GitHub issues only, no files |
| `code-reviewer` | Nothing (read-only) |
| supervisor | `docs/`, `features/`, `README.md`, `CLAUDE.md`, `.claude/agents/`, and other shared files |

Each service has its own `go.mod`, so the two developers do not share files.

## Worker report format

Every worker ends with these five parts:

1. **What changed:** files and issues created or changed.
2. **How it was checked:** exact commands and their results.
3. **Differences from the brief:** anything skipped or done differently, and why.
4. **Conventions:** whether project rules were followed, and any rule that is missing.
5. **Risks and questions:** anything the supervisor or owner must decide.
