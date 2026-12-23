package transport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/golang-jwt/jwt/v5"

	"github.com/gajendratandekar/fde-todo-app/services/todo/api"
	"github.com/gajendratandekar/fde-todo-app/services/todo/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/todo/migrations"
	"github.com/gajendratandekar/fde-todo-app/services/todo/service"
	"github.com/gajendratandekar/fde-todo-app/services/todo/store"
	"github.com/gajendratandekar/fde-todo-app/services/todo/transport"
)

const (
	testSecret = "test-secret-that-is-32-chars-long"
	alice      = "11111111-1111-1111-1111-111111111111"
	bob        = "22222222-2222-2222-2222-222222222222"
)

// app is a running todo service with a real database file in a temp folder.
type app struct {
	url    string
	store  *store.Store
	logs   *bytes.Buffer
	valkey *miniredis.Miniredis
}

func newApp(t *testing.T) app {
	t.Helper()
	valkey := miniredis.RunT(t)
	a := newAppWithValkey(t, valkey.Addr())
	a.valkey = valkey
	return a
}

// newAppWithValkey starts the service with its counters at valkeyAddr.
func newAppWithValkey(t *testing.T, valkeyAddr string) app {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "todos.db")

	m, err := migrations.New(dbPath)
	if err != nil {
		t.Fatalf("migrations: %v", err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("up: %v", err)
	}
	m.Close()

	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	limiter := store.NewLimiter(valkeyAddr)
	t.Cleanup(func() { limiter.Close() })

	logs := &bytes.Buffer{}
	logger := log.New(logs, "", 0)
	endpoints := endpoint.New(service.New(st), limiter, []byte(testSecret), logger)
	server := httptest.NewServer(transport.NewHandler(endpoints, logger))
	t.Cleanup(server.Close)

	return app{url: server.URL, store: st, logs: logs}
}

// sign returns a token for claims, signed with method and key.
func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// bearer returns the Authorization header of a logged-in user.
func bearer(t *testing.T, userID string) string {
	t.Helper()
	return "Bearer " + sign(t, jwt.SigningMethodHS256, []byte(testSecret),
		jwt.MapClaims{"sub": userID, "exp": time.Now().Add(time.Hour).Unix()})
}

type answer struct {
	status int
	header http.Header
	raw    string
}

// object decodes the body as a JSON object.
func (a answer) object(t *testing.T) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(a.raw), &out); err != nil {
		t.Fatalf("body is not a JSON object: %q", a.raw)
	}
	return out
}

// send makes one request with authorization as the Authorization header.
func (a app) send(t *testing.T, authorization, method, path, body string) answer {
	t.Helper()
	request, err := http.NewRequest(method, a.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return answer{response.StatusCode, response.Header, string(raw)}
}

// as makes one request as userID.
func (a app) as(t *testing.T, userID, method, path, body string) answer {
	t.Helper()
	return a.send(t, bearer(t, userID), method, path, body)
}

// wantError checks for the error shape of openapi.yaml with the given code.
func wantError(t *testing.T, got answer, status int, code string) {
	t.Helper()
	if got.status != status {
		t.Errorf("status = %d, want %d, body %s", got.status, status, got.raw)
		return
	}
	body := got.object(t)
	detail, _ := body["error"].(map[string]any)
	if len(body) != 1 || len(detail) != 2 || detail["code"] != code || detail["message"] == "" {
		t.Errorf("body = %v, want only error.code %q and error.message", body, code)
	}
}

func TestCreateTodo(t *testing.T) {
	a := newApp(t)

	got := a.as(t, alice, "POST", "/v1/todos",
		`{"title":"Learn go-kit layers","description":"Understand the layers"}`)

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body %s", got.status, got.raw)
	}
	body := got.object(t)
	for field, want := range map[string]any{
		"user_id": alice, "title": "Learn go-kit layers",
		"description": "Understand the layers", "status": "pending",
	} {
		if body[field] != want {
			t.Errorf("%s = %v, want %v", field, body[field], want)
		}
	}
	if id, _ := body["id"].(string); len(id) != 36 {
		t.Errorf("id = %v, want a UUID", body["id"])
	}
	for _, field := range []string{"created_at", "updated_at"} {
		text, _ := body[field].(string)
		if _, err := time.Parse(time.RFC3339, text); err != nil {
			t.Errorf("%s = %v, want an RFC 3339 time", field, body[field])
		}
	}
	if len(body) != 7 {
		t.Errorf("fields = %v, want the 7 of openapi.yaml", body)
	}
}

// routes is every request that needs a token.
var routes = []struct{ method, path, body string }{
	{"POST", "/v1/todos", `{"title":"x"}`},
	{"GET", "/v1/todos", ""},
	{"GET", "/v1/todos/some-id", ""},
	{"PATCH", "/v1/todos/some-id", `{"title":"x"}`},
	{"DELETE", "/v1/todos/some-id", ""},
}

func TestBadTokenIsRefused(t *testing.T) {
	a := newApp(t)
	later := time.Now().Add(time.Hour).Unix()
	good := jwt.MapClaims{"sub": alice, "exp": later}
	token := func(method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
		return "Bearer " + sign(t, method, key, claims)
	}
	key := []byte(testSecret)
	cases := map[string]string{
		"no header":    "",
		"not a token":  "Bearer nonsense",
		"not Bearer":   "Basic " + sign(t, jwt.SigningMethodHS256, key, good),
		"expired":      token(jwt.SigningMethodHS256, key, jwt.MapClaims{"sub": alice, "exp": time.Now().Add(-time.Minute).Unix()}),
		"no expiry":    token(jwt.SigningMethodHS256, key, jwt.MapClaims{"sub": alice}),
		"no user id":   token(jwt.SigningMethodHS256, key, jwt.MapClaims{"exp": later}),
		"wrong secret": token(jwt.SigningMethodHS256, []byte("another-secret-that-is-32-chars-!"), good),
		"HS512":        token(jwt.SigningMethodHS512, key, good),
		"alg none":     token(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, good),
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			wantError(t, a.send(t, header, "POST", "/v1/todos", `{"title":"x"}`), 401, "unauthorized")
		})
	}
}

func TestCreateValidation(t *testing.T) {
	a := newApp(t)
	// "é" is two bytes, so these also show that characters are counted.
	title := func(n int) string { return `{"title":"` + strings.Repeat("é", n) + `"}` }
	description := func(n int) string {
		return `{"title":"x","description":"` + strings.Repeat("é", n) + `"}`
	}
	cases := map[string]struct {
		body   string
		status int
	}{
		"no title":                   {`{}`, 400},
		"blank title":                {`{"title":"   "}`, 400},
		"title of 200":               {title(200), 201},
		"title of 201":               {title(201), 400},
		"200 after trimming":         {`{"title":"  ` + strings.Repeat("a", 200) + `  "}`, 201},
		"description of 2000":        {description(2000), 201},
		"description of 2001":        {description(2001), 400},
		"pending":                    {`{"title":"x","status":"pending"}`, 201},
		"in_progress":                {`{"title":"x","status":"in_progress"}`, 201},
		"completed":                  {`{"title":"x","status":"completed"}`, 400},
		"unknown status":             {`{"title":"x","status":"done"}`, 400},
		"empty status":               {`{"title":"x","status":""}`, 400},
		"unknown field is ignored":   {`{"title":"x","user_id":"` + bob + `"}`, 201},
		"not JSON":                   {`title=x`, 400},
		"title is a number":          {`{"title":5}`, 400},
		"text after the JSON object": {`{"title":"x"} junk`, 400},
		"body over 1 MB":             {`{"title":"x","a":"` + strings.Repeat("a", 1<<20) + `"}`, 400},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := a.as(t, alice, "POST", "/v1/todos", c.body)
			if c.status == 400 {
				wantError(t, got, 400, "validation_error")
				return
			}
			if got.status != c.status {
				t.Fatalf("status = %d, want %d, body %s", got.status, c.status, got.raw)
			}
			if got.object(t)["user_id"] != alice {
				t.Errorf("user_id = %v, want the user of the token", got.object(t)["user_id"])
			}
		})
	}
}

func TestTitleIsTrimmedAndStatusKept(t *testing.T) {
	a := newApp(t)
	body := a.as(t, alice, "POST", "/v1/todos", `{"title":"  Buy milk \t","status":"in_progress"}`).object(t)
	if body["title"] != "Buy milk" || body["status"] != "in_progress" || body["description"] != "" {
		t.Errorf("body = %v", body)
	}
}

// A request without a token is told so, whatever else is wrong with it.
func TestTokenIsCheckedBeforeTheBody(t *testing.T) {
	a := newApp(t)
	wantError(t, a.send(t, "", "POST", "/v1/todos", `junk`), 401, "unauthorized")
}

// create saves a todo of userID and returns it.
func (a app) create(t *testing.T, userID, body string) map[string]any {
	t.Helper()
	got := a.as(t, userID, "POST", "/v1/todos", body)
	if got.status != http.StatusCreated {
		t.Fatalf("create: %d %s", got.status, got.raw)
	}
	return got.object(t)
}

func path(todo map[string]any) string { return "/v1/todos/" + todo["id"].(string) }

func TestGetTodo(t *testing.T) {
	a := newApp(t)
	mine := a.create(t, alice, `{"title":"Write Gherkin tests","description":"d"}`)

	got := a.as(t, alice, "GET", path(mine), "")

	if got.status != http.StatusOK || !reflect.DeepEqual(got.object(t), mine) {
		t.Errorf("got %d %s, want 200 %v", got.status, got.raw, mine)
	}
}

func TestGetMissingOrForeignTodo(t *testing.T) {
	a := newApp(t)
	bobs := a.create(t, bob, `{"title":"Bob private task"}`)

	wantError(t, a.as(t, alice, "GET", "/v1/todos/non-existent-id", ""), 404, "todo_not_found")
	wantError(t, a.as(t, alice, "GET", path(bobs), ""), 404, "todo_not_found")
}

// titles lists userID's todos with query and returns their titles in order.
func (a app) titles(t *testing.T, userID, query string) []string {
	t.Helper()
	got := a.as(t, userID, "GET", "/v1/todos"+query, "")
	if got.status != http.StatusOK {
		t.Fatalf("list%s: %d %s", query, got.status, got.raw)
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(got.raw), &list); err != nil {
		t.Fatalf("body is not a JSON array: %q", got.raw)
	}
	titles := []string{}
	for _, todo := range list {
		titles = append(titles, todo["title"].(string))
	}
	return titles
}

func TestListIsEmptyArray(t *testing.T) {
	a := newApp(t)
	a.create(t, bob, `{"title":"Bob secret task"}`)

	got := a.as(t, alice, "GET", "/v1/todos", "")

	if got.status != http.StatusOK || strings.TrimSpace(got.raw) != "[]" {
		t.Errorf("got %d %q, want 200 []", got.status, got.raw)
	}
}

func TestListNewestFirstFilteredAndPaged(t *testing.T) {
	a := newApp(t)
	a.create(t, alice, `{"title":"one"}`)
	a.create(t, bob, `{"title":"Bob secret task"}`)
	a.create(t, alice, `{"title":"two","status":"in_progress"}`)
	a.create(t, alice, `{"title":"three"}`)

	for query, want := range map[string][]string{
		"":                                 {"three", "two", "one"},
		"?status=pending":                  {"three", "one"},
		"?status=in_progress":              {"two"},
		"?status=completed":                {},
		"?limit=1":                         {"three"},
		"?limit=100":                       {"three", "two", "one"},
		"?limit=1&offset=1":                {"two"},
		"?offset=0":                        {"three", "two", "one"},
		"?offset=3":                        {},
		"?status=pending&limit=1&offset=1": {"one"},
	} {
		if got := a.titles(t, alice, query); !reflect.DeepEqual(got, want) {
			t.Errorf("list%s = %v, want %v", query, got, want)
		}
	}
}

func TestListDefaultLimitIs20(t *testing.T) {
	a := newApp(t)
	for range 21 {
		a.create(t, alice, `{"title":"x"}`)
	}
	if got := len(a.titles(t, alice, "")); got != 20 {
		t.Errorf("listed %d todos, want 20", got)
	}
}

func TestListRefusesBadQuery(t *testing.T) {
	a := newApp(t)
	for _, query := range []string{
		"?status=done", "?status=", "?limit=0", "?limit=101", "?limit=-1",
		"?limit=abc", "?limit=", "?offset=-1", "?offset=1.5",
	} {
		t.Run(query, func(t *testing.T) {
			wantError(t, a.as(t, alice, "GET", "/v1/todos"+query, ""), 400, "validation_error")
		})
	}
}

func TestUpdateTodo(t *testing.T) {
	a := newApp(t)
	before := a.create(t, alice, `{"title":"Draft","description":"keep me"}`)
	time.Sleep(2 * time.Millisecond)

	got := a.as(t, alice, "PATCH", path(before), `{"title":"  Final  ","status":"completed","description":null}`)

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want 200, body %s", got.status, got.raw)
	}
	after := got.object(t)
	for field, want := range map[string]any{
		"id": before["id"], "user_id": alice, "title": "Final", "status": "completed",
		"description": "keep me", "created_at": before["created_at"],
	} {
		if after[field] != want {
			t.Errorf("%s = %v, want %v", field, after[field], want)
		}
	}
	old, _ := time.Parse(time.RFC3339Nano, before["updated_at"].(string))
	changed, _ := time.Parse(time.RFC3339Nano, after["updated_at"].(string))
	if !changed.After(old) {
		t.Errorf("updated_at = %v, want later than %v", after["updated_at"], before["updated_at"])
	}
	if stored := a.as(t, alice, "GET", path(before), "").object(t); !reflect.DeepEqual(stored, after) {
		t.Errorf("stored = %v, want %v", stored, after)
	}

	// Any status can follow any other, and a description can be emptied.
	for _, status := range []string{"pending", "in_progress", "completed", "in_progress"} {
		got := a.as(t, alice, "PATCH", path(before), `{"status":"`+status+`","description":""}`)
		if got.status != http.StatusOK || got.object(t)["status"] != status || got.object(t)["description"] != "" {
			t.Errorf("to %s: %d %s", status, got.status, got.raw)
		}
	}
}

func TestUpdateRefusesBadInput(t *testing.T) {
	a := newApp(t)
	mine := a.create(t, alice, `{"title":"Draft"}`)
	for name, body := range map[string]string{
		"nothing":             `{}`,
		"only unknown fields": `{"done":true,"user_id":"` + bob + `"}`,
		"only null":           `{"title":null}`,
		"blank title":         `{"title":"   "}`,
		"title of 201":        `{"title":"` + strings.Repeat("a", 201) + `"}`,
		"description of 2001": `{"description":"` + strings.Repeat("a", 2001) + `"}`,
		"unknown status":      `{"status":"invalid_status"}`,
		"empty status":        `{"status":""}`,
		"one bad, one good":   `{"title":"ok","status":"done"}`,
		"not JSON":            `junk`,
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, a.as(t, alice, "PATCH", path(mine), body), 400, "validation_error")
		})
	}
	if stored := a.as(t, alice, "GET", path(mine), "").object(t); !reflect.DeepEqual(stored, mine) {
		t.Errorf("stored = %v, want it unchanged %v", stored, mine)
	}
}

func TestUpdateMissingOrForeignTodo(t *testing.T) {
	a := newApp(t)
	bobs := a.create(t, bob, `{"title":"Bob private task"}`)
	body := `{"title":"mine now"}`

	wantError(t, a.as(t, alice, "PATCH", "/v1/todos/non-existent-id", body), 404, "todo_not_found")
	wantError(t, a.as(t, alice, "PATCH", path(bobs), body), 404, "todo_not_found")

	if stored := a.as(t, bob, "GET", path(bobs), "").object(t); !reflect.DeepEqual(stored, bobs) {
		t.Errorf("Bob's todo = %v, want it unchanged %v", stored, bobs)
	}
}

func TestDeleteTodo(t *testing.T) {
	a := newApp(t)
	mine := a.create(t, alice, `{"title":"Temporary task"}`)

	got := a.as(t, alice, "DELETE", path(mine), "")

	if got.status != http.StatusNoContent || got.raw != "" {
		t.Fatalf("got %d %q, want 204 and no body", got.status, got.raw)
	}
	wantError(t, a.as(t, alice, "GET", path(mine), ""), 404, "todo_not_found")
	wantError(t, a.as(t, alice, "DELETE", path(mine), ""), 404, "todo_not_found")
}

func TestDeleteMissingOrForeignTodo(t *testing.T) {
	a := newApp(t)
	bobs := a.create(t, bob, `{"title":"Bob private task"}`)

	wantError(t, a.as(t, alice, "DELETE", "/v1/todos/non-existent-id", ""), 404, "todo_not_found")
	wantError(t, a.as(t, alice, "DELETE", path(bobs), ""), 404, "todo_not_found")

	if got := a.titles(t, bob, ""); !reflect.DeepEqual(got, []string{"Bob private task"}) {
		t.Errorf("Bob's todos = %v, want his todo to remain", got)
	}
}

// exhaust uses up the 60 requests userID has in one minute.
func (a app) exhaust(t *testing.T, userID string) {
	t.Helper()
	for i := range 60 {
		if got := a.as(t, userID, "GET", "/v1/todos", ""); got.status != http.StatusOK {
			t.Fatalf("request %d: %d %s", i+1, got.status, got.raw)
		}
	}
}

func retryAfter(t *testing.T, got answer) int {
	t.Helper()
	wantError(t, got, 429, "rate_limited")
	seconds, err := strconv.Atoi(got.header.Get("Retry-After"))
	if err != nil {
		t.Fatalf("Retry-After = %q, want a number", got.header.Get("Retry-After"))
	}
	return seconds
}

func TestRateLimit(t *testing.T) {
	a := newApp(t)
	a.exhaust(t, alice)

	// The 61st request, and every other kind of request, is refused.
	for _, r := range routes {
		if got := retryAfter(t, a.as(t, alice, r.method, r.path, r.body)); got < 1 || got > 60 {
			t.Errorf("%s %s: Retry-After = %d, want 1 to 60", r.method, r.path, got)
		}
	}
	if got := a.as(t, bob, "GET", "/v1/todos", ""); got.status != http.StatusOK {
		t.Errorf("another user: %d %s", got.status, got.raw)
	}

	// The window does not move when more requests come in.
	a.valkey.FastForward(30 * time.Second)
	if got := retryAfter(t, a.as(t, alice, "GET", "/v1/todos", "")); got < 1 || got > 30 {
		t.Errorf("Retry-After after 30 seconds = %d, want 1 to 30", got)
	}
	a.valkey.FastForward(30 * time.Second)
	if got := a.as(t, alice, "GET", "/v1/todos", ""); got.status != http.StatusOK {
		t.Errorf("after the window: %d %s", got.status, got.raw)
	}
}

func TestRateLimitCountersAreInValkey(t *testing.T) {
	first := newApp(t)
	first.exhaust(t, alice)
	second := newAppWithValkey(t, first.valkey.Addr())

	retryAfter(t, second.as(t, alice, "GET", "/v1/todos", ""))
}

func TestBadTokenDoesNotCount(t *testing.T) {
	a := newApp(t)
	for range 61 {
		a.send(t, "Bearer nonsense", "GET", "/v1/todos", "")
	}
	a.exhaust(t, alice)
}

func TestDocsAreNotLimited(t *testing.T) {
	a := newApp(t)
	a.exhaust(t, alice)
	for _, path := range []string{"/docs", "/openapi.yaml"} {
		if got := a.as(t, alice, "GET", path, ""); got.status != http.StatusOK {
			t.Errorf("%s: %d", path, got.status)
		}
	}
}

func TestValkeyDownAllowsRequestsAndWarns(t *testing.T) {
	a := newApp(t)
	a.valkey.Close()

	for i := range 61 {
		if got := a.as(t, alice, "GET", "/v1/todos", ""); got.status != http.StatusOK {
			t.Fatalf("request %d: %d %s", i+1, got.status, got.raw)
		}
	}
	if !strings.Contains(a.logs.String(), "warning=") || !strings.Contains(a.logs.String(), "Valkey") {
		t.Errorf("logs have no Valkey warning: %s", a.logs)
	}

	// The limit works again when Valkey is back.
	if err := a.valkey.Restart(); err != nil {
		t.Fatal(err)
	}
	// go-redis notices within a few seconds that it can connect again.
	deadline := time.Now().Add(10 * time.Second)
	for a.as(t, alice, "GET", "/v1/todos", "").status != http.StatusTooManyRequests {
		if time.Now().After(deadline) {
			t.Fatal("no limit after Valkey came back")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// silentServer accepts connections and never answers, like a stuck Valkey.
func silentServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var connections []net.Conn
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			connections = append(connections, connection)
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		<-done
		for _, connection := range connections {
			connection.Close()
		}
	})
	return listener.Addr().String()
}

func TestStuckValkeyDoesNotHangRequests(t *testing.T) {
	a := newAppWithValkey(t, silentServer(t))
	start := time.Now()

	got := a.as(t, alice, "GET", "/v1/todos", "")

	if got.status != http.StatusOK {
		t.Errorf("got %d %s", got.status, got.raw)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("request took %v", took)
	}
}

func wantHealth(t *testing.T, a app, status int, sqlite, valkey string) {
	t.Helper()
	got := a.send(t, "", "GET", "/health", "")
	overall := "ok"
	if status != http.StatusOK {
		overall = "unavailable"
	}
	want := map[string]any{"status": overall, "checks": map[string]any{"sqlite": sqlite, "valkey": valkey}}
	if got.status != status || !reflect.DeepEqual(got.object(t), want) {
		t.Errorf("got %d %s, want %d %v", got.status, got.raw, status, want)
	}
}

func TestHealth(t *testing.T) {
	a := newApp(t)
	// More than 60 times: /health needs no token and is not limited.
	for range 61 {
		wantHealth(t, a, 200, "ok", "ok")
	}
	a.valkey.Close()
	wantHealth(t, a, 503, "ok", "unavailable")
}

func TestHealthWithoutDatabase(t *testing.T) {
	a := newApp(t)
	a.store.Close()
	wantHealth(t, a, 503, "unavailable", "ok")
}

func TestHealthWithStuckValkey(t *testing.T) {
	a := newAppWithValkey(t, silentServer(t))
	wantHealth(t, a, 503, "ok", "unavailable")
}

func TestUnexpectedFailureIsInternalError(t *testing.T) {
	a := newApp(t)
	a.store.Close()

	got := a.as(t, alice, "GET", "/v1/todos", "")

	wantError(t, got, 500, "internal_error")
	if strings.Contains(got.raw, "database") {
		t.Errorf("the cause is shown to the client: %s", got.raw)
	}
	if !strings.Contains(a.logs.String(), "database is closed") {
		t.Errorf("the cause is not logged: %s", a.logs)
	}
}

func TestLogsShowRequestsButNoTokensOrBodies(t *testing.T) {
	a := newApp(t)
	header := bearer(t, alice)
	a.send(t, header, "POST", "/v1/todos", `{"title":"private title"}`)

	logs := a.logs.String()
	if !strings.Contains(logs, "method=POST path=/v1/todos status=201") {
		t.Errorf("no request log: %s", logs)
	}
	if strings.Contains(logs, strings.TrimPrefix(header, "Bearer ")) || strings.Contains(logs, "private title") {
		t.Errorf("logs show a token or a body: %s", logs)
	}
}

func TestEveryRouteNeedsAGoodToken(t *testing.T) {
	a := newApp(t)
	for _, r := range routes {
		for name, header := range map[string]string{"no header": "", "bad token": "Bearer nonsense"} {
			t.Run(r.method+" "+r.path+" "+name, func(t *testing.T) {
				wantError(t, a.send(t, header, r.method, r.path, r.body), 401, "unauthorized")
			})
		}
	}
}

// A path must not be able to add lines to the log.
func TestLogKeepsThePathOnOneLine(t *testing.T) {
	a := newApp(t)

	a.as(t, alice, "GET", "/v1/todos/x%0Amethod=FORGED", "")

	logs := a.logs.String()
	if strings.Contains(logs, "\nmethod=FORGED") {
		t.Errorf("the path made a new log line: %q", logs)
	}
	if !strings.Contains(logs, "method=GET path=/v1/todos/x%0Amethod=FORGED status=404") {
		t.Errorf("no request log with the escaped path: %q", logs)
	}
}

// Todos made in the same microsecond are ordered by id, so ids must grow.
func TestIDsGrowWithTime(t *testing.T) {
	a := newApp(t)
	last := ""
	for range 20 {
		id := a.create(t, alice, `{"title":"x"}`)["id"].(string)
		if id <= last {
			t.Fatalf("id %s is not after %s", id, last)
		}
		last = id
	}
}

// A client that goes away says nothing about Valkey.
func TestCancelledRequestDoesNotWarnAboutValkey(t *testing.T) {
	logs := &bytes.Buffer{}
	st, err := store.Open(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	limiter := store.NewLimiter(miniredis.RunT(t).Addr())
	t.Cleanup(func() { limiter.Close() })
	endpoints := endpoint.New(service.New(st), limiter, []byte(testSecret), log.New(logs, "", 0))
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(),
		httptransport.ContextKeyRequestAuthorization, bearer(t, alice)))
	cancel()

	_, err = endpoints.List(ctx, api.ListTodosParams{})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if strings.Contains(logs.String(), "warning=") {
		t.Errorf("warning for a cancelled request: %s", logs)
	}
}
