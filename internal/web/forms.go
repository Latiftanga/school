package web

import (
	"errors"
	"net/http"
	"time"

	"github.com/Latiftanga/school/internal/domain"
)

// dateLayout is the format browsers send from <input type="date">.
const dateLayout = "2006-01-02"

// studentForm is the student registration form: the raw text the user typed
// (so it can be shown again if there are errors) plus any problems found.
type studentForm struct {
	AdmissionNumber string
	FirstName       string
	MiddleName      string
	LastName        string
	DateOfBirth     string
	Gender          string
	AdmissionDate   string
	NHISNo          string
	NationalID      string

	// Errors maps a field name (e.g. "first_name") to its problem, for
	// display next to that field.
	Errors map[string]string
}

// readStudentForm copies the submitted form values into a studentForm.
func readStudentForm(r *http.Request) studentForm {
	return studentForm{
		AdmissionNumber: r.PostFormValue("admission_number"),
		FirstName:       r.PostFormValue("first_name"),
		MiddleName:      r.PostFormValue("middle_name"),
		LastName:        r.PostFormValue("last_name"),
		DateOfBirth:     r.PostFormValue("date_of_birth"),
		Gender:          r.PostFormValue("gender"),
		AdmissionDate:   r.PostFormValue("admission_date"),
		NHISNo:          r.PostFormValue("nhis_no"),
		NationalID:      r.PostFormValue("national_id"),
		Errors:          map[string]string{},
	}
}

// toStudent converts the form text into a domain.Student.
//
// It only checks what the domain cannot: that dates are real dates. Business
// rules (required fields, Ghana Card format, ...) are checked by the domain
// service, so they are enforced the same way however a student is created.
// Date problems are recorded in f.Errors; the caller should stop if any exist.
func (f *studentForm) toStudent() domain.Student {
	return domain.Student{
		AdmissionNumber: f.AdmissionNumber,
		FirstName:       f.FirstName,
		MiddleName:      f.MiddleName,
		LastName:        f.LastName,
		DateOfBirth:     f.parseDate("date_of_birth", f.DateOfBirth),
		Gender:          domain.Gender(f.Gender),
		AdmissionDate:   f.parseDate("admission_date", f.AdmissionDate),
		NHISNo:          f.NHISNo,
		NationalID:      f.NationalID,
	}
}

// parseDate parses a date field. Empty input gives a zero time (the domain
// decides whether the field is required); unparseable input records an error.
func (f *studentForm) parseDate(field, value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		f.Errors[field] = "is not a valid date"
		return time.Time{}
	}
	return t
}

// duplicateFields says which form field to blame for each duplicate error
// from the domain, so the message appears next to the right input.
var duplicateFields = map[error]string{
	domain.ErrDuplicateAdmissionNumber: "admission_number",
	domain.ErrDuplicateNationalID:      "national_id",
	domain.ErrDuplicateNHISNo:          "nhis_no",
}

// addDomainErrors records validation and duplicate errors from the domain
// in f.Errors. It returns false if err is some other kind of error (e.g. the
// database is down), which the caller must treat as a server error.
func (f *studentForm) addDomainErrors(err error) bool {
	var verr *domain.ValidationError
	if errors.As(err, &verr) {
		for _, fe := range verr.Fields {
			f.Errors[fe.Field] = fe.Message
		}
		return true
	}
	for dupErr, field := range duplicateFields {
		if errors.Is(err, dupErr) {
			f.Errors[field] = "is already used by another student"
			return true
		}
	}
	return false
}
