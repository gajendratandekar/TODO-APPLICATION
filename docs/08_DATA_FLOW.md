# 8. Data flow: where information goes

## 8.1 The whole picture

```mermaid
flowchart LR
    P["password"] --> B["bcrypt"] --> H["password_hash in auth.db"]
    UID["user id"] --> TK["token signed with JWT_SECRET"]
    TK --> CK["todo checks the token"]
    CK --> UID2["user id"]
    UID2 --> Q["SQL filtered by user_id in todos.db"]
    UID2 --> RL["counter in Valkey"]
    REQ["every request to auth and todo"] --> NUM["method, route, time, and status"]
    NUM --> PR["Prometheus"] --> GR["Grafana"]
    NUM --> JA["Jaeger"]
```

**What it means**

- Your password becomes a one-way fingerprint. The password itself is never saved.
- Your user id goes into the token. `todo` takes it out again and uses it to find your rows and count your requests.
- Monitoring measures every request to both services, refused ones too (not `/metrics` itself). Prometheus gets method, route, status and time. Jaeger gets method, route and time, but no status. No names, emails, ids or tokens.

## 8.2 Where each piece of data lives

| Data | Where | How long |
| :--- | :--- | :--- |
| Email, password fingerprint | `auth.db`, table `users` | Until the database is removed |
| Tasks | `todos.db`, table `todos` | Until you delete them |
| Token | Only with you. No server stores it | 1 hour |
| Request count | Valkey key `todo:ratelimit:<user id>` | 1 minute |
| Secret key | `.env`, or the Kubernetes Secret `jwt` | Until changed |
| Counts and timings | Prometheus, on its pod's temporary disk | Lost on restart |
| Traces | Jaeger | Lost on restart |
| Log lines | The service's screen output | As long as the window or pod |

There is **no user deletion** and **no password change** in this app.

## 8.3 What a token holds

A **JWT** (JSON Web Token) has three parts: header, content, signature. Content here:

| Field | Meaning |
| :--- | :--- |
| `sub` | Your user id |
| `iat` | When it was made |
| `exp` | When it stops working |

Anyone holding a token can **read** these fields. Nobody can **change** them without the secret, because the signature would no longer match. That is why no password or email is put inside.

## 8.4 How a task changes shape

```mermaid
flowchart LR
    J1["JSON you send"] --> R["api.CreateTodoRequest"] --> S["store.Todo"] --> DB[("row in todos")]
    DB --> S2["store.Todo"] --> A["api.Todo"] --> J2["JSON you receive"]
```

**What it means:** the same task wears three "outfits": the request shape, the database shape and the answer shape. Keeping them separate lets the database change without changing what users see.
