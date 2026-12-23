package transport_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/gajendratandekar/fde-todo-app/services/auth/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/auth/migrations"
	"github.com/gajendratandekar/fde-todo-app/services/auth/service"
	"github.com/gajendratandekar/fde-todo-app/services/auth/store"
	"github.com/gajendratandekar/fde-todo-app/services/auth/transport"
)

const testSecret = "test-secret-that-is-32-chars-long"

// app is a running auth service with a real database file in a temp folder.
type app struct {
	url    string
	dbPath string
	store  *store.Store
	logs   *bytes.Buffer
}

func newApp(t *testing.T) app {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "auth.db")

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

	logs := &bytes.Buffer{}
	logger := log.New(logs, "", 0)
	svc, err := service.New(st, []byte(testSecret))
	if err != nil {
		t.Fatalf("service: %v", err)
	}
	endpoints := endpoint.New(svc, logger)
	server := httptest.NewServer(transport.NewHandler(endpoints, logger))
	t.Cleanup(server.Close)

	return app{url: server.URL, dbPath: dbPath, store: st, logs: logs}
}

// post sends body as JSON and returns the status and the decoded answer.
func (a app) post(t *testing.T, path, body string) (int, map[string]any) {
	t.Helper()
	response, err := http.Post(a.url+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return decode(t, response)
}

func decode(t *testing.T, response *http.Response) (int, map[string]any) {
	t.Helper()
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("body is not JSON: %q", raw)
	}
	return response.StatusCode, out
}

func TestRegisterNewUser(t *testing.T) {
	a := newApp(t)

	status, body := a.post(t, "/v1/auth/register", `{"email":"alice@example.com","password":"password123"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body %v", status, body)
	}
	if id, _ := body["id"].(string); len(id) != 36 {
		t.Errorf("id = %v, want a UUID", body["id"])
	}
	if body["email"] != "alice@example.com" {
		t.Errorf("email = %v", body["email"])
	}
	created, _ := body["created_at"].(string)
	if _, err := time.Parse(time.RFC3339, created); err != nil {
		t.Errorf("created_at = %v, want an RFC 3339 time", body["created_at"])
	}
	// Nothing else, so no password and no hash.
	if len(body) != 3 {
		t.Errorf("fields = %v, want only id, email, created_at", body)
	}
}

// wantError checks for the error shape of openapi.yaml with the given code.
func wantError(t *testing.T, status int, body map[string]any, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus {
		t.Errorf("status = %d, want %d, body %v", status, wantStatus, body)
	}
	detail, _ := body["error"].(map[string]any)
	if len(body) != 1 || len(detail) != 2 || detail["code"] != wantCode || detail["message"] == "" {
		t.Errorf("body = %v, want only error.code %q and error.message", body, wantCode)
	}
}

// register creates an account that a test needs before it starts.
func (a app) register(t *testing.T, email, password string) map[string]any {
	t.Helper()
	request, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	status, body := a.post(t, "/v1/auth/register", string(request))
	if status != http.StatusCreated {
		t.Fatalf("register %q: status = %d, body %v", email, status, body)
	}
	return body
}

func TestRegisterWithUsedEmail(t *testing.T) {
	a := newApp(t)
	a.register(t, "alice@example.com", "password123")

	status, body := a.post(t, "/v1/auth/register", `{"email":"alice@example.com","password":"password123"}`)

	wantError(t, status, body, http.StatusConflict, "email_already_exists")
}

func TestRegisterWithBadInput(t *testing.T) {
	a := newApp(t)
	body := func(email, password string) string {
		return `{"email":"` + email + `","password":"` + password + `"}`
	}
	cases := map[string]string{
		"feature example":         body("not-an-email", "123"),
		"invalid email":           body("not-an-email", "password123"),
		"name with address":       body("Alice <alice@example.com>", "password123"),
		"missing email":           `{"password":"password123"}`,
		"blank email":             body("   ", "password123"),
		"missing password":        `{"email":"a@example.com"}`,
		"7 characters":            body("a@example.com", "1234567"),
		"7 characters, 14 bytes":  body("a@example.com", strings.Repeat("é", 7)),
		"73 bytes":                body("a@example.com", strings.Repeat("a", 73)),
		"37 characters, 74 bytes": body("a@example.com", strings.Repeat("é", 37)),
		"empty body":              ``,
		"not JSON":                `email=a@example.com`,
		"text after the JSON":     body("a@example.com", "password123") + `x`,
		"over 1 MB":               body("a@example.com", "password123") + strings.Repeat(" ", 1<<20),
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			status, answer := a.post(t, "/v1/auth/register", request)

			wantError(t, status, answer, http.StatusBadRequest, "validation_error")
		})
	}
}

func TestRegisterAcceptsPasswordLimits(t *testing.T) {
	a := newApp(t)

	a.register(t, "min@example.com", "12345678")
	a.register(t, "max@example.com", strings.Repeat("a", 72))
	a.register(t, "multibyte@example.com", strings.Repeat("é", 36)) // 72 bytes
}

func TestEmailSpacesAndCapitalsAreIgnored(t *testing.T) {
	a := newApp(t)

	user := a.register(t, "  Alice@Example.COM ", "password123")
	a.register(t, "Émile@example.com", "password123")

	if user["email"] != "alice@example.com" {
		t.Errorf("email = %v, want alice@example.com", user["email"])
	}
	// The database alone only ignores capitals for the letters A to Z.
	for _, same := range []string{"alice@example.com", "ALICE@EXAMPLE.COM", "émile@example.com"} {
		status, body := a.post(t, "/v1/auth/register", `{"email":"`+same+`","password":"password123"}`)
		wantError(t, status, body, http.StatusConflict, "email_already_exists")
	}
}

func TestLoginGivesTokenForOneHour(t *testing.T) {
	a := newApp(t)
	user := a.register(t, "bob@example.com", "password123")
	before := time.Now().Add(-time.Second)

	status, body := a.post(t, "/v1/auth/login", `{"email":" Bob@Example.COM ","password":"password123"}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200, body %v", status, body)
	}
	if body["token_type"] != "Bearer" || body["expires_in"] != 3600.0 || len(body) != 3 {
		t.Errorf("body = %v, want access_token, token_type Bearer, expires_in 3600", body)
	}
	raw, _ := body["access_token"].(string)
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(raw, claims,
		func(*jwt.Token) (any, error) { return []byte(testSecret), nil },
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		t.Fatalf("token %q: %v", raw, err)
	}
	if len(claims) != 3 || claims["sub"] != user["id"] {
		t.Errorf("claims = %v, want only sub (the user id), iat and exp", claims)
	}
	issued, _ := claims["iat"].(float64)
	expires, _ := claims["exp"].(float64)
	if int64(issued) < before.Unix() || int64(issued) > time.Now().Unix() {
		t.Errorf("iat = %v, want now", claims["iat"])
	}
	if expires-issued != 3600 {
		t.Errorf("exp - iat = %v seconds, want 3600", expires-issued)
	}
}

func TestLoginWithWrongCredentials(t *testing.T) {
	a := newApp(t)
	longest := strings.Repeat("a", 72)
	a.register(t, "bob@example.com", "password123")
	a.register(t, "long@example.com", longest)

	cases := map[string]string{
		"wrong password": `{"email":"bob@example.com","password":"wrongpassword"}`,
		"unknown email":  `{"email":"nobody@example.com","password":"password123"}`,
		"not an email":   `{"email":"bob","password":"password123"}`,
		// bcrypt compares only the first 72 bytes, which are correct here.
		"too long password": `{"email":"long@example.com","password":"` + longest + `x"}`,
	}
	var first map[string]any
	for name, request := range cases {
		status, body := a.post(t, "/v1/auth/login", request)
		t.Log(name)
		wantError(t, status, body, http.StatusUnauthorized, "invalid_credentials")
		if first == nil {
			first = body
		}
		// The same answer every time, so it does not show which emails exist.
		if !reflect.DeepEqual(body, first) {
			t.Errorf("%s: body = %v, differs from %v", name, body, first)
		}
	}
}

func TestUnknownEmailTakesAsLongAsWrongPassword(t *testing.T) {
	a := newApp(t)
	a.register(t, "bob@example.com", "password123")
	fastest := func(email string) time.Duration {
		best := time.Hour
		for range 3 {
			start := time.Now()
			a.post(t, "/v1/auth/login", `{"email":"`+email+`","password":"wrongpassword"}`)
			best = min(best, time.Since(start))
		}
		return best
	}

	wrong, unknown := fastest("bob@example.com"), fastest("nobody@example.com")

	// Without the extra bcrypt work an unknown email answers many times faster.
	if unknown < wrong/2 {
		t.Errorf("unknown email took %v, wrong password %v", unknown, wrong)
	}
}

func TestLoginWithMissingFields(t *testing.T) {
	a := newApp(t)
	cases := map[string]string{
		"missing email":    `{"password":"password123"}`,
		"blank email":      `{"email":"  ","password":"password123"}`,
		"missing password": `{"email":"bob@example.com"}`,
		"empty object":     `{}`,
		"not JSON":         `bob`,
	}
	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			status, body := a.post(t, "/v1/auth/login", request)

			wantError(t, status, body, http.StatusBadRequest, "validation_error")
		})
	}
}

func (a app) health(t *testing.T) (int, map[string]any) {
	t.Helper()
	response, err := http.Get(a.url + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	return decode(t, response)
}

func TestHealth(t *testing.T) {
	a := newApp(t)

	status, body := a.health(t)
	want := map[string]any{"status": "ok", "checks": map[string]any{"sqlite": "ok"}}
	if status != http.StatusOK || !reflect.DeepEqual(body, want) {
		t.Errorf("got %d %v, want 200 %v", status, body, want)
	}

	// A closed database stands for one that cannot be reached.
	a.store.Close()

	status, body = a.health(t)
	want = map[string]any{"status": "unavailable", "checks": map[string]any{"sqlite": "unavailable"}}
	if status != http.StatusServiceUnavailable || !reflect.DeepEqual(body, want) {
		t.Errorf("got %d %v, want 503 %v", status, body, want)
	}
}

func TestLogShowsRequestsButNoSecrets(t *testing.T) {
	a := newApp(t)
	const password = "very-secret-password"
	a.register(t, "bob@example.com", password)
	_, login := a.post(t, "/v1/auth/login", `{"email":"bob@example.com","password":"`+password+`"}`)
	a.post(t, "/v1/auth/login", `{"email":"bob@example.com","password":"`+password+`-wrong"}`)
	a.post(t, "/v1/auth/register", `{"password":"`+password)
	token, _ := login["access_token"].(string)
	if token == "" {
		t.Fatalf("no token in %v", login)
	}

	logs := a.logs.String()

	for _, line := range []string{
		"method=POST path=/v1/auth/register status=201",
		"method=POST path=/v1/auth/login status=200",
		"method=POST path=/v1/auth/login status=401",
		"method=POST path=/v1/auth/register status=400",
	} {
		if !strings.Contains(logs, line) {
			t.Errorf("log has no line %q:\n%s", line, logs)
		}
	}
	// "$2a$" starts every bcrypt hash.
	for _, secret := range []string{password, "$2a$", token, testSecret} {
		if strings.Contains(logs, secret) {
			t.Errorf("log contains %q:\n%s", secret, logs)
		}
	}
}

func TestUnexpectedFailureIsNotDescribedToTheClient(t *testing.T) {
	a := newApp(t)
	a.store.Close()

	for _, path := range []string{"/v1/auth/register", "/v1/auth/login"} {
		status, body := a.post(t, path, `{"email":"bob@example.com","password":"password123"}`)

		wantError(t, status, body, http.StatusInternalServerError, "internal_error")
		if detail, _ := body["error"].(map[string]any); detail["message"] != "something went wrong" {
			t.Errorf("message = %v", detail["message"])
		}
	}
	// The cause is in the log, for the developer.
	if logs := a.logs.String(); !strings.Contains(logs, "database is closed") {
		t.Errorf("log does not say why:\n%s", logs)
	}
}

// US-01 is about what is stored, which HTTP cannot show, so the file is read.
func TestPasswordIsStoredAsBcryptHash(t *testing.T) {
	a := newApp(t)
	a.register(t, "bob@example.com", "password123")
	db, err := sql.Open("sqlite", a.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	var hash string
	if err := db.QueryRow(`SELECT password_hash FROM users`).Scan(&hash); err != nil {
		t.Fatal(err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("password123")); err != nil {
		t.Errorf("stored value is not a bcrypt hash of the password: %v", err)
	}
	if cost, _ := bcrypt.Cost([]byte(hash)); cost != bcrypt.DefaultCost {
		t.Errorf("cost = %d, want %d", cost, bcrypt.DefaultCost)
	}
}

func TestSameEmailAtTheSameTime(t *testing.T) {
	a := newApp(t)
	statuses := make(chan int)
	for range 10 {
		go func() {
			response, err := http.Post(a.url+"/v1/auth/register", "application/json",
				strings.NewReader(`{"email":"bob@example.com","password":"password123"}`))
			if err != nil {
				statuses <- 0
				return
			}
			response.Body.Close()
			statuses <- response.StatusCode
		}()
	}

	count := map[int]int{}
	for range 10 {
		count[<-statuses]++
	}

	if count[http.StatusCreated] != 1 || count[http.StatusConflict] != 9 {
		t.Errorf("statuses = %v, want one 201 and nine 409", count)
	}
}

func TestEmailLengthLimit(t *testing.T) {
	a := newApp(t)
	// "@example.com" is 12 characters.
	longest := strings.Repeat("a", 242) + "@example.com"
	a.register(t, "  "+longest+"  ", "password123")

	for _, path := range []string{"/v1/auth/register", "/v1/auth/login"} {
		status, body := a.post(t, path, `{"email":"a`+longest+`","password":"password123"}`)

		wantError(t, status, body, http.StatusBadRequest, "validation_error")
	}
}
