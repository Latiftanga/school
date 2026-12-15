package domain

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// fixedNow is the "current time" in these tests, so date rules give the
// same result whenever the tests run.
var fixedNow = time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)

// validStudent returns a student that passes validation. Each test changes
// one thing to check one rule.
func validStudent() Student {
	return Student{
		AdmissionNumber: "ADM-001",
		FirstName:       "Ama",
		LastName:        "Mensah",
		DateOfBirth:     time.Date(2010, 3, 14, 0, 0, 0, 0, time.UTC),
		Gender:          GenderFemale,
		Status:          StudentActive,
		AdmissionDate:   time.Date(2024, 9, 2, 0, 0, 0, 0, time.UTC),
	}
}

func TestStudentValidate(t *testing.T) {
	tests := []struct {
		name      string
		change    func(s *Student)
		wantField string // field expected in the ValidationError; empty means valid
	}{
		{name: "valid student", change: func(s *Student) {}},
		{name: "valid Ghana Card", change: func(s *Student) { s.NationalID = "GHA-123456789-0" }},
		{name: "missing admission number", change: func(s *Student) { s.AdmissionNumber = "" }, wantField: "admission_number"},
		{name: "missing first name", change: func(s *Student) { s.FirstName = "" }, wantField: "first_name"},
		{name: "missing last name", change: func(s *Student) { s.LastName = "" }, wantField: "last_name"},
		{name: "unknown gender", change: func(s *Student) { s.Gender = "x" }, wantField: "gender"},
		{name: "unknown status", change: func(s *Student) { s.Status = "expelled" }, wantField: "status"},
		{name: "missing date of birth", change: func(s *Student) { s.DateOfBirth = time.Time{} }, wantField: "date_of_birth"},
		{name: "birth in the future", change: func(s *Student) { s.DateOfBirth = fixedNow.AddDate(0, 0, 1) }, wantField: "date_of_birth"},
		{name: "admitted before birth", change: func(s *Student) { s.AdmissionDate = s.DateOfBirth.AddDate(0, 0, -1) }, wantField: "admission_date"},
		{name: "Ghana Card too short", change: func(s *Student) { s.NationalID = "GHA-12345-0" }, wantField: "national_id"},
		{name: "Ghana Card wrong prefix", change: func(s *Student) { s.NationalID = "GHX-123456789-0" }, wantField: "national_id"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := validStudent()
			tc.change(&s)
			err := s.Validate(fixedNow)

			if tc.wantField == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if !hasFieldError(err, tc.wantField) {
				t.Fatalf("Validate() = %v, want a problem with field %q", err, tc.wantField)
			}
		})
	}
}

func TestStudentNormalized(t *testing.T) {
	s := Student{
		FirstName:  "  Kofi ",
		NationalID: " gha-123456789-0 ",
		Gender:     " Male",
		Status:     "ACTIVE",
	}.Normalized()

	if s.FirstName != "Kofi" {
		t.Errorf("FirstName = %q, want %q", s.FirstName, "Kofi")
	}
	if s.NationalID != "GHA-123456789-0" {
		t.Errorf("NationalID = %q, want %q", s.NationalID, "GHA-123456789-0")
	}
	if s.Gender != GenderMale || s.Status != StudentActive {
		t.Errorf("Gender, Status = %q, %q, want male, active", s.Gender, s.Status)
	}
}

// fakeStudentRepo records what the service passes to storage, so tests can
// check the service's behaviour without a database.
type fakeStudentRepo struct {
	created []Student
}

func (f *fakeStudentRepo) CreateStudent(_ context.Context, schoolID uuid.UUID, s Student) (Student, error) {
	s.ID = uuid.New()
	s.SchoolID = schoolID
	f.created = append(f.created, s)
	return s, nil
}
func (f *fakeStudentRepo) GetStudent(context.Context, uuid.UUID, uuid.UUID) (Student, error) {
	return Student{}, ErrStudentNotFound
}
func (f *fakeStudentRepo) ListStudents(context.Context, uuid.UUID) ([]Student, error) {
	return f.created, nil
}
func (f *fakeStudentRepo) UpdateStudent(_ context.Context, _ uuid.UUID, s Student) (Student, error) {
	return s, nil
}

func TestRegisterAppliesDefaults(t *testing.T) {
	repo := &fakeStudentRepo{}
	svc := NewStudentService(repo, func() time.Time { return fixedNow })

	input := validStudent()
	input.Status = ""
	input.AdmissionDate = time.Time{}

	got, err := svc.Register(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("Register() unexpected error: %v", err)
	}
	if got.Status != StudentActive {
		t.Errorf("Status = %q, want active", got.Status)
	}
	if want := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC); !got.AdmissionDate.Equal(want) {
		t.Errorf("AdmissionDate = %v, want today %v", got.AdmissionDate, want)
	}
}

func TestRegisterRejectsInvalidStudentBeforeSaving(t *testing.T) {
	repo := &fakeStudentRepo{}
	svc := NewStudentService(repo, func() time.Time { return fixedNow })

	input := validStudent()
	input.FirstName = ""

	_, err := svc.Register(context.Background(), uuid.New(), input)
	if !hasFieldError(err, "first_name") {
		t.Fatalf("Register() error = %v, want first_name validation error", err)
	}
	if len(repo.created) != 0 {
		t.Errorf("invalid student was saved; repository received %d students", len(repo.created))
	}
}

// hasFieldError reports whether err is a *ValidationError mentioning field.
func hasFieldError(err error, field string) bool {
	var verr *ValidationError
	if !errors.As(err, &verr) {
		return false
	}
	for _, f := range verr.Fields {
		if f.Field == field {
			return true
		}
	}
	return false
}
