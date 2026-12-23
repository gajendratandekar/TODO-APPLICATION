// Package service holds the rules for todos.
package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/gajendratandekar/fde-todo-app/services/todo/store"
)

// Service manages the todos of logged-in users.
type Service struct {
	store *store.Store
}

// New returns a Service that keeps todos in st.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// now is the current time as it is stored: UTC with microseconds.
func now() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}

// ValidationError says what is wrong with a request.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

// The longest title and description, counted in characters.
const (
	maxTitleChars       = 200
	maxDescriptionChars = 2000
)

// cleanTitle removes the spaces around title and checks what is left.
func cleanTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if n := utf8.RuneCountInString(title); n < 1 || n > maxTitleChars {
		return "", ValidationError(fmt.Sprintf("title must be 1 to %d characters", maxTitleChars))
	}
	return title, nil
}

func checkDescription(description string) error {
	if utf8.RuneCountInString(description) > maxDescriptionChars {
		return ValidationError(fmt.Sprintf("description must be at most %d characters", maxDescriptionChars))
	}
	return nil
}

// Create saves a new todo of userID. A nil status means pending.
func (s *Service) Create(ctx context.Context, userID, title, description string, status *string) (store.Todo, error) {
	title, err := cleanTitle(title)
	if err != nil {
		return store.Todo{}, err
	}
	if err := checkDescription(description); err != nil {
		return store.Todo{}, err
	}
	if status != nil && *status != "pending" && *status != "in_progress" {
		return store.Todo{}, ValidationError("status of a new todo must be pending or in_progress")
	}
	created := now()
	// Version 7 ids grow with time, which orders todos made in the same instant.
	id, err := uuid.NewV7()
	if err != nil {
		return store.Todo{}, fmt.Errorf("make id: %w", err)
	}
	todo := store.Todo{
		ID:          id.String(),
		UserID:      userID,
		Title:       title,
		Description: description,
		Status:      "pending",
		CreatedAt:   created,
		UpdatedAt:   created,
	}
	if status != nil {
		todo.Status = *status
	}
	if err := s.store.Create(ctx, todo); err != nil {
		return store.Todo{}, err
	}
	return todo, nil
}

// ErrNotFound means the user has no todo with this id.
var ErrNotFound = store.ErrNotFound

// Get returns one todo of userID.
func (s *Service) Get(ctx context.Context, userID, id string) (store.Todo, error) {
	return s.store.Get(ctx, userID, id)
}

// The page size of a list.
const (
	defaultLimit = 20
	maxLimit     = 100
)

// validStatus reports whether a todo can have this status.
func validStatus(status string) bool {
	return status == "pending" || status == "in_progress" || status == "completed"
}

// List returns a page of userID's todos, newest first. A nil argument means it
// was not asked for.
func (s *Service) List(ctx context.Context, userID string, status *string, limit, offset *int) ([]store.Todo, error) {
	filter, size, skip := "", defaultLimit, 0
	if status != nil {
		if !validStatus(*status) {
			return nil, ValidationError("status must be pending, in_progress or completed")
		}
		filter = *status
	}
	if limit != nil {
		size = *limit
	}
	if size < 1 || size > maxLimit {
		return nil, ValidationError(fmt.Sprintf("limit must be 1 to %d", maxLimit))
	}
	if offset != nil {
		skip = *offset
	}
	if skip < 0 {
		return nil, ValidationError("offset must be 0 or more")
	}
	return s.store.List(ctx, userID, filter, size, skip)
}

// Update changes the given fields of one todo of userID.
func (s *Service) Update(ctx context.Context, userID, id string, c store.Change) (store.Todo, error) {
	if c == (store.Change{}) {
		return store.Todo{}, ValidationError("send a title, description or status to change")
	}
	if c.Title != nil {
		title, err := cleanTitle(*c.Title)
		if err != nil {
			return store.Todo{}, err
		}
		c.Title = &title
	}
	if c.Description != nil {
		if err := checkDescription(*c.Description); err != nil {
			return store.Todo{}, err
		}
	}
	if c.Status != nil && !validStatus(*c.Status) {
		return store.Todo{}, ValidationError("status must be pending, in_progress or completed")
	}
	return s.store.Update(ctx, userID, id, c, now())
}

// Delete removes one todo of userID.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.store.Delete(ctx, userID, id)
}

// Health returns an error when the database cannot be reached.
func (s *Service) Health(ctx context.Context) error {
	return s.store.Ping(ctx)
}
