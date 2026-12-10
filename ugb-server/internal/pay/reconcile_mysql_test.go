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
	if err := db.Create(&ugb.RechargeOrder{
		OrderNo: orderNo, UserID: userID, ProductKind: ugb.ProductKindVIP,
		PackageCode: planID, VipPlanID: &planID, ProductName: "红钻会员·30天会员",
		AmountFen: 9800, Diamond: 980, VipTierSnapshot: "RED", VipDaysSnapshot: 30,
		Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated,
		CreatedAt: time.Now().UTC().Add(-age),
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
