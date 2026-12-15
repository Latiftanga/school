// Package storage holds the PostgreSQL implementation of data access.
//
// Layer: data access. Only this package talks to the database. It implements
// the repository interfaces declared in internal/domain; business rules stay
// in domain, and this package only stores and fetches data.
//
// Two connection types exist, matching two database roles:
//
//	DB     the web app's connection (role school_app). Row-level security
//	       applies, so it only ever sees the school set by inSchool.
//	Admin  administrator connection, used for migrations and onboarding new
//	       schools. It bypasses row-level security; never give it to the
//	       web app.
//
// Files:
//
//	postgres.go  DB, connection setup, and the inSchool tenant helper
//	admin.go     Admin connection
//	schools.go   school queries
//	students.go  student queries
//	errors.go    translation of PostgreSQL errors into domain errors
//	migrate.go   schema migrations (goose)
package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB is the web app's handle to PostgreSQL. It wraps a connection pool,
// which is safe for concurrent use by many HTTP requests.
type DB struct {
	pool *pgxpool.Pool
}

// Open connects to PostgreSQL at databaseURL and verifies the connection.
//
// databaseURL must use the school_app role, not the admin role, or
// row-level security will not protect tenants. maxConns caps the pool size.
// ctx bounds how long Open may wait for the database; pass a context with a
// timeout so a missing database fails fast instead of hanging at startup.
//
// The caller must call Close when finished.
func Open(ctx context.Context, databaseURL string, maxConns int32) (*DB, error) {
	pool, err := newPool(ctx, databaseURL, maxConns)
	if err != nil {
		return nil, err
	}
	return &DB{pool: pool}, nil
}

// Ping checks that the database is reachable. It is used by the health check.
func (db *DB) Ping(ctx context.Context) error {
	if err := db.pool.Ping(ctx); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}
	return nil
}

// Close releases all database connections. Call it once, at shutdown.
func (db *DB) Close() {
	db.pool.Close()
}

// errNoSchool is returned when a tenant query is attempted without a school.
var errNoSchool = errors.New("school ID is required for tenant data access")

// inSchool runs fn inside a transaction acting for schoolID.
//
// This is the only way the app touches tenant data. It sets the PostgreSQL
// setting app.current_school_id for the transaction; the row-level security
// policies compare every row's school_id against it, so fn can only see and
// write rows of that school, even if a query forgets a WHERE clause.
//
// The transaction is committed if fn returns nil and rolled back otherwise.
// fn's error is returned unchanged so callers can inspect it.
func (db *DB) inSchool(ctx context.Context, schoolID uuid.UUID, fn func(tx pgx.Tx) error) error {
	if schoolID == uuid.Nil {
		return errNoSchool
	}

	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	// Rollback after a successful Commit does nothing, so it is safe to
	// always defer it; it only takes effect when we return early on error.
	defer func() { _ = tx.Rollback(ctx) }()

	// The third argument "true" makes the setting transaction-local (like
	// SET LOCAL). It disappears at commit/rollback, so it can never leak to
	// the next request that reuses this pooled connection.
	if _, err := tx.Exec(ctx, "SELECT set_config('app.current_school_id', $1, true)", schoolID.String()); err != nil {
		return fmt.Errorf("setting current school %s: %w", schoolID, err)
	}

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}
	return nil
}

// newPool creates a connection pool and pings the database so a bad host or
// password is reported immediately rather than on the first query.
func newPool(ctx context.Context, databaseURL string, maxConns int32) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		// Deliberately not including databaseURL: it may contain a password.
		return nil, fmt.Errorf("parsing database URL: %w", err)
	}
	poolConfig.MaxConns = maxConns

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("creating connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to database %s:%d as %s: %w",
			poolConfig.ConnConfig.Host, poolConfig.ConnConfig.Port, poolConfig.ConnConfig.User, err)
	}
	return pool, nil
}
