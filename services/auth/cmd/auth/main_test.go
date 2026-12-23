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

	"github.com/golang-jwt/jwt/v5"
)

const (
	secretA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" // 32 characters, the minimum
	secretB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// inTempProject moves the test into <temp>/services/auth, so that no real .env
// file is read and no real database is written. It returns <temp>.
func inTempProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "services", "auth")
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("JWT_SECRET", "")
	t.Setenv("AUTH_DB", "")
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

func post(t *testing.T, url, path string) (int, string) {
	t.Helper()
	response, err := http.Post(url+path, "application/json",
		strings.NewReader(`{"email":"bob@example.com","password":"password123"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(body)
}

// signedWith reports whether logging in gives a token signed with secret.
func signedWith(t *testing.T, url, secret string) bool {
	t.Helper()
	post(t, url, "/v1/auth/register")
	status, body := post(t, url, "/v1/auth/login")
	if status != http.StatusOK {
		t.Fatalf("login: %d %s", status, body)
	}
	_, after, _ := strings.Cut(body, `"access_token":"`)
	token, _, _ := strings.Cut(after, `"`)
	_, err := jwt.Parse(token, func(*jwt.Token) (any, error) { return []byte(secret), nil })
	return err == nil
}

func TestSecondStartOnTheSameDatabaseKeepsUsers(t *testing.T) {
	inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)

	url, stop := start(t)
	if status, body := post(t, url, "/v1/auth/register"); status != http.StatusCreated {
		t.Fatalf("register: %d %s", status, body)
	}
	stop()
	url, _ = start(t)

	if status, body := post(t, url, "/v1/auth/login"); status != http.StatusOK {
		t.Errorf("login after restart: %d %s", status, body)
	}
	if _, err := os.Stat("auth.db"); err != nil {
		t.Errorf("auth.db is not in the start folder: %v", err)
	}
}

func TestAUTH_DBChangesTheDatabaseFile(t *testing.T) {
	root := inTempProject(t)
	t.Setenv("JWT_SECRET", secretA)
	path := filepath.Join(root, "other.db")
	t.Setenv("AUTH_DB", path)

	start(t)

	if _, err := os.Stat(path); err != nil {
		t.Errorf("no database at AUTH_DB: %v", err)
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

			if !signedWith(t, url, c.want) {
				t.Error("the token is not signed with the expected secret")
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

	if !signedWith(t, url, secretB) {
		t.Error("the token is not signed with the expected secret")
	}
}
