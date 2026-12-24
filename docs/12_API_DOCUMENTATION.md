# 12. API

An **API** is the list of requests a program accepts. The exact descriptions are in `services/auth/openapi.yaml` and `services/todo/openapi.yaml`.

## 12.1 Status codes used

| Code | Meaning |
| :--- | :--- |
| 200 | OK |
| 201 | Created |
| 204 | Done, nothing to show |
| 400 | Your input is wrong |
| 401 | Who are you? |
| 404 | Not found |
| 405 | Wrong method |
| 409 | Already exists |
| 429 | Too many requests |
| 500 | The server failed |
| 503 | Not ready |

Errors from API actions look like this:

```json
{"error": {"code": "validation_error", "message": "title must be 1 to 200 characters"}}
```

Exceptions: `/health` has its own shape, and unknown addresses get Go's plain text `404`/`405`.

## 12.2 Flow of an API call

```mermaid
flowchart LR
    C["Client"] --> R["router"] --> D["decode"] --> E["endpoint and middleware"] --> S["service"] --> ST["store"]
    ST --> S --> E --> EN["encode"] --> C
```

**What it means:** every API call goes down through the layers and comes back up.

## 12.3 `auth` service (port 8081)

### POST /v1/auth/register

- **Purpose:** make an account. **Token:** not needed.
- **Body:** `{"email": "alice@example.com", "password": "password123"}`
- **Checks:** email at most 254 characters and a plain address; password at least 8 characters and at most 72 bytes; body at most 1 MB. Unknown fields are ignored.
- **201:** `{"id": "...", "email": "alice@example.com", "created_at": "..."}`
- **Errors:** 400 `validation_error`, 409 `email_already_exists`, 500 `internal_error`
- **Code:** `decode` → `register` → `Service.Register` → `Store.CreateUser`

### POST /v1/auth/login

- **Purpose:** get a token. **Token:** not needed.
- **Body:** `{"email": "...", "password": "..."}`
- **200:** `{"access_token": "<token>", "token_type": "Bearer", "expires_in": 3600}`
- **Errors:** 400 `validation_error` (something missing, bad JSON, body over 1 MB, or email over 254 characters), 401 `invalid_credentials` (does not say which part was wrong), 500
- **Code:** `decode` → `login` → `Service.Login` → `Store.UserByEmail`

## 12.4 `todo` service (port 8082)

All five task requests need the header `Authorization: Bearer <token>`, and are limited to 60 per minute per user. Any of them can answer 401, 429 (with `Retry-After` in seconds) or 500.

A task looks like:

```json
{"id": "...", "user_id": "...", "title": "Buy milk", "description": "",
 "status": "pending", "created_at": "...", "updated_at": "..."}
```

### POST /v1/todos

- **Body:** `title` (required, 1 to 200 characters after trimming), `description` (up to 2000), `status` (`pending` or `in_progress`)
- **201:** the task. **400:** `validation_error`
- **Code:** `decodeJSON` → `create` → `Service.Create` → `Store.Create`

### GET /v1/todos

- **Query:** `status` (any of the three), `limit` (1 to 100, default 20), `offset` (0 or more, default 0)
- **200:** a list, newest first; `[]` if none. **400:** bad value
- **Code:** `decodeList` → `list` → `Service.List` → `Store.List`

### GET /v1/todos/{id}

- **200:** the task. **404** `todo_not_found`: no such task **or it belongs to someone else**. The same answer for both, so nobody can discover other people's tasks.
- **Code:** `decodeID` → `get` → `Service.Get` → `Store.Get`

### PATCH /v1/todos/{id}

- **Body:** any of `title`, `description`, `status`; at least one. A missing or `null` field stays as it is.
- **200:** the changed task. **400**, **404**
- **Code:** `decodeUpdate` → `update` → `Service.Update` → `Store.Update`

### DELETE /v1/todos/{id}

- **204**, no body. **404** if not yours or not there. Permanent.
- **Code:** `decodeID` → `remove` → `Service.Delete` → `Store.Delete`

## 12.5 Support addresses on both services

None of these needs a token or is rate limited.

| Request | Purpose | Answer |
| :--- | :--- | :--- |
| `GET /health` | Are the parts working? | 200 or 503. `auth`: `{"status":"ok","checks":{"sqlite":"ok"}}`; `todo` also has `valkey` |
| `GET /openapi.yaml` | The API description | 200, YAML. Also used by Kubernetes to check the program is alive |
| `GET /docs`, `/docs/` | Swagger UI | A web page |
| `GET /metrics` | Numbers for Prometheus | Plain text. Not listed in `openapi.yaml` |

## 12.6 Do agents use these APIs?

Not as part of the app. During building, the `tester` sent requests to them to check behaviour.

## 12.7 Try it from PowerShell

```powershell
$body = '{"email":"me@example.com","password":"password123"}'
Invoke-RestMethod -Method Post http://localhost:8081/v1/auth/register -ContentType application/json -Body $body
$token = (Invoke-RestMethod -Method Post http://localhost:8081/v1/auth/login -ContentType application/json -Body $body).access_token
Invoke-RestMethod -Method Post http://localhost:8082/v1/todos -Headers @{Authorization="Bearer $token"} -ContentType application/json -Body '{"title":"Buy milk"}'
Invoke-RestMethod http://localhost:8082/v1/todos -Headers @{Authorization="Bearer $token"}
```

(These commands follow the API description; they were not run while writing this page.)
