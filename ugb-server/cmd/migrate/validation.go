package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	ugbMigrations "github.com/yougeban/ugb-server/migrations"
)

// Validate the database's own version, never a deployment-side version file.
// Only explicit local/test environments may bootstrap an empty or older schema.
func validateMigrationSource(environment string, version uint, dirty bool, versionErr error) error {
	if dirty {
		return fmt.Errorf("refusing dirty migration source at version %d", version)
	}
	if version > ugbMigrations.LatestVersion {
		return fmt.Errorf("database version %d exceeds embedded latest %d", version, ugbMigrations.LatestVersion)
	}
	environment = strings.ToLower(strings.TrimSpace(environment))
	bootstrap := environment == "local" || environment == "test"
	if versionErr != nil {
		if bootstrap && errors.Is(versionErr, migrate.ErrNilVersion) {
			return nil
		}
		return fmt.Errorf("read migration source version: %w", versionErr)
	}
	if !bootstrap && version < ugbMigrations.MinMigrationVersion {
		return fmt.Errorf("database version %d is below reviewed migration source %d", version, ugbMigrations.MinMigrationVersion)
	}
	return nil
}

func validateMigrationResult(version uint, dirty bool, versionErr error) error {
	if versionErr != nil {
		return fmt.Errorf("read migration result version: %w", versionErr)
	}
	if dirty {
		return fmt.Errorf("migration ended dirty at version %d", version)
	}
	if version != ugbMigrations.LatestVersion {
		return fmt.Errorf("migration ended at version %d, want exactly %d", version, ugbMigrations.LatestVersion)
	}
	return nil
}

type migrationRunner interface {
	Version() (uint, bool, error)
	Up() error
}

func applyReviewedMigrations(environment string, runner migrationRunner) (uint, error) {
	version, dirty, err := runner.Version()
	if err := validateMigrationSource(environment, version, dirty, err); err != nil {
		return 0, err
	}
	if err := runner.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, fmt.Errorf("apply migrations: %w", err)
	}
	version, dirty, err = runner.Version()
	if err := validateMigrationResult(version, dirty, err); err != nil {
		return 0, err
	}
	return version, nil
}
