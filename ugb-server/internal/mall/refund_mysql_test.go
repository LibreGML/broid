package mall

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
	"github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newRefundFixture 起一个隔离库：AutoMigrate 业务表 + 手跑 000073（ugb_asset_ledger 唯一键）。
func newRefundFixture(t *testing.T) *gorm.DB {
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
	admin, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	const fixture = "ugb_auth_test_mall_refund_20261120"
	_ = admin.Exec("DROP DATABASE " + fixture).Error
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if err == nil {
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
	if err := db.AutoMigrate(
		&ugb.MallOrder{}, &ugb.MallProduct{}, &ugb.MallMerchantPayable{},
		&ugb.Wallet{},
	); err != nil {
		t.Fatal(err)
	}
	data, err := migrations.Embedded.ReadFile("000073_security_foundation.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	// 只执行建 ugb_asset_ledger 的语句块（000073 含多表，AutoMigrate 已覆盖其余）。
	// 按 ; 切分完整语句，避免逐行执行被 CRLF/跨行 DDL 拆坏。
	var ledgerDDL []string
	inLedger := false
	var buf strings.Builder
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") {
			continue
		}
		if strings.Contains(line, "CREATE TABLE IF NOT EXISTS ugb_asset_ledger") {
			inLedger = true
		}
		if inLedger {
			buf.WriteString(line)
			buf.WriteString("\n")
			if strings.HasSuffix(trimmed, ";") {
				ledgerDDL = append(ledgerDDL, strings.TrimSpace(buf.String()))
				buf.Reset()
				if len(ledgerDDL) > 0 && strings.Contains(ledgerDDL[len(ledgerDDL)-1], "ENGINE=InnoDB") {
					inLedger = false
				}
			}
		}
	}
	if len(ledgerDDL) == 0 {
		t.Fatal("ugb_asset_ledger DDL not found in 000073")
	}
	for _, stmt := range ledgerDDL {
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatalf("ledger ddl: %v (stmt=%q)", err, stmt)
		}
	}
	// AutoMigrate 补齐 000073 原文没有的拆分列（delta_welfare 等，84 迁移才加）。
	// 用 gormstatement 逐列加，避免 AutoMigrate 重建索引时对 ascii VARBINARY 报键长错。
	for _, ddl := range []string{
		"ALTER TABLE ugb_asset_ledger ADD COLUMN delta_welfare BIGINT NOT NULL DEFAULT 0",
		"ALTER TABLE ugb_asset_ledger ADD COLUMN delta_paid BIGINT NOT NULL DEFAULT 0",
		"ALTER TABLE ugb_asset_ledger ADD COLUMN balance_welfare_after BIGINT NOT NULL DEFAULT 0",
		"ALTER TABLE ugb_asset_ledger ADD COLUMN balance_paid_after BIGINT NOT NULL DEFAULT 0",
	} {
		if err := db.Exec(ddl).Error; err != nil && !strings.Contains(err.Error(), "Duplicate column") {
			t.Fatalf("ledger alter: %v", err)
		}
	}
	// 双池开关探测依赖 ugb_wallet.balance_welfare 列（AutoMigrate 已带）+ 福利池行（000085 schema 手工建）。
	if err := db.Exec("CREATE TABLE IF NOT EXISTS ugb_welfare_pool (id TINYINT NOT NULL PRIMARY KEY DEFAULT 1, total BIGINT NOT NULL DEFAULT 500000000, issued BIGINT NOT NULL DEFAULT 0, frozen BIGINT NOT NULL DEFAULT 0, register_slots_used INT NOT NULL DEFAULT 0, updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4").Error; err != nil {
		t.Fatalf("welfare pool ddl: %v", err)
	}
	if err := db.Exec("INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 500000000, 0, 0) ON DUPLICATE KEY UPDATE total=VALUES(total), frozen=VALUES(frozen)").Error; err != nil {
		t.Fatalf("welfare pool seed: %v", err)
	}
	return db
}

func refundSeedOrder(t *testing.T, db *gorm.DB, orderNo string, welfare, paid int64) int64 {
	t.Helper()
	p := &ugb.MallProduct{ShopID: 1, Title: "混合支付测试品", SKU: "TEST-REFUND", Status: "ON", Stock: 10, PriceDiamond: welfare + paid, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := db.Create(p).Error; err != nil {
		t.Fatal(err)
	}
	o := &ugb.MallOrder{
		OrderNo: orderNo, UserID: 9001, ShopID: 1, ProductID: p.ID, ProductTitle: p.Title,
		Qty: 1, PayCurrency: "DIAMOND", PayChannel: "WALLET",
		Amount: welfare + paid, AmountU: welfare + paid, WelfareDebit: welfare, PaidDebit: paid,
		Status: "PAID", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := db.Create(o).Error; err != nil {
		t.Fatal(err)
	}
	return o.ID
}

// TestMySQLMixedDualPoolRefundWritesBothLedgerRows：混合双池退款必须落两条流水且事务不回滚（#15 回归）。
func TestMySQLMixedDualPoolRefundWritesBothLedgerRows(t *testing.T) {
	db := newRefundFixture(t)
	ctx := context.Background()
	svc := NewService(New(db))
	orderID := refundSeedOrder(t, db, "REFUND-MIX-001", 3, 7)

	out, err := svc.AdminRefundOrder(ctx, orderID, "工单#15回归")
	if err != nil {
		t.Fatalf("mixed-pool refund failed: %v", err)
	}
	if out.CreditWelfare != 3 || out.CreditPaid != 7 {
		t.Fatalf("refund split wrong: %+v", out)
	}
	var rows []ugb.AssetLedger
	if err := db.Where("user_id=? AND biz_type=?", 9001, "MALL_REFUND").Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 MALL_REFUND ledger rows, got %d", len(rows))
	}
	if rows[0].BizID != "refund:REFUND-MIX-001:W" || rows[1].BizID != "refund:REFUND-MIX-001:P" {
		t.Fatalf("bizIDs = %q,%q want :W/:P split", rows[0].BizID, rows[1].BizID)
	}
	if rows[0].DeltaWelfare != 3 || rows[1].DeltaPaid != 7 {
		t.Fatalf("deltas = %+v", rows)
	}
	var w ugb.Wallet
	if err := db.Where("user_id=?", 9001).Take(&w).Error; err != nil {
		t.Fatal(err)
	}
	if w.BalanceWelfare != 3 || w.BalancePaid != 7 {
		t.Fatalf("balances = welfare:%d paid:%d, want 3/7", w.BalanceWelfare, w.BalancePaid)
	}
	// 幂等重放：再次退款不产生第三条流水。
	if _, err := svc.AdminRefundOrder(ctx, orderID, "replay"); err != nil {
		t.Fatalf("replay refund failed: %v", err)
	}
	var n int64
	db.Model(&ugb.AssetLedger{}).Where("user_id=? AND biz_type=?", 9001, "MALL_REFUND").Count(&n)
	if n != 2 {
		t.Fatalf("replay added rows: %d", n)
	}
}

// TestMySQLWelfareOnlyRefundSingleRow：纯福利退款仍只落一条（:W），不回归。
func TestMySQLWelfareOnlyRefundSingleRow(t *testing.T) {
	db := newRefundFixture(t)
	svc := NewService(New(db))
	orderID := refundSeedOrder(t, db, "REFUND-W-001", 5, 0)
	if _, err := svc.AdminRefundOrder(context.Background(), orderID, "纯福利"); err != nil {
		t.Fatalf("welfare-only refund failed: %v", err)
	}
	var rows []ugb.AssetLedger
	db.Where("user_id=? AND biz_type=?", 9001, "MALL_REFUND").Find(&rows)
	if len(rows) != 1 || rows[0].BizID != "refund:REFUND-W-001:W" {
		t.Fatalf("rows=%+v", rows)
	}
}

// TestLegacyBizIDStillUniquenessGuarded：直接插同 bizID 两行必须被唯一键拒绝（证明唯一键在位）。
func TestLegacyBizIDStillUniquenessGuarded(t *testing.T) {
	db := newRefundFixture(t)
	ctx := context.Background()
	if err := ugb.EnsureWallet(ctx, db, 9002); err != nil {
		t.Fatal(err)
	}
	if _, err := walletpkg.CreditPaid(ctx, db, 9002, 1, "MALL_REFUND", "refund:LEGACY:1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := walletpkg.CreditPaid(ctx, db, 9002, 1, "MALL_REFUND", "refund:LEGACY:1", nil); err == nil {
		t.Fatal("duplicate bizID must violate uq_asset_ledger_business")
	}
	// 不同 bizID 正常写入（新格式 :W/:P 能共存）。
	if _, err := walletpkg.CreditPaid(ctx, db, 9002, 1, "MALL_REFUND", "refund:LEGACY:1:P", nil); err != nil {
		t.Fatalf("distinct bizID insert failed: %v", err)
	}
}
