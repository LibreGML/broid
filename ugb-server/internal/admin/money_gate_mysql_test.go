package admin

// money_gate_mysql_test.go — #73：6 处资金写接口共用闸门的用例。
//
// 为什么必须逐接口测：闸门只能证明「某一处」挂上了，不等于 6 处都挂上。
// 漏挂一处就是一条「撞到会话就能关单/退款/结算/改冻结额」的路径，
// 这正是复核指出「只覆盖 2/6」的那条。这里对 6 个入口各跑两种拒绝：
//
//  1. 资金角色未绑 MFA → 403 ADMIN_MFA_REQUIRED（比缺二次校验更靠前）
//  2. 已绑 MFA 但没带二次校验 → 403 ADMIN_REAUTH_REQUIRED
//
// 两种拒绝都断言零副作用：不落审计、不动业务行、不写流水。

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/pay"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// gateActor 是这组用例统一使用的资金角色（super_admin 具备 finance 权限）。
var gateActor = Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}

// gateOrderNo 是关单用例的订单号，断言用它确认状态没被改。
const gateOrderNo = "UGBGATE0001"

// gateCase 描述一个资金写接口：
// call 按 withCred 决定是否带 password/mfaCode；changed 断言业务行是否被改动。
type gateCase struct {
	name    string
	call    func(h handler, withCred bool) (int, string)
	changed func(t *testing.T, db *gorm.DB) bool
}

// gateSeedRows 造出 6 个接口各自需要的行：套餐、待关订单、目标用户 + 钱包。
// 福利池行由 openMoneyFixture 写入（frozen=0）。
func gateSeedRows(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.AutoMigrate(&ugb.VipPlanConfig{}); err != nil {
		t.Fatalf("建套餐表失败: %v", err)
	}
	now := time.Now().UTC()
	if err := db.Create(&ugb.VipPlanConfig{
		ID: "red_30", Tier: "RED", Name: "红钻", Days: 30,
		PriceFen: 9800, PriceYuan: 98, GiftU: 980, Sort: 20, Enabled: true,
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入套餐失败: %v", err)
	}
	if err := db.Create(&ugb.RechargeOrder{
		OrderNo: gateOrderNo, UserID: 9, ProductKind: ugb.ProductKindRecharge,
		PackageCode: "p1", ProductName: "测试", AmountFen: 100, Diamond: 10,
		Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusCreated,
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入订单失败: %v", err)
	}
	// 调账目标必须是一个真实存在的在用用户（#75）：用既有 seedUser 夹具，
	// 缺行时调账会先撞到 404，测不到闸门。
	seedUser(t, db, 100, "闸门目标", "13800000100", "ACTIVE")
	if err := db.Exec(
		"INSERT INTO ugb_wallet (user_id, balance_diamond, balance_welfare, balance_paid, balance_silver, total_charged, created_at, updated_at) " +
			"VALUES (100, 0, 100, 0, 0, 0, NOW(3), NOW(3)) ON DUPLICATE KEY UPDATE balance_welfare = 100",
	).Error; err != nil {
		t.Fatalf("写入钱包失败: %v", err)
	}
}

// callCloseWithBody 直接调关单 handler（带请求体，用于测闸门）。
func callCloseWithBody(h handler, orderNo, body string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/finance/orders/"+orderNo+"/close", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "orderNo", Value: orderNo}}
	c.Set(adminCtxKey, gateActor)
	h.closeFinanceOrder(c)
	return w.Code, w.Body.String()
}

// callRefundWithBody 直接调商城退款 handler（带请求体，用于测闸门）。
func callRefundWithBody(h handler, id int64, body string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/mall/orders/"+strconv.FormatInt(id, 10)+"/refund", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: strconv.FormatInt(id, 10)}}
	c.Set(adminCtxKey, gateActor)
	h.refundMallOrder(c)
	return w.Code, w.Body.String()
}

// callSettlePayables 直接调商户结算 handler（带请求体，用于测闸门）。
func callSettlePayables(h handler, body string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/mall/payables/settle", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(adminCtxKey, gateActor)
	h.settleMallPayables(c)
	return w.Code, w.Body.String()
}

// gateMoneyCases 返回 6 个资金写接口的用例。
func gateMoneyCases(t *testing.T) []gateCase {
	t.Helper()
	return []gateCase{
		{
			name: "调账",
			call: func(h handler, withCred bool) (int, string) {
				body := `{"pool":"welfare","delta":10,"confirm":true,"idempotencyKey":"gate-adj"}`
				if withCred {
					body = `{"pool":"welfare","delta":10,"confirm":true,"idempotencyKey":"gate-adj","password":"Passw0rd!23"}`
				}
				return callWalletAdjust(h, adjustRequest{userID: "100", body: body, admin: gateActor})
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				welfare, _ := walletBalances(t, db, 100)
				return welfare != 100 || ledgerCount(t, db, 100, "OPS_ADJUST", "") != 0
			},
		},
		{
			name: "改价",
			call: func(h handler, withCred bool) (int, string) {
				body := map[string]any{"priceFen": 12800, "giftU": 980, "version": 0}
				if withCred {
					body["mfaCode"] = "000000"
				}
				return callUpdateVipPlan(h, gateActor, body)
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				var row ugb.VipPlanConfig
				if err := db.Where("id = ?", "red_30").Take(&row).Error; err != nil {
					t.Fatalf("读套餐失败: %v", err)
				}
				return row.PriceFen != 9800 || row.Version != 0
			},
		},
		{
			name: "关单",
			call: func(h handler, withCred bool) (int, string) {
				body := `{}`
				if withCred {
					body = `{"password":"Passw0rd!23"}`
				}
				return callCloseWithBody(h, gateOrderNo, body)
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				var order ugb.RechargeOrder
				if err := db.Where("order_no = ?", gateOrderNo).Take(&order).Error; err != nil {
					t.Fatalf("读订单失败: %v", err)
				}
				return order.Status != ugb.RechargeStatusCreated
			},
		},
		{
			name: "商城退款",
			call: func(h handler, withCred bool) (int, string) {
				body := `{"reason":"gate","confirm":true}`
				if withCred {
					body = `{"reason":"gate","confirm":true,"password":"Passw0rd!23"}`
				}
				return callRefundWithBody(h, 1, body)
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				return auditCount(t, db, "MALL_ORDER_REFUND") != 0
			},
		},
		{
			name: "商户结算",
			call: func(h handler, withCred bool) (int, string) {
				body := `{"shopId":1,"ids":[1],"settleRef":"gate"}`
				if withCred {
					body = `{"shopId":1,"ids":[1],"settleRef":"gate","password":"Passw0rd!23"}`
				}
				return callSettlePayables(h, body)
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				return auditCount(t, db, "MALL_PAYABLE_SETTLE") != 0
			},
		},
		{
			name: "福利池",
			call: func(h handler, withCred bool) (int, string) {
				body := fmt.Sprintf(`{"frozen":%d}`, walletpkg.WelfarePoolFrozen)
				if withCred {
					body = fmt.Sprintf(`{"frozen":%d,"mfaCode":"000000"}`, walletpkg.WelfarePoolFrozen)
				}
				return callPatchWelfarePool(h, body)
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				var frozen int64
				if err := db.Raw("SELECT frozen FROM ugb_welfare_pool WHERE id = 1").Scan(&frozen).Error; err != nil {
					t.Fatalf("读福利池失败: %v", err)
				}
				return frozen != 0
			},
		},
		{
			// 第 7 处（#72）：把现金会员单标记为已退款。
			// 它是把已支付订单落成「已退款」的资金状态，必须与另外 6 处同闸门。
			name: "标记退款",
			call: func(h handler, withCred bool) (int, string) {
				body := `{"refundNo":"R-GATE"}`
				if withCred {
					body = `{"refundNo":"R-GATE","password":"Passw0rd!23"}`
				}
				return callRefundMark(h, gateOrderNo, body)
			},
			changed: func(t *testing.T, db *gorm.DB) bool {
				return auditCount(t, db, "ORDER_REFUND_MARK") != 0
			},
		},
	}
}

// auditCount 统计指定 action 的审计条数：闸门失败必须一条都不留。
func auditCount(t *testing.T, db *gorm.DB, action string) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&AdminAudit{}).Where("action = ?", action).Count(&n).Error; err != nil {
		t.Fatalf("统计审计失败: %v", err)
	}
	return n
}

// TestMoneyGateRequiresMFABound 锁定 #73：6 处资金写接口在资金角色未绑 MFA 时全部 403。
func TestMoneyGateRequiresMFABound(t *testing.T) {
	for i, tc := range gateMoneyCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			db := openMoneyFixture(t, fmt.Sprintf("gate_mfa_%d", i))
			gateSeedRows(t, db)
			// 只 seed 管理员、不绑 MFA：闸门必须先挡「未绑定」这一层。
			seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
			h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

			code, body := tc.call(h, true)
			if code != http.StatusForbidden {
				t.Fatalf("状态=%d 期望 403 body=%s", code, body)
			}
			if got := decodeErrorCode(t, body); got != "ADMIN_MFA_REQUIRED" {
				t.Fatalf("错误码=%s 期望 ADMIN_MFA_REQUIRED body=%s", got, body)
			}
			if tc.changed(t, db) {
				t.Fatalf("%s 在未绑 MFA 时改了业务行", tc.name)
			}
			var audits int64
			if err := db.Model(&AdminAudit{}).Count(&audits).Error; err != nil {
				t.Fatalf("统计审计失败: %v", err)
			}
			if audits != 0 {
				t.Fatalf("%s 被拒后仍落审计 %d 条", tc.name, audits)
			}
		})
	}
}

// TestMoneyGateRequiresReauth 锁定 #73：6 处资金写接口缺二次校验时全部 403。
func TestMoneyGateRequiresReauth(t *testing.T) {
	for i, tc := range gateMoneyCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			db := openMoneyFixture(t, fmt.Sprintf("gate_reauth_%d", i))
			gateSeedRows(t, db)
			seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
			bindAdminMFA(t, db, 1)
			h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

			// 已绑 MFA、但请求体没有 password/mfaCode：必须 403，而不是放行。
			code, body := tc.call(h, false)
			if code != http.StatusForbidden {
				t.Fatalf("状态=%d 期望 403 body=%s", code, body)
			}
			if got := decodeErrorCode(t, body); got != "ADMIN_REAUTH_REQUIRED" {
				t.Fatalf("错误码=%s 期望 ADMIN_REAUTH_REQUIRED body=%s", got, body)
			}
			if tc.changed(t, db) {
				t.Fatalf("%s 缺二次校验仍改了业务行", tc.name)
			}
			var audits int64
			if err := db.Model(&AdminAudit{}).Count(&audits).Error; err != nil {
				t.Fatalf("统计审计失败: %v", err)
			}
			if audits != 0 {
				t.Fatalf("%s 被拒后仍落审计 %d 条", tc.name, audits)
			}
		})
	}
}

// callRefundMark 直接调「标记已退款」handler（带请求体，用于测闸门）。
func callRefundMark(h handler, orderNo, body string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/finance/orders/"+orderNo+"/refund-mark", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "orderNo", Value: orderNo}}
	c.Set(adminCtxKey, gateActor)
	h.markOrderRefund(c)
	return w.Code, w.Body.String()
}

// fakeRefundMarker 记录是否真的调到了支付域：
// 闸门失败时它必须一次都不被调用（否则就是「没校验却打了钱」）。
type fakeRefundMarker struct {
	calls []string
	err   error
}

func (f *fakeRefundMarker) MarkRefunded(ctx context.Context, orderNo, refundNo string) error {
	f.calls = append(f.calls, orderNo+"/"+refundNo)
	return f.err
}

func (f *fakeRefundMarker) ListRefundRequired(ctx context.Context, limit int) ([]ugb.RechargeOrder, error) {
	return nil, nil
}

// TestMarkOrderRefundIdempotent 锁定 #72：已退款单重复标记返回 200 且不过闸门。
//
// 财务补录/更正流水号是正常操作：已 REFUNDED 的单再标一次必须是幂等成功，
// 不能因为「同一个码只能用一次」被打成 403，也不能要求再输一次动态码。
func TestMarkOrderRefundIdempotent(t *testing.T) {
	db := openMoneyFixture(t, "refund_mark_idem")
	now := time.Now().UTC()
	// 刻意不 seed 管理员、不绑 MFA：已退款单的重复标记必须与二次校验无关。
	if err := db.Create(&ugb.RechargeOrder{
		OrderNo: "REFMARK0001", UserID: 9, ProductKind: ugb.ProductKindVIP,
		PackageCode: "red_30", ProductName: "红钻", AmountFen: 9800, Diamond: 980,
		Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusPaid,
		RefundState: pay.RefundStateRefunded, CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入订单失败: %v", err)
	}
	marker := &fakeRefundMarker{}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey, RefundMarker: marker}}

	code, body := callRefundMark(h, "REFMARK0001", `{"refundNo":"4200001234"}`)
	if code != http.StatusOK {
		t.Fatalf("重复标记状态=%d 期望 200 body=%s", code, body)
	}
	if !containsAll(body, `"refundState":"REFUNDED"`) {
		t.Fatalf("响应缺少 refundState body=%s", body)
	}
	if len(marker.calls) != 1 {
		t.Fatalf("标志位未下发到支付域: %v", marker.calls)
	}
}

// TestMarkOrderRefundWithoutPayServiceReturns503 锁定：支付域未接线时明确 503。
//
// 不能假装成功（那会让财务以为钱已退），也不能 panic（整包 500）。
func TestMarkOrderRefundWithoutPayServiceReturns503(t *testing.T) {
	db := openMoneyFixture(t, "refund_mark_nopay")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	now := time.Now().UTC()
	if err := db.Create(&ugb.RechargeOrder{
		OrderNo: "REFMARK0002", UserID: 9, ProductKind: ugb.ProductKindVIP,
		PackageCode: "red_30", ProductName: "红钻", AmountFen: 9800, Diamond: 980,
		Channel: ugb.RechargeChannelWechat, Status: ugb.RechargeStatusPaid,
		RefundState: pay.RefundStateRequired, CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入订单失败: %v", err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	body := fmt.Sprintf(`{"refundNo":"4200009999","mfaCode":%q}`, currentTOTP(t, mfaSecret))
	code, resp := callRefundMark(h, "REFMARK0002", body)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("未接线状态=%d 期望 503 body=%s", code, resp)
	}
	if got := decodeErrorCode(t, resp); got != "PAY_UNAVAILABLE" {
		t.Fatalf("错误码=%s 期望 PAY_UNAVAILABLE body=%s", got, resp)
	}
}
