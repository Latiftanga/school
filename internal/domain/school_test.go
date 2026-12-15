package domain

import "testing"

func TestSchoolValidate(t *testing.T) {
	valid := func() School {
		return School{Code: "stmarys", Name: "St. Mary's SHS", Status: SchoolActive}
	}

	tests := []struct {
		name      string
		change    func(s *School)
		wantField string // empty means valid
	}{
		{name: "valid school", change: func(s *School) {}},
		{name: "valid optional fields", change: func(s *School) {
			s.Email = "info@stmarys.edu.gh"
			s.LogoURL = "https://cdn.example.com/logo.png"
		}},
		{name: "code with uppercase", change: func(s *School) { s.Code = "StMarys" }, wantField: "code"},
		{name: "code too short", change: func(s *School) { s.Code = "s" }, wantField: "code"},
		{name: "code with space", change: func(s *School) { s.Code = "st marys" }, wantField: "code"},
		{name: "missing name", change: func(s *School) { s.Name = "" }, wantField: "name"},
		{name: "unknown status", change: func(s *School) { s.Status = "closed" }, wantField: "status"},
		{name: "bad email", change: func(s *School) { s.Email = "not-an-email" }, wantField: "email"},
		{name: "logo over http", change: func(s *School) { s.LogoURL = "http://example.com/logo.png" }, wantField: "logo_url"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := valid()
			tc.change(&s)
			err := s.Validate()

			if tc.wantField == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if !hasFieldError(err, tc.wantField) {
				t.Fatalf("Validate() = %v, want a problem with field %q", err, tc.wantField)
			}
		})
	}
}

func TestSchoolNormalizedLowercasesCode(t *testing.T) {
	if got := (School{Code: " StMarys "}).Normalized().Code; got != "stmarys" {
		t.Errorf("Normalized().Code = %q, want %q", got, "stmarys")
	}
}
