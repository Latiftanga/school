package domain

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// OnboardingService registers new schools. It is an administrator use case,
// used by the create-school command, never by the web app.
type OnboardingService struct {
	registry SchoolRegistry
}

// NewOnboardingService returns an OnboardingService that stores schools in
// registry.
func NewOnboardingService(registry SchoolRegistry) *OnboardingService {
	return &OnboardingService{registry: registry}
}

// Onboard registers a new school. It normalizes and validates the input,
// defaults the status to active, and stores it. It returns a
// *ValidationError for invalid input, or a duplicate error from the registry.
func (svc *OnboardingService) Onboard(ctx context.Context, school School) (School, error) {
	school = school.Normalized()
	if school.Status == "" {
		school.Status = SchoolActive
	}
	if err := school.Validate(); err != nil {
		return School{}, err
	}

	created, err := svc.registry.CreateSchool(ctx, school)
	if err != nil {
		return School{}, fmt.Errorf("onboarding school %q: %w", school.Code, err)
	}
	return created, nil
}

// SchoolService holds the school use cases available to the web app.
type SchoolService struct {
	repo SchoolRepository
}

// NewSchoolService returns a SchoolService backed by repo.
func NewSchoolService(repo SchoolRepository) *SchoolService {
	return &SchoolService{repo: repo}
}

// ByCode returns the school with the given code (case and surrounding
// spaces ignored), or an error wrapping ErrSchoolNotFound.
func (svc *SchoolService) ByCode(ctx context.Context, code string) (School, error) {
	code = strings.ToLower(strings.TrimSpace(code))

	id, err := svc.repo.SchoolIDByCode(ctx, code)
	if err != nil {
		return School{}, fmt.Errorf("finding school %q: %w", code, err)
	}
	school, err := svc.repo.GetSchool(ctx, id)
	if err != nil {
		return School{}, fmt.Errorf("loading school %q: %w", code, err)
	}
	return school, nil
}

// StudentService holds the student-related use cases. Handlers call these
// methods instead of the repository directly, so every write goes through
// the same normalization and validation.
type StudentService struct {
	repo StudentRepository
	now  func() time.Time
}

// NewStudentService returns a StudentService backed by repo.
//
// now supplies the current time; pass time.Now in production, or a fixed
// clock in tests.
func NewStudentService(repo StudentRepository, now func() time.Time) *StudentService {
	return &StudentService{repo: repo, now: now}
}

// Register enrols a new student at the school. Status defaults to active and
// admission date to today. It returns a *ValidationError for invalid input,
// or a duplicate error from the repository.
func (svc *StudentService) Register(ctx context.Context, schoolID uuid.UUID, student Student) (Student, error) {
	now := svc.now()
	student = student.Normalized()
	if student.Status == "" {
		student.Status = StudentActive
	}
	if student.AdmissionDate.IsZero() {
		student.AdmissionDate = dateOnly(now)
	}
	if err := student.Validate(now); err != nil {
		return Student{}, err
	}

	created, err := svc.repo.CreateStudent(ctx, schoolID, student)
	if err != nil {
		return Student{}, fmt.Errorf("registering student %q: %w", student.AdmissionNumber, err)
	}
	return created, nil
}

// Get returns one student of the school, or an error wrapping
// ErrStudentNotFound.
func (svc *StudentService) Get(ctx context.Context, schoolID, studentID uuid.UUID) (Student, error) {
	student, err := svc.repo.GetStudent(ctx, schoolID, studentID)
	if err != nil {
		return Student{}, fmt.Errorf("getting student %s: %w", studentID, err)
	}
	return student, nil
}

// List returns all students of the school.
func (svc *StudentService) List(ctx context.Context, schoolID uuid.UUID) ([]Student, error) {
	students, err := svc.repo.ListStudents(ctx, schoolID)
	if err != nil {
		return nil, fmt.Errorf("listing students: %w", err)
	}
	return students, nil
}

// Update saves changes to an existing student after normalizing and
// validating them.
func (svc *StudentService) Update(ctx context.Context, schoolID uuid.UUID, student Student) (Student, error) {
	student = student.Normalized()
	if err := student.Validate(svc.now()); err != nil {
		return Student{}, err
	}

	updated, err := svc.repo.UpdateStudent(ctx, schoolID, student)
	if err != nil {
		return Student{}, fmt.Errorf("updating student %s: %w", student.ID, err)
	}
	return updated, nil
}

// dateOnly returns midnight UTC of t's calendar day, matching how PostgreSQL
// date columns come back from the database.
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
