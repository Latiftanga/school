package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Latiftanga/school/internal/domain"
)

// Compile-time check that *DB satisfies the domain's student interface.
var _ domain.StudentRepository = (*DB)(nil)

// studentColumns lists the columns read by every student query, in the
// order scanStudent expects them. Keep the two in sync.
const studentColumns = `id, school_id, admission_number, first_name, middle_name, last_name,
	date_of_birth, gender, status, admission_date, nhis_no, national_id,
	created_at, updated_at`

// scanStudent reads one row selected with studentColumns into a Student.
func scanStudent(row pgx.Row) (domain.Student, error) {
	var s domain.Student
	err := row.Scan(
		&s.ID, &s.SchoolID, &s.AdmissionNumber, &s.FirstName, &s.MiddleName, &s.LastName,
		&s.DateOfBirth, &s.Gender, &s.Status, &s.AdmissionDate, &s.NHISNo, &s.NationalID,
		&s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

// CreateStudent inserts a new student into the school.
// The student's ID and SchoolID fields are ignored: the database generates
// the ID, and the school is always schoolID.
func (db *DB) CreateStudent(ctx context.Context, schoolID uuid.UUID, s domain.Student) (domain.Student, error) {
	var created domain.Student
	err := db.inSchool(ctx, schoolID, func(tx pgx.Tx) error {
		var err error
		created, err = scanStudent(tx.QueryRow(ctx, `
			INSERT INTO students (school_id, admission_number, first_name, middle_name, last_name,
			                      date_of_birth, gender, status, admission_date, nhis_no, national_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING `+studentColumns,
			schoolID, s.AdmissionNumber, s.FirstName, s.MiddleName, s.LastName,
			s.DateOfBirth, string(s.Gender), string(s.Status), s.AdmissionDate, s.NHISNo, s.NationalID,
		))
		return err
	})
	if err != nil {
		return domain.Student{}, fmt.Errorf("inserting student: %w", translateError(err))
	}
	return created, nil
}

// GetStudent returns one student of the school. A student that belongs to
// another school is invisible under row-level security, so it is reported as
// domain.ErrStudentNotFound, exactly like one that does not exist.
func (db *DB) GetStudent(ctx context.Context, schoolID, studentID uuid.UUID) (domain.Student, error) {
	var student domain.Student
	err := db.inSchool(ctx, schoolID, func(tx pgx.Tx) error {
		var err error
		student, err = scanStudent(tx.QueryRow(ctx,
			`SELECT `+studentColumns+` FROM students WHERE id = $1`, studentID))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Student{}, domain.ErrStudentNotFound
	}
	if err != nil {
		return domain.Student{}, fmt.Errorf("selecting student: %w", err)
	}
	return student, nil
}

// ListStudents returns all students of the school, ordered by name.
//
// There is no WHERE school_id clause: row-level security already limits the
// rows to the current school. Pagination will be added when lists grow large.
func (db *DB) ListStudents(ctx context.Context, schoolID uuid.UUID) ([]domain.Student, error) {
	var students []domain.Student
	err := db.inSchool(ctx, schoolID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT `+studentColumns+` FROM students ORDER BY last_name, first_name, admission_number`)
		if err != nil {
			return err
		}
		// CollectRows reads every row with scanStudent and closes rows.
		students, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Student, error) {
			return scanStudent(row)
		})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("listing students: %w", err)
	}
	return students, nil
}

// UpdateStudent saves the editable fields of the student identified by
// s.ID. SchoolID, CreatedAt, and UpdatedAt in s are ignored: a student can
// never be moved to another school, and timestamps are set by the database.
func (db *DB) UpdateStudent(ctx context.Context, schoolID uuid.UUID, s domain.Student) (domain.Student, error) {
	var updated domain.Student
	err := db.inSchool(ctx, schoolID, func(tx pgx.Tx) error {
		var err error
		updated, err = scanStudent(tx.QueryRow(ctx, `
			UPDATE students
			SET admission_number = $2, first_name = $3, middle_name = $4, last_name = $5,
			    date_of_birth = $6, gender = $7, status = $8, admission_date = $9,
			    nhis_no = $10, national_id = $11
			WHERE id = $1
			RETURNING `+studentColumns,
			s.ID, s.AdmissionNumber, s.FirstName, s.MiddleName, s.LastName,
			s.DateOfBirth, string(s.Gender), string(s.Status), s.AdmissionDate,
			s.NHISNo, s.NationalID,
		))
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// No row matched: the student does not exist in this school.
		return domain.Student{}, domain.ErrStudentNotFound
	}
	if err != nil {
		return domain.Student{}, fmt.Errorf("updating student: %w", translateError(err))
	}
	return updated, nil
}
