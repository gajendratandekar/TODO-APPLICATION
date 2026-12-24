# 17. How to run the project

There are two ways. **A** is simpler. **B** is closer to real companies. Do not run both at once: they use the same ports.

All commands are for PowerShell, from the project folder.

## Software needed

| Software | For A | For B |
| :--- | :-: | :-: |
| Git | yes | yes |
| Go 1.27.5 | yes | only for tests |
| Docker Desktop | for Valkey (optional) | yes |
| k3d, kubectl | | yes |
| k6 | for load tests | for load tests |

Where to get them (official pages): [Go](https://go.dev/dl/), [Docker Desktop](https://docs.docker.com/desktop/), [k3d](https://k3d.io), [kubectl](https://kubernetes.io/docs/tasks/tools/), [Git](https://git-scm.com), [GitHub CLI](https://cli.github.com) (only for the agent team). For k6, see [../loadtest/README.md](../loadtest/README.md).

Go downloads the libraries by itself the first time you run or test.

Company note: Docker Desktop is paid for larger companies (decision D4 asks you to check).

## Step 0: the secret (both ways)

Create a file named `.env` in the project folder with one line:

```text
JWT_SECRET=replace-this-with-your-own-long-random-text
```

At least 32 characters, no spaces, no `#`, no quotes. Never share it or upload it.

## A. Run directly with Go

**1. Valkey (optional but recommended):**

```powershell
docker run -d --name fde-valkey -p 127.0.0.1:6379:6379 valkey/valkey
```

Next time: `docker start fde-valkey`.

**2. `auth`, in its own window:**

```powershell
cd services/auth
go run ./cmd/auth
```

**3. `todo`, in another window:**

```powershell
cd services/todo
go run ./cmd/todo
```

**4. Check:** http://localhost:8081/health and http://localhost:8082/health, then use `/docs`.

`Ctrl+C` stops a service.

## B. Run in Kubernetes

The full commands are kept in one place, so they cannot drift apart: [../k8s/README.md](../k8s/README.md). In outline:

| Step | What happens |
| :--- | :--- |
| `k3d cluster create todo ...` | Make a small Kubernetes inside Docker |
| `docker build` | Pack each service into an image |
| `docker save`, `docker cp`, `ctr images import` | Carry the images into the cluster |
| `kubectl create namespace todo` | Make the named area; needed before the secret |
| `kubectl create secret ... --from-env-file=.env` | Give the secret to Kubernetes |
| `kubectl apply -f k8s/app.yaml` | Start the app |
| `kubectl apply -f k8s/monitoring.yaml` | Start monitoring |
| `k3d cluster stop todo` / `start todo` | Pause and continue; data stays |
| `k3d cluster delete todo` | Remove everything, **including your data** |

## "Production"

There is no production (real public) deployment, and no CI/CD (automatic building and releasing). The Docker images are the closest thing to a production build.

## The agents

There is nothing to deploy. Run `claude` in the project folder and talk to the supervisor. The plugins are enabled by `.claude/settings.json`; if a skill is reported missing, run `/plugin` and install it.

## Check that everything works

```powershell
cd tests
go test -count=1 -v ./...
```

Run each service's tests the same way from `services/auth` and `services/todo`. Details: [20_TESTING_DOCUMENTATION.md](20_TESTING_DOCUMENTATION.md).
