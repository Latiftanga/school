// Command school runs the School Management System.
//
// Usage:
//
//	school [serve]                          run the web server (default)
//	school migrate up|down|status           manage the database schema
//	school create-school -code C -name N    onboard a new school
//
// Each subcommand lives in its own file (serve.go, migrate.go,
// createschool.go). Those files only wire the application together; the
// business logic is in internal/domain.
package main

import (
	"fmt"
	"os"
)

const usage = `usage:
  school [serve]                          run the web server (default)
  school migrate up|down|status           manage the database schema
  school create-school -code C -name N    onboard a new school (see -h for all flags)`

func main() {
	// Real work happens in run, which returns an error instead of exiting.
	// That keeps a single exit point here and lets deferred cleanup (closing
	// the database) run before the process ends.
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "school: %v\n", err)
		os.Exit(1)
	}
}

// run dispatches to the subcommand named by args[0].
func run(args []string) error {
	if len(args) == 0 {
		return runServe()
	}

	switch args[0] {
	case "serve":
		return runServe()
	case "migrate":
		return runMigrate(args[1:])
	case "create-school":
		return runCreateSchool(args[1:])
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}
