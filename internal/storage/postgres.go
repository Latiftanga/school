// Package storage holds the PostgreSQL implementation of data access.
//
// Layer: data access. Only this package talks to the database. Business rules
// live in internal/domain; this package only stores and fetches data.
//
// Multi-tenancy: tenant-owned tables will carry a school_id column protected
// by PostgreSQL row-level security (RLS). Queries for a school will run inside
// a transaction that first sets the current school, so the database itself
// refuses to return another school's rows even if a query forgets a filter.
// That helper is added together with the first tenant-owned table.
package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB is the application's handle to PostgreSQL. It wraps a connection pool,
// which is safe for concurrent use by many HTTP requests.
type DB struct {
	pool *pgxpool.Pool
}

// Open connects to PostgreSQL at databaseURL and verifies the connection.
//
// maxConns caps the pool size. ctx bounds how long Open may wait for the
// database; pass a context with a timeout so a missing database fails fast
// instead of hanging at startup.
//
// It returns an error if the URL is invalid or the database is unreachable.
// The caller must call Close when finished.
func Open(ctx context.Context, databaseURL string, maxConns int32) (*DB, error) {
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

	// pgxpool connects lazily, so ping now to surface a bad host or password
	// at startup rather than on the first user request.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connecting to database %s:%d: %w",
			poolConfig.ConnConfig.Host, poolConfig.ConnConfig.Port, err)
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
