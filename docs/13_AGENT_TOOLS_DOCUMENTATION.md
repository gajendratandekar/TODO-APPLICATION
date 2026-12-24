# 13. Agent tools

A **tool** is an action Claude may ask the computer to do. The agent does not touch files by itself: it asks for a tool, Claude Code runs it (after permission checks), and the result goes back to the agent.

```mermaid
sequenceDiagram
    participant A as Agent
    participant C as Claude Code
    participant P as Your computer
    A->>C: I want to use a tool
    C->>C: is it allowed?
    C->>P: run it
    P-->>C: result
    C-->>A: result
```

**What it means:** Claude Code stands between the agent and your computer.

These are tools built into Claude Code. This project **does not define any custom tool** and no MCP server (a plug-in connection to an outside service) is configured in the project.

## 13.1 The tools

| Tool | What it does | When an agent uses it |
| :--- | :--- | :--- |
| `Read` | Opens a file | To understand code before changing or judging it |
| `Glob` | Finds files by name pattern | "Where are all `_test.go` files?" |
| `Grep` | Searches inside files | "Where is `JWT_SECRET` used?" |
| `Write` | Creates or replaces a file | New code or tests |
| `Edit` | Changes part of a file | Small fixes |
| `Bash` | Runs a command | `go test ./...`, `docker build`, `gh issue list`, `k6 run` |
| `Skill` | Loads an instruction pack | First step of every worker |

## 13.2 Who has what

| Tool | auth-developer | todo-developer | code-reviewer | tester | issue-creator |
| :--- | :-: | :-: | :-: | :-: | :-: |
| Read, Grep, Glob | yes | yes | yes | yes | yes |
| Write, Edit | yes | yes | **no** | yes | no |
| Bash | yes | yes | **no** | yes | yes |
| Skill | yes | yes | yes | yes | yes |

Note: `issue-creator` has no `Write` or `Edit`, but `Bash` could still change files. Its "do not edit files" is a written rule.

## 13.3 Commands the workers actually rely on

| Command | Who | Purpose |
| :--- | :--- | :--- |
| `go test ./...` | developers, tester | Run tests |
| `go vet ./...`, `gofmt -l .` | developers | Find suspicious code, check layout |
| `docker build` | developers (issues #8, #9) | Check the container builds |
| `k6 run` | tester | Load tests |
| `gh issue ...` | issue-creator, supervisor | GitHub issues |
| `git commit`, `git push` | supervisor only (by rule) | Save history |

## 13.4 Skills (instruction packs)

| Skill | What it tells the agent | Used by |
| :--- | :--- | :--- |
| `andrej-karpathy-skills:karpathy-guidelines` | Think first, keep it simple, change only what is needed, define how to check success | everyone |
| `mattpocock-skills:tdd` | Test-driven development: write a failing test, then just enough code, one step at a time | developers |
| `mattpocock-skills:code-review` | Review along two lines: Standards and Spec, with a list of "code smells" (signs of messy design) | reviewer |

They come from plugins turned on in `.claude/settings.json`.
