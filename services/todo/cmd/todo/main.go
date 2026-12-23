// Command todo runs the todo service.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/golang-migrate/migrate/v4"

	"github.com/gajendratandekar/fde-todo-app/services/todo/endpoint"
	"github.com/gajendratandekar/fde-todo-app/services/todo/migrations"
	"github.com/gajendratandekar/fde-todo-app/services/todo/service"
	"github.com/gajendratandekar/fde-todo-app/services/todo/store"
	"github.com/gajendratandekar/fde-todo-app/services/todo/transport"
)

const minSecretChars = 32

// envOr returns the environment variable name, or else fallback.
func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	addr := envOr("TODO_ADDR", ":8082")

	handler, _, err := setup(log.Default())
	if err != nil {
		log.Fatalf("todo service cannot start: %v", err)
	}

	server := &http.Server{
		Addr:    addr,
		Handler: handler,
		// Stops a slow client from holding a connection open forever.
		ReadHeaderTimeout: 5 * time.Second,
		// The same for the whole request, so that a slow body is cut off too.
		ReadTimeout: 10 * time.Second,
	}

	log.Printf("todo service listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

// setup loads the secret, creates the tables and builds the HTTP handler. It
// does not need Valkey to be running. closeApp releases the database file and
// the Valkey connections. main does not call it, because the end of the program
// releases them.
func setup(logger *log.Logger) (handler http.Handler, closeApp func(), err error) {
	secret, err := loadSecret()
	if err != nil {
		return nil, nil, err
	}
	dbPath := envOr("TODO_DB", "todos.db")
	if err := migrateUp(dbPath); err != nil {
		return nil, nil, fmt.Errorf("create tables: %w", err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return nil, nil, err
	}
	limiter := store.NewLimiter(envOr("VALKEY_ADDR", "localhost:6379"))
	endpoints := endpoint.New(service.New(st), limiter, secret, logger)
	stopTracing := startTracing(logger)
	closeApp = func() {
		stopTracing()
		limiter.Close()
		st.Close()
	}
	return transport.NewHandler(endpoints, logger), closeApp, nil
}

func migrateUp(dbPath string) (err error) {
	m, err := migrations.New(dbPath)
	if err != nil {
		return err
	}
	defer func() {
		sourceErr, dbErr := m.Close()
		err = errors.Join(err, sourceErr, dbErr)
	}()
	// ErrNoChange means the tables already exist.
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

// loadSecret returns JWT_SECRET from the environment, or else from the .env
// file in the project root. Errors never contain the secret.
func loadSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		var err error
		if secret, err = secretFromEnvFile(); err != nil {
			return nil, fmt.Errorf("read JWT_SECRET: %w", err)
		}
	}
	// A space or "#" usually means a comment or a typing mistake in .env.
	if utf8.RuneCountInString(secret) < minSecretChars ||
		strings.ContainsFunc(secret, func(r rune) bool { return r == '#' || unicode.IsSpace(r) }) {
		return nil, fmt.Errorf("JWT_SECRET must be set to at least %d characters with no spaces or #, "+
			"in the environment or in the .env file at the project root", minSecretChars)
	}
	return []byte(secret), nil
}

// secretFromEnvFile looks upwards from the current folder for the project root,
// the folder that contains .git, and reads the secret from its .env file. It
// returns "" when there is no project root or no .env file.
func secretFromEnvFile() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		_, err := os.Stat(filepath.Join(dir, ".git"))
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
	content, err := os.ReadFile(filepath.Join(dir, ".env"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return secretFrom(string(content)), nil
}

// secretFrom returns the value of the JWT_SECRET line of a .env file, or "".
func secretFrom(content string) string {
	// Some Windows editors start a file with an invisible byte order mark.
	for line := range strings.Lines(strings.TrimPrefix(content, "\ufeff")) {
		name, value, found := strings.Cut(line, "=")
		if found && strings.TrimSpace(name) == "JWT_SECRET" {
			return strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return ""
}
