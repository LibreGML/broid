package pay

// reconcile_mysql_test.go — 主动查单补偿（#72 F0）。
//
// 为什么必须有：回调会丢。微信重试耗尽、网关 5xx、发布期间连接被切，
// 都会让「钱已到商户号、本地订单还停在 CREATED」。
// 改造前全仓没有一处主动查单：这种单永远补不回来，只能靠人工对账。
//
// 覆盖维度：
//   - 回调丢失：超过阈值仍未支付的单被查单任务补成 PAID 并履约；
//   - 并发安全：补单与回调同时跑，也只履约一次；
//   - 不误伤：只查「超时且仍 CREATED」的微信单，其它状态不动。

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"github.com/yougeban/ugb-server/internal/vip"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// stubSigner 是最小签名器：查单是 GET 请求但 SDK 仍要求配置一个 Signer，
// 测试里不需要真实商户私钥，用一个固定头占位即可。
type stubSigner struct{}

func (stubSigner) Sign(ctx context.Context, message string) (*auth.SignatureResult, error) {
	return &auth.SignatureResult{
		MchID:               "1900000001",
		CertificateSerialNo: "STUB_SERIAL",
		Signature:           "stub",
	}, nil
}

// Algorithm 返回签名算法名（SDK 用于拼 Authorization 头）。
func (stubSigner) Algorithm() string { return "SHA256-RSA2048" }

// stubValidator 是应答校验占位：测试里不存在真实微信签名，
// 查单只关心「HTTP 返回什么 JSON」，签名校验由生产密钥负责。
type stubValidator struct{}

func (stubValidator) Validate(ctx context.Context, response *http.Response) error {
	return nil
}

func (stubValidator) GetAcceptSerial(ctx context.Context) (string, error) { return "STUB", nil }

// rsaStubKey 生成一个一次性 RSA 公钥供应答校验器占位（测试不校验签名）。
func rsaStubKey() *rsa.PublicKey {
	key, err := rsa.GenerateKey(randReader(), 2048)
	if err != nil {
		panic(err)
	}
	return &key.PublicKey
}

// randReader 是 crypto/rand.Reader 的别名，避免与测试里的同名变量冲突。
func randReader() io.Reader { return rand.Reader }

// roundTripFunc 让测试用函数直接产出 HTTP 响应，不真的连微信。
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// stubWechatSuccess 让所有查单请求返回「已支付」。
func stubWechatSuccess(txID string, amountFen int64) *core.Client {
	body := `{"trade_state":"SUCCESS","transaction_id":"` + txID + `","amount":{"total":` +
		itoa(amountFen) + `}}`
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     http.Header{"Content-Type": []string{"application/json"}},
		}, nil
	})}
	client, err := core.NewClientWithDialSettings(context.Background(), &core.DialSettings{
		HTTPClient: httpClient,
		Signer:     stubSigner{},
		Validator:  stubValidator{},
	})
	if err != nil {
		panic(err)
	}
	return client
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// openReconcileFixture 建一个含订单、钱包、流水、会员的隔离库。
func openReconcileFixture(t *testing.T, suffix string) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	name := "ugb_auth_test_pay_reconcile_" + suffix
	if err := admin.Exec("DROP DATABASE IF EXISTS " + name).Error; err != nil {
		t.Fatal(err)
	}
	if err := admin.Exec("CREATE DATABASE " + name).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = admin.Exec("DROP DATABASE " + name).Error
		_ = adminSQL.Close()
	})
	cfg.DBName = name
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(
		&ugb.RechargeOrder{}, &ugb.Wallet{}, &ugb.AssetLedger{},
		&ugb.VipMembership{}, &ugb.VipOrder{}, &ugb.VipTierGiftClaim{},
		&ugb.VipPlanConfig{}, &ugb.UserDomainLock{}, &ugb.SecurityOperation{},
	); err != nil {
		t.Fatal(err)
	}
	if err := securityops.Prepare(context.Background(), db, true); err != nil {
		t.Fatal(err)
	}
	return db
}

// seedPendingVipOrder 写入一笔「下单后回调丢失」的现金会员单。
func seedPendingVipOrder(t *testing.T, db *gorm.DB, orderNo string, userID int64, age time.Duration) {
	t.Helper()
	planID := "red_30"
	// 老单的 updated_at 必须与 created_at 一致：生产里下单只有一个时刻，
	// GORM 默认会把 updated_at 填成「现在」，那样按 updated_at 轮转就失去意义，
	// 也测不出「过期老单占住批次」的饿死缺陷。
	createdAt := time.Now().UTC().Add(-age)
	if err := db.Create(&ugb.RechargeOrder{
		OrderNo: orderNo, UserID: userID, ProductKind: ugb.ProductKindVIP,
		PackageCode: planID, VipPlanID: &planID, ProductName: "红钻会员·30天会员",
		AmountFen: 9800, Diamond: 980, VipTierSnapshot: "RED", VipDaysSnapshot: 30,
		Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated,
		CreatedAt: createdAt, UpdatedAt: createdAt,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

// TestReconcileSettlesMissedCallback 锁定 #72 F0：回调丢失的单能被补成 PAID。
func TestReconcileSettlesMissedCallback(t *testing.T) {
	db := openReconcileFixture(t, "missed")
	ctx := context.Background()
	seedPendingVipOrder(t, db, "RECON20261210001", 7001, 10*time.Minute)
	svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}, client: stubWechatSuccess("4200000001", 9800)}
	svc.SetVIP(vip.NewService(vip.New(db)))

	settled, failed := svc.ReconcilePendingOrders(ctx)
	if settled != 1 || failed != 0 {
		t.Fatalf("补单结果 settled=%d failed=%d 期望 1/0", settled, failed)
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "RECON20261210001").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusPaid {
		t.Fatalf("订单状态=%s 期望 PAID", order.Status)
	}
	if order.WxTransactionID == nil || *order.WxTransactionID != "4200000001" {
		t.Fatal("微信交易号未落库")
	}
	// 履约必须真的生效。
	var mem ugb.VipMembership
	if err := db.Where("user_id = ?", 7001).Take(&mem).Error; err != nil {
		t.Fatalf("补单没有开通会员: %v", err)
	}
	if mem.Tier != "RED" {
		t.Fatalf("钻级=%s 期望 RED", mem.Tier)
	}
}

// TestReconcileSkipsFreshOrders 锁定：刚下单的订单不能被提前判成未支付。
func TestReconcileSkipsFreshOrders(t *testing.T) {
	db := openReconcileFixture(t, "fresh")
	ctx := context.Background()
	seedPendingVipOrder(t, db, "RECON20261210002", 7002, 10*time.Second)
	svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}, client: stubWechatSuccess("4200000002", 9800)}
	svc.SetVIP(vip.NewService(vip.New(db)))

	if settled, _ := svc.ReconcilePendingOrders(ctx); settled != 0 {
		t.Fatalf("刚下单的订单被提前补单: %d", settled)
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "RECON20261210002").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusCreated {
		t.Fatalf("状态=%s 期望仍 CREATED", order.Status)
	}
}

// TestReconcileConcurrentWithCallbackFulfilsOnce 锁定：补单与回调并发只履约一次。
func TestReconcileConcurrentWithCallbackFulfilsOnce(t *testing.T) {
	db := openReconcileFixture(t, "concurrent")
	ctx := context.Background()
	seedPendingVipOrder(t, db, "RECON20261210003", 7003, 10*time.Minute)
	svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}, client: stubWechatSuccess("4200000003", 9800)}
	svc.SetVIP(vip.NewService(vip.New(db)))

	var wg sync.WaitGroup
	var fulfilled int64
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				if err := svc.MarkPaid(ctx, "RECON20261210003", "4200000003", 9800); err == nil {
					atomic.AddInt64(&fulfilled, 1)
				}
				return
			}
			if settled, _ := svc.ReconcilePendingOrders(ctx); settled > 0 {
				atomic.AddInt64(&fulfilled, 1)
			}
		}(i)
	}
	wg.Wait()
	if fulfilled == 0 {
		t.Fatal("回调与补单全部失败")
	}
	// 赠币只能发一次：并发下重复履约会让赠币翻倍。
	var wallet ugb.Wallet
	if err := db.Where("user_id = ?", 7003).Take(&wallet).Error; err != nil {
		t.Fatalf("读钱包失败: %v", err)
	}
	if wallet.BalancePaid != 980 {
		t.Fatalf("赠币=%d 期望 980（并发只发一次）", wallet.BalancePaid)
	}
}

// TestReconcileNoStarvationWithExpiredBacklog 锁定饿死修复：先积 60 笔过期未付单，
// 新丢回调的单仍必须在少量轮次内被补成 PAID。
//
// 改造前的缺陷：每轮固定 ORDER BY id ASC LIMIT 50，非 SUCCESS 的单直接 continue、
// 从不关单；7 天内积满 50 笔「用户已放弃支付」的单后，新单永远轮不到。
func TestReconcileNoStarvationWithExpiredBacklog(t *testing.T) {
	db := openReconcileFixture(t, "starve")
	ctx := context.Background()
	// 60 笔超过 2 小时仍未支付的单（用户早已放弃）：查单应把它们关掉，释放批次。
	for i := 0; i < 60; i++ {
		seedPendingVipOrder(t, db, fmt.Sprintf("STARVE20261210%03d", i), 7300, 3*time.Hour)
	}
	const target = "STARVE20261210NEW"
	seedPendingVipOrder(t, db, target, 7301, 10*time.Minute)
	// 与 seed 辅助保持同一口径：老单的 updated_at 就是 created_at。
	if err := db.Exec("UPDATE ugb_recharge_order SET updated_at=created_at WHERE order_no LIKE 'STARVE20261210%'").Error; err != nil {
		t.Fatal(err)
	}

	var closedCalls int64
	svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}}
	svc.SetVIP(vip.NewService(vip.New(db)))
	svc.queryOrderFn = func(_ context.Context, orderNo string) (string, string, int64, error) {
		if orderNo == target {
			return "SUCCESS", "4200009998", 9800, nil
		}
		// 老单：NOTPAY 且 created_at 已超过 time_expire → 查单任务必须落终态。
		return "NOTPAY", "", 0, nil
	}
	svc.closeOrderFn = func(_ context.Context, orderNo string) (string, error) {
		atomic.AddInt64(&closedCalls, 1)
		return WechatCloseClosed, nil
	}

	settledTotal := 0
	for round := 0; round < 5; round++ {
		settled, _ := svc.ReconcilePendingOrders(ctx)
		settledTotal += settled
	}
	if settledTotal < 1 {
		t.Fatal("新丢回调的单没有被补单")
	}
	var fresh ugb.RechargeOrder
	if err := db.Where("order_no = ?", target).Take(&fresh).Error; err != nil {
		t.Fatal(err)
	}
	if fresh.Status != ugb.RechargeStatusPaid {
		t.Fatalf("新单状态=%s 期望 PAID（饿死修复失败）", fresh.Status)
	}
	var mem ugb.VipMembership
	if err := db.Where("user_id = ?", 7301).Take(&mem).Error; err != nil {
		t.Fatalf("新单没有履约: %v", err)
	}
	// 过期老单必须被关掉，而不是继续占住批次。
	var stillOpen int64
	if err := db.Model(&ugb.RechargeOrder{}).
		Where("order_no LIKE 'STARVE20261210%' AND status = ?", ugb.RechargeStatusCreated).
		Count(&stillOpen).Error; err != nil {
		t.Fatal(err)
	}
	if stillOpen != 0 {
		t.Fatalf("仍有 %d 笔过期未付单没落的终态（会再次饿死）", stillOpen)
	}
	if got := atomic.LoadInt64(&closedCalls); got < 60 {
		t.Fatalf("关单次数=%d 期望至少 60", got)
	}
}

// TestReconcileClaimsEachOrderOnceAcrossReplicas 锁定 CAS 认领：
// 两个副本同时跑一轮，同一单只会被查一次、被处理一次。
func TestReconcileClaimsEachOrderOnceAcrossReplicas(t *testing.T) {
	db := openReconcileFixture(t, "claim")
	ctx := context.Background()
	const orderNo = "CLAIM20261210001"
	seedPendingVipOrder(t, db, orderNo, 7401, 3*time.Hour)
	if err := db.Exec("UPDATE ugb_recharge_order SET updated_at=created_at WHERE order_no=?", orderNo).Error; err != nil {
		t.Fatal(err)
	}

	var queryCalls, closeCalls int64
	newReplica := func() *Service {
		svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}}
		svc.queryOrderFn = func(context.Context, string) (string, string, int64, error) {
			atomic.AddInt64(&queryCalls, 1)
			return "NOTPAY", "", 0, nil
		}
		svc.closeOrderFn = func(context.Context, string) (string, error) {
			atomic.AddInt64(&closeCalls, 1)
			return WechatCloseClosed, nil
		}
		return svc
	}

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = newReplica().ReconcilePendingOrders(ctx)
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt64(&queryCalls); got != 1 {
		t.Fatalf("查单次数=%d 期望 1（CAS 认领只放行一个副本）", got)
	}
	if got := atomic.LoadInt64(&closeCalls); got != 1 {
		t.Fatalf("关单次数=%d 期望 1", got)
	}
}
