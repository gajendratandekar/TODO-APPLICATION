# Todo Application

A to-do list program you run on your own computer. This one file tells you how to set it up, run it, use it and test it.

**Contents:** [1. About](#1-what-this-project-is) · [2. Architecture](#2-architecture) · [3. Technologies](#3-technologies-used) · [4. Folders](#4-folder-structure) · [5. Install](#5-what-you-need-to-install) · [6. Start and stop](#6-start-check-and-stop) · [7. Use it](#7-how-to-use-it) · [8. Endpoints](#8-all-api-endpoints) · [9. Tests](#9-tests-and-load-tests) · [10. Grafana and Jaeger](#10-grafana-and-jaeger) · [11. The agent team](#11-how-the-agent-team-built-this) · [12. Problems](#12-common-problems-and-fixes) · [13. Limits](#13-known-limits)

---

## 1. What this project is

It is a **backend**: a program that runs in the background and answers requests. It has no screen of its own.

With it you can:

- make an account with an email and password,
- log in and get a **token** (a temporary pass that proves who you are, valid for 1 hour),
- create, list, read, change and delete your own tasks,
- never see another person's tasks.

It also limits each user to 60 task requests per minute, and lets you watch what it is doing with charts.

It is made of two **services** (two separate programs):

| Service | Job | Address |
| :--- | :--- | :--- |
| `auth` | accounts and login | http://localhost:8081 |
| `todo` | tasks | http://localhost:8082 |

`localhost` means "this computer". The number after it is a **port**: a numbered door that leads to one program.

The app itself contains **no AI**. A team of Claude agents built it (see section 11).

## 2. Architecture

"Architecture" means the parts and how they talk to each other.

```mermaid
flowchart LR
    U["You: browser or k6"]
    A["auth service :8081"]
    T["todo service :8082"]
    ADB[("auth.db")]
    TDB[("todos.db")]
    V[("Valkey")]
    U -->|"register and log in"| A
    U -->|"tasks, with token"| T
    A --> ADB
    T --> TDB
    T -->|"count requests"| V
```

- You ask `auth` for an account and a token.
- You send that token to `todo` with every task request.
- Each service keeps its own **database** (a file that stores information).
- **Valkey** is a very fast store that counts your requests.
- `auth` and `todo` never talk to each other. They share a **secret key**, so `todo` can check by itself that a token is real.

Inside each service the code has four **layers** (steps a request passes through): **transport** (reads the web request), **endpoint** (one action, plus checks), **service** (the rules), **store** (the database).

### Full architecture (Kubernetes way)

```mermaid
flowchart TB
    U["You: browser or k6, on your computer"]
    subgraph CLUSTER["k3d cluster todo (Kubernetes inside Docker)"]
        subgraph AUTH["auth pod :8081"]
            AT["transport"] --> AE["endpoint"] --> AS["service: password and token"] --> AST["store"]
        end
        subgraph TODO["todo pod :8082"]
            TT["transport"] --> TE["endpoint: token check and limit"] --> TS["service: task rules"] --> TST["store"]
        end
        ADB[("auth.db on its own disk")]
        TDB[("todos.db on its own disk")]
        V[("Valkey pod")]
        P["Prometheus pod"]
        G["Grafana pod"]
        J["Jaeger pod"]
    end
    U -->|"register, log in"| AT
    U -->|"tasks, with token"| TT
    AST --> ADB
    TST --> TDB
    TE -->|"count requests"| V
    P -->|"reads /metrics"| AT
    P -->|"reads /metrics"| TT
    G -->|"asks for numbers"| P
    AT -.->|"sends traces"| J
    TT -.->|"sends traces"| J
```

- **Top:** you send requests to port 8081 or 8082.
- **Two large boxes:** the two services, each with its four layers. A request goes through them from left to right.
- **Cylinders:** where information is kept. Valkey only counts requests.
- **Monitoring:** Prometheus collects numbers, Grafana draws them, Jaeger receives traces (dotted arrows).
- You open Grafana and Jaeger with a port-forward (section 10).

## 3. Technologies used

A **library** is ready-made code. A **tool** is a program you run.

| Technology | What it is | Why it is used here |
| :--- | :--- | :--- |
| Go 1.27.5 | A programming language | Builds a small program with a web server built in |
| go-kit | A Go library for building services | Keeps the four layers separate |
| HTTP and JSON | The web's request rules, and a text format for data | Every program understands them |
| SQLite | A database kept in one file | No database server to install |
| golang-migrate | Creates database tables in numbered steps | Every computer gets the same tables |
| bcrypt | Turns a password into a one-way fingerprint | Passwords are never stored |
| JWT | The format of the token: signed text | `todo` can check it without asking `auth` |
| Valkey | A fast in-memory store | Counts requests for the limit |
| OpenAPI and Swagger UI | A written description of the requests, shown as a web page | You can try the app by clicking |
| Docker | Packs a program into a **container** (program plus what it needs) | Runs the same on any computer |
| Kubernetes | Manages containers | Restarts crashed ones and connects them |
| k3d | Runs a small Kubernetes inside Docker | Practise Kubernetes on a laptop |
| kubectl | The command that talks to Kubernetes | To start and inspect the app |
| Prometheus | Collects numbers over time | How many requests, errors, how slow |
| Grafana | Draws charts | Makes those numbers easy to read |
| OpenTelemetry and Jaeger | Records and shows each step of a request (a **trace**) | See where time is spent |
| k6 | A **load test** tool (sends many requests) | Checks behaviour with several users |
| Git and GitHub | Save the history of the code, online | Track the work |

Kubernetes, Valkey and the monitoring tools are more than a small to-do app needs. They are here to learn how larger systems are run.

## 4. Folder structure

| Folder | What is in it |
| :--- | :--- |
| `services/auth/` | The login service |
| `services/todo/` | The task service |
| `tests/` | End-to-end tests (they use the app as a user would) |
| `loadtest/` | k6 load tests |
| `k8s/` | Kubernetes files (`k8s` is short for Kubernetes) |
| `features/` | Examples of how the app must behave |
| `docs/` | Detailed documents, decisions and user stories |
| `.claude/` | The agent team's job descriptions and settings |

## 5. What you need to install

All commands in this file are for **Windows PowerShell** (the blue or black command window).

```powershell
winget install --exact --id Git.Git
winget install --exact --id GoLang.Go --version 1.27.5
winget install --exact --id Docker.DockerDesktop
winget install --exact --id k3d.k3d --version 5.9.0
winget install --exact --id GrafanaLabs.k6 --version 2.4.0
winget install --exact --id GitHub.cli
```

`winget` is the Windows program installer. After installing, **close PowerShell and open a new one**.

| Program | Needed for |
| :--- | :--- |
| Git | getting the code |
| Go | running and testing |
| Docker Desktop | Valkey and Kubernetes. It includes `kubectl` |
| k3d | the Kubernetes way only |
| k6 | load tests only |
| GitHub CLI (`gh`) | signing in to get the private code |

Start Docker Desktop and wait until it says it is running. Larger companies must pay for Docker Desktop, so check your company's rules.

Check the installs:

```powershell
git --version
go version
docker version
kubectl version --client
k3d version
k6 version
```

### Get the code

A **repository** is the project folder that Git saves. This one is private, so your GitHub account needs access.

```powershell
gh auth login
git clone https://github.com/gajendratandekar/TODO-APPLICATION.git
cd TODO-APPLICATION
```

Below, **project folder** means this folder.

### Create the secret key (once)

The services sign tokens with a secret. This command puts a random one in a file named `.env`. It does nothing if the file already exists.

```powershell
if (-not (Test-Path .env)) {
  $bytes = New-Object byte[] 32
  [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
  Set-Content -Path .env -Encoding ascii -Value ("JWT_SECRET=" + [Convert]::ToBase64String($bytes))
}
```

If you write the file yourself: one line, `JWT_SECRET=` followed by at least 32 characters, with no spaces, `#` or quotes. **Never share or upload this file.**

## 6. Start, check and stop

Choose **one** way. Both use ports 8081 and 8082.

| Way | Good for |
| :--- | :--- |
| **A. With Go** | the quickest start |
| **B. In Kubernetes** | the full setup, with charts and traces |

### Way A: with Go

Open three PowerShell windows, each in the project folder.

**Window 1: Valkey.** The first time:

```powershell
docker run -d --name fde-valkey -p 127.0.0.1:6379:6379 valkey/valkey
```

Later: `docker start fde-valkey`

**Window 2: auth**

```powershell
cd services/auth
go run ./cmd/auth
```

**Window 3: todo**

```powershell
cd services/todo
go run ./cmd/todo
```

The first run is slow because Go downloads libraries. Wait for `auth service listening on :8081` and `todo service listening on :8082`, with no error after them.

**Check it is running** (in any other window):

```powershell
Invoke-RestMethod http://localhost:8081/health
Invoke-RestMethod http://localhost:8082/health
```

Both should show `status` as `ok`.

**Stop:** press `Ctrl+C` in windows 2 and 3, then run `docker stop fde-valkey`. Your data stays in `services/auth/auth.db` and `services/todo/todos.db`.

### Way B: in Kubernetes

Words: a **cluster** is one running Kubernetes. A **pod** is one running copy of a program. An **image** is a packed program, ready to run. A **namespace** is a named area in the cluster.

Docker Desktop must be running. Stop way A first.

#### First time only

Skip this if you already have the cluster (`k3d cluster list` shows `todo`).

```powershell
k3d cluster create todo --no-lb --k3s-arg "--disable=traefik@server:0" --api-port 127.0.0.1:6550 -p "127.0.0.1:8081:30081@server:0:direct" -p "127.0.0.1:8082:30082@server:0:direct"
```

Build the two images and copy them into the cluster:

```powershell
docker build -t fde-auth:local services/auth
docker build -t fde-todo:local services/todo
docker save --platform linux/amd64 -o app.tar fde-auth:local fde-todo:local
docker cp app.tar k3d-todo-server-0:/tmp/app.tar
docker exec k3d-todo-server-0 ctr -n k8s.io images import /tmp/app.tar
Remove-Item app.tar
```

Give Kubernetes the secret, then start the app and the monitoring:

```powershell
kubectl --context k3d-todo create namespace todo
kubectl --context k3d-todo -n todo create secret generic jwt --from-env-file=.env
kubectl --context k3d-todo apply -f k8s/app.yaml
kubectl --context k3d-todo apply -f k8s/monitoring.yaml
kubectl --context k3d-todo -n todo wait --for=condition=available deployment --all --timeout=300s
```

A warning about `last-applied-configuration` is harmless.

#### Every time after

**Start:**

```powershell
k3d cluster start todo
kubectl --context k3d-todo -n todo wait --for=condition=available deployment --all --timeout=300s
```

**Check it is running:**

```powershell
kubectl --context k3d-todo -n todo get pods
Invoke-RestMethod http://localhost:8081/health
Invoke-RestMethod http://localhost:8082/health
```

Each pod should show `1/1` and `Running`.

**Stop** (your data stays):

```powershell
k3d cluster stop todo
```

**Read a service's messages:**

```powershell
kubectl --context k3d-todo -n todo logs deployment/todo
```

**After you change the code** of `todo`:

```powershell
docker build -t fde-todo:local services/todo
docker save --platform linux/amd64 -o app.tar fde-todo:local
docker cp app.tar k3d-todo-server-0:/tmp/app.tar
docker exec k3d-todo-server-0 ctr -n k8s.io images import /tmp/app.tar
Remove-Item app.tar
kubectl --context k3d-todo -n todo rollout restart deployment/todo
```

For `auth`, change `fde-todo:local`, `services/todo` and `deployment/todo` to the `auth` names. Keep the other `todo` words: they are the cluster's name.

**Remove everything.** This **deletes your users and tasks**:

```powershell
k3d cluster delete todo
```

## 7. How to use it

**Swagger UI** is a web page that lists the requests and lets you send them. For each request: click its line, press **Try it out**, fill it in, press **Execute**, and read the **Code** under "Server response".

### Register and log in

1. Open http://localhost:8081/docs.
2. Open `POST /v1/auth/register`. Use this, then **Execute**. Expect **201**.

   ```json
   {"email": "me@example.com", "password": "password123"}
   ```

3. Open `POST /v1/auth/login` with the same text. Expect **200**.
4. Copy the value of `access_token` (without the quotes).

The email and password above are only examples.

### Work with tasks

1. Open http://localhost:8082/docs.
2. Press **Authorize**, paste the token, press **Authorize**, then **Close**.

| Action | Request | Type this | Expect |
| :--- | :--- | :--- | :--- |
| Create | `POST /v1/todos` | `{"title": "Buy milk"}` | **201**. Copy the `id` |
| List | `GET /v1/todos` | nothing | **200** and your tasks |
| Read one | `GET /v1/todos/{id}` | the `id` | **200** |
| Update | `PATCH /v1/todos/{id}` | the `id`, and `{"status": "completed"}` | **200** |
| Delete | `DELETE /v1/todos/{id}` | the `id` | **204** |

A status is `pending`, `in_progress` or `completed`. A new task cannot start as `completed`. After 1 hour, log in again.

## 8. All API endpoints

An **API** is the list of requests a program accepts. An **endpoint** is one of them: a **method** (the action) and a **path** (the address). The number in the answer is the **status code**.

### auth (port 8081)

| Method | Path | What it does | Success | Errors |
| :--- | :--- | :--- | :--- | :--- |
| POST | `/v1/auth/register` | Make an account | 201 | 400 bad email or password, 409 email already used, 500 |
| POST | `/v1/auth/login` | Get a token | 200 | 400 missing or bad input, 401 wrong email or password, 500 |

### todo (port 8082)

All need the token.

| Method | Path | What it does | Success | Errors |
| :--- | :--- | :--- | :--- | :--- |
| POST | `/v1/todos` | Create a task | 201 | 400, 401, 429, 500 |
| GET | `/v1/todos` | List your tasks, newest first | 200 | 400, 401, 429, 500 |
| GET | `/v1/todos/{id}` | Read one task | 200 | 401, 404, 429, 500 |
| PATCH | `/v1/todos/{id}` | Change a task | 200 | 400, 401, 404, 429, 500 |
| DELETE | `/v1/todos/{id}` | Delete a task for good | 204 | 401, 404, 429, 500 |

### Both services

No token needed, and no request limit.

| Method | Path | What it does | Success | Errors |
| :--- | :--- | :--- | :--- | :--- |
| GET | `/health` | Are the parts working? | 200 | 503 |
| GET | `/docs` | Swagger UI (sends you on to `/docs/`) | 200 | |
| GET | `/openapi.yaml` | The description of the requests | 200 | |
| GET | `/metrics` | Numbers for Prometheus | 200 | |

### What the error codes mean

| Code | Meaning |
| :--- | :--- |
| 400 | Your input is wrong |
| 401 | Token missing, wrong or expired (or wrong password at login) |
| 404 | No such task, **or it belongs to someone else** |
| 405 | Wrong method for that path |
| 409 | Email already registered |
| 429 | More than 60 requests in a minute. The `Retry-After` value says how many seconds to wait |
| 500 | The server failed |
| 503 | A needed part (database or Valkey) is not reachable |

Lists accept `status`, `limit` (1 to 100, normally 20) and `offset` (how many to skip). A title is 1 to 200 characters; a description up to 2000; a password at least 8 characters and at most 72 bytes.

## 9. Tests and load tests

A **test** is code that checks other code. Start each block from the project folder.

```powershell
cd services/auth
go test ./...
```

```powershell
cd services/todo
go test ./...
```

```powershell
cd tests
go test -count=1 -v ./...
```

The last one builds and starts both services by itself, with temporary data. The request-limit test shows `SKIP` unless a Valkey is given. With the Valkey from way A running:

```powershell
cd tests
$env:E2E_VALKEY_ADDR = "localhost:6379"
go test -count=1 -v ./...
```

### Load tests

The app must be running (way A or B). Run one at a time:

```powershell
cd loadtest
k6 run crud.js
k6 run errors.js
k6 run ratelimit.js
```

| Script | What it does | What passing looks like |
| :--- | :--- | :--- |
| `crud.js` | Normal use, 5 pretend users for 30 seconds | all checks succeed, 95% of task requests under 500 ms |
| `errors.js` | Wrong requests, 5 users for 30 seconds | each gets the right error |
| `ratelimit.js` | 70 requests at once | 60 succeed, 10 are refused with 429 |

In the result, `checks_succeeded: 100.00%` is what you want. `http_req_failed` is above 0 on purpose, because the scripts ask for some errors.

The load tests leave test users and tasks behind. To protect your own data, use way A with temporary databases, as explained in [loadtest/README.md](loadtest/README.md).

## 10. Grafana and Jaeger

This needs way B. A **port-forward** is a temporary tunnel from your computer into the cluster. Run each command in its own window and leave it open. `Ctrl+C` closes it.

```powershell
kubectl --context k3d-todo -n todo port-forward svc/grafana 3000:3000
```

```powershell
kubectl --context k3d-todo -n todo port-forward svc/jaeger 16686:16686
```

**Grafana:** http://localhost:3000, no password. You should see the dashboard (page of charts) **FDE Todo App** with three charts:

- Requests per second
- Error answers per second (4xx and 5xx)
- Time per request (95% are faster than this)

Use the app for a minute to see lines move.

**Jaeger:** http://localhost:16686. Choose the service `todo`, then the operation `GET /v1/todos` (list your tasks once first), then **Find Traces**. Open one: you should see the request, and inside it a step named `rate limit check`.

The service list may also show `auth` and `jaeger`. Kubernetes checks the services often, so you will see `GET /openapi.yaml` traces too.

**Prometheus** (the raw numbers), if you like:

```powershell
kubectl --context k3d-todo -n todo port-forward svc/prometheus 9090:9090
```

Open http://localhost:9090, type `http_requests_total`, press **Execute**.

Charts and traces are lost when these pods restart. Users and tasks are not.

## 11. How the agent team built this

An **agent** is a separate copy of Claude that is given one job. The owner talked only to the **supervisor** (the main Claude window). The supervisor gave work to the others, checked their reports and reported back.

| Member | Job | May change |
| :--- | :--- | :--- |
| Supervisor | Plans, asks the owner, checks, saves to Git | documents and shared files |
| `issue-creator` | Writes GitHub **issues** (numbered work items) | GitHub issues only |
| `auth-developer` | Builds the login service | `services/auth/` |
| `todo-developer` | Builds the task service | `services/todo/` |
| `code-reviewer` | Reads the changes and reports mistakes | nothing |
| `tester` | Runs the app and writes tests | `tests/`, `loadtest/` |

```mermaid
flowchart TD
    O["Owner"] <--> S["Supervisor"]
    S --> D["1. Developers build"]
    D --> R["2. code-reviewer reads"]
    R --> F["3. Fixes, if needed"]
    F --> T["4. tester runs it"]
    T --> C["5. Supervisor commits and closes the issue"]
```

Every arrow between workers goes through the supervisor: workers never talk to each other. The two developers could work at the same time, because they own different folders. In some later issues the reviewer and tester also worked at the same time.

The work was nine issues: stories, database, API description, `auth`, `todo`, end-to-end tests, load tests, Kubernetes, monitoring. In this project's history `issue-creator` was only tried once as a setup test. A **commit** is a saved step in Git; messages look like `feat(todo): ...`, `docs: ...` or `test: ...`.

The rules are in [CLAUDE.md](CLAUDE.md). More detail: [docs/README.md](docs/README.md).

## 12. Common problems and fixes

### "k3d is not recognized" in PowerShell

PowerShell does not know where k3d is. This is usually because the window was opened **before** k3d was installed. Close it and open a new one. If that does not help (for example, in a terminal inside an editor), refresh the list of program locations in the window you have:

```powershell
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
k3d version
```

If it is still not found, check that it is installed with `winget list k3d`, and install it (section 5). The same fix works for `k6` and `go`.

### Other problems

| What you see | Fix |
| :--- | :--- |
| Docker says it cannot connect | Start Docker Desktop and wait |
| `JWT_SECRET must be set to at least 32 characters` | Check the `.env` file (section 5) |
| Port 8081 or 8082 already in use | Stop way A, or run `k3d cluster stop todo` |
| Port 6379 already in use | A Valkey is already running: `docker ps` |
| `docker run` says the name `fde-valkey` is in use | Use `docker start fde-valkey` |
| `k3d cluster create` says the cluster exists | Use `k3d cluster start todo` |
| Pod shows `ImagePullBackOff` | Repeat the image build and copy commands |
| Pod shows `CreateContainerConfigError` | The secret is probably missing: create it again |
| `401` | Log in again and paste the new token |
| `429` | Wait a minute |
| `/health` shows `valkey: unavailable` | Start Valkey. Tasks still work, without the limit |
| Grafana charts are empty | Use the app, then wait a few seconds |

## 13. Known limits

**Not built:**

- No web page of its own.
- No HTTPS (encryption). Do **not** put this on the internet as it is.
- No limit on login or register attempts.
- No logout, password change or account deletion. A token works until it expires.
- `/metrics` has no protection.
- One copy of each service only, because of SQLite. No backups.
- No automatic testing or release on GitHub (CI/CD).

**Behaviour to know:**

- With way A, the services listen on all network connections, so others on your network may be able to reach them.
- If Valkey is down, there is no request limit.
- The limit counts in one-minute blocks, so up to 120 requests can pass in a short burst.

**Not tested:**

- This guide has not been followed from start to finish on a new computer.
- The install commands and the first-time cluster commands were not repeated when this file was written.
- Only small loads were tried (5 users). It is not known how many users the app can handle.
