package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/yougeban/ugb-server/internal/config"
	ugbMigrations "github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 文件 ugb-server/cmd/migrate/main.go — 进程入口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/migrate/main.go
// 搜: main
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// mysqlDSNWithMultiStatements：mysqlDSNWithMultiStatements（见实现）。
func mysqlDSNWithMultiStatements(dsn string) string {
	if strings.Contains(dsn, "multiStatements=") {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&multiStatements=true"
	}
	return dsn + "?multiStatements=true"
}

// main：main（见实现）。
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	if cfg.MySQLDSN == "" {
		slog.Error("UGB_MYSQL_DSN is required for migration")
		os.Exit(1)
	}
	db, err := gorm.Open(gormmysql.Open(mysqlDSNWithMultiStatements(cfg.MySQLDSN)), &gorm.Config{})
	if err != nil {
		slog.Error("open mysql", "error", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("get mysql handle", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()
	driver, err := migratemysql.WithInstance(sqlDB, &migratemysql.Config{MigrationsTable: ugbMigrations.TableName})
	if err != nil {
		slog.Error("create migration driver", "error", err)
		os.Exit(1)
	}
	source, err := iofs.New(ugbMigrations.Embedded, ".")
	if err != nil {
		slog.Error("load embedded migrations", "error", err)
		os.Exit(1)
	}
	m, err := migrate.NewWithInstance("iofs", source, "mysql", driver)
	if err != nil {
		slog.Error("load migrations", "error", err)
		os.Exit(1)
	}
	version, err := applyReviewedMigrations(cfg.Env, m)
	if err != nil {
		slog.Error("reviewed migration failed", "error", err)
		os.Exit(1)
	}
	fmt.Printf("ugb migrations current: version=%d\n", version)
}
