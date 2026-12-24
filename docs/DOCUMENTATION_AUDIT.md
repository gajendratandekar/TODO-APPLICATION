# Documentation audit

Date: 2026-12-24. Project state: commit `7e28452`.

## Who audited

The documents were written by the supervisor. They were then checked by `code-reviewer`, a read-only agent with fresh memory, against the source code and the session history. It is the same kind of AI as the writer, so a human check is still worth doing.

## Numbers

| Item | Count |
| :--- | :--- |
| Files saved in Git before this documentation | about 100, including generated files and `go.sum` |
| Source and settings files the auditor read in full | 58 |
| Agents | 5 workers, plus the supervisor (the main session) |
| Business APIs | 7 (2 in `auth`, 5 in `todo`) |
| Support addresses per service | 4: `/health`, `/openapi.yaml`, `/docs`, `/metrics` |
| Major modules documented | 2 services, each with `cmd`, `transport`, `endpoint`, `service`, `store`, `migrations`, `api`; plus `tests`, `loadtest`, `k8s`, the agent team |
| Documents | 23, an index, a progress file and this report |
| Diagrams | 20 Mermaid diagrams, also copied into `diagrams/` |

## What the audit found and what was done

The auditor reported 14 wrong statements, 12 missing items and 2 style points.

### Fixed

| Problem | Fix |
| :--- | :--- |
| Order of agent runs was wrong for issue #5; a later run for #6 was missing | 05 and 23 corrected |
| A diagram showed the supervisor always committing | Now says "only if you asked for this issue" |
| Your request for issue #3 was not quoted correctly | Quoted from the history |
| Start-up order of `todo` described wrongly | 07 corrected |
| Data flow diagram suggested only accepted `todo` requests are measured | 08 corrected |
| A note implied `auth` talks to Valkey | 04 corrected |
| "Not tested: different secrets" was partly false | 20 corrected |
| "Only reachable from your computer" is not true with `go run` | 01 and 16 corrected |
| Docker version was really the engine version; rate limit wording; Prometheus storage; whether subagents get `CLAUDE.md` | Corrected |
| Missing: unreadable `todo` database, login 400 cases, namespace step, download links, `migrations.New`, "built by" lines, tester writes tests, words in the glossary | Added |
| Audit file and progress ticks missing | Done |

### Not changed, on purpose

| Auditor's point | Why |
| :--- | :--- |
| "Developers ran `docker build` only for issue #8" | Wrong. The session history shows both developers also ran it for issue #9 |
| Delete the duplicate diagram files | The request asked for a `diagrams/` folder |

## Not verified

- **Diagram drawing:** no tool here draws Mermaid, so the diagrams were checked by eye only. Open one in GitHub or an editor preview.
- **k6 load tests:** not run for this documentation. The figures in 20.5 are from 2026-12-23.
- **Rate-limit end-to-end test:** skipped in this run (no `E2E_VALKEY_ADDR`).
- **Versions of Docker, Kubernetes and kubectl:** read from this computer earlier; they are not fixed by the project.
- **PowerShell examples in 12.7:** not run.
- **The explanation in 21 of the flat 429 line:** comes from the tester's report and general Prometheus behaviour.
- **Look of Grafana and Jaeger:** nobody has opened them in a browser.
- **Claims about which agents ran:** based on session history stored only on this computer. If it is deleted, they cannot be re-checked.

## Remaining gaps

- The bodies of most unit tests are not explained one by one.
- Third-party library internals are not explained.
- The issue #9 walkthrough is shorter than the issue #5 one.
- There is no frontend, AI runtime or CI/CD to document, because the project has none.

## Assessment

The documentation covers the application's files, functions, APIs, database, deployment and the agent team. It is good enough to learn and present the project. It is **not** a proof that every sentence is right: check the source when something matters.

No application code was changed.
