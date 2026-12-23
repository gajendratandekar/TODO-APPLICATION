// Package migrations creates and removes the tables of the auth database.
package migrations

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// files holds the SQL files inside the compiled program.
//
//go:embed *.sql
var files embed.FS

// New returns a migrator for the SQLite database file at dbPath.
// The caller must call Close on it to release the file.
func New(dbPath string) (*migrate.Migrate, error) {
	source, err := iofs.New(files, ".")
	if err != nil {
		return nil, fmt.Errorf("read migration files: %w", err)
	}

	// The file is opened here, not from a "sqlite://" URL, so that Windows
	// paths do not need URL escaping.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("prepare database: %w", err), db.Close())
	}

	return migrate.NewWithInstance("iofs", source, "sqlite", driver)
}
