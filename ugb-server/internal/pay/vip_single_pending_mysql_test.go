package pay

// vip_single_pending_mysql_test.go — 现金会员单「同一用户只有一笔未付单」（#72）。
//
// 为什么必须有：改造前 CreateVipWechatAppOrder 没有任何「已有未付单」检查，
// 用户可以在微信里同时拿到多笔可支付订单。任何一笔付款都可能对应「另一笔被关单」，
// 钱进了商户号、本地只有已关单，只能走人工对账；两笔都付则变成两笔权益或一次退款。
//
// 覆盖维度：
//   - 已有未付单：先关旧单（先微信后本地），新单成功；
//   - 旧单其实已支付：当场查单补单，并拒绝新单（对应错误码 VP_ORDER_SETTLING）；
//   - 并发下单：后到的一笔被拒（对应错误码 VP_ORDER_PENDING），不会同时留两笔未付单。

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/vip"
)

// seedVipPlan 写入一个在售现金套餐：下单金额与快照都从这一行来。
func seedVipPlan(t *testing.T, db *gorm.DB, id, tier string, days, priceFen int, giftU int64) {
	t.Helper()
	if err := db.Create(&ugb.VipPlanConfig{
		ID: id, Tier: tier, Name: "红钻会员", Subtitle: "30天会员", Days: days,
		PriceFen: priceFen, PriceYuan: priceFen / 100, GiftU: giftU,
		Sort: 1, Enabled: true,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

// fakePrepay 返回一组可用的预支付参数：测试里没有商户私钥，不能真连微信。
func fakePrepay(ctx context.Context, order ugb.RechargeOrder) (*AppPayParams, error) {
	return &AppPayParams{
		OrderNo: order.OrderNo, AppID: "wx-test", PartnerID: "1900000001",
		PrepayID: "prepay-" + order.OrderNo, Package: "Sign=WXPay",
		NonceStr: "nonce", Timestamp: "1700000000", Sign: "sig",
	}, nil
}

// newCashCheckoutService 组装一个只走注入钩子的支付服务。
func newCashCheckoutService(db *gorm.DB,
	query func(context.Context, string) (string, string, int64, error),
	closeFn func(context.Context, string) (string, error)) *Service {
	svc := &Service{
		db: db, cfg: Config{Enabled: true, MchID: "1900000001"},
		prepayFn: fakePrepay, queryOrderFn: query, closeOrderFn: closeFn,
	}
	svc.SetVIP(vip.NewService(vip.New(db)))
	return svc
}

// TestVipCashCheckoutClosesPreviousPendingOrder 锁定：已有未付单时必须先关旧单再建新单。
func TestVipCashCheckoutClosesPreviousPendingOrder(t *testing.T) {
	db := openReconcileFixture(t, "vip_single_close")
	ctx := context.Background()
	seedVipPlan(t, db, "red_30", "RED", 30, 9800, 980)
	seedPendingVipOrder(t, db, "VIPPEND20261210001", 7101, 12*time.Minute)

	var closeCalls int64
	svc := newCashCheckoutService(db, nil, func(_ context.Context, orderNo string) (string, error) {
		if orderNo != "VIPPEND20261210001" {
			t.Errorf("关单对象=%s 期望旧单", orderNo)
		}
		atomic.AddInt64(&closeCalls, 1)
		return WechatCloseClosed, nil
	})

	params, err := svc.CreateVipWechatAppOrder(ctx, 7101, "red_30", "127.0.0.1", "req-vip-single-1")
	if err != nil {
		t.Fatalf("下单失败: %v", err)
	}
	if params == nil || params.PrepayID == "" || params.OrderNo == "" {
		t.Fatalf("预支付参数不完整: %+v", params)
	}
	if atomic.LoadInt64(&closeCalls) != 1 {
		t.Fatalf("关单调用=%d 期望 1（先关旧单）", closeCalls)
	}
	var old ugb.RechargeOrder
	if err := db.Where("order_no = ?", "VIPPEND20261210001").Take(&old).Error; err != nil {
		t.Fatal(err)
	}
	if old.Status != ugb.RechargeStatusClosed {
		t.Fatalf("旧单状态=%s 期望 CLOSED", old.Status)
	}
	var open []ugb.RechargeOrder
	if err := db.Where("user_id = ? AND status = ?", 7101, ugb.RechargeStatusCreated).Find(&open).Error; err != nil {
		t.Fatal(err)
	}
	if len(open) != 1 || open[0].OrderNo != params.OrderNo {
		t.Fatalf("未付单=%v 期望只有新单 %s", open, params.OrderNo)
	}
	if open[0].AmountFen != 9800 || open[0].VipTierSnapshot != "RED" || open[0].VipDaysSnapshot != 30 {
		t.Fatalf("新单金额/快照不对: %+v", open[0])
	}
}

// TestVipCashCheckoutSettlesPaidPreviousOrder 锁定：旧单其实已支付 → 补单 + 拒绝新单。
func TestVipCashCheckoutSettlesPaidPreviousOrder(t *testing.T) {
	db := openReconcileFixture(t, "vip_single_settled")
	ctx := context.Background()
	seedVipPlan(t, db, "red_30", "RED", 30, 9800, 980)
	seedPendingVipOrder(t, db, "VIPPEND20261210002", 7102, 12*time.Minute)

	svc := newCashCheckoutService(db,
		func(_ context.Context, orderNo string) (string, string, int64, error) {
			if orderNo != "VIPPEND20261210002" {
				t.Errorf("查单对象=%s", orderNo)
			}
			return "SUCCESS", "4200009999", 9800, nil
		},
		func(_ context.Context, orderNo string) (string, error) {
			return WechatClosePaid, nil
		})

	_, err := svc.CreateVipWechatAppOrder(ctx, 7102, "red_30", "127.0.0.1", "req-vip-single-2")
	if !errors.Is(err, errVipSettling) {
		t.Fatalf("错误=%v 期望 errVipSettling（上一笔已支付，正在处理）", err)
	}
	var old ugb.RechargeOrder
	if err := db.Where("order_no = ?", "VIPPEND20261210002").Take(&old).Error; err != nil {
		t.Fatal(err)
	}
	if old.Status != ugb.RechargeStatusPaid || old.WxTransactionID == nil || *old.WxTransactionID != "4200009999" {
		t.Fatalf("旧单没有补成 PAID: status=%s txid=%v", old.Status, old.WxTransactionID)
	}
	var mem ugb.VipMembership
	if err := db.Where("user_id = ?", 7102).Take(&mem).Error; err != nil {
		t.Fatalf("补单没有开通会员: %v", err)
	}
	if mem.Tier != "RED" {
		t.Fatalf("钻级=%s 期望 RED", mem.Tier)
	}
	var created int64
	if err := db.Model(&ugb.RechargeOrder{}).
		Where("user_id = ? AND status = ?", 7102, ugb.RechargeStatusCreated).Count(&created).Error; err != nil {
		t.Fatal(err)
	}
	if created != 0 {
		t.Fatalf("拒绝下单后仍有 %d 笔 CREATED", created)
	}
}

// TestVipCashCheckoutConcurrentOrdersKeepSinglePending 锁定：并发下单最终只有一笔未付单。
func TestVipCashCheckoutConcurrentOrdersKeepSinglePending(t *testing.T) {
	db := openReconcileFixture(t, "vip_single_race")
	ctx := context.Background()
	seedVipPlan(t, db, "red_30", "RED", 30, 9800, 980)
	svc := newCashCheckoutService(db, nil, func(_ context.Context, orderNo string) (string, error) {
		return WechatCloseClosed, nil
	})

	var wg sync.WaitGroup
	var okCount, pendingCount int64
	for _, rid := range []string{"req-vip-race-a", "req-vip-race-b"} {
		wg.Add(1)
		go func(requestID string) {
			defer wg.Done()
			_, err := svc.CreateVipWechatAppOrder(ctx, 7103, "red_30", "127.0.0.1", requestID)
			switch {
			case err == nil:
				atomic.AddInt64(&okCount, 1)
			case errors.Is(err, errVipPending):
				atomic.AddInt64(&pendingCount, 1)
			default:
				t.Logf("并发下单返回非预期错误: %v", err)
			}
		}(rid)
	}
	wg.Wait()
	if ok := atomic.LoadInt64(&okCount); ok != 1 {
		t.Fatalf("成功下单=%d 期望 1（并发只能一笔成功）", ok)
	}
	if got := atomic.LoadInt64(&pendingCount); got != 1 {
		t.Fatalf("待支付拒绝=%d 期望 1", got)
	}
	var created int64
	if err := db.Model(&ugb.RechargeOrder{}).
		Where("user_id = ? AND status = ?", 7103, ugb.RechargeStatusCreated).Count(&created).Error; err != nil {
		t.Fatal(err)
	}
	if created != 1 {
		t.Fatalf("未付单=%d 期望 1", created)
	}
}
