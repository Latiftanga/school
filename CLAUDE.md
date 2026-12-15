# School Management System — Project Conventions

These conventions apply to all code in this repository, whether written by a
human or with an AI assistant. The goal is code that any programmer can read,
understand, and debug on their own.

## 0. Language and target

- The application is written in **Go**.
- It must run well on **memory-limited, low-power devices**. Prefer a small
  binary, low memory use, and fast startup over convenience.
- Prefer the Go standard library. Add a third-party dependency only when it
  saves significant, hard-to-get-right work, and note why in the commit
  message.

## 1. Separation of concerns (core principle)

Separation of concerns is a hallmark of this project. Each package, type, and
function has **one responsibility**.

- Keep these layers distinct:
  - **Configuration**: settings, environment variables, constants.
  - **Data access (storage)**: database queries and persistence. No business
    rules here.
  - **Domain / business logic**: the school's rules (enrolment, grading,
    attendance, etc.). Pure logic, with no direct I/O.
  - **Validation**: checks on input data, kept separate from storage and
    presentation.
  - **Interface / presentation**: HTTP handlers, CLI, or UI. Takes requests,
    hands them to the domain layer, formats the response. No business logic.
- Dependencies flow inward: interface → domain → storage. The domain layer
  must never import the interface layer.
- The domain layer depends on **interfaces** (defined in the domain package)
  for storage, not on concrete database code. This keeps logic testable
  without a database.
- If a function both computes something and reads or writes data, split it.

### Suggested layout

```
cmd/school/        main package: wiring only (load config, build deps, start server)
internal/config/   configuration loading
internal/domain/   business types, rules, and storage interfaces
internal/storage/  implementations of the storage interfaces
internal/http/     HTTP handlers, routing, request/response formatting
```

Code under `internal/` cannot be imported by other modules, which keeps the
boundaries enforced by the compiler.

## 2. Documentation for human programmers

- Every package has a package doc comment (`// Package x ...`) describing its
  purpose and which layer it belongs to.
- Every exported type, function, and method has a doc comment, starting with
  its name (Go convention), covering:
  - what it does,
  - its parameters and return values,
  - the errors it can return,
  - side effects (database writes, network calls, file I/O).
- Comments explain **why**, not what. If the code needs a comment to explain
  *what* it does, rewrite the code to be clearer first.
- Non-obvious decisions (workarounds, trade-offs, business rules taken from
  school policy) are documented at the point where they are implemented.

## 3. Debuggability

- Use descriptive names; avoid abbreviations except Go-idiomatic short names
  in small scopes (`i`, `err`, `ctx`).
- Never ignore an error. Wrap errors with context using
  `fmt.Errorf("loading student %d: %w", id, err)` so the error chain reads as
  a trail back to the cause.
- Define sentinel errors (`var ErrStudentNotFound = errors.New(...)`) for
  conditions callers need to check, and test them with `errors.Is`.
- Use structured logging with the standard `log/slog` package, never
  `fmt.Println`. Log at the right level (`Debug`, `Info`, `Warn`, `Error`)
  and include relevant fields (`slog.Int("student_id", id)`).
- Pass `context.Context` as the first parameter to functions that do I/O, so
  requests can be cancelled and traced.
- Avoid hidden "magic": no package-level mutable state, no `init()` side
  effects beyond trivial setup, no reflection where a plain function would do.
- Keep functions small enough to step through in a debugger (Delve).

## 4. Quality checks

Before committing, the code must pass:

```
gofmt -l .        # must print nothing
go vet ./...
go test ./...
```

## 5. Version control

- Do **not** add AI co-author trailers (e.g. `Co-Authored-By: Claude ...`) to
  commit messages, or "Generated with ..." lines to pull request descriptions.
- Write commit messages that explain what changed and why.
