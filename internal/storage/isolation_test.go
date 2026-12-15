package storage

// These tests run against a real PostgreSQL, because row-level security only
// exists in the database: a fake cannot prove that one school is unable to
// see another's data.
//
// They are skipped unless TEST_ADMIN_DATABASE_URL and TEST_APP_DATABASE_URL
// are set. `make test-db` sets both and points them at the school_test
// database. Each test starts from empty tables.

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Latiftanga/school/internal/domain"
)

// pgInsufficientPrivilege is the code for a permission error; PostgreSQL also
// uses it when a row-level security WITH CHECK policy rejects a write.
const pgInsufficientPrivilege = "42501"

// testEnv holds both connections a test needs.
type testEnv struct {
	admin *Admin // creates schools and resets tables
	app   *DB    // the web app's connection, subject to RLS
}

// setup migrates the test database, empties the tables, and opens both
// connections. Everything is closed automatically when the test ends.
func setup(t *testing.T) testEnv {
	t.Helper()
	adminURL := os.Getenv("TEST_ADMIN_DATABASE_URL")
	appURL := os.Getenv("TEST_APP_DATABASE_URL")
	if adminURL == "" || appURL == "" {
		t.Skip("database tests skipped: run `make test-db` (needs TEST_ADMIN_DATABASE_URL and TEST_APP_DATABASE_URL)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	migrator, err := NewMigrator(adminURL)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer migrator.Close()
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("migrating test database: %v", err)
	}

	admin, err := OpenAdmin(ctx, adminURL)
	if err != nil {
		t.Fatalf("OpenAdmin: %v", err)
	}
	t.Cleanup(admin.Close)

	if _, err := admin.pool.Exec(ctx, "TRUNCATE students, schools"); err != nil {
		t.Fatalf("emptying tables: %v", err)
	}

	app, err := Open(ctx, appURL, 4)
	if err != nil {
		t.Fatalf("Open (app role): %v", err)
	}
	t.Cleanup(app.Close)

	return testEnv{admin: admin, app: app}
}

// mustCreateSchool onboards a school with the given code, failing the test
// on error.
func mustCreateSchool(t *testing.T, env testEnv, code string) domain.School {
	t.Helper()
	school, err := env.admin.CreateSchool(context.Background(), domain.School{
		Code: code, Name: "School " + code, Status: domain.SchoolActive,
	})
	if err != nil {
		t.Fatalf("creating school %q: %v", code, err)
	}
	return school
}

// newStudent returns a valid student with the given admission number.
func newStudent(admissionNumber string) domain.Student {
	return domain.Student{
		AdmissionNumber: admissionNumber,
		FirstName:       "Kwame",
		LastName:        "Asante",
		DateOfBirth:     time.Date(2011, 5, 20, 0, 0, 0, 0, time.UTC),
		Gender:          domain.GenderMale,
		Status:          domain.StudentActive,
		AdmissionDate:   time.Date(2024, 9, 2, 0, 0, 0, 0, time.UTC),
	}
}

// mustCreateStudent stores a student in the school, failing the test on error.
func mustCreateStudent(t *testing.T, env testEnv, school domain.School, s domain.Student) domain.Student {
	t.Helper()
	created, err := env.app.CreateStudent(context.Background(), school.ID, s)
	if err != nil {
		t.Fatalf("creating student %q in %s: %v", s.AdmissionNumber, school.Code, err)
	}
	return created
}

// wantPgCode fails the test unless err is a PostgreSQL error with code.
func wantPgCode(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("error = %v, want PostgreSQL error code %s", err, code)
	}
}

func TestStudentRoundTrip(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	school := mustCreateSchool(t, env, "alpha")

	input := newStudent("ADM-001")
	input.MiddleName = "Yaw"
	input.NHISNo = "NHIS-778899"
	input.NationalID = "GHA-123456789-0"
	created := mustCreateStudent(t, env, school, input)

	got, err := env.app.GetStudent(ctx, school.ID, created.ID)
	if err != nil {
		t.Fatalf("GetStudent: %v", err)
	}
	if got.SchoolID != school.ID || got.MiddleName != "Yaw" || got.NHISNo != "NHIS-778899" ||
		got.NationalID != "GHA-123456789-0" || got.Gender != domain.GenderMale ||
		!got.DateOfBirth.Equal(input.DateOfBirth) {
		t.Errorf("stored student does not match input:\n got  %+v\n sent %+v", got, input)
	}
	if got.ID.Version() != 7 {
		t.Errorf("student ID %s is UUID version %d, want 7", got.ID, got.ID.Version())
	}

	got.Status = domain.StudentGraduated
	updated, err := env.app.UpdateStudent(ctx, school.ID, got)
	if err != nil {
		t.Fatalf("UpdateStudent: %v", err)
	}
	if updated.Status != domain.StudentGraduated {
		t.Errorf("Status after update = %q, want graduated", updated.Status)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("UpdatedAt was not advanced by the update trigger")
	}
}

func TestSchoolCannotSeeAnotherSchoolsStudents(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	alpha := mustCreateSchool(t, env, "alpha")
	beta := mustCreateSchool(t, env, "beta")
	alphaStudent := mustCreateStudent(t, env, alpha, newStudent("ADM-001"))

	// Beta asks for Alpha's student by its exact ID.
	if _, err := env.app.GetStudent(ctx, beta.ID, alphaStudent.ID); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("beta GetStudent(alpha's student) error = %v, want ErrStudentNotFound", err)
	}

	// Beta's list must be empty; Alpha's must contain its one student.
	if list, err := env.app.ListStudents(ctx, beta.ID); err != nil || len(list) != 0 {
		t.Errorf("beta ListStudents = %d students, err %v; want 0", len(list), err)
	}
	if list, err := env.app.ListStudents(ctx, alpha.ID); err != nil || len(list) != 1 {
		t.Errorf("alpha ListStudents = %d students, err %v; want 1", len(list), err)
	}
}

func TestSchoolCannotUpdateAnotherSchoolsStudent(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	alpha := mustCreateSchool(t, env, "alpha")
	beta := mustCreateSchool(t, env, "beta")
	alphaStudent := mustCreateStudent(t, env, alpha, newStudent("ADM-001"))

	tampered := alphaStudent
	tampered.FirstName = "Changed"
	if _, err := env.app.UpdateStudent(ctx, beta.ID, tampered); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Fatalf("beta UpdateStudent(alpha's student) error = %v, want ErrStudentNotFound", err)
	}

	unchanged, err := env.app.GetStudent(ctx, alpha.ID, alphaStudent.ID)
	if err != nil {
		t.Fatalf("GetStudent: %v", err)
	}
	if unchanged.FirstName != "Kwame" {
		t.Errorf("alpha's student was modified by beta: first name = %q", unchanged.FirstName)
	}
}

func TestSchoolCannotInsertIntoAnotherSchool(t *testing.T) {
	env := setup(t)
	alpha := mustCreateSchool(t, env, "alpha")
	beta := mustCreateSchool(t, env, "beta")

	// Simulates a bug: acting as Alpha but writing a row labelled for Beta.
	// The RLS WITH CHECK policy must reject it.
	err := env.app.inSchool(context.Background(), alpha.ID, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `
			INSERT INTO students (school_id, admission_number, first_name, last_name, date_of_birth, gender)
			VALUES ($1, 'X-1', 'Bad', 'Row', '2010-01-01', 'male')`, beta.ID)
		return err
	})
	wantPgCode(t, err, pgInsufficientPrivilege)
}

func TestStudentCannotBeMovedToAnotherSchool(t *testing.T) {
	env := setup(t)
	alpha := mustCreateSchool(t, env, "alpha")
	beta := mustCreateSchool(t, env, "beta")
	student := mustCreateStudent(t, env, alpha, newStudent("ADM-001"))

	// The app role has no UPDATE privilege on school_id at all.
	err := env.app.inSchool(context.Background(), alpha.ID, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(),
			`UPDATE students SET school_id = $1 WHERE id = $2`, beta.ID, student.ID)
		return err
	})
	wantPgCode(t, err, pgInsufficientPrivilege)
}

func TestNoSchoolSetSeesNothing(t *testing.T) {
	env := setup(t)
	alpha := mustCreateSchool(t, env, "alpha")
	mustCreateStudent(t, env, alpha, newStudent("ADM-001"))

	// A query that bypasses inSchool (a bug) must see no rows, not all rows.
	var students, schools int
	err := env.app.pool.QueryRow(context.Background(),
		`SELECT (SELECT count(*) FROM students), (SELECT count(*) FROM schools)`).Scan(&students, &schools)
	if err != nil {
		t.Fatalf("counting rows: %v", err)
	}
	if students != 0 || schools != 0 {
		t.Errorf("without a current school the app saw %d students and %d schools, want 0 and 0", students, schools)
	}
}

func TestSchoolSeesOnlyItsOwnSchoolRow(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	alpha := mustCreateSchool(t, env, "alpha")
	mustCreateSchool(t, env, "beta")

	got, err := env.app.GetSchool(ctx, alpha.ID)
	if err != nil || got.Code != "alpha" {
		t.Fatalf("GetSchool(alpha) = %q, %v; want alpha", got.Code, err)
	}

	var visible int
	err = env.app.inSchool(ctx, alpha.ID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM schools`).Scan(&visible)
	})
	if err != nil || visible != 1 {
		t.Errorf("alpha sees %d schools (err %v), want 1", visible, err)
	}
}

func TestSchoolIDByCode(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	alpha := mustCreateSchool(t, env, "alpha")

	// The app role can resolve a code before any school is set...
	id, err := env.app.SchoolIDByCode(ctx, " Alpha ")
	if err != nil || id != alpha.ID {
		t.Fatalf("SchoolIDByCode(alpha) = %s, %v; want %s", id, err, alpha.ID)
	}
	// ...gets ErrSchoolNotFound for an unknown code...
	if _, err := env.app.SchoolIDByCode(ctx, "missing"); !errors.Is(err, domain.ErrSchoolNotFound) {
		t.Errorf("SchoolIDByCode(missing) error = %v, want ErrSchoolNotFound", err)
	}
	// ...and the lookup does not open up the schools table itself.
	var visible int
	if err := env.app.pool.QueryRow(ctx, `SELECT count(*) FROM schools`).Scan(&visible); err != nil || visible != 0 {
		t.Errorf("after lookup, app sees %d schools without a current school (err %v), want 0", visible, err)
	}
}

func TestAppCannotCreateSchools(t *testing.T) {
	env := setup(t)

	_, err := env.app.pool.Exec(context.Background(),
		`INSERT INTO schools (code, name) VALUES ('rogue', 'Rogue School')`)
	wantPgCode(t, err, pgInsufficientPrivilege)
}

func TestDuplicatesAreTranslatedToDomainErrors(t *testing.T) {
	env := setup(t)
	ctx := context.Background()
	alpha := mustCreateSchool(t, env, "alpha")
	beta := mustCreateSchool(t, env, "beta")

	first := newStudent("ADM-001")
	first.NationalID = "GHA-111111111-1"
	first.NHISNo = "NHIS-1"
	mustCreateStudent(t, env, alpha, first)

	tests := []struct {
		name    string
		student domain.Student
		want    error
	}{
		{"same admission number", newStudent("ADM-001"), domain.ErrDuplicateAdmissionNumber},
		{"same national ID", func() domain.Student { s := newStudent("ADM-002"); s.NationalID = "GHA-111111111-1"; return s }(), domain.ErrDuplicateNationalID},
		{"same NHIS number", func() domain.Student { s := newStudent("ADM-003"); s.NHISNo = "NHIS-1"; return s }(), domain.ErrDuplicateNHISNo},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := env.app.CreateStudent(ctx, alpha.ID, tc.student); !errors.Is(err, tc.want) {
				t.Errorf("CreateStudent error = %v, want %v", err, tc.want)
			}
		})
	}

	// The same values are fine in a different school.
	if _, err := env.app.CreateStudent(ctx, beta.ID, first); err != nil {
		t.Errorf("beta reusing alpha's admission number/IDs: %v, want success", err)
	}

	// Duplicate school code.
	if _, err := env.admin.CreateSchool(ctx, domain.School{Code: "alpha", Name: "Again", Status: domain.SchoolActive}); !errors.Is(err, domain.ErrDuplicateSchoolCode) {
		t.Errorf("CreateSchool duplicate code error = %v, want ErrDuplicateSchoolCode", err)
	}
}
