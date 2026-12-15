package storage

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver for database/sql, which goose uses
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/Latiftanga/school/internal/storage/migrations"
)

// Migrator applies the embedded schema migrations (internal/storage/migrations)
// using goose. It must connect with the admin role, which owns the tables.
type Migrator struct {
	db       *sql.DB
	provider *goose.Provider
}

// MigrationState describes one migration and whether it has been applied.
type MigrationState struct {
	Version int64
	File    string
	Applied bool
}

// NewMigrator connects to the database at adminDatabaseURL and prepares the
// migrations. The caller must call Close when finished.
func NewMigrator(adminDatabaseURL string) (*Migrator, error) {
	db, err := sql.Open("pgx", adminDatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("opening database for migrations: %w", err)
	}

	// The session locker takes a PostgreSQL advisory lock while migrating, so
	// two app instances starting at once cannot apply the same migration twice.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("creating migration lock: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS,
		goose.WithSessionLocker(locker))
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("loading migrations: %w", err)
	}
	return &Migrator{db: db, provider: provider}, nil
}

// Up applies every migration not yet applied, in order, and returns the file
// names it applied (empty if the database was already up to date).
func (m *Migrator) Up(ctx context.Context) ([]string, error) {
	results, err := m.provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("applying migrations: %w", err)
	}
	applied := make([]string, len(results))
	for i, r := range results {
		applied[i] = r.Source.Path
	}
	return applied, nil
}

// Down rolls back the most recently applied migration and returns its file
// name. Use with care: rolling back a migration that dropped data cannot
// bring that data back.
func (m *Migrator) Down(ctx context.Context) (string, error) {
	result, err := m.provider.Down(ctx)
	if err != nil {
		return "", fmt.Errorf("rolling back migration: %w", err)
	}
	return result.Source.Path, nil
}

// Status lists every known migration and whether it has been applied.
func (m *Migrator) Status(ctx context.Context) ([]MigrationState, error) {
	statuses, err := m.provider.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading migration status: %w", err)
	}
	states := make([]MigrationState, len(statuses))
	for i, s := range statuses {
		states[i] = MigrationState{
			Version: s.Source.Version,
			File:    s.Source.Path,
			Applied: s.State == goose.StateApplied,
		}
	}
	return states, nil
}

// Close releases the database connection.
func (m *Migrator) Close() error {
	return m.db.Close()
}
