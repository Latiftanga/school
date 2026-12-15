package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Latiftanga/school/internal/domain"
)

// Compile-time checks: the build fails here, with a clear message, if these
// types stop satisfying the domain interfaces.
var (
	_ domain.SchoolRepository = (*DB)(nil)
	_ domain.SchoolRegistry   = (*Admin)(nil)
)

// schoolColumns lists the columns read by every school query, in the order
// scanSchool expects them. Keep the two in sync.
const schoolColumns = `id, code, name, motto, logo_url, email, phone, address,
	ges_number, waec_no, status, created_at, updated_at`

// scanSchool reads one row selected with schoolColumns into a School.
func scanSchool(row pgx.Row) (domain.School, error) {
	var s domain.School
	err := row.Scan(
		&s.ID, &s.Code, &s.Name, &s.Motto, &s.LogoURL, &s.Email, &s.Phone, &s.Address,
		&s.GESNumber, &s.WAECNo, &s.Status, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

// GetSchool returns the school with schoolID, or domain.ErrSchoolNotFound.
func (db *DB) GetSchool(ctx context.Context, schoolID uuid.UUID) (domain.School, error) {
	var school domain.School
	err := db.inSchool(ctx, schoolID, func(tx pgx.Tx) error {
		var err error
		school, err = scanSchool(tx.QueryRow(ctx,
			`SELECT `+schoolColumns+` FROM schools WHERE id = $1`, schoolID))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.School{}, domain.ErrSchoolNotFound
	}
	if err != nil {
		return domain.School{}, fmt.Errorf("selecting school %s: %w", schoolID, err)
	}
	return school, nil
}

// SchoolIDByCode returns the ID of the school with the given code, or
// domain.ErrSchoolNotFound. It uses the school_id_by_code database function
// (migration 00003), the only lookup the app role may make before a current
// school is set.
func (db *DB) SchoolIDByCode(ctx context.Context, code string) (uuid.UUID, error) {
	// NullUUID because the function returns NULL when no school matches.
	var id uuid.NullUUID
	if err := db.pool.QueryRow(ctx, `SELECT school_id_by_code($1)`, code).Scan(&id); err != nil {
		return uuid.Nil, fmt.Errorf("looking up school code %q: %w", code, err)
	}
	if !id.Valid {
		return uuid.Nil, domain.ErrSchoolNotFound
	}
	return id.UUID, nil
}

// CreateSchool inserts a new school using the admin connection, which is
// allowed to create rows for any school. ID, timestamps, and defaults are
// set by the database and returned.
func (a *Admin) CreateSchool(ctx context.Context, s domain.School) (domain.School, error) {
	created, err := scanSchool(a.pool.QueryRow(ctx, `
		INSERT INTO schools (code, name, motto, logo_url, email, phone, address,
		                     ges_number, waec_no, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+schoolColumns,
		s.Code, s.Name, s.Motto, s.LogoURL, s.Email, s.Phone, s.Address,
		s.GESNumber, s.WAECNo, string(s.Status),
	))
	if err != nil {
		return domain.School{}, fmt.Errorf("inserting school: %w", translateError(err))
	}
	return created, nil
}
