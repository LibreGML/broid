package pay

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// fakeSigner 只满足 SDK 的签名接口；验签用 WithoutValidator 关掉。
type fakeSigner struct{}

func (fakeSigner) Sign(ctx context.Context, message string) (*auth.SignatureResult, error) {
	return &auth.SignatureResult{MchID: "1900000001", CertificateSerialNo: "serial", Signature: "sig"}, nil
}
func (fakeSigner) Algorithm() string { return "WECHATPAY2-SHA256-RSA2048" }

// rewriteTransport 把发往 api.mch.weixin.qq.com 的请求转到本地 httptest。
type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = t.target.Scheme
	clone.URL.Host = t.target.Host
	clone.Host = t.target.Host
	return t.base.RoundTrip(clone)
}

func openPayFixture(t *testing.T, name string) *gorm.DB {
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
	fixture := "ugb_auth_test_" + name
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
	if err := db.AutoMigrate(&ugb.RechargeOrder{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func newCloseService(t *testing.T, db *gorm.DB, handler http.HandlerFunc) (*Service, *int32) {
	t.Helper()
	var calls int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.Method != http.MethodPost || !strings.Contains(r.URL.Path, "/v3/pay/transactions/out-trade-no/") ||
			!strings.HasSuffix(r.URL.Path, "/close") {
			t.Errorf("unexpected close request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") == "" {
			t.Error("missing authorization")
		}
		handler(w, r)
	}))
	t.Cleanup(ts.Close)
	target, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	client, err := core.NewClient(context.Background(),
		option.WithHTTPClient(&http.Client{Transport: &rewriteTransport{target: target, base: http.DefaultTransport}}),
		option.WithSigner(fakeSigner{}),
		option.WithoutValidator(),
	)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{db: db, cfg: Config{Enabled: true, MchID: "1900000001"}}
	svc.client = client
	return svc, &calls
}

func newCloseOrder(t *testing.T, db *gorm.DB, orderNo, status string) {
	t.Helper()
	now := time.Now().UTC()
	row := ugb.RechargeOrder{OrderNo: orderNo, UserID: 9, ProductKind: ugb.ProductKindRecharge,
		PackageCode: "p1", ProductName: "测试", AmountFen: 100, Diamond: 10,
		Channel: ugb.RechargeChannelWechat, Status: status, CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
}

func orderStatus(t *testing.T, db *gorm.DB, orderNo string) string {
	t.Helper()
	var row ugb.RechargeOrder
	if err := db.Where("order_no = ?", orderNo).Take(&row).Error; err != nil {
		t.Fatal(err)
	}
	return row.Status
}

// TestCloseOrderSuccessClosesLocal：微信 204 后本地才置 CLOSED。
func TestCloseOrderSuccessClosesLocal(t *testing.T) {
	db := openPayFixture(t, "pay_close_ok")
	svc, calls := newCloseService(t, db, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	newCloseOrder(t, db, "UGB20261205001", ugb.RechargeStatusCreated)
	res, err := svc.CloseOrder(context.Background(), "UGB20261205001")
	if err != nil {
		t.Fatal(err)
	}
	if res.WechatResult != WechatCloseClosed || res.LocalStatus != ugb.RechargeStatusClosed {
		t.Fatalf("result=%+v", res)
	}
	if orderStatus(t, db, "UGB20261205001") != ugb.RechargeStatusClosed {
		t.Fatal("local not closed")
	}
	if *calls != 1 {
		t.Fatalf("wechat calls=%d", *calls)
	}
}

// TestCloseOrderWechatPaidKeepsCreated：微信已支付时不能关本地，返回对账错误。
func TestCloseOrderWechatPaidKeepsCreated(t *testing.T) {
	db := openPayFixture(t, "pay_close_paid")
	svc, _ := newCloseService(t, db, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "ORDER_PAID", "message": "订单已支付"})
	})
	newCloseOrder(t, db, "UGB20261205002", ugb.RechargeStatusCreated)
	res, err := svc.CloseOrder(context.Background(), "UGB20261205002")
	if !errors.Is(err, ErrOrderPaid) {
		t.Fatalf("err=%v", err)
	}
	if res.WechatResult != WechatClosePaid {
		t.Fatalf("result=%+v", res)
	}
	if orderStatus(t, db, "UGB20261205002") != ugb.RechargeStatusCreated {
		t.Fatal("paid order must stay CREATED for reconcile")
	}
}

// TestCloseOrderNotExistClosesLocal：微信侧订单不存在（幂等重关）仍算本地可关。
func TestCloseOrderNotExistClosesLocal(t *testing.T) {
	db := openPayFixture(t, "pay_close_notexist")
	svc, _ := newCloseService(t, db, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "ORDER_NOT_EXIST", "message": "订单不存在"})
	})
	newCloseOrder(t, db, "UGB20261205003", ugb.RechargeStatusCreated)
	res, err := svc.CloseOrder(context.Background(), "UGB20261205003")
	if err != nil {
		t.Fatal(err)
	}
	if res.WechatResult != WechatCloseNotExist {
		t.Fatalf("result=%+v", res)
	}
	if orderStatus(t, db, "UGB20261205003") != ugb.RechargeStatusClosed {
		t.Fatal("local not closed")
	}
}

// TestCloseOrderWechatErrorKeepsCreated：微信 5xx/网络错误时本地保持 CREATED，可重试。
func TestCloseOrderWechatErrorKeepsCreated(t *testing.T) {
	db := openPayFixture(t, "pay_close_error")
	svc, _ := newCloseService(t, db, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "SYSTEM_ERROR", "message": "系统繁忙"})
	})
	newCloseOrder(t, db, "UGB20261205004", ugb.RechargeStatusCreated)
	if _, err := svc.CloseOrder(context.Background(), "UGB20261205004"); err == nil {
		t.Fatal("wechat error must surface")
	}
	if orderStatus(t, db, "UGB20261205004") != ugb.RechargeStatusCreated {
		t.Fatal("local must stay CREATED")
	}
}

// TestCloseOrderAlreadyClosedSkipsWechat：本地已关单直接可解释返回，不再打微信。
func TestCloseOrderAlreadyClosedSkipsWechat(t *testing.T) {
	db := openPayFixture(t, "pay_close_already")
	svc, calls := newCloseService(t, db, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	newCloseOrder(t, db, "UGB20261205005", ugb.RechargeStatusClosed)
	res, err := svc.CloseOrder(context.Background(), "UGB20261205005")
	if err != nil {
		t.Fatal(err)
	}
	if !res.AlreadyClosed || res.WechatResult != "already_closed" {
		t.Fatalf("result=%+v", res)
	}
	if *calls != 0 {
		t.Fatalf("already closed must skip wechat: calls=%d", *calls)
	}
}
