package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	mysqlclient "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	ugbMigrations "github.com/yougeban/ugb-server/migrations"
)

type observedMySQLRunner struct {
	runner  *migrate.Migrate
	upCalls int
	upError error
}

func (r *observedMySQLRunner) Version() (uint, bool, error) { return r.runner.Version() }
func (r *observedMySQLRunner) Up() error                    { r.upCalls++; r.upError = r.runner.Up(); return r.upError }

// This fixture never uses a shared/production schema. Both the supplied DSN
// and the fixed disposable destination must have the isolated test prefix.
func TestMySQLReviewedMigrationRunner(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL DSN not configured")
	}
	cfg, err := mysqlclient.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated test DSN")
	}
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 30 * time.Second
	cfg.WriteTimeout = 15 * time.Second
	cfg.MultiStatements = true
	cfg.ParseTime = true
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("cannot open isolated MySQL")
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := admin.PingContext(ctx); err != nil {
		t.Fatal("isolated MySQL is unavailable")
	}
	const fixture = "ugb_auth_test_migration_wavea"
	// Intentionally no IF NOT EXISTS: never erase a fixture we did not create.
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE `"+fixture+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		t.Fatal("cannot create fixed isolated migration fixture; verify privileges or leftover fixture")
	}
	defer func() {
		cleanupCtx, done := context.WithTimeout(context.Background(), 15*time.Second)
		defer done()
		if _, err := admin.ExecContext(cleanupCtx, "DROP DATABASE `"+fixture+"`"); err != nil {
			t.Error("failed to clean fixed isolated migration fixture")
		}
	}()
	cfg.DBName = fixture
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("cannot open isolated migration fixture")
	}
	defer db.Close()
	driver, err := migratemysql.WithInstance(db, &migratemysql.Config{MigrationsTable: ugbMigrations.TableName})
	if err != nil {
		t.Fatal("cannot initialize isolated migration driver")
	}
	source, err := iofs.New(ugbMigrations.Embedded, ".")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := migrate.NewWithInstance("iofs", source, "mysql", driver)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		sourceErr, dbErr := runner.Close()
		if sourceErr != nil || dbErr != nil {
			t.Error("failed to close isolated migration runner")
		}
	}()
	if _, err := db.ExecContext(ctx, "INSERT INTO ugb_schema_migrations (version, dirty) VALUES (?, ?)", ugbMigrations.MinMigrationVersion, false); err != nil {
		t.Fatal("cannot seed isolated version metadata")
	}
	assertState := func(t *testing.T, version uint, dirty bool) {
		t.Helper()
		var got uint
		var gotDirty bool
		var count int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ugb_schema_migrations").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatal("migration metadata row count changed")
		}
		if err := db.QueryRowContext(ctx, "SELECT version, dirty FROM ugb_schema_migrations").Scan(&got, &gotDirty); err != nil {
			t.Fatal(err)
		}
		if got != version || gotDirty != dirty {
			t.Fatalf("metadata changed: got %d/%v, want %d/%v", got, gotDirty, version, dirty)
		}
	}
	t.Run("reviewed_source_to_latest", func(t *testing.T) {
		observed := &observedMySQLRunner{runner: runner}
		version, err := applyReviewedMigrations("production", observed)
		if err != nil {
			t.Fatal(err)
		}
		if version != ugbMigrations.LatestVersion || observed.upCalls != 1 || observed.upError != nil {
			t.Fatal("real migration did not apply once")
		}
		assertState(t, ugbMigrations.LatestVersion, false)
		var count int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME IN ('ugb_security_operation','ugb_asset_ledger','ugb_auth_refresh_retry','ugb_user_domain_lock')", fixture).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 4 {
			t.Fatal("embedded migration did not create all four security tables")
		}
	})
	if t.Failed() {
		return
	}
	t.Run("latest_returns_real_no_change", func(t *testing.T) {
		observed := &observedMySQLRunner{runner: runner}
		if _, err := applyReviewedMigrations("production", observed); err != nil {
			t.Fatal(err)
		}
		if observed.upCalls != 1 || !errors.Is(observed.upError, migrate.ErrNoChange) {
			t.Fatal("expected actual driver ErrNoChange")
		}
		assertState(t, ugbMigrations.LatestVersion, false)
	})
	for _, tc := range []struct {
		name    string
		version uint
		dirty   bool
	}{
		{"dirty_latest", ugbMigrations.LatestVersion, true},
		{"unreviewed_older", ugbMigrations.MinMigrationVersion - 1, false},
		{"unknown_newer", ugbMigrations.LatestVersion + 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := db.ExecContext(ctx, "UPDATE ugb_schema_migrations SET version=?, dirty=?", tc.version, tc.dirty); err != nil {
				t.Fatal(err)
			}
			observed := &observedMySQLRunner{runner: runner}
			if _, err := applyReviewedMigrations("production", observed); err == nil {
				t.Fatal("unreviewed real metadata was accepted")
			}
			if observed.upCalls != 0 {
				t.Fatal("Up was called on rejected database")
			}
			assertState(t, tc.version, tc.dirty)
		})
	}
}
