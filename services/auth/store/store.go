// Package store saves and reads users in the SQLite database.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite" // also registers the "sqlite" database driver
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrEmailTaken means the email is already registered.
var ErrEmailTaken = errors.New("email is already registered")

// ErrNotFound means there is no such user.
var ErrNotFound = errors.New("user not found")

// User is one row of the users table.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Store reads and writes the users table.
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

// CreateUser saves a new user.
func (s *Store) CreateUser(ctx context.Context, u User) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at) VALUES (?, ?, ?, ?)`,
		u.ID, u.Email, u.PasswordHash, u.CreatedAt.Format(time.RFC3339))
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

// UserByEmail returns the user with this email, or ErrNotFound.
func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	// Only what login needs is read.
	u := User{Email: email}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, password_hash FROM users WHERE email = ?`, email).
		Scan(&u.ID, &u.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("select user: %w", err)
	}
	return u, nil
}

// Ping reports whether the users table can be read.
func (s *Store) Ping(ctx context.Context) error {
	// db.PingContext does not touch the file, so a real query is used.
	_, err := s.db.ExecContext(ctx, `SELECT 1 FROM users LIMIT 1`)
	return err
}
