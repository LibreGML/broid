package gift

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func securityFoundation(t *testing.T, db *gorm.DB, activate ...bool) {
	t.Helper()
	data, err := migrations.Embedded.ReadFile("000073_security_foundation.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			lines = append(lines, line)
		}
	}
	for _, statement := range regexp.MustCompile(`;[\t ]*(?:\r?\n|$)`).Split(strings.Join(lines, "\n"), -1) {
		if strings.TrimSpace(statement) != "" {
			if err := db.Exec(statement).Error; err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := securityops.Prepare(context.Background(), db, len(activate) == 0 || activate[0]); err != nil {
		t.Fatal(err)
	}
}

// 银币兑换已废除；保留 foundation 探针确认 assets 门禁仍可用。
func TestMySQLAssetsGateStillBoots(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL DSN not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated database")
	}
	cfg.ParseTime = true
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated database unavailable")
	}
	adminSQL, _ := db.DB()
	defer adminSQL.Close()
	const fixture = "ugb_auth_test_assets_u_20261023"
	if err := db.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal("cannot create owned fixture", err)
	}
	defer func() { _ = db.Exec("DROP DATABASE " + fixture) }()
	cfg.DBName = fixture
	db, err = gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	if err := db.AutoMigrate(&ugb.Wallet{}); err != nil {
		t.Fatal(err)
	}
	securityFoundation(t, db, true)
	on, err := securityops.AssetsEnabled(db)
	if err != nil || !on {
		t.Fatalf("assets gate: on=%v err=%v", on, err)
	}
}
