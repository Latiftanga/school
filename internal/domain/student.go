package domain

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Gender of a student, as recorded by the school.
type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

// Valid reports whether g is a known gender value.
func (g Gender) Valid() bool {
	return g == GenderMale || g == GenderFemale
}

// StudentStatus is where a student is in their time at the school.
type StudentStatus string

const (
	StudentActive    StudentStatus = "active"
	StudentGraduated StudentStatus = "graduated"
	StudentWithdrawn StudentStatus = "withdrawn"
	StudentSuspended StudentStatus = "suspended"
)

// Valid reports whether s is a known status.
func (s StudentStatus) Valid() bool {
	switch s {
	case StudentActive, StudentGraduated, StudentWithdrawn, StudentSuspended:
		return true
	}
	return false
}

// Student is a learner enrolled at one school.
type Student struct {
	ID              uuid.UUID
	SchoolID        uuid.UUID
	AdmissionNumber string // the school's own ID for the student; unique within the school
	FirstName       string
	MiddleName      string // may be empty
	LastName        string
	DateOfBirth     time.Time // date only; the time part is ignored
	Gender          Gender
	Status          StudentStatus
	AdmissionDate   time.Time // date only
	NHISNo          string    // National Health Insurance Scheme number; may be empty
	NationalID      string    // Ghana Card number, e.g. "GHA-123456789-0"; may be empty
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ghanaCardPattern is the Ghana Card number format: GHA-, nine digits, a
// hyphen, and one check digit.
var ghanaCardPattern = regexp.MustCompile(`^GHA-[0-9]{9}-[0-9]$`)

// Normalized returns a copy of s with surrounding spaces trimmed, the Ghana
// Card number uppercased, and gender/status lowercased, so that small typing
// differences do not cause validation failures or duplicates.
func (s Student) Normalized() Student {
	s.AdmissionNumber = strings.TrimSpace(s.AdmissionNumber)
	s.FirstName = strings.TrimSpace(s.FirstName)
	s.MiddleName = strings.TrimSpace(s.MiddleName)
	s.LastName = strings.TrimSpace(s.LastName)
	s.NHISNo = strings.TrimSpace(s.NHISNo)
	s.NationalID = strings.ToUpper(strings.TrimSpace(s.NationalID))
	s.Gender = Gender(strings.ToLower(strings.TrimSpace(string(s.Gender))))
	s.Status = StudentStatus(strings.ToLower(strings.TrimSpace(string(s.Status))))
	return s
}

// Validate checks the student's business rules and returns a
// *ValidationError listing every problem, or nil if the student is valid.
//
// now is the current time, passed in (rather than read from the clock) so
// tests can check date rules deterministically. Call Normalized first.
func (s Student) Validate(now time.Time) error {
	var v validator
	v.check(s.AdmissionNumber != "", "admission_number", "is required")
	v.check(s.FirstName != "", "first_name", "is required")
	v.check(s.LastName != "", "last_name", "is required")
	v.check(s.Gender.Valid(), "gender", "must be male or female")
	v.check(s.Status.Valid(), "status", "must be active, graduated, withdrawn, or suspended")

	if s.DateOfBirth.IsZero() {
		v.check(false, "date_of_birth", "is required")
	} else {
		v.check(!s.DateOfBirth.After(now), "date_of_birth", "cannot be in the future")
	}

	if s.AdmissionDate.IsZero() {
		v.check(false, "admission_date", "is required")
	} else if !s.DateOfBirth.IsZero() {
		v.check(!s.AdmissionDate.Before(s.DateOfBirth), "admission_date", "cannot be before date of birth")
	}

	if s.NationalID != "" {
		v.check(ghanaCardPattern.MatchString(s.NationalID), "national_id",
			"must be a Ghana Card number like GHA-123456789-0")
	}
	return v.err()
}

// StudentRepository is the storage the domain needs for students.
//
// Every method takes the schoolID it acts for. Implementations must only
// read or write that school's students; the PostgreSQL implementation
// enforces this with row-level security.
type StudentRepository interface {
	// CreateStudent stores a new student and returns it with ID and
	// timestamps set. It returns ErrDuplicateAdmissionNumber,
	// ErrDuplicateNationalID, or ErrDuplicateNHISNo for taken values.
	CreateStudent(ctx context.Context, schoolID uuid.UUID, student Student) (Student, error)

	// GetStudent returns one student, or ErrStudentNotFound if it does not
	// exist in this school (including when it belongs to another school).
	GetStudent(ctx context.Context, schoolID, studentID uuid.UUID) (Student, error)

	// ListStudents returns the school's students ordered by last name, then
	// first name.
	ListStudents(ctx context.Context, schoolID uuid.UUID) ([]Student, error)

	// UpdateStudent saves the editable fields of an existing student
	// (identified by student.ID) and returns the stored result. It returns
	// ErrStudentNotFound, or the same duplicate errors as CreateStudent.
	UpdateStudent(ctx context.Context, schoolID uuid.UUID, student Student) (Student, error)
}
