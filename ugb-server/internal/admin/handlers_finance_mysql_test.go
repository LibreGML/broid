package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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
	return closeCallAs(h, orderNo, Identity{ID: 1, DisplayName: "ops"}, "")
}

// closeCallAs 以指定身份与动态码调用关单：关单是资金写接口，
// 未过二次校验会被闸门挡在业务之前（#73），所以状态机用例必须带上。
func closeCallAs(h handler, orderNo string, actor Identity, code string) *httptest.ResponseRecorder {
	payload := "{}"
	if code != "" {
		payload = fmt.Sprintf("{\"mfaCode\":\"%s\"}", code)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/finance/orders/"+orderNo+"/close", strings.NewReader(payload))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "orderNo", Value: orderNo}}
	c.Set(adminCtxKey, actor)
	h.closeFinanceOrder(c)
	return w
}

// seedCloseAdmin 建一个已绑 MFA 的资金管理员并返回身份与 secret。
// 关单闸门要求「资金角色已绑 MFA + 二次校验」，用例必须走真实用户路径，
// 不能用 dev bypass 绕过（那等于不测闸门）。
func seedCloseAdmin(t *testing.T, db *gorm.DB) (Identity, string) {
	t.Helper()
	if err := db.AutoMigrate(&AdminUser{}); err != nil {
		t.Fatalf("建管理员表失败: %v", err)
	}
	return seedMoneyAdmin(t, db, 1, roleFinanceAdmin)
}

// TestCloseOrderWechatPaidGoesReconcile：微信侧已支付不能关单，本地保持 CREATED 并留痕。
func TestCloseOrderWechatPaidGoesReconcile(t *testing.T) {
	db := openAdminFixture(t, "close_paid")
	closeActor, closeSecret := seedCloseAdmin(t, db)
	newOrder(t, db, "UGB20261205001", ugb.RechargeStatusCreated)
	closer := &fakeOrderCloser{result: OrderCloseResult{WechatResult: "paid", Paid: true}}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer, MFAEncryptionKey: moneyMFAEncKey}}
	w := closeCallAs(h, "UGB20261205001", closeActor, currentTOTP(t, closeSecret))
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
	closeActor, closeSecret := seedCloseAdmin(t, db)
	newOrder(t, db, "UGB20261205002", ugb.RechargeStatusCreated)
	closer := &fakeOrderCloser{err: errors.New("wechat down")}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer, MFAEncryptionKey: moneyMFAEncKey}}
	w := closeCallAs(h, "UGB20261205002", closeActor, currentTOTP(t, closeSecret))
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
	closeActor, closeSecret := seedCloseAdmin(t, db)
	newOrder(t, db, "UGB20261205003", ugb.RechargeStatusClosed)
	closer := &fakeOrderCloser{result: OrderCloseResult{WechatResult: "already_closed", AlreadyClosed: true}}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer, MFAEncryptionKey: moneyMFAEncKey}}
	w := closeCallAs(h, "UGB20261205003", closeActor, currentTOTP(t, closeSecret))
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
	closeActor, closeSecret := seedCloseAdmin(t, db)
	newOrder(t, db, "UGB20261205004", ugb.RechargeStatusCreated)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	if w := closeCallAs(h, "UGB20261205004", closeActor, currentTOTP(t, closeSecret)); w.Code != http.StatusOK {
		t.Fatalf("first close status=%d body=%s", w.Code, w.Body.String())
	}
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "UGB20261205004").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusClosed {
		t.Fatalf("status=%s", order.Status)
	}
	if w := closeCallAs(h, "UGB20261205004", closeActor, currentTOTP(t, closeSecret)); w.Code != http.StatusOK {
		t.Fatalf("repeat close status=%d body=%s", w.Code, w.Body.String())
	}
}

// TestCloseOrderMissingReturns404：不存在的订单 404，且不调微信。
func TestCloseOrderMissingReturns404(t *testing.T) {
	db := openAdminFixture(t, "close_missing")
	closer := &fakeOrderCloser{}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, OrderCloser: closer, MFAEncryptionKey: moneyMFAEncKey}}
	if w := closeCall(h, "UGB20261205099"); w.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(closer.calls) != 0 {
		t.Fatalf("missing order must not call wechat: %v", closer.calls)
	}
}
