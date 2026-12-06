package admin

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type fakeOrderCloser struct {
	result OrderCloseResult
	err    error
	calls  []string
}

func (f *fakeOrderCloser) CloseOrder(ctx context.Context, orderNo string) (OrderCloseResult, error) {
	f.calls = append(f.calls, orderNo)
	return f.result, f.err
}

func newOrder(t *testing.T, db *gorm.DB, orderNo, status string) ugb.RechargeOrder {
	t.Helper()
	now := time.Now().UTC()
	row := ugb.RechargeOrder{
		OrderNo: orderNo, UserID: 9, ProductKind: ugb.ProductKindRecharge, PackageCode: "p1",
		ProductName: "测试", AmountFen: 100, Diamond: 10, Channel: ugb.RechargeChannelWechat,
		Status: status, CreatedAt: now, UpdatedAt: now,
	}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	return row
}

func closeCall(h handler, orderNo string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/finance/orders/"+orderNo+"/close", nil)
	c.Params = gin.Params{{Key: "orderNo", Value: orderNo}}
	c.Set(adminCtxKey, Identity{ID: 1, DisplayName: "ops"})
	h.closeFinanceOrder(c)
	return w
}

// TestCloseOrderWechatPaidGoesReconcile：微信侧已支付不能关单，本地保持 CREATED 并留痕。
func TestCloseOrderWechatPaidGoesReconcile(t *testing.T) {
	db := openAdminFixture(t, "close_paid")
	newOrder(t, db, "UGB20261205001", ugb.RechargeStatusCreated)
	closer := &fakeOrderCloser{result: OrderCloseResult{WechatResult: "paid", Paid: true}}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer}}
	w := closeCall(h, "UGB20261205001")
	if w.Code != http.StatusConflict {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(closer.calls) != 1 {
		t.Fatalf("wechat close not called: %v", closer.calls)
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "UGB20261205001").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusCreated {
		t.Fatalf("local status=%s", order.Status)
	}
	var audits int64
	if err := db.Model(&AdminAudit{}).Where("action = ?", "ORDER_CLOSE_WECHAT_PAID").Count(&audits).Error; err != nil || audits != 1 {
		t.Fatalf("audit n=%d err=%v", audits, err)
	}
}

// TestCloseOrderWechatFailureKeepsCreated：微信关单失败时本地不能先关（否则漏账）。
func TestCloseOrderWechatFailureKeepsCreated(t *testing.T) {
	db := openAdminFixture(t, "close_wechat_fail")
	newOrder(t, db, "UGB20261205002", ugb.RechargeStatusCreated)
	closer := &fakeOrderCloser{err: errors.New("wechat down")}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer}}
	w := closeCall(h, "UGB20261205002")
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "UGB20261205002").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusCreated {
		t.Fatalf("local status=%s", order.Status)
	}
}

// TestCloseOrderAlreadyClosedIdempotent：重复关单回可解释状态，不再是 409/500。
func TestCloseOrderAlreadyClosedIdempotent(t *testing.T) {
	db := openAdminFixture(t, "close_idempotent")
	newOrder(t, db, "UGB20261205003", ugb.RechargeStatusClosed)
	closer := &fakeOrderCloser{result: OrderCloseResult{WechatResult: "already_closed", AlreadyClosed: true}}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer}}
	w := closeCall(h, "UGB20261205003")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(closer.calls) != 0 {
		t.Fatalf("already closed must not call wechat: %v", closer.calls)
	}
}

// TestCloseOrderLocalFallbackIsIdempotent：未启用微信支付时本地关单幂等。
func TestCloseOrderLocalFallbackIsIdempotent(t *testing.T) {
	db := openAdminFixture(t, "close_local")
	newOrder(t, db, "UGB20261205004", ugb.RechargeStatusCreated)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	if w := closeCall(h, "UGB20261205004"); w.Code != http.StatusOK {
		t.Fatalf("first close status=%d body=%s", w.Code, w.Body.String())
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "UGB20261205004").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusClosed {
		t.Fatalf("status=%s", order.Status)
	}
	if w := closeCall(h, "UGB20261205004"); w.Code != http.StatusOK {
		t.Fatalf("repeat close status=%d body=%s", w.Code, w.Body.String())
	}
}

// TestCloseOrderMissingReturns404：不存在的订单 404，且不调微信。
func TestCloseOrderMissingReturns404(t *testing.T) {
	db := openAdminFixture(t, "close_missing")
	closer := &fakeOrderCloser{}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer}}
	if w := closeCall(h, "UGB20261205099"); w.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(closer.calls) != 0 {
		t.Fatalf("missing order must not call wechat: %v", closer.calls)
	}
}
