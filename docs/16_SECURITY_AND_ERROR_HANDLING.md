# 16. Security and error handling

## 16.1 Protections that exist

| Protection | How | Where |
| :--- | :--- | :--- |
| Passwords are not stored | bcrypt fingerprint, default strength | `auth/service` |
| Signed tokens with expiry | HS256, 1 hour, only HS256 accepted | `auth/service`, `todo/endpoint/auth.go` |
| Strong secret required | At least 32 characters, or no start | `loadSecret` |
| Secret kept out of Git and images | `.gitignore`, `.dockerignore`, Kubernetes Secret | |
| Each user sees only their tasks | `user_id` in every query | `todo/store` |
| Other people's tasks look "not found" | Same 404 | |
| Login does not reveal which part was wrong | One message; dummy fingerprint for timing | `Service.Login` |
| SQL injection blocked | `?` placeholders | `store/` |
| Input limits | Body 1 MB, email, password, title, description, page size | |
| Slow clients cut off | Read timeouts | `main.go` |
| Request limit | 60 per minute per user on task requests | `ratelimit.go` |
| No secrets in logs, numbers or traces | Only method, path or route, status, time; tests check this | |
| Log line faking blocked (todo) | Escaped path | `logRequest` |
| Containers without administrator rights (auth, todo) | User 65532, minimal image | `k8s/app.yaml`, Dockerfiles |
| In Kubernetes, reachable only from your computer (with `go run`, see 18.1) | Ports bound to `127.0.0.1` | k3d command |
| Grafana view-only | No login possible | `monitoring.yaml` |

## 16.2 Missing before this could go on the internet

These are **not implemented**.

| Gap | Risk | Possible fix |
| :--- | :--- | :--- |
| No HTTPS | Passwords and tokens readable on the network | TLS in front |
| No login or register limit (decision D14) | Password guessing | Limit per email and address |
| `/metrics` has no protection | Anyone who reaches the app can read traffic numbers | Separate internal port |
| Register answers 409 for a used email | Reveals who has an account | Neutral answer with email confirmation |
| One shared secret for both services | If `todo` is broken into, tokens can be forged | `auth` signs with a private key, `todo` checks with a public one |
| Tokens cannot be cancelled | A stolen token works up to 1 hour. No logout | A block list |
| No issuer or audience in tokens | Another system sharing the secret would be trusted | Add and check them |
| Valkey has no password, version `latest`, no security settings | Anything inside the cluster can change counters | Fix version, add password and settings |
| No CPU or memory limits in Kubernetes | One program could use everything | Add limits |
| Database files not encrypted, no backup | Data loss or exposure | Backups, disk encryption |
| Agent folder limits are only words | An agent could edit outside its area | Permission rules |

## 16.3 AI safety points

- The app contains no AI, so **prompt injection** (hidden instructions that fool an AI) cannot attack it through user input.
- During building it can matter: agents read files and web pages. The project has no special defence beyond tool lists, the permission system of Claude Code, and the supervisor checking claims.

## 16.4 How errors travel

```mermaid
flowchart TD
    ST["store returns an error"] --> SV["service may translate it"]
    SV --> EP["endpoint: logErrors writes it down"]
    EP --> TR["transport: encodeError picks the status"]
    TR --> U["you get code and message"]
```

**What it means:** errors climb up the same ladder the request came down. Only the last step decides what you are told. Unexpected errors are described to you only as "something went wrong"; the real cause is in the log.

| Error value | Status |
| :--- | :--- |
| `ValidationError` | 400 |
| `ErrInvalidCredentials` (auth) | 401 |
| `ErrUnauthorized` (todo) | 401 |
| `ErrNotFound` (todo) | 404 |
| `ErrEmailTaken` (auth) | 409 |
| `RateLimitedError` (todo) | 429 |
| anything else | 500 |

## 16.5 Failures, timeouts and retries

| Failure | Handling | Retry |
| :--- | :--- | :--- |
| Valkey down or slow | 200 ms per step, 500 ms total, then allow the request | None; the next request tries again |
| Jaeger down | Spans sent in the background; requests unaffected | The tracing library handles sending |
| Database error | 500 | None |
| Second writer on SQLite | Waits for the single connection | |
| Program crash in Kubernetes | Restarted | Automatic |
| Program stops answering `/openapi.yaml` | Kubernetes restarts it (liveness) | Automatic |
| `auth` database unreadable | Not "ready" (readiness uses `/health`) | Checked again |
| `todo` database unreadable | Still "ready" (readiness uses `/openapi.yaml`), so requests arrive and get 500 | None |

**Why does `todo` readiness not use `/health`?** `/health` says 503 when Valkey is down, and then Kubernetes would stop sending requests to a service that still works (decision D57).

A recover step for a Go "panic" (a sudden crash inside one request) is not written in this project; Go's web server has its own basic protection that keeps the program running.

## 16.6 Agent failures

A worker that fails reports it. The supervisor retries or asks you; after 3 failures it must stop and ask. There is no automatic retry or timeout defined by the project.
