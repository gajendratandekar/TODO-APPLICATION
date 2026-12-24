# 20. Testing

A **test** is code that uses your code and checks the result.

## 20.1 The kinds used here

| Kind | Meaning | Where |
| :--- | :--- | :--- |
| Unit and integration | Tests of one service. Most send real HTTP requests to a temporary server with a real temporary database | `services/*/..._test.go` |
| API description tests | Is `openapi.yaml` valid and complete? | `openapi_test.go`, `spec_test.go` |
| End-to-end | Build and start both real programs, use them like a user | `tests/` |
| Load | Many requests from several pretend users | `loadtest/` |
| Agent tests | None automated. At setup, each agent got a short trial call | |

## 20.2 Pretend parts ("mocks")

| Real thing | Replaced by | Why |
| :--- | :--- | :--- |
| Valkey | `miniredis` in todo tests | No server needed |
| Network server | `httptest.NewServer` | Temporary local server |
| Jaeger | A tiny fake collector or an in-memory span collector | Check what would be sent |
| Database | **Not** replaced: a real SQLite file in a temporary folder | Real behaviour |

Test data: made-up emails, fixed test secret, fixed user ids for "alice" and "bob".

## 20.3 Commands

Start each block from the project folder.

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

With the limit test (needs Valkey on port 6379):

```powershell
$env:E2E_VALKEY_ADDR = "localhost:6379"
go test -count=1 -v ./...
```

Load tests (services must be running): see [../loadtest/README.md](../loadtest/README.md).

## 20.4 Results measured while writing this document

Run on 2026-12-24, Go 1.27.5, Windows 11.

| What | Result |
| :--- | :--- |
| `go test` and `go vet` in `services/auth` | all passed |
| `go test` and `go vet` in `services/todo` | all passed |
| `tests/` without Valkey | 16 passed, **1 skipped** (rate limit) |
| k6 load tests | **not run this time** |

Coverage means the share of code lines that ran during tests. Measured across all packages (`-coverpkg=./...`), leaving out generated types:

| Service | Coverage |
| :--- | :--- |
| auth | 88.5% |
| todo | 90.9% |

A plain `go test -cover` shows 0% for `service` and `store`, which is misleading: they are tested through HTTP from the `transport` tests.

## 20.5 What the load tests checked earlier

From `loadtest/README.md` (run on 2026-12-23): `crud.js` 615 of 615 checks, `errors.js` 818 of 818, `ratelimit.js` 93 of 93 with 10 blocked.

## 20.6 Not tested (recommended additions)

| Gap | Suggested test |
| :--- | :--- |
| `main` itself (0%) | Covered only indirectly by end-to-end tests |
| Some error branches in `store` and `migrations` | Broken or read-only database file |
| Kubernetes files | An automated deploy check |
| Grafana and Jaeger pages | A person has not yet looked at them in a browser |
| Tracing problem with a stopped Jaeger inside the cluster | Stop the pod, send requests |
| Heavy load | Larger k6 runs; current ones are very small |
| Two real programs with different secrets, end to end | Expect 401. (`todo` unit tests already refuse a wrong secret) |

No automatic test run on GitHub (CI) exists.
