# 6. Each agent in detail

Sources: `.claude/agents/*.md` and `CLAUDE.md`.

## Words used

- **Tool:** an action an agent may take. `Read` (open a file), `Write` and `Edit` (change files), `Grep` and `Glob` (search), `Bash` (run commands), `Skill` (load an instruction pack).
- **Skill:** a ready-made set of instructions.

## What every worker shares

- **Input:** a brief from the supervisor, plus the project files.
- **Output:** the five-part report (below).
- **Talks to:** the supervisor only.
- **First step:** load its skills. If one fails, say so.
- **Cannot** ask you questions.
- **Starts** when the supervisor calls it. **Ends** when it sends its report. The supervisor may wake the same worker again with a follow-up message, and it then remembers its earlier work.
- **APIs:** workers have no special API of their own. Those with `Bash` can run commands, which can reach the network.

The five-part report: (1) What changed, (2) How it was checked, with exact commands and results, (3) Differences from the brief, (4) Conventions followed or missing, (5) Risks and questions.

## 6.0 Supervisor (the main session)

| Question | Answer |
| :--- | :--- |
| What is it? | The Claude you chat with |
| Why? | So you deal with one person, not six |
| Instructions | `CLAUDE.md` |
| Model and tools | Whatever your session uses |
| Receives | Your requests and the workers' reports |
| Produces | Briefs, checks, documents, commits, explanations |
| Starts and ends | With your Claude session |

Its eight rules, simply: pick one issue; settle choices first; write clear briefs; check reports; review then test; explain to you; commit without asking only for an issue you asked for; ask before design choices, installs, deletions or user-visible changes.

Example: you say "start issue 9". It decides the monitoring design, records it as D58 to D62, and sends one brief to each developer.

## 6.1 `auth-developer`

| Question | Answer |
| :--- | :--- |
| Purpose | Build the login service |
| Why it exists | A specialist that stays inside one folder, so it cannot collide with the other developer |
| Model | `sonnet` |
| Tools | Read, Write, Edit, Grep, Glob, Bash, Skill |
| Skills | `tdd`, `karpathy-guidelines` |
| Follows | User stories US-01, US-02, US-09 and `features/auth.feature` |
| May edit | `services/auth/` |
| Receives | A brief with a list of things to test |
| Does | Writes a failing test, then just enough code to pass it |
| Returns | Code, tests, report |
| Must not | Edit `services/todo/`, commit or push |
| If unclear | Stops and asks in the report |
| Depends on | Go installed; decisions in `docs/decisions.md` |
| Position | First step of an issue that touches `auth` |

Real-life example: a plumber who is told "install the sink, and show me it does not leak".

## 6.2 `todo-developer`

Same as `auth-developer`, with these differences:

| Question | Answer |
| :--- | :--- |
| Purpose | Build the tasks service |
| Follows | US-03 to US-09 and `features/todo.feature` |
| May edit | `services/todo/` |
| Special rule | Every read, update and delete must filter by **both** task id and user id |

That special rule is the most important privacy rule of the app. You can see it obeyed in `store/store.go`: `WHERE id = ? AND user_id = ?`.

## 6.3 `code-reviewer`

| Question | Answer |
| :--- | :--- |
| Purpose | Find mistakes before they are saved |
| Why it exists | The writer of code is a poor judge of it. A second reader with fresh memory sees more |
| Model | `sonnet` |
| Tools | **Read, Grep, Glob, Skill only** |
| Skills | `code-review`, `karpathy-guidelines` |
| Receives | The list of changed files (it cannot run Git) |
| Does | Two checks: **Standards** (project rules, messy code) and **Spec** (does it match what was asked?) |
| Returns | Findings with file, line, effect and seriousness |
| Must not | Change anything, start other agents, or claim it ran something |
| Position | After developers, before the commit |

Note: the `code-review` skill normally starts two helper agents. The agent file tells this worker to do both parts itself instead.

Real example (issue #9): it found that the monitoring instructions would not work on a cluster created earlier. The guide was fixed before the commit.

## 6.4 `tester`

| Question | Answer |
| :--- | :--- |
| Purpose | Prove the app really works |
| Why it exists | Reading code is not the same as running it |
| Model | `sonnet` |
| Tools | Read, Write, Edit, Grep, Glob, Bash, Skill |
| Skills | `karpathy-guidelines` |
| Does | Writes the end-to-end and load tests, runs unit tests, checks the examples in `features/`, runs load tests when asked |
| May edit | `tests/`, `loadtest/` |
| Must not | Change service code to make a test pass; leave programs running; commit or push |
| Returns | Commands with results |
| Position | After the review |

Real-life example: the person who opens every tap in the new house.

## 6.5 `issue-creator`

| Question | Answer |
| :--- | :--- |
| Purpose | Create and update GitHub issues |
| Why it exists | Keeps planning work separate from coding |
| Model | `haiku` (small and cheap; the job is simple) |
| Tools | Read, Grep, Glob, Bash, Skill |
| Uses | The `gh` command (GitHub from the command line) |
| Does first | `gh issue list --state all`, to avoid duplicates |
| Must not | Edit files, commit, push; close or delete an issue unless told |
| Used so far | Only for a setup test |

## 6.6 How they work together on one task

Task: "add monitoring" (issue #9).

1. You ask the supervisor to start.
2. The supervisor writes the choices into `docs/decisions.md`.
3. It briefs `auth-developer` and `todo-developer` at the same time.
4. Both report. The supervisor sends `todo-developer` one extra message so both services behave alike.
5. It writes `k8s/monitoring.yaml` itself (a shared file).
6. It starts `tester` and `code-reviewer`.
7. It fixes the guide, commits, pushes and closes the issue.
8. It tells you what was checked, and what was **not** (nobody looked at the chart pages in a browser).
