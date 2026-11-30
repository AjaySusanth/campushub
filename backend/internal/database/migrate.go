package database

import (
	"errors"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"net/url"
	"strings"
)

func RunMigrations(dbURL, migrationsPath string) error {
	parsedURL, err := url.Parse(dbURL)
	if err != nil {
		return fmt.Errorf("failed to parse migration database URL: %w", err)
	}

	// golang-migrate pgx/v5 driver requires the "pgx5" scheme
	if parsedURL.Scheme == "postgres" || parsedURL.Scheme == "postgresql" {
		parsedURL.Scheme = "pgx5"
	}
	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationsPath),
		parsedURL.String(),
	)

	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", sanitizeURLError(err, parsedURL))
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to apply migrations: %w", sanitizeURLError(err, parsedURL))
	}

	return nil

}

// sanitizeURLError scrubs any raw passwords from the error message.
func sanitizeURLError(err error, u *url.URL) error {
	if err == nil || u == nil || u.User == nil {
		return err
	}
	if password, ok := u.User.Password(); ok && password != "" {
		if strings.Contains(err.Error(), password) {
			return errors.New(strings.ReplaceAll(err.Error(), password, "xxxxx"))
		}
	}
	return err
}
