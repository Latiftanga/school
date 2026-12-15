// Package domain holds the school's business types and rules.
//
// Layer: domain (business logic). This is the heart of the application:
// students, classes, attendance, grades, and the rules that govern them.
//
// Rules for this package:
//   - It must not import net/http, database drivers, or any other
//     infrastructure package. It knows nothing about how data is stored or
//     how requests arrive.
//   - When it needs to load or save data, it declares a small interface here
//     (e.g. StudentRepository) and internal/storage implements it. This lets
//     the rules be tested with in-memory fakes, without a database.
//
// The package is empty until the first feature is added.
package domain
