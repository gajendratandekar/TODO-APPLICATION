# 23. One complete story: Alice adds "Buy milk"

Values such as ids are examples. `<token>` and `<hash>` stand for real secret values, which are not shown.

## Part A: what happens in the app

### Step 1: Alice registers

```http
POST http://localhost:8081/v1/auth/register
{"email": "Alice@Example.com", "password": "password123"}
```

| Where | What happens | Data now |
| :--- | :--- | :--- |
| `transport/observe.go` | Starts timing | |
| `transport/handler.go` `decode` | JSON → `api.RegisterRequest` | email, password |
| `endpoint.go` `register` | Calls the service | |
| `service.go` `Register` | `alice@example.com`; checks; bcrypt; new id | `<hash>`, id `a1…` |
| `store.go` `CreateUser` | `INSERT INTO users` | row saved |
| `encode(201)` | Answer | `{"id":"a1…","email":"alice@example.com","created_at":"…"}` |

### Step 2: Alice logs in

`Service.Login` finds the row, bcrypt agrees, and signs a token with `sub = a1…`, `exp = now + 1 hour`.

Answer: `{"access_token":"<token>","token_type":"Bearer","expires_in":3600}`

Alice pastes the token into **Authorize** on the `todo` page.

### Step 3: Alice adds the task

```http
POST http://localhost:8082/v1/todos
Authorization: Bearer <token>
{"title": "  Buy milk  "}
```

| # | Where | Result |
| :-- | :--- | :--- |
| 1 | `observe` | route `/v1/todos`, span `POST /v1/todos` |
| 2 | go-kit | header copied into the context |
| 3 | `decodeJSON` | `Title: "  Buy milk  "` |
| 4 | `authenticate` | signature good, user id `a1…` |
| 5 | `rateLimit` | `todo:ratelimit:a1…` = 1 (child span "rate limit check") |
| 6 | `create` → `Service.Create` | title `Buy milk`, status `pending`, id `t9…` |
| 7 | `Store.Create` | row in `todos` |
| 8 | `toAPI`, `encode(201)` | the JSON below |
| 9 | `logRequest` | `method=POST path=/v1/todos status=201` |
| 10 | `observe` | counter for `POST`, `/v1/todos`, `201` goes up by 1 |

```json
{"id":"t9…","user_id":"a1…","title":"Buy milk","description":"",
 "status":"pending","created_at":"…","updated_at":"…"}
```

### Step 4: behind the scenes, a few seconds later

This part happens only in Kubernetes with `monitoring.yaml` applied. Prometheus reads `/metrics` (every 5 s). Grafana's chart "Requests per second" moves. Jaeger has a trace with two spans.

```mermaid
sequenceDiagram
    participant A as Alice
    participant AU as auth
    participant TO as todo
    participant DB as databases
    participant VK as Valkey
    participant MO as monitoring
    A->>AU: register
    AU->>DB: save user
    A->>AU: log in
    AU-->>A: token
    A->>TO: create "Buy milk" with token
    TO->>VK: count request
    TO->>DB: save task
    TO-->>A: 201 and the task
    MO->>TO: read /metrics
    TO->>MO: send trace
```

**What it means:** `auth` is used twice at the start. Afterwards Alice talks only to `todo`.

**Agents activated: none. Prompts used: none. Tools: none.** It is normal program code.

### What if Bob tries to read Alice's task?

`GET /v1/todos/t9…` with Bob's token. The query is `WHERE id = 't9…' AND user_id = <Bob's id>`. No row → `404 todo_not_found`.

## Part B: how that feature was built by the agents

This is where agents, prompts and tools appear (issue #5, from the session history).

| # | Who | Input | Tools | Output |
| :-- | :--- | :--- | :--- | :--- |
| 1 | You | "Start issue 3 now, and continue automatically through issue 6" | | request |
| 2 | Supervisor | decisions, stories | Read, Write | choices D40 to D46, a brief |
| 3 | `todo-developer` | the brief ([14.4](14_PROMPT_ENGINEERING.md)) | Skill, Read, Write, Bash | code and tests in `services/todo/` |
| 4 | `code-reviewer` | list of files | Skill, Read, Grep | findings |
| 5 | `todo-developer` | five fixes | Edit, Bash | fixed code |
| 6 (same time as 7) | `code-reviewer` | re-check | Read | confirmation |
| 7 (same time as 6) | `tester` | what to verify | Bash | results |
| 8 | Supervisor | reports | Bash (git, gh) | commit `f8ef266` |

One step happened later: issue #5 was kept open until the limit was tested with a real Valkey, and then closed.

```mermaid
sequenceDiagram
    participant Y as You
    participant S as Supervisor
    participant D as todo-developer
    participant R as code-reviewer
    participant T as tester
    Y->>S: carry on
    S->>D: brief for issue 5
    D-->>S: code and report
    S->>R: review these files
    R-->>S: findings
    S->>D: fix them
    D-->>S: report
    par second review
        S->>R: check again
        R-->>S: result
    and testing
        S->>T: test it
        T-->>S: results
    end
    S-->>Y: summary
```

**What it means:** every message goes through the supervisor.
