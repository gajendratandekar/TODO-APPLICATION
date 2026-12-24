# Setup and run guide

From a new Windows computer to a running app. Follow the parts in order.

All commands are for **PowerShell**. "Project folder" means the folder that holds this file.

| Part | What | Needed? |
| :--- | :--- | :--- |
| 1 | Install software | yes |
| 2 | Get the project | yes |
| 3 | Create the secret key | yes |
| 4 | Way A: run with Go | choose A or B |
| 5 | Way B: run in Kubernetes | choose A or B |
| 6 | Use the app | yes |
| 7 | Monitoring | only with B |
| 8 | Tests | when you want |
| 9 | The Claude agent team | only to build more |
| 10 | Problems | when stuck |

**A or B?** A is quick and simple. B is how larger systems run. They use the same ports, so run only one at a time.

---

## Part 1. Install software

Run the lines you need. Then **close PowerShell and open it again**, so it finds the new programs.

```powershell
winget install --exact --id Git.Git
winget install --exact --id GoLang.Go --version 1.27.5
winget install --exact --id Docker.DockerDesktop
winget install --exact --id k3d.k3d --version 5.9.0
winget install --exact --id GrafanaLabs.k6 --version 2.4.0
winget install --exact --id GitHub.cli
```

| Program | Used for |
| :--- | :--- |
| Git | get and save the code |
| Go | run and test the services |
| Docker Desktop | Valkey, and Kubernetes. It also brings `kubectl` |
| k3d | way B only |
| k6 | load tests only |
| GitHub CLI (`gh`) | GitHub issues, for the agent team |

Start Docker Desktop once and wait until it says it is running. It is paid for larger companies, so check your company's rules.

Check:

```powershell
git --version
go version
docker version
kubectl version --client
k3d version
k6 version
```

## Part 2. Get the project

The repository is private: the GitHub account you use needs access.

```powershell
gh auth login
git clone https://github.com/gajendratandekar/TODO-APPLICATION.git
cd TODO-APPLICATION
```

If you already have the folder, just go into it.

## Part 3. Create the secret key

The services sign login tokens with a secret. This creates a random one in a file named `.env`. It does nothing if `.env` already exists.

```powershell
if (-not (Test-Path .env)) {
  $bytes = New-Object byte[] 32
  [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
  Set-Content -Path .env -Encoding ascii -Value ("JWT_SECRET=" + [Convert]::ToBase64String($bytes))
}
```

Never share this file or upload it. Git ignores it.

---

## Part 4. Way A: run with Go

You need three PowerShell windows, each starting in the project folder.

**Window 1: Valkey** (counts requests for the limit)

```powershell
docker run -d --name fde-valkey -p 127.0.0.1:6379:6379 valkey/valkey
```

Next time use `docker start fde-valkey`.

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

Wait for `auth service listening on :8081` and `todo service listening on :8082`, with no error after. The first run takes longer, because Go downloads the libraries.

**Stop:** press `Ctrl+C` in windows 2 and 3, then `docker stop fde-valkey`.

Your data is kept in `services/auth/auth.db` and `services/todo/todos.db`.

---

## Part 5. Way B: run in Kubernetes

Docker Desktop must be running. Stop way A first.

### First time only

**1. Make the cluster**

```powershell
k3d cluster create todo --no-lb --k3s-arg "--disable=traefik@server:0" --api-port 127.0.0.1:6550 -p "127.0.0.1:8081:30081@server:0:direct" -p "127.0.0.1:8082:30082@server:0:direct"
```

**2. Build the two images and put them in the cluster**

```powershell
docker build -t fde-auth:local services/auth
docker build -t fde-todo:local services/todo
docker save --platform linux/amd64 -o app.tar fde-auth:local fde-todo:local
docker cp app.tar k3d-todo-server-0:/tmp/app.tar
docker exec k3d-todo-server-0 ctr -n k8s.io images import /tmp/app.tar
Remove-Item app.tar
```

**3. Give Kubernetes the secret and start the app**

```powershell
kubectl --context k3d-todo create namespace todo
kubectl --context k3d-todo -n todo create secret generic jwt --from-env-file=.env
kubectl --context k3d-todo apply -f k8s/app.yaml
kubectl --context k3d-todo -n todo wait --for=condition=available deployment --all --timeout=180s
```

A warning about `last-applied-configuration` is harmless.

**4. Start monitoring** (optional)

```powershell
kubectl --context k3d-todo apply -f k8s/monitoring.yaml
kubectl --context k3d-todo -n todo wait --for=condition=available deployment --all --timeout=300s
```

### Every day after

```powershell
k3d cluster start todo
kubectl --context k3d-todo -n todo get pods
k3d cluster stop todo
```

Start, check that every pod shows `1/1 Running`, use the app, and stop when finished. Your data stays.

### After you change code

For `todo`:

```powershell
docker build -t fde-todo:local services/todo
docker save --platform linux/amd64 -o app.tar fde-todo:local
docker cp app.tar k3d-todo-server-0:/tmp/app.tar
docker exec k3d-todo-server-0 ctr -n k8s.io images import /tmp/app.tar
Remove-Item app.tar
kubectl --context k3d-todo -n todo rollout restart deployment/todo
```

For `auth`, change `fde-todo:local`, `services/todo` and `deployment/todo` to the `auth` names. Keep the other `todo` words: they are the cluster's name.

### Remove everything

This also **deletes your users and tasks**:

```powershell
k3d cluster delete todo
```

---

## Part 6. Use the app

1. Open http://localhost:8081/docs.
2. `POST /v1/auth/register` → **Try it out** → **Execute**. Expect 201.
3. `POST /v1/auth/login` with the same details. Copy `access_token`.
4. Open http://localhost:8082/docs, press **Authorize**, paste the token.
5. Create, list, change and delete tasks.

A token lasts 1 hour. Then log in again.

Health checks: http://localhost:8081/health and http://localhost:8082/health.

## Part 7. Monitoring (way B)

Run each in its own window and leave it open:

```powershell
kubectl --context k3d-todo -n todo port-forward svc/grafana 3000:3000
```

```powershell
kubectl --context k3d-todo -n todo port-forward svc/jaeger 16686:16686
```

```powershell
kubectl --context k3d-todo -n todo port-forward svc/prometheus 9090:9090
```

| Tool | Address | What to do |
| :--- | :--- | :--- |
| Grafana | http://localhost:3000 | Charts appear after you use the app |
| Jaeger | http://localhost:16686 | Choose `todo`, then `GET /v1/todos`, then **Find Traces** |
| Prometheus | http://localhost:9090 | Type `http_requests_total`, press **Execute** |

## Part 8. Tests

Each block starts from the project folder.

```powershell
cd services/auth
go test ./...
```

```powershell
cd services/todo
go test ./...
```

End-to-end (starts both programs by itself, on free ports):

```powershell
cd tests
go test -count=1 -v ./...
```

The limit test shows `SKIP` unless you give it a Valkey (start the one from Part 4):

```powershell
$env:E2E_VALKEY_ADDR = "localhost:6379"
go test -count=1 -v ./...
```

Load tests (the app must be running):

```powershell
cd loadtest
k6 run crud.js
k6 run errors.js
k6 run ratelimit.js
```

Load tests create test users and tasks in the running app. To keep your own data clean, follow [loadtest/README.md](loadtest/README.md), which uses temporary databases.

## Part 9. The Claude agent team

Only needed to change the project with agents. The app runs without it.

1. Install Claude Code: https://code.claude.com/docs
2. In the project folder, run `claude` and sign in.
3. Inside Claude, type these one at a time:

```text
/plugin marketplace add multica-ai/andrej-karpathy-skills
/plugin install andrej-karpathy-skills@karpathy-skills
/plugin install mattpocock-skills@claude-plugins-official
```

4. Talk to the supervisor, for example: "Add a due date to tasks." It asks you about design choices first.

The rules are in [CLAUDE.md](CLAUDE.md); the workers are in `.claude/agents/`.

## Part 10. Problems

| Problem | Fix |
| :--- | :--- |
| A command is "not recognised" | Open a new PowerShell window |
| `JWT_SECRET must be set...` | Check `.env` (Part 3) |
| Port 8081 or 8082 already in use | Stop way A, or `k3d cluster stop todo` |
| Docker cannot connect | Start Docker Desktop |
| Pod shows `ImagePullBackOff` | Repeat step 2 of Part 5 |
| `401` | Log in again and paste the new token |
| `429` | Wait a minute |

More: [docs/21_TROUBLESHOOTING.md](docs/21_TROUBLESHOOTING.md).

---

**About this guide:** the app commands come from the project's own files and have been used on the computer it was built on. The whole guide has not been tried from start to finish on a new computer. The install names in Part 1 were looked up with `winget`; the installs were not repeated.
