// Package store saves and reads data in SQLite and Valkey.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" database driver
)

// timeLayout always has six decimal places, so that the text order of two times
// is also their order in time.
const timeLayout = "2006-01-02T15:04:05.000000Z"

// Todo is one row of the todos table.
type Todo struct {
	ID          string
	UserID      string
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Store reads and writes the todos table.
type Store struct {
	db *sql.DB
}

// Open opens the SQLite database file at path. The tables must already exist.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// SQLite allows one writer at a time. One connection makes requests wait
	// for each other instead of failing with "database is locked".
	db.SetMaxOpenConns(1)
	return &Store{db: db}, nil
}

// Close releases the database file.
func (s *Store) Close() error {
	return s.db.Close()
}

// Create saves a new todo.
func (s *Store) Create(ctx context.Context, t Todo) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO todos (id, user_id, title, description, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.UserID, t.Title, t.Description, t.Status,
		t.CreatedAt.Format(timeLayout), t.UpdatedAt.Format(timeLayout))
	if err != nil {
		return fmt.Errorf("insert todo: %w", err)
	}
	return nil
}

// ErrNotFound means the user has no todo with this id.
var ErrNotFound = errors.New("you have no todo with this id")

// columns are read by scan, in this order.
const columns = `id, user_id, title, description, status, created_at, updated_at`

// scan reads one row of columns.
func scan(row interface{ Scan(...any) error }) (Todo, error) {
	var t Todo
	var created, updated string
	err := row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrNotFound
	}
	if err != nil {
		return Todo{}, fmt.Errorf("read todo: %w", err)
	}
	if t.CreatedAt, err = time.Parse(timeLayout, created); err != nil {
		return Todo{}, fmt.Errorf("read created_at: %w", err)
	}
	if t.UpdatedAt, err = time.Parse(timeLayout, updated); err != nil {
		return Todo{}, fmt.Errorf("read updated_at: %w", err)
	}
	return t, nil
}

// Get returns the todo with this id if it belongs to userID, or else ErrNotFound.
func (s *Store) Get(ctx context.Context, userID, id string) (Todo, error) {
	return scan(s.db.QueryRowContext(ctx,
		`SELECT `+columns+` FROM todos WHERE id = ? AND user_id = ?`, id, userID))
}

// List returns a page of userID's todos, newest first. An empty status means
// every status.
func (s *Store) List(ctx context.Context, userID, status string, limit, offset int) ([]Todo, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+columns+` FROM todos
		 WHERE user_id = ? AND (? = '' OR status = ?)
		 ORDER BY created_at DESC, id DESC
		 LIMIT ? OFFSET ?`,
		userID, status, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	defer rows.Close()
	// Not nil, so that no todos is [] in JSON and not null.
	todos := []Todo{}
	for rows.Next() {
		t, err := scan(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	return todos, nil
}

// Change holds the new values of a todo. A nil field stays as it is.
type Change struct {
	Title       *string
	Description *string
	Status      *string
}

// Update changes the todo with this id if it belongs to userID, and returns it,
// or else ErrNotFound.
func (s *Store) Update(ctx context.Context, userID, id string, c Change, updatedAt time.Time) (Todo, error) {
	return scan(s.db.QueryRowContext(ctx,
		`UPDATE todos SET title = COALESCE(?, title), description = COALESCE(?, description),
		        status = COALESCE(?, status), updated_at = ?
		 WHERE id = ? AND user_id = ?
		 RETURNING `+columns,
		c.Title, c.Description, c.Status, updatedAt.Format(timeLayout), id, userID))
}

// Delete removes the todo with this id if it belongs to userID, or else returns
// ErrNotFound.
func (s *Store) Delete(ctx context.Context, userID, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Ping reports whether the todos table can be read.
func (s *Store) Ping(ctx context.Context) error {
	// db.PingContext does not touch the file, so a real query is used.
	_, err := s.db.ExecContext(ctx, `SELECT 1 FROM todos LIMIT 1`)
	return err
}
