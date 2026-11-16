package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	ugbMigrations "github.com/yougeban/ugb-server/migrations"
)

// 文件 ugb-server/cmd/migrate/validation.go — 本文件职责：validation（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/migrate/validation.go
// 搜: validation
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// validateMigrationSource：校验MigrationSource。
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

// validateMigrationResult：校验MigrationResult。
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

// migrationRunner 接口：migrationRunner（见实现）（≈ Java interface）。
type migrationRunner interface {
	Version() (uint, bool, error)
	Up() error
}

// applyReviewedMigrations：应用ReviewedMigrations。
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
