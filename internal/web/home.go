package web

import (
	"net/http"
	"net/url"
	"strings"
)

// home shows the start page, where the user types their school code.
//
// Temporary: once login exists, users will be sent to their own school
// automatically and this page will become the sign-in page.
func (a *app) home(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusOK, "home.html", "layout", nil)
}

// goToSchool receives the home page form (?code=...) and redirects to that
// school's student list. The school is checked there, not here, so an unknown
// code shows the normal "school not found" page.
func (a *app) goToSchool(w http.ResponseWriter, r *http.Request) {
	code := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("code")))
	if code == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	// PathEscape so a code with odd characters cannot alter the URL.
	http.Redirect(w, r, "/s/"+url.PathEscape(code)+"/students", http.StatusSeeOther)
}
