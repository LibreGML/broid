package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	ugbMigrations "github.com/yougeban/ugb-server/migrations"
)

func TestValidateMigrationSource(t *testing.T) {
	minimum, latest := ugbMigrations.MinMigrationVersion, ugbMigrations.LatestVersion
	readFailure := errors.New("injected version query failure")
	for _, tc := range []struct {
		name, environment string
		version           uint
		dirty             bool
		err               error
		wantOK            bool
	}{
		{"production-reviewed-minimum", "production", minimum, false, nil, true},
		{"production-current", "production", latest, false, nil, true},
		{"prod-alias", "prod", minimum, false, nil, true},
		{"staging-reviewed", "staging", minimum, false, nil, true},
		{"unknown-environment-reviewed", "custom", minimum, false, nil, true},
		{"production-too-old", "production", minimum - 1, false, nil, false},
		{"prod-too-old", "prod", minimum - 1, false, nil, false},
		{"staging-too-old", "staging", minimum - 1, false, nil, false},
		{"production-newer", "production", latest + 1, false, nil, false},
		{"local-newer", "local", latest + 1, false, nil, false},
		{"test-newer", "test", latest + 1, false, nil, false},
		{"production-dirty", "production", minimum, true, nil, false},
		{"local-dirty", "local", minimum, true, nil, false},
		{"test-dirty-empty", "test", 0, true, migrate.ErrNilVersion, false},
		{"production-empty", "production", 0, false, migrate.ErrNilVersion, false},
		{"staging-empty", "staging", 0, false, migrate.ErrNilVersion, false},
		{"unknown-environment-empty", "", 0, false, migrate.ErrNilVersion, false},
		{"production-zero", "production", 0, false, nil, false},
		{"local-bootstrap", "local", 0, false, migrate.ErrNilVersion, true},
		{"test-bootstrap-wrapped", "test", 0, false, fmt.Errorf("driver: %w", migrate.ErrNilVersion), true},
		{"local-older", "local", minimum - 1, false, nil, true},
		{"test-zero", "test", 0, false, nil, true},
		{"local-read-failure", "local", 0, false, readFailure, false},
		{"production-read-failure", "production", minimum, false, readFailure, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateMigrationSource(tc.environment, tc.version, tc.dirty, tc.err)
			if (err == nil) != tc.wantOK {
				t.Fatalf("error=%v, wantOK=%v", err, tc.wantOK)
			}
		})
	}
}

func TestValidateMigrationResult(t *testing.T) {
	latest := ugbMigrations.LatestVersion
	for _, tc := range []struct {
		name    string
		version uint
		dirty   bool
		err     error
		wantOK  bool
	}{
		{"exact-clean", latest, false, nil, true},
		{"older", latest - 1, false, nil, false},
		{"newer", latest + 1, false, nil, false},
		{"dirty", latest, true, nil, false},
		{"empty", 0, false, migrate.ErrNilVersion, false},
		{"read-error", latest, false, errors.New("query failed"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateMigrationResult(tc.version, tc.dirty, tc.err); (err == nil) != tc.wantOK {
				t.Fatalf("error=%v, wantOK=%v", err, tc.wantOK)
			}
		})
	}
}

type fakeMigrationRunner struct {
	beforeVersion, afterVersion uint
	beforeDirty, afterDirty     bool
	beforeErr, afterErr, upErr  error
	versionCalls, upCalls       int
}

func (f *fakeMigrationRunner) Version() (uint, bool, error) {
	f.versionCalls++
	if f.versionCalls == 1 {
		return f.beforeVersion, f.beforeDirty, f.beforeErr
	}
	return f.afterVersion, f.afterDirty, f.afterErr
}
func (f *fakeMigrationRunner) Up() error { f.upCalls++; return f.upErr }

func TestApplyReviewedMigrationsChecksBeforeUpAndAfterNoChange(t *testing.T) {
	latest := ugbMigrations.LatestVersion
	for _, tc := range []struct {
		name        string
		environment string
		runner      fakeMigrationRunner
		wantOK      bool
		wantUp      int
	}{
		{"reject-real-newer-before-up", "production", fakeMigrationRunner{beforeVersion: latest + 1}, false, 0},
		{"reject-dirty-before-up", "local", fakeMigrationRunner{beforeVersion: latest, beforeDirty: true}, false, 0},
		{"reject-empty-production-before-up", "production", fakeMigrationRunner{beforeErr: migrate.ErrNilVersion}, false, 0},
		{"reviewed-upgrade", "production", fakeMigrationRunner{beforeVersion: ugbMigrations.MinMigrationVersion, afterVersion: latest}, true, 1},
		{"local-empty-bootstrap", "local", fakeMigrationRunner{beforeErr: migrate.ErrNilVersion, afterVersion: latest}, true, 1},
		{"clean-no-change", "production", fakeMigrationRunner{beforeVersion: latest, afterVersion: latest, upErr: migrate.ErrNoChange}, true, 1},
		{"no-change-does-not-hide-dirty-result", "production", fakeMigrationRunner{beforeVersion: latest, afterVersion: latest, afterDirty: true, upErr: migrate.ErrNoChange}, false, 1},
		{"up-failure", "production", fakeMigrationRunner{beforeVersion: latest, upErr: errors.New("migration failed")}, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version, err := applyReviewedMigrations(tc.environment, &tc.runner)
			if (err == nil) != tc.wantOK {
				t.Fatalf("error=%v, wantOK=%v", err, tc.wantOK)
			}
			if tc.wantOK && version != latest {
				t.Fatal("wrong result version")
			}
			if tc.runner.upCalls != tc.wantUp {
				t.Fatal("Up executed before source validation")
			}
		})
	}
}
