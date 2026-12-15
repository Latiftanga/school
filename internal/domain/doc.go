// Package domain holds the school's business types and rules.
//
// Layer: domain (business logic). This is the heart of the application:
// schools, students, and the rules that govern them.
//
// Rules for this package:
//   - It must not import net/http, database drivers, or any other
//     infrastructure package. It knows nothing about how data is stored or
//     how requests arrive. (It does use github.com/google/uuid, which is a
//     plain value type, not infrastructure.)
//   - When it needs to load or save data, it declares a small interface here
//     (e.g. StudentRepository) and internal/storage implements it. This lets
//     the rules be tested with in-memory fakes, without a database.
//
// Files:
//
//	school.go    School type, its rules, and its storage interfaces
//	student.go   Student type, its rules, and its storage interface
//	services.go  use cases (onboard a school, register a student, ...)
//	errors.go    sentinel errors and the ValidationError type
package domain
