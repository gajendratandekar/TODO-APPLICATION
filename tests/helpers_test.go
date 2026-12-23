package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const password = "password123"

var client = &http.Client{Timeout: 10 * time.Second}

var emails atomic.Int64

// newEmail returns an address that no other test uses, so that tests share
// neither accounts, todos nor a rate limit.
func newEmail(name string) string {
	return name + "-" + strconv.FormatInt(emails.Add(1), 10) + "@example.com"
}

type response struct {
	status int
	header http.Header
	body   []byte
}

// send makes a request. An empty token or body is left out.
func send(t *testing.T, method, url, token, body string) response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{res.StatusCode, res.Header, content}
}

// The body is not printed on failure: it can hold a token.
func wantStatus(t *testing.T, res response, status int) {
	t.Helper()
	if res.status != status {
		t.Fatalf("status = %d, want %d (error code %q)", res.status, status, errorCode(res))
	}
}

func errorCode(res response) string {
	var body struct {
		Error struct{ Code string }
	}
	json.Unmarshal(res.body, &body)
	return body.Error.Code
}

func wantError(t *testing.T, res response, status int, code string) {
	t.Helper()
	wantStatus(t, res, status)
	if got := errorCode(res); got != code {
		t.Errorf("error code = %q, want %q", got, code)
	}
}

func object(t *testing.T, res response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatalf("the response is not a JSON object: %v", err)
	}
	return body
}

// wantField checks one field of a JSON object.
func wantField(t *testing.T, body map[string]any, name, want string) {
	t.Helper()
	if body[name] != want {
		t.Errorf("field %q = %v, want %q", name, body[name], want)
	}
}

// nonEmptyField returns a field that must be a string with something in it.
func nonEmptyField(t *testing.T, body map[string]any, name string) string {
	t.Helper()
	value, _ := body[name].(string)
	if value == "" {
		t.Fatalf("field %q is missing or empty", name)
	}
	return value
}

func credentials(email, password string) string {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return string(body)
}

func register(t *testing.T, email string) {
	t.Helper()
	wantStatus(t, send(t, "POST", authURL+"/v1/auth/register", "", credentials(email, password)), 201)
}

// loggedIn registers a new user and returns the token from logging in.
func loggedIn(t *testing.T, name string) (token string) {
	t.Helper()
	email := newEmail(name)
	register(t, email)
	res := send(t, "POST", authURL+"/v1/auth/login", "", credentials(email, password))
	wantStatus(t, res, 200)
	return nonEmptyField(t, object(t, res), "access_token")
}

// createTodo creates a todo and returns its URL.
func createTodo(t *testing.T, token, title string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"title": title})
	res := send(t, "POST", todoURL+"/v1/todos", token, string(body))
	wantStatus(t, res, 201)
	return todoURL + "/v1/todos/" + nonEmptyField(t, object(t, res), "id")
}
