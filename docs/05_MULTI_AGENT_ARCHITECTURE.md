# 5. Multi-agent architecture: the team that built the app

Remember: these agents **build** the app. They are not inside it.

## 5.1 The idea, with a real-life example

Imagine a small building company:

| Company | This project |
| :--- | :--- |
| Customer | You |
| Site manager | The **supervisor** (your main Claude window) |
| Plumber | `auth-developer` |
| Electrician | `todo-developer` |
| Inspector who only looks | `code-reviewer` |
| Person who tries every tap and switch | `tester` |
| Office clerk who writes work orders | `issue-creator` |

You talk only to the manager. The workers report only to the manager.

## 5.2 What is an agent, exactly?

An **agent** (here called a *subagent*) is a second copy of Claude that the main session starts for one job. It gets:

- its own instructions (a file in `.claude/agents/`),
- its own list of allowed tools,
- a **brief**: a message saying what to do,
- a **fresh, empty memory**. It does not see your chat.

When it finishes, it sends one report back and stops.

The **supervisor is not one of the agent files**. It is your normal Claude session, following the rules in `CLAUDE.md`.

## 5.3 Who talks to whom

```mermaid
flowchart TB
    U["You, the owner"]
    S["Supervisor: main Claude session"]
    IC["issue-creator"]
    AD["auth-developer"]
    TD["todo-developer"]
    CR["code-reviewer"]
    TE["tester"]
    R[("Project files")]
    GH[("GitHub issues")]
    U <-->|"requests, questions, results"| S
    S <-->|"brief and report"| IC
    S <-->|"brief and report"| AD
    S <-->|"brief and report"| TD
    S <-->|"brief and report"| CR
    S <-->|"brief and report"| TE
    AD -->|"edits services/auth"| R
    TD -->|"edits services/todo"| R
    TE -->|"edits tests and loadtest"| R
    CR -.->|reads| R
    IC -->|manages| GH
    S -->|"docs, k8s, commits"| R
    S -->|closes| GH
```

**What the arrows mean**

- There is **no arrow between two workers**. They never talk to each other.
- If the tester finds a bug in `auth`, it tells the supervisor, who tells `auth-developer`.
- The workers share information only through the **project files** and through what the supervisor writes in a brief.
- There is no shared memory database, and no program that routes tasks. The supervisor decides.

## 5.4 How the team is started

1. You run `claude` in the project folder.
2. Claude Code reads `CLAUDE.md` (the rules) and finds the files in `.claude/agents/`.
3. You ask for something. The supervisor decides which worker to use, from the `description` line of each agent file and the ownership table in `CLAUDE.md`.
4. The supervisor calls the worker with a brief.

No agent starts by itself. Nothing runs on a timer or on a Git event.

## 5.5 How work is handed out

The ownership table in `CLAUDE.md`:

| Worker | May edit |
| :--- | :--- |
| `auth-developer` | `services/auth/` |
| `todo-developer` | `services/todo/` |
| `tester` | `tests/`, `loadtest/` |
| `issue-creator` | GitHub issues only |
| `code-reviewer` | nothing |
| supervisor | `docs/`, `features/`, `README.md`, `CLAUDE.md`, `.claude/agents/`, shared files |

**Important:** for developers and the tester, this is a **written rule, not a lock**. Their tools would allow them to edit other files. Only `code-reviewer` is truly prevented, because its tool list has no editing tool and no command line.

## 5.6 One issue from start to finish

```mermaid
flowchart TD
    A["Owner asks for an issue"] --> B["Supervisor settles design choices"]
    B --> C["Developers build"]
    C --> D["code-reviewer reads the changes"]
    D --> E{"Blocking problem?"}
    E -->|yes| F["Supervisor sends it back to the developer"]
    F --> D
    E -->|no| G["tester runs the app and tests"]
    G --> H{"All pass?"}
    H -->|no| F
    H -->|yes| I["Supervisor commits, pushes, closes if you asked for this issue, else asks first"]
    I --> J["Supervisor reports to you in simple English"]
```

**What it means:** work goes in a circle until the reviewer and tester are satisfied. If something keeps failing 3 times, the rules say: stop and ask you.

## 5.7 One after another, or at the same time?

Both, depending on whether the work can collide.

- **At the same time (parallel):** the two developers, because they own different folders. This happened for issues #2, #3, #8 and #9.
- **One after another (sequential):** build, then review, then test. This is the written rule (CLAUDE.md, rule 5).
- **A difference from the written rule:** for some work (the re-check of issue #5, the re-check after issue #6, and issues #8 and #9) the reviewer and tester were started at the same time. That saves time, but a fix after review can then make the test result stale.
- **Never:** two workers editing the same files at once.

## 5.8 What really happened (from the session history)

| Issue | Agent calls, in order |
| :--- | :--- |
| #1 | Done before the team existed |
| Setup | Short test calls to all five agents, to check they load |
| #2 | `auth-developer` + `todo-developer` together, both asked to upgrade SQLite, then `code-reviewer`, `tester` |
| #3 | both developers together, `code-reviewer`, fixes, `tester` |
| #4 | `auth-developer`, `code-reviewer`, fixes, `tester` |
| #5 | `todo-developer`, `code-reviewer`, fixes, then the second review and `tester` at the same time |
| #6 | `tester` writes tests, `code-reviewer`, `tester` fixes. Later, `tester` (with a real Valkey) and `code-reviewer` together |
| #7 | `tester` writes load tests, `code-reviewer`, `tester` fixes |
| #8 | both developers write Dockerfiles, then `tester` + `code-reviewer`. The supervisor wrote the Kubernetes files |
| #9 | both developers, one follow-up to `todo-developer`, then `tester` + `code-reviewer`. The supervisor wrote `k8s/monitoring.yaml` |

The supervisor also used two **built-in helpers** that are not part of your team: `web-fetch` (read official web pages) and `claude-code-guide` (answer questions about Claude Code).

`issue-creator` appears only in the setup test. It did **not** create the nine issues.

## 5.9 Disagreements, failures and retries

| Situation | What handles it |
| :--- | :--- |
| Reviewer disagrees with developer | The supervisor judges and sends fixes back |
| Two documents disagree | `docs/decisions.md` wins |
| A worker claims something | Rule 4: the supervisor checks important claims itself |
| A worker is unsure | It cannot ask you; it writes the question in its report |
| Something fails again and again | After 3 tries, stop and ask you |
| Automatic retry | None is defined in this project |

## 5.10 How the final result is made

There is no merging program. Each developer changes real files. The supervisor reads the reports, checks them, commits the files with Git, and writes you a summary.
