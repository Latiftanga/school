package domain

import (
	"context"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SchoolStatus is whether a school may use the system.
type SchoolStatus string

const (
	SchoolActive    SchoolStatus = "active"
	SchoolSuspended SchoolStatus = "suspended"
)

// Valid reports whether s is a known status.
func (s SchoolStatus) Valid() bool {
	return s == SchoolActive || s == SchoolSuspended
}

// School is one tenant: an institution using the system. All of its data
// (students, classes, ...) is isolated from every other school.
type School struct {
	ID        uuid.UUID
	Code      string // short unique handle, e.g. "stmarys"; lowercase letters, digits, hyphens
	Name      string
	Motto     string
	LogoURL   string // https link to the logo image; may be empty
	Email     string
	Phone     string
	Address   string
	GESNumber string // Ghana Education Service registration number; may be empty
	WAECNo    string // WAEC centre number; may be empty
	Status    SchoolStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// schoolCodePattern must match the schools_code_format check in the database.
var schoolCodePattern = regexp.MustCompile(`^[a-z0-9-]{2,40}$`)

// Normalized returns a copy of s with surrounding spaces trimmed and the code
// lowercased, so " StMarys " and "stmarys" are treated as the same code.
func (s School) Normalized() School {
	s.Code = strings.ToLower(strings.TrimSpace(s.Code))
	s.Name = strings.TrimSpace(s.Name)
	s.Motto = strings.TrimSpace(s.Motto)
	s.LogoURL = strings.TrimSpace(s.LogoURL)
	s.Email = strings.TrimSpace(s.Email)
	s.Phone = strings.TrimSpace(s.Phone)
	s.Address = strings.TrimSpace(s.Address)
	s.GESNumber = strings.TrimSpace(s.GESNumber)
	s.WAECNo = strings.TrimSpace(s.WAECNo)
	return s
}

// Validate checks the school's business rules and returns a
// *ValidationError listing every problem, or nil if the school is valid.
// Call Normalized first.
func (s School) Validate() error {
	var v validator
	v.check(schoolCodePattern.MatchString(s.Code), "code",
		"must be 2-40 lowercase letters, digits, or hyphens")
	v.check(s.Name != "", "name", "is required")
	v.check(s.Status.Valid(), "status", "must be active or suspended")
	if s.Email != "" {
		_, err := mail.ParseAddress(s.Email)
		v.check(err == nil, "email", "is not a valid email address")
	}
	if s.LogoURL != "" {
		v.check(isHTTPSURL(s.LogoURL), "logo_url", "must be an https:// link")
	}
	return v.err()
}

// isHTTPSURL reports whether raw is an absolute https URL with a host.
func isHTTPSURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// SchoolRepository is the storage the app needs for the current school.
// Implementations must only return the school identified by schoolID.
type SchoolRepository interface {
	// SchoolIDByCode returns the ID of the school with the given code (as
	// used in URLs), or ErrSchoolNotFound. It reveals nothing else.
	SchoolIDByCode(ctx context.Context, code string) (uuid.UUID, error)

	// GetSchool returns the school, or ErrSchoolNotFound.
	GetSchool(ctx context.Context, schoolID uuid.UUID) (School, error)
}

// SchoolRegistry creates schools. It is an administrator capability: it
// works across all schools, so it is kept separate from SchoolRepository and
// is never given to the web app.
type SchoolRegistry interface {
	// CreateSchool stores a new school and returns it with ID and timestamps
	// set. It returns ErrDuplicateSchoolCode, ErrDuplicateGESNumber, or
	// ErrDuplicateWAECNo when those values are already taken.
	CreateSchool(ctx context.Context, school School) (School, error)
}
