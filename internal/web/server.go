// Package web is the HTTP interface of the application.
//
// Layer: interface / presentation. Handlers here decode requests, call the
// domain services, and render HTML pages (html/template + htmx). They contain
// no business rules and never touch the database directly.
//
// The package is named "web" rather than "http" so it does not clash with
// the standard library's net/http package.
//
// Files:
//
//	server.go    routes and the interfaces this package needs
//	render.go    loads templates and writes pages
//	home.go      the home page (pick a school)
//	students.go  student list and registration
//	forms.go     converting form input into domain values
//	health.go    GET /healthz
//	middleware.go request logging
//	templates/   HTML templates
//	static/      CSS and htmx, served at /static/
package web

import (
	"context"
	"embed"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/Latiftanga/school/internal/domain"
)

// staticFS holds the CSS and JavaScript served at /static/. They are
// embedded in the binary, so the app needs no files on disk and works on
// school networks without internet access.
//
//go:embed static
var staticFS embed.FS

// HealthChecker reports whether a dependency the app needs is working.
// storage.DB satisfies it; tests use a fake.
type HealthChecker interface {
	Ping(ctx context.Context) error
}

// SchoolFinder finds the school named in a URL. domain.SchoolService
// satisfies it.
type SchoolFinder interface {
	ByCode(ctx context.Context, code string) (domain.School, error)
}

// StudentManager is the student use cases the pages need.
// domain.StudentService satisfies it.
type StudentManager interface {
	List(ctx context.Context, schoolID uuid.UUID) ([]domain.Student, error)
	Register(ctx context.Context, schoolID uuid.UUID, student domain.Student) (domain.Student, error)
}

// Dependencies lists everything the HTTP layer needs. main builds these and
// passes them in. The interfaces are declared in this package, where they are
// used, so this package does not depend on how they are implemented.
type Dependencies struct {
	Logger   *slog.Logger
	Database HealthChecker
	Schools  SchoolFinder
	Students StudentManager
}

// app carries the dependencies to every handler. Handlers are methods on it,
// so each one can reach the logger, services, and templates.
type app struct {
	Dependencies
	pages *renderer
}

// NewHandler builds the application's router with every route and the
// request-logging middleware applied. It returns an error if the HTML
// templates fail to parse, so a broken template stops startup instead of
// failing on the first request.
//
// Routes use the standard library's pattern syntax: "METHOD /path/{param}".
// Every school page lives under /s/{code}/, where code is the school code.
func NewHandler(deps Dependencies) (http.Handler, error) {
	pages, err := newRenderer()
	if err != nil {
		return nil, fmt.Errorf("loading templates: %w", err)
	}
	a := &app{Dependencies: deps, pages: pages}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler(deps.Logger, deps.Database))
	mux.Handle("GET /static/", http.FileServerFS(staticFS))

	mux.HandleFunc("GET /{$}", a.home)      // {$} = exactly "/", not every path
	mux.HandleFunc("GET /go", a.goToSchool) // home page form submits here
	mux.HandleFunc("GET /s/{code}/students", a.listStudents)
	mux.HandleFunc("POST /s/{code}/students", a.registerStudent)

	return logRequests(deps.Logger, mux), nil
}
