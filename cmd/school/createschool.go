package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/Latiftanga/school/internal/config"
	"github.com/Latiftanga/school/internal/domain"
	"github.com/Latiftanga/school/internal/logging"
	"github.com/Latiftanga/school/internal/storage"
)

// runCreateSchool handles `school create-school`, which onboards a new
// school. It uses the admin database connection, because creating a school
// is the one action that is not limited to an existing school.
func runCreateSchool(args []string) error {
	var school domain.School
	flags := flag.NewFlagSet("create-school", flag.ContinueOnError)
	flags.StringVar(&school.Code, "code", "", "unique short code, e.g. stmarys (required)")
	flags.StringVar(&school.Name, "name", "", "full school name (required)")
	flags.StringVar(&school.Motto, "motto", "", "school motto")
	flags.StringVar(&school.LogoURL, "logo-url", "", "https link to the school logo")
	flags.StringVar(&school.Email, "email", "", "contact email")
	flags.StringVar(&school.Phone, "phone", "", "contact phone")
	flags.StringVar(&school.Address, "address", "", "postal or physical address")
	flags.StringVar(&school.GESNumber, "ges-number", "", "Ghana Education Service registration number")
	flags.StringVar(&school.WAECNo, "waec-no", "", "WAEC centre number")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil // -h printed the flag list; not a failure
		}
		return err
	}

	cfg, err := config.LoadAdmin(os.Getenv)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)

	ctx, cancel := context.WithTimeout(context.Background(), databaseConnectTimeout)
	defer cancel()

	admin, err := storage.OpenAdmin(ctx, cfg.AdminDatabaseURL)
	if err != nil {
		return fmt.Errorf("opening admin database: %w", err)
	}
	defer admin.Close()

	created, err := domain.NewOnboardingService(admin).Onboard(ctx, school)
	if err != nil {
		return err
	}

	logger.Info("school created",
		slog.String("id", created.ID.String()),
		slog.String("code", created.Code),
		slog.String("name", created.Name))
	return nil
}
