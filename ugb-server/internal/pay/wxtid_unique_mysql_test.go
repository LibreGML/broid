package pay

import (
	"context"
	"os"
	"strings"
	"testing"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestMySQLWxTransactionUniqueGuard：#20 回归——
// 两个不同订单携带相同 wx_transaction_id 结算时，DB 唯一键必须拒绝第二单（COUNT 查重的并发兜底）。
func TestMySQLWxTransactionUniqueGuard(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated database")
	}
	cfg.ParseTime = true
	admin, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	const fixture = "ugb_auth_test_pay_wxtid_20261120"
	_ = admin.Exec("DROP DATABASE " + fixture).Error
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a, e := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if e == nil {
			_ = a.Exec("DROP DATABASE " + fixture).Error
			s, _ := a.DB()
			_ = s.Close()
		}
	})
	cfg.DBName = fixture
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	t.Cleanup(func() { _ = sql.Close() })
	if err := db.AutoMigrate(&ugb.RechargeOrder{}); err != nil {
		t.Fatal(err)
	}
	// 模拟线上执行 000113 迁移后的形态。
	up, err := migrations.Embedded.ReadFile("000113_recharge_wx_tid_unique.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(strings.SplitN(string(up), ";", 2)[0]).Error; err != nil {
		t.Fatalf("apply 000113: %v", err)
	}
	// 未支付订单 wx_transaction_id=NULL 可多行（唯一键不约束 NULL）。
	for _, no := range []string{"PENDING-1", "PENDING-2"} {
		if err := db.Create(&ugb.RechargeOrder{OrderNo: no, UserID: 1, AmountFen: 100, Diamond: 10, Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated}).Error; err != nil {
			t.Fatalf("pending %s: %v", no, err)
		}
	}
	// 第一单写入交易号成功。
	if err := db.Model(&ugb.RechargeOrder{}).Where("order_no=?", "PENDING-1").
		Update("wx_transaction_id", "4200001234567890").Error; err != nil {
		t.Fatal(err)
	}
	// 第二单同交易号必须被唯一键拒绝。
	if err := db.Model(&ugb.RechargeOrder{}).Where("order_no=?", "PENDING-2").
		Update("wx_transaction_id", "4200001234567890").Error; err == nil {
		t.Fatal("duplicate wx_transaction_id must violate uk_ugb_recharge_wx_tid (#20)")
	}
	// 其它订单不同交易号不受影响。
	if err := db.Model(&ugb.RechargeOrder{}).Where("order_no=?", "PENDING-2").
		Update("wx_transaction_id", "4200009876543210").Error; err != nil {
		t.Fatalf("distinct tid rejected: %v", err)
	}
	_ = context.Background()
}
