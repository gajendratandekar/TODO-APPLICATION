package migrations_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gajendratandekar/fde-todo-app/services/todo/migrations"
)

func TestUpDownUpAgain(t *testing.T) {
	m, err := migrations.New(filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// Close before t.TempDir is removed: Windows cannot delete an open file.
	t.Cleanup(func() { m.Close() })

	if err := m.Up(); err != nil {
		t.Fatalf("first up: %v", err)
	}
	if err := m.Down(); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

func TestUnknownStatusIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.db")
	m, err := migrations.New(path)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { m.Close() })
	if err := m.Up(); err != nil {
		t.Fatalf("up: %v", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`INSERT INTO todos (id, user_id, title, status, created_at, updated_at)
		VALUES ('t1', 'u1', 'Buy milk', 'done', '2026-12-23T11:00:00Z', '2026-12-23T11:00:00Z')`)
	// Any other error, such as a missing column, must not make this test pass.
	if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("insert with status 'done': got error %v, want a CHECK constraint failure", err)
	}
}
