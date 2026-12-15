package web

import (
	"errors"
	"net/http"

	"github.com/Latiftanga/school/internal/domain"
)

// studentsPage is the data for students.html.
type studentsPage struct {
	School   domain.School
	Students []domain.Student
	Form     studentForm
	Notice   string // success message shown above the list, e.g. "Ama Mensah registered"
}

// loadSchool finds the school named by the {code} in the URL.
//
// On failure it writes the response itself (404 for an unknown code, 403
// for a suspended school, 500 otherwise) and returns false; the handler
// should then return immediately.
func (a *app) loadSchool(w http.ResponseWriter, r *http.Request) (domain.School, bool) {
	school, err := a.Schools.ByCode(r.Context(), r.PathValue("code"))
	switch {
	case errors.Is(err, domain.ErrSchoolNotFound):
		a.showError(w, r, http.StatusNotFound, "School not found",
			"There is no school with the code \""+r.PathValue("code")+"\". Check the code and try again.")
		return domain.School{}, false
	case err != nil:
		a.serverError(w, r, err)
		return domain.School{}, false
	case school.Status != domain.SchoolActive:
		a.showError(w, r, http.StatusForbidden, "School suspended",
			"This school's account is suspended. Please contact support.")
		return domain.School{}, false
	}
	return school, true
}

// listStudents shows the school's students and the registration form.
// GET /s/{code}/students
func (a *app) listStudents(w http.ResponseWriter, r *http.Request) {
	school, ok := a.loadSchool(w, r)
	if !ok {
		return
	}
	students, err := a.Students.List(r.Context(), school.ID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	a.render(w, r, http.StatusOK, "students.html", "layout", studentsPage{
		School:   school,
		Students: students,
		Form:     studentForm{Errors: map[string]string{}},
	})
}

// registerStudent handles the registration form.
// POST /s/{code}/students
//
// With htmx (the normal case) it replies with only the "students" block,
// which htmx swaps into the page: either the form with error messages, or an
// empty form and the updated list. Without JavaScript it falls back to a
// full page, redirecting after success so a browser refresh cannot submit
// the same student twice.
func (a *app) registerStudent(w http.ResponseWriter, r *http.Request) {
	school, ok := a.loadSchool(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		a.showError(w, r, http.StatusBadRequest, "Invalid form", "The form could not be read. Please try again.")
		return
	}

	form := readStudentForm(r)
	student := form.toStudent()

	var created domain.Student
	if len(form.Errors) == 0 {
		var err error
		created, err = a.Students.Register(r.Context(), school.ID, student)
		if err != nil && !form.addDomainErrors(err) {
			a.serverError(w, r, err)
			return
		}
	}

	isHTMX := r.Header.Get("HX-Request") == "true"

	// Success without htmx: redirect to the list (Post/Redirect/Get).
	if len(form.Errors) == 0 && !isHTMX {
		http.Redirect(w, r, "/s/"+school.Code+"/students", http.StatusSeeOther)
		return
	}

	page := studentsPage{School: school, Form: form}
	if len(form.Errors) == 0 {
		// Success with htmx: clear the form and confirm.
		page.Form = studentForm{Errors: map[string]string{}}
		page.Notice = created.FirstName + " " + created.LastName + " registered."
	}

	students, err := a.Students.List(r.Context(), school.ID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	page.Students = students

	if isHTMX {
		// Status 200 even when there are errors: htmx only swaps in content
		// from successful responses by default.
		a.render(w, r, http.StatusOK, "students.html", "students", page)
		return
	}
	a.render(w, r, http.StatusUnprocessableEntity, "students.html", "layout", page)
}
