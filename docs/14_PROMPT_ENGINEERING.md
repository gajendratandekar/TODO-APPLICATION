# 14. Prompts and how agents share information

A **prompt** is the text given to Claude that tells it what to do.

The **running app has no prompts**. All prompts here belong to the building team.

## 14.1 What one worker reads

```mermaid
flowchart TB
    F["Agent file: who you are, your limits"]
    K["Skills: how to work"]
    C["CLAUDE.md: project rules"]
    B["Brief: the job now"]
    P["Project files it opens"]
    W["Worker's working memory"]
    R["Five-part report to supervisor"]
    F --> W
    K --> W
    C --> W
    B --> W
    P --> W
    W --> R
```

**What it means:** five sources are combined into the worker's "working memory" (called its **context**). Your chat with the supervisor is **not** one of them. So the brief must contain everything the worker needs.

(Claude Code hands `CLAUDE.md` to subagents; the session history of this project shows it. Each agent file also says "Follow `CLAUDE.md`".)

## 14.2 The layers of instruction

| Layer | Where | Lasts |
| :--- | :--- | :--- |
| Project rules | `CLAUDE.md` | Every session |
| Agent instructions (the "system prompt") | `.claude/agents/<name>.md` | Every time that agent runs |
| Skills | plugins | Loaded at the first step |
| Task brief | written by the supervisor | One job |
| Follow-up message | supervisor to the same worker | Same job |
| Your messages | the chat | Read by the supervisor only |

## 14.3 How the agent files are built

Each has a header and a body.

Header:

| Line | Effect |
| :--- | :--- |
| `name` | How the supervisor calls it |
| `description` | Helps the supervisor choose ("Use for any change inside services/auth/") |
| `tools` | What it can do. A real limit |
| `skills` | Instruction packs to load |
| `model` | Which Claude model |

Body, and why each kind of line is there:

| Instruction | Why it was written | Effect |
| :--- | :--- | :--- |
| "Edit only files inside `services/auth/`" | Two developers work together | No collisions |
| "Follow US-01, US-02..." | Gives a definition of "done" | No invented features |
| "Do not commit or push" | Review must come first | Only the supervisor saves history |
| "Load the skills first; if one fails, say so" | Silent failure would go unnoticed | Visible problems |
| "You did not run anything, so do not claim you did" (reviewer) | AI can sound sure without proof | Honest reports |
| "Never change service code to make a test pass" (tester) | Cheating hides bugs | Failures are reported |
| "You cannot talk to the owner: put questions in your report" | One point of contact | Questions reach you through the supervisor |

The full text is short. Read the five files directly.

## 14.4 A real brief (issue #5, shortened)

> Task: GitHub issue #5, build the todo service. Do your "First step". Read CLAUDE.md, docs/decisions.md (...), US-03 to US-09, features/todo.feature, and existing services/todo/ (...). For consistency, read (do not edit) services/auth/ (...)
>
> Build only in services/todo/: store/, service/, endpoint/, transport/, cmd/todo/main.go. (...) Every read/update/delete filters by id AND user_id. (...)
>
> Tests (agreed seams): HTTP-level with temp SQLite and miniredis (...). Include another user's todo on GET/PATCH/DELETE, (...) 61st request 429 with Retry-After, (...)
>
> Do not touch .env (it exists at the project root and holds a real local secret; never print it). Install no programs (...). Do not commit. Brief five-part report; if something fails 3 times, stop and report.

What makes it a good brief:

| Part | Example |
| :--- | :--- |
| The job | "issue #5, build the todo service" |
| What to read | decisions, stories, feature file |
| Where to work | "only in services/todo/" |
| What to prove | a list of tests |
| What not to do | ".env", "install no programs", "do not commit" |
| When to stop | "fails 3 times" |

## 14.5 A real follow-up (after review)

> Review fixes for issue #5 (...): (1) BLOCKING: test that every route (...) returns 401 (...); (2) log forging: log r.URL.EscapedPath() (...); (3) use uuid.NewV7() for todo ids (...)

This is **prompt chaining**: the reviewer's output is read by the supervisor, rewritten as precise instructions, and becomes the developer's input. You can see all five results in today's code.

```mermaid
sequenceDiagram
    participant S as Supervisor
    participant D as todo-developer
    participant R as code-reviewer
    S->>D: brief
    D-->>S: report
    S->>R: list of changed files
    R-->>S: findings
    S->>D: fix these points
    D-->>S: report
```

**What it means:** the developer and reviewer never speak. The supervisor is the messenger.

## 14.6 Output format

The only required structure is the five-part report in `CLAUDE.md`. It is plain text. No JSON format is enforced.

## 14.7 Context management

- Each worker starts fresh, which keeps its context small and its judgement independent.
- A follow-up message to the same worker keeps its earlier context.
- Long supervisor sessions are summarised automatically by Claude Code.
- Lasting knowledge is written into files (`docs/decisions.md`), because chat memory is not reliable.

## 14.8 Ideas to improve (not implemented)

- Lock each worker to its folder with permission rules or hooks, not only words.
- Ask the reviewer and tester for a clear `PASS` or `FAIL` line.
- Always run the tester after the reviewer's fixes, never at the same time.
