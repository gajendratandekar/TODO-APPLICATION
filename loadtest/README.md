# Load tests

A load test sends many requests to the app, from several users at the same time,
and checks that the answers stay correct and fast. We use a tool called **k6**.
A **virtual user** is a pretend user that k6 runs.

| Script | What it does | Load |
| :--- | :--- | :--- |
| `crud.js` | Create, list, read, update and delete todos, then check that a deleted todo is gone. Also checks `/health`. CRUD means create, read, update, delete. | 5 users, 30 seconds |
| `errors.js` | Sends wrong requests and checks for the right error. | 5 users, 30 seconds |
| `ratelimit.js` | One user sends 70 requests at once. The first 60 must work and the other 10 must get `429` (too many requests). | 1 user, about 1 second |

`lib.js` holds the code that the three scripts share.

## Before you run

You need Go, k6 and Docker Desktop (started). You also need the `.env` file with
`JWT_SECRET`, as described in "Run it" in the main `README.md`.

To install k6 2.4.0, run this in PowerShell, then open a new PowerShell window so
that it can find `k6`:

```powershell
winget install --exact --id GrafanaLabs.k6 --version 2.4.0
```

**First, stop the services if they are already running** (press `Ctrl+C` in their
windows). Otherwise your tests would use your own database, not a temporary one.

**1. Start Valkey** (PowerShell). Valkey counts the requests of each user.

```powershell
docker run -d --name fde-valkey -p 127.0.0.1:6379:6379 valkey/valkey
```

The next time, use `docker start fde-valkey`.

If Docker says port 6379 is already in use, another program holds that port,
usually a Valkey that is already running. Type `docker ps` to see the running
containers. The failed `docker run` can leave a stopped `fde-valkey` container
behind. Remove it with `docker rm fde-valkey`. If a Valkey is already running,
you can then skip this step.

**2. Start the auth service** in a new PowerShell window, from the project root.
The `AUTH_DB` line keeps test data out of your own database.

```powershell
$env:AUTH_DB = "$env:TEMP\loadtest-auth.db"
cd services/auth
go run ./cmd/auth
```

**3. Start the todo service** in another new window, from the project root.

```powershell
$env:TODO_DB = "$env:TEMP\loadtest-todos.db"
cd services/todo
go run ./cmd/todo
```

**Run no tests unless each service window shows that its service is listening**
(`auth service listening on :8081`, `todo service listening on :8082`), with no
error after that line. If a window shows an error and returns to the prompt, that
service did not start, and something else may be answering on its port.

Then open http://localhost:8082/health. It should show `ok` for `sqlite` and
`valkey`.

## Run

In a third window, from the project root. Run one script at a time.

```powershell
cd loadtest
k6 run crud.js
k6 run errors.js
k6 run ratelimit.js
```

To see whether the last run passed, type `$LASTEXITCODE`. `0` means passed. Any
other number means failed.

When you finish, press `Ctrl+C` in the service windows. Then run
`docker stop fde-valkey`, if you started it.

## How to read the result

- **checks**: one check is one question about an answer, such as "is the status
  201?". A run passes only if every check succeeds.
- **threshold**: a rule for the whole run. A `✓` means it passed, `✗` means it failed.
- **p(95)**: 95 of 100 requests were at least this fast. `ms` is one thousandth
  of a second.
- **http_req_failed**: k6 counts every `4xx` answer as "failed". All three scripts
  ask for some errors on purpose (`crud.js` reads a deleted todo), so a number
  above 0 is normal. Look at **checks** instead.

## Results

Run on 2026-12-23, on one Windows 11 computer that ran k6, both services and
Valkey (in Docker). k6 2.4.0, Go 1.27.5. Your numbers will be different.

| Script | Requests | Checks passed | Speed, p(95) | Result |
| :--- | :--- | :--- | :--- | :--- |
| `crud.js` | 330 | 615 of 615 | 45 ms (`todo` requests, limit 500 ms) | Passed |
| `errors.js` | 418 | 818 of 818 | 72 ms (all requests) | Passed |
| `ratelimit.js` | 72 | 93 of 93, and 10 requests blocked | 2 ms (all requests) | Passed |

This is a small load. It shows that the app works correctly with a few users at
once. It does not show how many users the app can handle.
