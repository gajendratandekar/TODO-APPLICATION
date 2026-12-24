# 15. Every function, explained

A **function** is a named block of code: it receives something, does a job, gives something back. A **method** is a function that belongs to a type, such as `Store.Get`.

## 15.1 The five functions worth understanding deeply

### `authenticate` (`todo/endpoint/auth.go`): the guard

- **Why:** only real users may touch tasks.
- **Receives:** the secret key. Returns a middleware.
- **Inside:** reads the `Authorization` header from the context → splits it into `Bearer` and the token → checks the signature with the secret, allows only HS256, requires an expiry → requires a user id.
- **Result:** puts the user id into the context and calls the next step, or returns `ErrUnauthorized` (401).
- **Example:** like a bouncer checking a wristband's stamp (signature) and date (expiry). The bouncer does not phone the ticket office.
- **Why "only HS256"?** Otherwise a forger could send a token saying "no signature needed".

### `rateLimit` + `Limiter.Count`: the queue keeper

- **Receives:** the user id.
- **Inside:** in one transaction, `INCR` (count), `EXPIRE NX` (start the minute if not started), `PTTL` (time left). Limit 500 ms for the whole call.
- **Result:** count above 60 → `RateLimitedError` with the time left (429). Valkey error → warning, request **allowed**. User cancelled → silently continue.
- **Example:** a ticket counter that resets each minute. The minute starts with your first ticket, so up to 120 requests can pass quickly around the moment it resets.

### `Service.Login` (`auth/service`)

- Cleans the email; rejects empty values; finds the user.
- If not found, uses the dummy fingerprint `noUserHash`, so the work and time are the same.
- Refuses passwords over 72 bytes, because bcrypt would ignore the extra part.
- Returns a signed token, or `ErrInvalidCredentials`.

### `observe` (both `transport/observe.go`)

- Wraps the router. Skips `/metrics`.
- Finds the route **pattern**, starts a timer and a span, lets the router work, remembers the status with `statusRecorder`, then records the numbers.
- `auth` learns the pattern **after** the router ran (`r.Pattern`) and renames the span; `todo` asks **before** (`mux.Handler(r)`).

### `loadSecret` (both `main.go`)

- Takes `JWT_SECRET` from the environment; otherwise `secretFromEnvFile` walks up the folders until it finds `.git` (the project root) and reads `.env` there.
- Rejects fewer than 32 characters, spaces or `#`.
- Error messages never include the secret.

## 15.2 `auth` service

### `cmd/auth`

| Function | Receives → returns | Job | Called by | If it fails |
| :--- | :--- | :--- | :--- | :--- |
| `main` | | Start the server | the system | Program ends |
| `setup` | logger → handler, close function | Connect all parts | `main`, tests | Returns the error |
| `migrateUp` | path → error | Create tables | `setup` | Start-up stops |
| `loadSecret` | → secret | See above | `setup` | Start-up stops |
| `secretFromEnvFile` | → text | Find and read `.env` | `loadSecret` | Error, or empty text |
| `secretFrom` | file text → value | Pick the `JWT_SECRET=` line; ignores quotes and an invisible mark some editors add | `secretFromEnvFile` | Empty text |
| `startTracing` | logger → stop function | Turn tracing on | `setup` | Logs; tracing off |

### `transport`

| Function | Job |
| :--- | :--- |
| `NewHandler` | List all addresses, return the wrapped router |
| `decode[T]` | Read JSON (max 1 MB) into type `T`; bad body → `ValidationError`. (`[T]` means "works for any type") |
| `encode(status)` | Make a writer that answers with that status |
| `writeJSON` | Set the header, status and JSON body |
| `serveSpec` | Send `openapi.yaml` |
| `encodeError` | Turn an error into 400, 401, 409 or 500 |
| `encodeHealth` | 200 or 503 |
| `logRequest` | Log method, path, status |
| `observe`, `labelsOf` | Count, time, trace; keep labels to known values |
| `statusRecorder.WriteHeader` | Remember the status |

### `endpoint`

| Function | Job | If it fails |
| :--- | :--- | :--- |
| `New` | Build the three actions | |
| `logErrors` | Log the error, never the request | Passes the error on |
| `register` | Call `Service.Register`, build the answer without the password | Error goes to `encodeError` |
| `login` | Call `Service.Login`, build the token answer | same |
| `health` | Check the database; report instead of failing | Answers `unavailable` |

### `service`

| Function | Job |
| :--- | :--- |
| `New` | Keep the store and secret; prepare the dummy fingerprint |
| `normalize` | `"  Alice@Example.com "` → `"alice@example.com"` |
| `checkEmailLength` | Refuse more than 254 characters |
| `Register` | Validate, fingerprint, make id, save |
| `Login` | See 15.1 |
| `Health` | Ask the store to `Ping` |
| `ValidationError.Error` | The message text |

### `store` and `migrations`

| Function | Job | Special result |
| :--- | :--- | :--- |
| `Open` | Open the file with one connection | |
| `Close` | Release it | |
| `CreateUser` | Insert a user | Duplicate email → `ErrEmailTaken` |
| `UserByEmail` | Read id and fingerprint | None → `ErrNotFound` |
| `Ping` | Test query | |
| `migrations.New` | Prepare the table builder | Error if the file cannot be opened |

## 15.3 `todo` service

### `cmd/todo`

`main`, `setup`, `migrateUp`, `loadSecret`, `secretFromEnvFile`, `secretFrom` and `startTracing` do the same jobs as in `auth`. Extra: `envOr(name, fallback)` returns a setting or its default. `setup` also creates the `Limiter`.

### `transport`

| Function | Job |
| :--- | :--- |
| `NewHandler` | List all addresses |
| `decodeJSON[T]` | Read the body. A bad body is **passed on as the request value**, so the token is checked first |
| `decodeID` | Take `{id}` from the address |
| `decodeList` | Read `status`, `limit`, `offset`; a non-number becomes a `ValidationError` |
| `decodeUpdate` | Combine `{id}` and body into `UpdateRequest` |
| `encode`, `writeJSON` | Write JSON |
| `encodeNoContent` | 204 |
| `encodeHealth` | 200 or 503 |
| `encodeError` | 429 (with `Retry-After`, rounded up, at least 1), 400, 404, 401, else 500 |
| `logRequest` | Log line; the path is escaped so nobody can fake extra log lines |
| `observe`, `knownMethod`, `statusRecorder.WriteHeader` | Numbers and traces |

### `endpoint`

| Function | Job |
| :--- | :--- |
| `New` | Build six actions; `protect` puts the four guards around five of them |
| `logErrors` | Log failures |
| `authenticate`, `userID` | Check the token; fetch the user id from the context |
| `rateLimit`, `RateLimitedError.Error` | Limit; the message |
| `rejectUnreadable` | If the request value is an error, return it |
| `create`, `get`, `list`, `update`, `remove` | Call the matching service function (`remove` is delete, because `delete` is a Go word) |
| `health` | Check SQLite and Valkey |
| `toAPI` | `store.Todo` → `api.Todo` |

### `service`

| Function | Job |
| :--- | :--- |
| `New` | Keep the store |
| `now` | UTC time with microseconds |
| `cleanTitle` | Trim; require 1 to 200 characters |
| `checkDescription` | At most 2000 |
| `Create` | Validate, make a version 7 id, save |
| `Get`, `Delete` | Pass to the store with the user id |
| `validStatus` | One of the three words? |
| `List` | Apply defaults (20, 0) and limits |
| `Update` | Require at least one field; validate each |
| `Health` | Ping |

### `store`

| Function | Job |
| :--- | :--- |
| `Open`, `Close`, `Ping` | As in auth |
| `Create` | Insert |
| `scan` | Turn a database row into a `Todo`; no row → `ErrNotFound` |
| `Get`, `List`, `Update`, `Delete` | See [11_DATABASE_DOCUMENTATION.md](11_DATABASE_DOCUMENTATION.md). `Delete` returns `ErrNotFound` if no row was removed |
| `migrations.New` | Prepare the table builder for `todos.db` |
| `NewLimiter` | Prepare the Valkey client: 200 ms per step, no retries |
| `Limiter.Close`, `Count`, `Ping` | Release, count, check |

## 15.4 Functions in the test code

| File | Function | Job |
| :--- | :--- | :--- |
| `tests/main_test.go` | `TestMain`, `run` | Start everything, run tests, clean up |
| | `freeAddrs`, `start`, `printLog` | Find free ports; build and run a service; show its log on failure |
| `tests/helpers_test.go` | `send`, `newEmail`, `credentials` | Make requests and unique users |
| | `wantStatus`, `wantError`, `wantField`, `nonEmptyField`, `object`, `errorCode` | Check answers |
| | `register`, `loggedIn`, `createTodo` | Prepare data |
| `loadtest/lib.js` | `params`, `field`, `noPassword`, `newUser` | Request settings; safe JSON reading; check no password leaks; make a user |
| `loadtest/*.js` | `setup`, `default` | Prepare once; what each virtual user repeats |
| `loadtest/errors.js` | `createTodo`, `wantError` | Helpers |
