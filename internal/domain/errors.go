package domain

import (
	"errors"
	"strings"
)

// Sentinel errors for conditions callers need to recognise. Check them with
// errors.Is, which also works when the error has been wrapped with context:
//
//	if errors.Is(err, domain.ErrStudentNotFound) { ... show 404 ... }
var (
	ErrSchoolNotFound      = errors.New("school not found")
	ErrDuplicateSchoolCode = errors.New("school code already in use")
	ErrDuplicateGESNumber  = errors.New("GES number already registered to another school")
	ErrDuplicateWAECNo     = errors.New("WAEC number already registered to another school")

	ErrStudentNotFound          = errors.New("student not found")
	ErrDuplicateAdmissionNumber = errors.New("admission number already used in this school")
	ErrDuplicateNationalID      = errors.New("national ID already used by another student in this school")
	ErrDuplicateNHISNo          = errors.New("NHIS number already used by another student in this school")
)

// FieldError describes one invalid input field.
type FieldError struct {
	Field   string // name of the field, e.g. "first_name"
	Message string // human-readable problem, e.g. "is required"
}

// ValidationError lists every invalid field found in one input, so a form can
// show all problems at once. Retrieve it from a wrapped error with errors.As:
//
//	var verr *domain.ValidationError
//	if errors.As(err, &verr) { for _, f := range verr.Fields { ... } }
type ValidationError struct {
	Fields []FieldError
}

// Error formats every problem on one line, e.g.
// "invalid input: first_name is required; gender must be male or female".
func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + " " + f.Message
	}
	return "invalid input: " + strings.Join(parts, "; ")
}

// validator collects field problems while checking an input.
// Usage: call check for each rule, then return v.err().
type validator struct {
	fields []FieldError
}

// check records a problem for field when ok is false.
func (v *validator) check(ok bool, field, message string) {
	if !ok {
		v.fields = append(v.fields, FieldError{Field: field, Message: message})
	}
}

// err returns a *ValidationError if any check failed, otherwise nil.
func (v *validator) err() error {
	if len(v.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: v.fields}
}
