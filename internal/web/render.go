package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// templateFS holds the HTML templates, embedded in the binary.
//
//go:embed templates
var templateFS embed.FS

// pageNames lists every page template. Each is parsed together with
// layout.html, which provides the shared <html>, header, and footer.
var pageNames = []string{"home.html", "students.html", "error.html"}

// templateFuncs are helper functions callable from templates.
var templateFuncs = template.FuncMap{
	// date formats a date for display, e.g. "14 Mar 2010". Zero dates show
	// as empty rather than "1 Jan 0001".
	"date": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format("2 Jan 2006")
	},
	"fieldArgs": fieldArgs,
}

// fieldData is the data for the "field" template: one labelled form input.
type fieldData struct {
	Name  string // form field name, e.g. "first_name"
	Label string // visible label, e.g. "First name *"
	Type  string // input type: "text", "date", ...
	Value string // current value, kept when the form is shown again
	Error string // full error message, e.g. "First name is required"; empty if none
}

// fieldArgs builds fieldData for the "field" template. Templates can only
// pass one value to a sub-template, so this bundles the arguments.
//
// The error message starts with the label minus any hint, so "First name *"
// and the domain message "is required" become "First name is required".
func fieldArgs(name, label, inputType, value string, errs map[string]string) fieldData {
	f := fieldData{Name: name, Label: label, Type: inputType, Value: value}
	if msg, ok := errs[name]; ok {
		short := label
		if i := strings.IndexAny(short, "*("); i > 0 {
			short = strings.TrimSpace(short[:i])
		}
		f.Error = short + " " + msg
	}
	return f
}

// renderer holds the parsed templates, one set per page.
//
// Each page gets its own set (layout + page) so that blocks with the same
// name in different pages, such as "content", do not overwrite each other.
type renderer struct {
	pages map[string]*template.Template
}

// newRenderer parses every template. html/template escapes all data, so text
// typed by users can never inject HTML or scripts into a page.
func newRenderer() (*renderer, error) {
	r := &renderer{pages: make(map[string]*template.Template)}
	for _, name := range pageNames {
		t, err := template.New(name).Funcs(templateFuncs).
			ParseFS(templateFS, "templates/layout.html", "templates/"+name)
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", name, err)
		}
		r.pages[name] = t
	}
	return r, nil
}

// render executes block from page's template set and writes it with status.
//
// Use block "layout" for a full page, or a named block (e.g. "students") to
// send just that fragment, which is what htmx requests expect.
//
// The output is built in memory first: if the template fails halfway, the
// user gets a clean error page instead of half a page, and the cause is logged.
func (a *app) render(w http.ResponseWriter, r *http.Request, status int, page, block string, data any) {
	t, ok := a.pages.pages[page]
	if !ok {
		a.serverError(w, r, fmt.Errorf("unknown page template %q", page))
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, block, data); err != nil {
		a.serverError(w, r, fmt.Errorf("rendering %s/%s: %w", page, block, err))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// errorPage is the data for error.html.
type errorPage struct {
	Title   string
	Message string
}

// showError renders a friendly error page with status.
func (a *app) showError(w http.ResponseWriter, r *http.Request, status int, title, message string) {
	a.render(w, r, status, "error.html", "layout", errorPage{Title: title, Message: message})
}

// serverError logs err with the request details and shows a generic 500
// page. The real error is never shown to the user, because it may contain
// internal details; look for "request failed" in the logs instead.
func (a *app) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.Logger.ErrorContext(r.Context(), "request failed",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.String("error", err.Error()))

	// Plain text, not a template: if templates are what failed, rendering an
	// error template could fail the same way.
	http.Error(w, "Something went wrong. Please try again.", http.StatusInternalServerError)
}
