package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/golang-jwt/jwt/v5"
)

const (
	secretA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" // 32 characters, the minimum
	secretB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// inTempProject moves the test into <temp>/services/todo, so that no real .env
// file is read and no real database is written. It returns <temp>.
func inTempProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "services", "todo")
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("JWT_SECRET", "")
	t.Setenv("TODO_DB", "")
	t.Setenv("VALKEY_ADDR", miniredis.RunT(t).Addr())
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	return root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// start runs the startup steps of the program and serves the result.
func start(t *testing.T) (url string, stop func()) {
	t.Helper()
	handler, closeApp, err := setup(log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	server := httptest.NewServer(handler)
	stop = func() {
		server.Close()
		closeApp()
	}
	t.Cleanup(stop)
	return server.URL, stop
}

// request sends one request with a token signed with secret.
func request(t *testing.T, method, url, secret, body string) (int, string) {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "u1", "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(answer)
}

// accepts reports whether the service accepts a token signed with secret.
func accepts(t *testing.T, url, secret string) bool {
	t.Helper()
	status, _ := request(t, "GET", url+"/v1/todos", secret, "")
	return status == http.StatusOK
}

func TestSecondStartOnTheSameDatabaseKeepsTodos(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)

	url, stop := start(t)
	if status, body := request(t, "POST", url+"/v1/todos", secretA, `{"title":"Buy milk"}`); status != http.StatusCreated {
		t.Fatalf("create: %d %s", status, body)
	}
	stop()
	url, _ = start(t)

	if _, body := request(t, "GET", url+"/v1/todos", secretA, ""); !strings.Contains(body, "Buy milk") {
		t.Errorf("list after restart: %s", body)
	}
	if _, err := os.Stat("todos.db"); err != nil {
		t.Errorf("todos.db is not in the start folder: %v", err)
	}
}

func TestTODO_DBChangesTheDatabaseFile(t *testing.T) {
	root := inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	path := filepath.Join(root, "other.db")
	t.Setenv("TODO_DB", path)

	start(t)

	if _, err := os.Stat(path); err != nil {
		t.Errorf("no database at TODO_DB: %v", err)
	}
}

func TestStartsWithValkeyOff(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	off := miniredis.RunT(t)
	t.Setenv("VALKEY_ADDR", off.Addr())
	off.Close()

	url, _ := start(t)

	if !accepts(t, url, secretA) {
		t.Error("requests are refused while Valkey is off")
	}
	if status, _ := request(t, "GET", url+"/health", secretA, ""); status != http.StatusServiceUnavailable {
		t.Errorf("health = %d, want 503", status)
	}
}

func TestSecretIsReadFromTheRightPlace(t *testing.T) {
	cases := map[string]struct {
		env, here, root string
		want            string
	}{
		"environment":                {env: secretA, root: "JWT_SECRET=" + secretB, want: secretA},
		".env at the project root":   {root: "# shared\nOTHER=1\nJWT_SECRET=" + secretB + "\n", want: secretB},
		".env elsewhere is not read": {here: "JWT_SECRET=" + secretA, root: "JWT_SECRET=" + secretB, want: secretB},
		"quotes, spaces, CRLF":       {root: "JWT_SECRET = \"" + secretB + "\"\r\n", want: secretB},
		"byte order mark":            {root: "\ufeffJWT_SECRET=" + secretB, want: secretB},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			root := inTempProject(t)
			t.Setenv("JWT_SECRET", c.env)
			if c.here != "" {
				writeFile(t, ".env", c.here)
			}
			writeFile(t, filepath.Join(root, ".env"), c.root)

			url, _ := start(t)

			if !accepts(t, url, c.want) {
				t.Error("a token signed with the expected secret is refused")
			}
		})
	}
}

func TestStartFailsWithoutAValidSecret(t *testing.T) {
	short := strings.Repeat("s", 31)
	cases := map[string]struct{ env, file string }{
		"no secret anywhere":                     {},
		"short in environment, good one in .env": {env: short, file: "JWT_SECRET=" + secretA},
		"short in .env":                          {file: "JWT_SECRET=" + short},
		"empty in .env":                          {file: "JWT_SECRET="},
		"space inside":                           {env: secretA + " x"},
		"tab inside":                             {env: secretA + "\tx"},
		"newline at the end":                     {env: secretA + "\n"},
		"hash inside":                            {env: secretA + "#x"},
		"comment after value":                    {file: "JWT_SECRET=" + secretA + " # note"},
		"comment, no space":                      {file: "JWT_SECRET=" + secretA + "#note"},
		"quoted with a space":                    {file: `JWT_SECRET="` + secretA + ` x"`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			root := inTempProject(t)
			t.Setenv("JWT_SECRET", c.env)
			if c.file != "" {
				writeFile(t, filepath.Join(root, ".env"), c.file)
			}

			_, _, err := setup(log.New(io.Discard, "", 0))

			if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
				t.Fatalf("error = %v, want one that names JWT_SECRET", err)
			}
			if strings.Contains(err.Error(), short) || strings.Contains(err.Error(), secretA) {
				t.Errorf("error shows the secret: %v", err)
			}
		})
	}
}

func TestEnvFileOutsideTheProjectRootIsIgnored(t *testing.T) {
	for _, path := range []string{".env", "../.env"} {
		t.Run(path, func(t *testing.T) {
			inTempProject(t)
			writeFile(t, path, "JWT_SECRET="+secretA)

			_, _, err := setup(log.New(io.Discard, "", 0))

			if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
				t.Fatalf("error = %v, want one that names JWT_SECRET", err)
			}
		})
	}
}

func TestEnvFileIsFoundWhenStartedAtTheProjectRoot(t *testing.T) {
	root := inTempProject(t)
	writeFile(t, filepath.Join(root, ".env"), "JWT_SECRET="+secretB)
	t.Chdir(root)

	url, _ := start(t)

	if !accepts(t, url, secretB) {
		t.Error("a token signed with the expected secret is refused")
	}
}
