package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// adminMaxConns is small because admin work (onboarding, maintenance) is
// occasional and never serves web traffic.
const adminMaxConns = 2

// Admin is an administrator connection to PostgreSQL. Its role bypasses
// row-level security, so it can act across all schools, e.g. to create one.
//
// Only command-line admin tools use it. The web app must never hold an
// Admin, so a bug in a web handler cannot reach another school's data.
type Admin struct {
	pool *pgxpool.Pool
}

// OpenAdmin connects with the admin role at databaseURL. The caller must
// call Close when finished.
func OpenAdmin(ctx context.Context, databaseURL string) (*Admin, error) {
	pool, err := newPool(ctx, databaseURL, adminMaxConns)
	if err != nil {
		return nil, err
	}
	return &Admin{pool: pool}, nil
}

// Close releases the admin connections.
func (a *Admin) Close() {
	a.pool.Close()
}
