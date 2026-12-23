// Package service holds the rules for registering and logging in.
package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/gajendratandekar/fde-todo-app/services/auth/store"
)

// ErrEmailTaken means the email is already registered.
var ErrEmailTaken = store.ErrEmailTaken

// TokenLifetime is how long an access token is valid.
const TokenLifetime = time.Hour

// ErrInvalidCredentials means the email or password is wrong.
var ErrInvalidCredentials = errors.New("the email or password is wrong")

// ValidationError says what is wrong with a request.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

// A password is at least minPasswordChars characters and at most
// maxPasswordBytes bytes, the most that bcrypt reads.
const (
	minPasswordChars = 8
	maxPasswordBytes = 72
)

// maxEmailChars is the longest email that is accepted.
const maxEmailChars = 254

func checkEmailLength(email string) error {
	if utf8.RuneCountInString(email) > maxEmailChars {
		return ValidationError(fmt.Sprintf("email must be at most %d characters", maxEmailChars))
	}
	return nil
}

// Service registers users and logs them in.
type Service struct {
	store  *store.Store
	secret []byte
	// noUserHash is compared when the email is unknown, so that login takes
	// about as long as for a wrong password.
	noUserHash []byte
}

// New returns a Service that signs tokens with secret.
func New(st *store.Store, secret []byte) (*Service, error) {
	noUserHash, err := bcrypt.GenerateFromPassword([]byte("no such user"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	return &Service{store: st, secret: secret, noUserHash: noUserHash}, nil
}

// normalize makes "  Alice@Example.com " and "alice@example.com" the same.
func normalize(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Register creates an account.
func (s *Service) Register(ctx context.Context, email, password string) (store.User, error) {
	email = normalize(email)
	if err := checkEmailLength(email); err != nil {
		return store.User{}, err
	}
	// Only a plain address: "Alice <a@example.com>" parses but differs.
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		return store.User{}, ValidationError("email must be an address such as name@example.com")
	}
	if utf8.RuneCountInString(password) < minPasswordChars || len(password) > maxPasswordBytes {
		return store.User{}, ValidationError(fmt.Sprintf("password must be at least %d characters and at most %d bytes",
			minPasswordChars, maxPasswordBytes))
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return store.User{}, fmt.Errorf("hash password: %w", err)
	}
	user := store.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().UTC().Truncate(time.Second),
	}
	if err := s.store.CreateUser(ctx, user); err != nil {
		return store.User{}, err
	}
	return user, nil
}

// Login returns an access token for the user with this email and password.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	email = normalize(email)
	if email == "" || password == "" {
		return "", ValidationError("email and password are required")
	}
	if err := checkEmailLength(email); err != nil {
		return "", err
	}
	user, err := s.store.UserByEmail(ctx, email)
	hash := []byte(user.PasswordHash)
	if errors.Is(err, store.ErrNotFound) {
		hash = s.noUserHash
	} else if err != nil {
		return "", err
	}
	mismatch := bcrypt.CompareHashAndPassword(hash, []byte(password))
	// bcrypt ignores what follows byte 72, so a longer password is refused here.
	if err != nil || mismatch != nil || len(password) > maxPasswordBytes {
		return "", ErrInvalidCredentials
	}

	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   user.ID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TokenLifetime)),
	}).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return token, nil
}

// Health returns an error when the database cannot be reached.
func (s *Service) Health(ctx context.Context) error {
	return s.store.Ping(ctx)
}
