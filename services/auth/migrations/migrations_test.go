package migrations_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gajendratandekar/fde-todo-app/services/auth/migrations"
)

func TestUpDownUp(t *testing.T) {
	m, err := migrations.New(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// Close before the temp folder is removed; Windows cannot delete an open file.
	t.Cleanup(func() { m.Close() })

	if err := m.Up(); err != nil {
		t.Fatalf("first up: %v", err)
	}
	if err := m.Down(); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("second up: %v", err)
	}
}

func TestSecondUserWithSameEmailIsRefused(t *testing.T) {
	cases := map[string]string{
		"same email":         "sara@example.com",
		"different capitals": "Sara@Example.COM",
	}
	for name, secondEmail := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "auth.db")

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

			const insert = `INSERT INTO users (id, email, password_hash, created_at)
				VALUES (?, ?, 'hash', '2026-12-23T11:00:00Z')`

			if _, err := db.Exec(insert, "id-1", "sara@example.com"); err != nil {
				t.Fatalf("first user: %v", err)
			}
			_, err = db.Exec(insert, "id-2", secondEmail)
			if err == nil || !strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
				t.Fatalf("second user %q: got error %v, want a unique email error", secondEmail, err)
			}
		})
	}
}
