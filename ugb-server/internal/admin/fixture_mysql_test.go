package admin

import (
	"os"
	"strings"
	"testing"

	driver "github.com/go-sql-driver/mysql"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// openAdminFixture 创建隔离库并迁移 admin 测试所需的最小表。
// 与既有 MySQL 测试同一约定：库名必须 ugb_auth_test_ 开头，结束即 DROP。
func openAdminFixture(t *testing.T, name string) *gorm.DB {
	t.Helper()
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated database")
	}
	cfg.ParseTime = true
	admin, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	const prefix = "ugb_auth_test_"
	if !strings.HasPrefix(prefix+name, "ugb_auth_test_") || strings.ContainsAny(name, "; `'\"") {
		t.Fatal("unsafe fixture name")
	}
	fixture := prefix + name
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := admin.Exec("DROP DATABASE " + fixture).Error; err != nil {
			t.Error(err)
		}
		_ = adminSQL.Close()
	})
	cfg.DBName = fixture
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	t.Cleanup(func() { _ = sql.Close() })
	if err := db.AutoMigrate(
		&AdminUser{}, &AdminAudit{}, &MediaAudit{},
		&ugb.Media{}, &ugb.RechargeOrder{}, &ugb.UserAvatar{}, &ugb.UserPhoto{},
		&ugb.TrendComment{}, &ugb.Topic{}, &ugb.ChatSticker{}, &ugb.Wallet{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}
