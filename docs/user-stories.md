# User Stories & Acceptance Criteria

This document defines **what** the `auth` and `todo` services must do before any code is written.

---

## Service 1: `auth` Service

### US-01: User Registration
**As a** new user,  
**I want to** register with an email and password,  
**So that** I can create an account and manage my own private todos.

**Acceptance Criteria:**
- Valid email format and password (minimum 8 characters) creates a user and returns `201 Created` with `id`, `email`, and `created_at`.
- Password must be hashed with `bcrypt` before storing; `password` or `password_hash` must **never** appear in the response or logs.
- Duplicate email returns `409 Conflict` with error code `email_already_exists`.
- Missing/invalid email or password shorter than 8 characters returns `400 Bad Request` with error code `validation_error`.
- Emails are not case sensitive.
- A password longer than 72 bytes returns `400 Bad Request` with error code `validation_error`.

---

### US-02: User Login
**As a** registered user,  
**I want to** log in with my email and password,  
**So that** I receive a JWT access token to use the Todo API.

**Acceptance Criteria:**
- Matching email and password returns `200 OK` with `access_token`, `token_type` (`"Bearer"`), and `expires_in`.
- The token expires after 1 hour.
- Wrong password or unregistered email returns `401 Unauthorized` with error code `invalid_credentials` (without revealing whether the email exists).
- Missing email or password returns `400 Bad Request` with error code `validation_error`.

---

## Service 2: `todo` Service

### US-03: Create a Todo
**As an** authenticated user,  
**I want to** create a new todo item,  
**So that** I can keep track of a task I need to complete.

**Acceptance Criteria:**
- Valid JWT + non-empty `title` (1–200 characters) + optional `description` creates a todo owned by the logged-in `user_id`.
- New todo starts with `status = "pending"` unless specified as `"pending"` or `"in_progress"`.
- Returns `201 Created` with the created todo (`id`, `user_id`, `title`, `description`, `status`, `created_at`, `updated_at`).
- Spaces at the start and end of `title` are removed. A blank `title` returns `400 Bad Request`.
- `description` is at most 2,000 characters.
- A new todo with `status = "completed"` returns `400 Bad Request`.
- Missing/invalid/expired JWT returns `401 Unauthorized`.

---

### US-04: Get a Todo by ID
**As an** authenticated user,  
**I want to** fetch a specific todo by its ID,  
**So that** I can view its details.

**Acceptance Criteria:**
- Valid JWT and an existing todo owned by the user returns `200 OK` with the todo JSON.
- Non-existent todo ID returns `404 Not Found` with error code `todo_not_found`.
- Todo belonging to a **different** user returns `404 Not Found` (preventing data leaks across users).
- Missing/invalid JWT returns `401 Unauthorized`.

---

### US-05: List Todos
**As an** authenticated user,  
**I want to** list my todos,  
**So that** I can see all my tasks and filter by status if needed.

**Acceptance Criteria:**
- Valid JWT returns `200 OK` with an array of todos belonging **only** to the authenticated user (empty array `[]` if none exist).
- Supports optional query filter `?status=pending|in_progress|completed` and pagination with `limit` (default 20, maximum 100) and `offset`.
- Newest todos come first.
- Invalid `status` query value returns `400 Bad Request`.
- Missing/invalid JWT returns `401 Unauthorized`.

---

### US-06: Update a Todo
**As an** authenticated user,  
**I want to** update a todo's title, description, or status,  
**So that** I can mark tasks as `in_progress` or `completed` or edit details.

**Acceptance Criteria:**
- Valid JWT + owner todo ID updates provided fields (`title`, `description`, `status`) and updates `updated_at`.
- Allowed `status` values are strictly `pending`, `in_progress`, `completed`.
- A todo can move between any of these statuses.
- The title and description rules from US-03 also apply here.
- Invalid `status` or empty `title` returns `400 Bad Request`.
- Missing todo ID or another user's todo returns `404 Not Found`.
- Returns `200 OK` with the updated todo.

---

### US-07: Delete a Todo
**As an** authenticated user,  
**I want to** delete a todo item,  
**So that** I can remove tasks I no longer need.

**Acceptance Criteria:**
- Valid JWT + owner todo ID deletes the todo and returns `204 No Content`.
- Deleting a non-existent todo or another user's todo returns `404 Not Found`.
- Subsequent `GET` on the deleted ID returns `404 Not Found`.
- Delete is permanent.

---

### US-08: Distributed Rate Limiting (Valkey)
**As a** platform operator,  
**I want to** limit excessive API requests per user using Valkey,  
**So that** one abusive client cannot overload the service.

**Acceptance Criteria:**
- On the `todo` service, more than 60 requests per minute from one logged-in user are rejected with `429 Too Many Requests`.
- Response includes a `Retry-After` header and JSON error `{"error": {"code": "rate_limited", "message": "..."}}`.
- Rate-limit counters live in **Valkey**, not in-process memory.
- If Valkey is down, requests are allowed and a warning is logged.

---

### US-09: Health Checks & API Documentation UI
**As a** developer or Kubernetes probe,  
**I want** `/health` and Swagger UI (`/docs`) endpoints on both services,  
**So that** Kubernetes can verify service readiness and users can test endpoints interactively.

**Acceptance Criteria:**
- `GET /health` returns `200 OK` when the service is alive (and checks SQLite/Valkey connectivity for readiness).
- `GET /docs` serves Swagger UI backed by each service's OpenAPI YAML specification.
