package storage

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Latiftanga/school/internal/domain"
)

// PostgreSQL error codes this package reacts to.
// Full list: https://www.postgresql.org/docs/current/errcodes-appendix.html
const pgUniqueViolation = "23505"

// uniqueViolations maps each unique constraint or index name (as defined in
// the migrations) to the domain error it means. When adding a unique
// constraint to a migration, add its name here too, or callers will get a
// raw database error instead of a clear message.
var uniqueViolations = map[string]error{
	"schools_code_key":                     domain.ErrDuplicateSchoolCode,
	"schools_ges_number_key":               domain.ErrDuplicateGESNumber,
	"schools_waec_no_key":                  domain.ErrDuplicateWAECNo,
	"students_school_admission_number_key": domain.ErrDuplicateAdmissionNumber,
	"students_school_national_id_key":      domain.ErrDuplicateNationalID,
	"students_school_nhis_no_key":          domain.ErrDuplicateNHISNo,
}

// translateError converts known PostgreSQL errors into domain errors so the
// layers above never need to understand database error codes. Unknown errors
// are returned unchanged.
func translateError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		if domainErr, ok := uniqueViolations[pgErr.ConstraintName]; ok {
			return domainErr
		}
	}
	return err
}
