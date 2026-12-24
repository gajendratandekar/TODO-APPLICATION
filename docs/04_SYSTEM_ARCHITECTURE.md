# 4. System architecture

"Architecture" just means: what the parts are, and who talks to whom.

## 4.1 High-level view

```mermaid
flowchart LR
    U["You: browser, k6 or any program"]
    A["auth service, port 8081"]
    T["todo service, port 8082"]
    ADB[("auth.db")]
    TDB[("todos.db")]
    V[("Valkey")]
    U -->|"register, login"| A
    U -->|"task requests with token"| T
    A --> ADB
    T --> TDB
    T -->|"count requests"| V
```

**What each box means**

- **You**: whoever sends requests.
- **auth service**: the program that handles accounts.
- **todo service**: the program that handles tasks.
- **auth.db** and **todos.db**: two separate database files. Neither service can read the other's file.
- **Valkey**: a fast counter.

**What each arrow means**

- You send your email and password to `auth` and get a token back.
- You send that token to `todo` with every task request.
- Each service saves in its own file.
- `todo` asks Valkey "how many requests has this user made this minute?".

Notice what is missing: **no arrow between `auth` and `todo`**. They never talk. They only share the secret key `JWT_SECRET`.

## 4.2 Inside the services (component view)

```mermaid
flowchart TB
    subgraph AUTH["auth service"]
        AM["cmd/auth: main and tracing"]
        AT["transport: handler and observe"]
        AE["endpoint: register, login, health"]
        AS["service: rules, bcrypt, token"]
        AST["store: SQL"]
        AT --> AE --> AS --> AST
        AM -.builds.-> AT
    end
    subgraph TODO["todo service"]
        TM["cmd/todo: main and tracing"]
        TT["transport: http and observe"]
        TE["endpoint: log, token check, limit, action"]
        TS["service: task rules"]
        TST["store: SQL"]
        TL["store: Limiter"]
        TT --> TE --> TS --> TST
        TE --> TL
        TM -.builds.-> TT
    end
    AST --> ADB[("auth.db")]
    TST --> TDB[("todos.db")]
    TL --> V[("Valkey")]
```

**What it means**

- Each large box is one program. Each small box is one layer (a folder of code).
- A solid arrow means "calls". A dotted arrow means "creates at start-up".
- `endpoint` in `todo` does more work than in `auth`, because task requests need a token check and a limit.

**Why layers?** So that each file has one job. You can change how data is saved without touching how requests are read.

## 4.3 The layers in detail

| Layer | Knows about | Does not know about |
| :--- | :--- | :--- |
| transport | HTTP, JSON, status codes | databases |
| endpoint | one action, token, limit, logging | HTTP status codes |
| service | the rules | HTTP |
| store | SQL or Valkey | rules |

One honest exception: in `todo`, the endpoint middleware reads the `Authorization` header value that go-kit copies into the request context.

## 4.4 Frontend

There is **no frontend written in this project**. The only screen is **Swagger UI**, a ready-made page from the `swgui` library, served at `/docs/` by each service. It reads `/openapi.yaml` and builds forms from it.

## 4.5 API style

A plain JSON **REST API**: the address says *what* (`/v1/todos/{id}`), the method says *do what* (`GET`, `POST`, `PATCH`, `DELETE`), and the status code says *how it went*. `v1` is the version. See [12_API_DOCUMENTATION.md](12_API_DOCUMENTATION.md).

## 4.6 Login and permission

- **Authentication** ("who are you?"): `auth` checks the password and signs a token.
- **Authorization** ("what may you do?"): every task query includes `user_id`, so you only reach your own rows. There are no roles such as "admin".

```mermaid
sequenceDiagram
    participant U as You
    participant A as auth
    participant T as todo
    U->>A: email and password
    A-->>U: token, valid 1 hour
    U->>T: request with token
    T->>T: check signature with the shared secret
    T-->>U: your data
```

**What it means:** `todo` checks the token alone. If `auth` is switched off, your existing token still works on `todo` until it expires.

## 4.7 Outside services

The app calls **no outside internet service**. Everything it talks to (SQLite, Valkey, Jaeger) is on your computer.

## 4.8 Errors and recovery, in short

| If this breaks | What happens |
| :--- | :--- |
| Valkey is down | `todo` keeps working **without** the limit and logs a warning |
| Jaeger is down | Requests work. Timing records are lost |
| A database cannot be read | `500 internal_error`; `/health` says `503` |
| A program crashes in Kubernetes | Kubernetes starts it again |
| The secret is missing | The service refuses to start and says why |

Full detail: [16_SECURITY_AND_ERROR_HANDLING.md](16_SECURITY_AND_ERROR_HANDLING.md).

## 4.9 Deployment (where it runs)

```mermaid
flowchart TB
    PC["Your laptop: 127.0.0.1 ports 8081 and 8082"]
    subgraph DOCKER["Docker Desktop"]
        subgraph CL["k3d cluster todo, one node, namespace todo"]
            SA["Service auth, NodePort 30081"] --> PA["pod auth"]
            ST["Service todo, NodePort 30082"] --> PT["pod todo"]
            PA --> VA[("volume auth-data")]
            PT --> VT[("volume todo-data")]
            PT --> PV["pod valkey"]
            PA -->|traces| J["pod jaeger"]
            PT -->|traces| J
            P["pod prometheus"] -->|"reads /metrics"| PA
            P -->|"reads /metrics"| PT
            G["pod grafana"] -->|queries| P
        end
    end
    PC --> SA
    PC --> ST
    PC -.->|"port-forward"| G
    PC -.->|"port-forward"| J
    PC -.->|"port-forward"| P
```

**What it means**

- A **pod** is one running copy of a program.
- A **Service** (Kubernetes meaning) is a fixed network name in front of a pod.
- A **volume** is disk space that survives when a pod is replaced.
- Only `auth` and `todo` are reachable directly from your laptop, and only from your laptop (`127.0.0.1`).
- The dotted lines are **port-forwards**: temporary tunnels you open by hand to look at the monitoring tools.

The arrow from `todo` to Valkey goes through a Service named `valkey`; Jaeger, Prometheus and Grafana also have Services. They are left out of the picture to keep it readable.

You can also run the app **without Kubernetes**, with `go run`. Then the databases are ordinary files in the service folders. See [17_DEPLOYMENT_GUIDE.md](17_DEPLOYMENT_GUIDE.md).
