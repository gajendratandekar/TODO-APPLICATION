package tests

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
)

// Scenarios of features/todo.feature. The "Background" of that file is the call
// to loggedIn in each test.

func TestRejectUnauthenticatedAccessToTodos(t *testing.T) {
	res := send(t, "GET", todoURL+"/v1/todos", "", "")

	wantError(t, res, 401, "unauthorized")
}

func TestCreateANewTodoSuccessfully(t *testing.T) {
	token := loggedIn(t, "alice")

	res := send(t, "POST", todoURL+"/v1/todos", token,
		`{"title": "Learn go-kit layers", "description": "Understand transport, endpoint, service, and store"}`)

	wantStatus(t, res, 201)
	body := object(t, res)
	nonEmptyField(t, body, "id")
	wantField(t, body, "title", "Learn go-kit layers")
	wantField(t, body, "status", "pending")
}

func TestFailToCreateATodoWithEmptyTitle(t *testing.T) {
	token := loggedIn(t, "alice")

	res := send(t, "POST", todoURL+"/v1/todos", token, `{"title": "   "}`)

	wantError(t, res, 400, "validation_error")
}

func TestGetATodoByID(t *testing.T) {
	token := loggedIn(t, "alice")
	url := createTodo(t, token, "Write Gherkin tests")

	res := send(t, "GET", url, token, "")

	wantStatus(t, res, 200)
	wantField(t, object(t, res), "title", "Write Gherkin tests")
}

func TestReturn404WhenGettingANonExistentTodo(t *testing.T) {
	token := loggedIn(t, "alice")

	res := send(t, "GET", todoURL+"/v1/todos/non-existent-id", token, "")

	wantError(t, res, 404, "todo_not_found")
}

func TestListOnlyTheAuthenticatedUsersTodos(t *testing.T) {
	alice := loggedIn(t, "alice")
	createTodo(t, alice, "Alice task 1")
	createTodo(t, loggedIn(t, "bob"), "Bob secret task")

	res := send(t, "GET", todoURL+"/v1/todos", alice, "")

	wantStatus(t, res, 200)
	var todos []struct{ Title string }
	if err := json.Unmarshal(res.body, &todos); err != nil {
		t.Fatalf("the response is not a JSON list: %v", err)
	}
	var titles []string
	for _, todo := range todos {
		titles = append(titles, todo.Title)
	}
	if !slices.Contains(titles, "Alice task 1") {
		t.Errorf("the list %q should contain Alice's task", titles)
	}
	if slices.Contains(titles, "Bob secret task") {
		t.Errorf("the list %q should not contain Bob's task", titles)
	}
}

func TestPreventUserFromAccessingAnotherUsersTodo(t *testing.T) {
	alice := loggedIn(t, "alice")
	bobsTodo := createTodo(t, loggedIn(t, "bob"), "Bob private task")

	res := send(t, "GET", bobsTodo, alice, "")

	wantError(t, res, 404, "todo_not_found")
}

func TestUpdateATodosTitleAndStatus(t *testing.T) {
	token := loggedIn(t, "alice")
	url := createTodo(t, token, "Draft OpenAPI spec")

	res := send(t, "PATCH", url, token, `{"title": "Finalize OpenAPI spec", "status": "completed"}`)

	wantStatus(t, res, 200)
	body := object(t, res)
	wantField(t, body, "title", "Finalize OpenAPI spec")
	wantField(t, body, "status", "completed")
}

func TestFailToUpdateATodoWithInvalidStatus(t *testing.T) {
	token := loggedIn(t, "alice")
	url := createTodo(t, token, "Draft OpenAPI spec")

	res := send(t, "PATCH", url, token, `{"status": "invalid_status"}`)

	wantError(t, res, 400, "validation_error")
}

func TestDeleteATodoSuccessfully(t *testing.T) {
	token := loggedIn(t, "alice")
	url := createTodo(t, token, "Temporary task")

	wantStatus(t, send(t, "DELETE", url, token, ""), 204)
	wantStatus(t, send(t, "GET", url, token, ""), 404)
}

func TestEnforceDistributedRateLimitingViaValkey(t *testing.T) {
	if realValkey == "" {
		t.Skip("rate limit NOT tested: set E2E_VALKEY_ADDR to the address of a running Valkey, for example localhost:6379")
	}
	token := loggedIn(t, "alice") // a new user, so the count starts at zero

	// The limit is 60 requests in one minute (D14).
	for i := 1; i <= 60; i++ {
		if res := send(t, "GET", todoURL+"/v1/todos", token, ""); res.status != 200 {
			t.Fatalf("request %d: status = %d, want 200", i, res.status)
		}
	}
	res := send(t, "GET", todoURL+"/v1/todos", token, "")

	wantError(t, res, 429, "rate_limited")
	if seconds, err := strconv.Atoi(res.header.Get("Retry-After")); err != nil || seconds < 1 || seconds > 60 {
		t.Errorf("Retry-After = %q, want a number of seconds from 1 to 60", res.header.Get("Retry-After"))
	}
}
