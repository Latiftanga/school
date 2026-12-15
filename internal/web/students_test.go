package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Latiftanga/school/internal/domain"
)

// fakeSchools knows a single school, "stmarys".
type fakeSchools struct {
	school domain.School
}

func (f fakeSchools) ByCode(_ context.Context, code string) (domain.School, error) {
	if code == f.school.Code {
		return f.school, nil
	}
	return domain.School{}, domain.ErrSchoolNotFound
}

// fakeRepo is an in-memory student store. The tests use the real
// domain.StudentService on top of it, so validation behaves exactly as in
// production.
type fakeRepo struct {
	students []domain.Student
}

func (f *fakeRepo) CreateStudent(_ context.Context, schoolID uuid.UUID, s domain.Student) (domain.Student, error) {
	for _, existing := range f.students {
		if existing.AdmissionNumber == s.AdmissionNumber {
			return domain.Student{}, domain.ErrDuplicateAdmissionNumber
		}
	}
	s.ID, s.SchoolID = uuid.New(), schoolID
	f.students = append(f.students, s)
	return s, nil
}
func (f *fakeRepo) GetStudent(context.Context, uuid.UUID, uuid.UUID) (domain.Student, error) {
	return domain.Student{}, domain.ErrStudentNotFound
}
func (f *fakeRepo) ListStudents(context.Context, uuid.UUID) ([]domain.Student, error) {
	return f.students, nil
}
func (f *fakeRepo) UpdateStudent(_ context.Context, _ uuid.UUID, s domain.Student) (domain.Student, error) {
	return s, nil
}

// newTestServer returns the full router backed by fakes, and the fake
// student store so tests can inspect what was saved.
func newTestServer(t *testing.T, status domain.SchoolStatus) (http.Handler, *fakeRepo) {
	t.Helper()
	repo := &fakeRepo{}
	now := func() time.Time { return time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC) }
	handler, err := NewHandler(Dependencies{
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Database: fakeDatabase{},
		Schools: fakeSchools{school: domain.School{
			ID: uuid.New(), Code: "stmarys", Name: "St. Mary's SHS", Motto: "Lux et Veritas", Status: status,
		}},
		Students: domain.NewStudentService(repo, now),
	})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	return handler, repo
}

// do sends one request and returns the response recorder.
func do(handler http.Handler, method, target string, form url.Values, htmx bool) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, target, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if htmx {
		req.Header.Set("HX-Request", "true")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func validForm() url.Values {
	return url.Values{
		"admission_number": {"ADM-001"},
		"first_name":       {"Ama"},
		"last_name":        {"Mensah"},
		"date_of_birth":    {"2010-03-14"},
		"gender":           {"female"},
		"national_id":      {"gha-123456789-0"},
	}
}

func TestStudentsPageShowsSchool(t *testing.T) {
	handler, _ := newTestServer(t, domain.SchoolActive)

	rec := do(handler, http.MethodGet, "/s/stmarys/students", nil, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"St. Mary&#39;s SHS", "Lux et Veritas", "No students yet"} {
		if !strings.Contains(body, want) {
			t.Errorf("page does not contain %q", want)
		}
	}
}

func TestUnknownSchoolIsNotFound(t *testing.T) {
	handler, _ := newTestServer(t, domain.SchoolActive)
	if rec := do(handler, http.MethodGet, "/s/nowhere/students", nil, false); rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestSuspendedSchoolIsForbidden(t *testing.T) {
	handler, _ := newTestServer(t, domain.SchoolSuspended)
	if rec := do(handler, http.MethodGet, "/s/stmarys/students", nil, false); rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rec.Code)
	}
}

func TestRegisterStudentWithHTMX(t *testing.T) {
	handler, repo := newTestServer(t, domain.SchoolActive)

	rec := do(handler, http.MethodPost, "/s/stmarys/students", validForm(), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body)
	}
	if len(repo.students) != 1 {
		t.Fatalf("saved %d students, want 1", len(repo.students))
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Ama Mensah registered.") || !strings.Contains(body, "GHA-123456789-0") {
		t.Errorf("response should confirm and list the new student; got:\n%s", body)
	}
	if strings.Contains(body, "<html") {
		t.Error("htmx response should be a fragment, not a full page")
	}
}

func TestRegisterStudentWithoutJavaScriptRedirects(t *testing.T) {
	handler, _ := newTestServer(t, domain.SchoolActive)

	rec := do(handler, http.MethodPost, "/s/stmarys/students", validForm(), false)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/s/stmarys/students" {
		t.Errorf("got %d to %q, want 303 to /s/stmarys/students", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRegisterStudentShowsErrors(t *testing.T) {
	tests := []struct {
		name    string
		change  func(url.Values)
		wantMsg string
	}{
		{"missing first name", func(f url.Values) { f.Del("first_name") }, "First name is required"},
		{"bad Ghana Card", func(f url.Values) { f.Set("national_id", "123") }, "Ghana Card number must be a Ghana Card number"},
		{"impossible date", func(f url.Values) { f.Set("date_of_birth", "2010-02-31") }, "Date of birth is not a valid date"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler, repo := newTestServer(t, domain.SchoolActive)
			form := validForm()
			tc.change(form)

			rec := do(handler, http.MethodPost, "/s/stmarys/students", form, true)
			if !strings.Contains(rec.Body.String(), tc.wantMsg) {
				t.Errorf("response does not contain %q; got:\n%s", tc.wantMsg, rec.Body)
			}
			if len(repo.students) != 0 {
				t.Errorf("invalid student was saved")
			}
		})
	}
}

func TestDuplicateAdmissionNumberShownOnField(t *testing.T) {
	handler, _ := newTestServer(t, domain.SchoolActive)
	do(handler, http.MethodPost, "/s/stmarys/students", validForm(), true)

	rec := do(handler, http.MethodPost, "/s/stmarys/students", validForm(), true)
	if want := "Admission number is already used by another student"; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("response does not contain %q", want)
	}
}

func TestUserInputIsEscaped(t *testing.T) {
	handler, _ := newTestServer(t, domain.SchoolActive)
	form := validForm()
	form.Set("first_name", "<script>alert(1)</script>")

	rec := do(handler, http.MethodPost, "/s/stmarys/students", form, true)
	if strings.Contains(rec.Body.String(), "<script>alert(1)") {
		t.Error("user input was written into the page unescaped")
	}
}
