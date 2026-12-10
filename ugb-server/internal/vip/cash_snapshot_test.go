package vip

// cash_snapshot_test.go — 现金 VIP 按下单快照履约（#72）。
//
// 为什么单独一个文件：履约原来按「付款时」的在售套餐行执行，
// 下单到回调之间一旦下架/改天数/改赠币，就会出现三种事故：
//   - 下架 → PLAN_NOT_FOUND，MarkPaid 回滚、回调 FAIL，钱收了却没会员；
//   - 改天数/赠币 → 按新值履约，付旧价拿新权益；
//   - 紫钻已生效 → 直接拒单，钱收了却没有账单可查。
// 这里按 #72 的验收逐条锁定「按下单快照履约、付后不拒单」。

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
)

// openCashFixture 建一个含会员、钱包、流水、赠币领取的隔离库。
func openCashFixture(t *testing.T, suffix string) *gorm.DB {
	t.Helper()
	db := vipFixture(t, suffix)
	if err := db.AutoMigrate(
		&ugb.Wallet{}, &ugb.AssetLedger{}, &ugb.VipTierGiftClaim{},
		&ugb.VipOrder{}, &ugb.VipMembership{}, &ugb.VipPlanConfig{},
		&ugb.RechargeOrder{}, &ugb.UserDomainLock{}, &ugb.SecurityOperation{},
	); err != nil {
		t.Fatalf("建现金会员表失败: %v", err)
	}
	// 履约与退款都要读写安全操作回执（幂等 + 行锁），缺表会直接报错。
	if err := securityops.Prepare(context.Background(), db, true); err != nil {
		t.Fatalf("准备资产门禁失败: %v", err)
	}
	return db
}

// TestFulfillCashPaidUsesOrderSnapshot 锁定 #72 F1：按下单快照履约。
//
// 表里放的是「改后的新套餐」（天数 30→365、赠币 980→0），
// 而订单快照是下单当时的（30 天、980 赠币）：
// 履约必须按快照，否则用户付旧价拿到 365 天。
func TestFulfillCashPaidUsesOrderSnapshot(t *testing.T) {
	db := openCashFixture(t, "snap_days")
	ctx := context.Background()
	now := time.Now().UTC()
	// 下单后套餐被改成 365 天、赠币清零。
	if err := db.Create(&ugb.VipPlanConfig{
		ID: "red_30", Tier: "RED", Name: "红钻", Subtitle: "30天会员", Days: 365,
		PriceFen: 9800, PriceYuan: 98, GiftU: 0, Sort: 20, Enabled: true,
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewService(New(db))
	snap := CashSnapshot{PlanID: "red_30", Tier: "RED", Name: "红钻会员·30天会员", Days: 30, GiftU: 980}
	err := db.Transaction(func(tx *gorm.DB) error {
		return svc.FulfillCashPaid(ctx, tx, 5001, snap, "cash-snap-days")
	})
	if err != nil {
		t.Fatalf("履约失败: %v", err)
	}
	var mem ugb.VipMembership
	if err := db.Where("user_id = ?", 5001).Take(&mem).Error; err != nil {
		t.Fatalf("读会员失败: %v", err)
	}
	if mem.Tier != "RED" {
		t.Fatalf("钻级=%s 期望 RED", mem.Tier)
	}
	if mem.ExpireAt == nil {
		t.Fatal("会员到期时间缺失")
	}
	// 必须按快照的 30 天，而不是表里的 365 天（容差 1 分钟）。
	want := now.Add(30 * 24 * time.Hour)
	if diff := mem.ExpireAt.Sub(want); diff > time.Minute || diff < -time.Minute {
		t.Fatalf("到期时间偏离快照 30 天过多: %v", diff)
	}
	// 赠币同样按快照 980 入账。
	var wallet ugb.Wallet
	if err := db.Where("user_id = ?", 5001).Take(&wallet).Error; err != nil {
		t.Fatalf("读钱包失败: %v", err)
	}
	if wallet.BalancePaid != 980 {
		t.Fatalf("赠币=%d 期望 980（按下单快照）", wallet.BalancePaid)
	}
}

// TestFulfillCashPaidDelistedPlanStillFulfils 锁定 #72 F1：下架后仍履约。
//
// 这是 #72 描述的核心事故：下单后套餐被下架，回调时 FindPlanForCheckout 返回
// 未找到，MarkPaid 整体回滚、回调 FAIL，用户付了钱却没有会员。
func TestFulfillCashPaidDelistedPlanStillFulfils(t *testing.T) {
	db := openCashFixture(t, "snap_delisted")
	ctx := context.Background()
	now := time.Now().UTC()
	// 套餐已下架（enabled=0）：FindPlanForCheckout 查不到。
	if err := db.Create(&ugb.VipPlanConfig{
		ID: "blue_7", Tier: "BLUE", Name: "蓝钻", Subtitle: "7天会员", Days: 7,
		PriceFen: 5800, PriceYuan: 58, GiftU: 580, Sort: 10, Enabled: false,
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewService(New(db))
	snap := CashSnapshot{PlanID: "blue_7", Tier: "BLUE", Name: "蓝钻会员·7天会员", Days: 7, GiftU: 580}
	err := db.Transaction(func(tx *gorm.DB) error {
		return svc.FulfillCashPaid(ctx, tx, 5002, snap, "cash-delisted")
	})
	if err != nil {
		t.Fatalf("下架后履约失败（钱已收不能拒单）: %v", err)
	}
	var mem ugb.VipMembership
	if err := db.Where("user_id = ?", 5002).Take(&mem).Error; err != nil {
		t.Fatalf("读会员失败: %v", err)
	}
	if mem.Tier != "BLUE" {
		t.Fatalf("钻级=%s 期望 BLUE", mem.Tier)
	}
}

// TestFulfillCashPaidPurpleCoveredBecomesRefundRequired 锁定 #72 F1b/F6。
//
// 紫钻生效时买红钻：钱已收、权益被覆盖。改造前直接 return nil，
// 只留一条 Warn，用户看到「付了钱、会员天数没变」，也没有退款流程。
// 现在必须明确返回「需退款」的信号，让订单落成「已付 + 待退款」。
func TestFulfillCashPaidPurpleCoveredBecomesRefundRequired(t *testing.T) {
	db := openCashFixture(t, "snap_purple")
	ctx := context.Background()
	svc := NewService(New(db))
	snap := CashSnapshot{PlanID: "red_30", Tier: "RED", Name: "红钻会员", Days: 30, GiftU: 980}
	// 先开通终身紫钻。
	if err := db.Create(&ugb.VipMembership{
		UserID: 5003, Tier: "PURPLE", ExpireAt: nil,
	}).Error; err != nil {
		t.Fatal(err)
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		return svc.FulfillCashPaid(ctx, tx, 5003, snap, "cash-covered")
	})
	var covered *CashCoveredError
	if !errors.As(err, &covered) {
		t.Fatalf("紫钻覆盖必须返回需退款信号，实际 err=%v", err)
	}
	if covered.OrderNo != "cash-covered" {
		t.Fatalf("错误里的订单号=%s", covered.OrderNo)
	}
}

// TestFulfillCashPaidRefundWithoutPriceU 锁定 #72 F7：现金单退款不 500。
func TestRefundOrderRejectsCashOrderExplicitly(t *testing.T) {
	db := openCashFixture(t, "snap_refund_cash")
	ctx := context.Background()
	svc := NewService(New(db))
	// 存在一笔现金会员单（在 ugb_recharge_order，而不是 ugb_vip_order）。
	if err := db.Create(&ugb.RechargeOrder{
		OrderNo: "CASH20261210001", UserID: 5004, ProductKind: ugb.ProductKindVIP,
		PackageCode: "red_30", AmountFen: 9800, Status: ugb.RechargeStatusPaid,
	}).Error; err != nil {
		t.Fatal(err)
	}
	err := svc.RefundOrder(ctx, 5004, "CASH20261210001", "refund-cash-1")
	var bizErr *Error
	if !errors.As(err, &bizErr) {
		t.Fatalf("现金单退款必须回明确错误码，实际 err=%v", err)
	}
	if bizErr.Code != "CASH_REFUND_MANUAL" {
		t.Fatalf("错误码=%s 期望 CASH_REFUND_MANUAL", bizErr.Code)
	}
}

// TestFulfillCashPaidConcurrentOnlyOnce 锁定：并发履约只生效一次。
//
// 回调与查单任务可能同时履约同一单：快照履约也必须幂等，
// 否则天数会被加两遍、赠币会被发两份。
func TestFulfillCashPaidConcurrentOnlyOnce(t *testing.T) {
	db := openCashFixture(t, "snap_concurrent")
	ctx := context.Background()
	svc := NewService(New(db))
	snap := CashSnapshot{PlanID: "red_30", Tier: "RED", Name: "红钻会员", Days: 30, GiftU: 980}
	const goroutines = 6
	var wg sync.WaitGroup
	var okCount int64
	var mu sync.Mutex
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := db.Transaction(func(tx *gorm.DB) error {
				return svc.FulfillCashPaid(ctx, tx, 5005, snap, "cash-concurrent")
			})
			if err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount == 0 {
		t.Fatal("并发履约全部失败")
	}
	// 赠币只能发一次：同一单的赠币不会因为并发被重复发放。
	var wallet ugb.Wallet
	if err := db.Where("user_id = ?", 5005).Take(&wallet).Error; err != nil {
		t.Fatalf("读钱包失败: %v", err)
	}
	if wallet.BalancePaid != 980 {
		t.Fatalf("赠币=%d 期望 980（并发只发一次）", wallet.BalancePaid)
	}
}
