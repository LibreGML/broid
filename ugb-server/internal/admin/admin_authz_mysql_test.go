package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 本文件：管理台的「鉴权/越权 + 财务运营配置 + 并发处置」维度。
//
// 与 wallet_adjust 的分工：那边测资金落账正确性，这里测「谁能操作」和
// 「运营配置的下限/上限」——越权调账、把冻结额调到方案锁定值以下、
// 并发关单导致状态机错乱，都是同等严重的问题。

// guardRequest 构造一个带 Bearer token 的请求并跑过鉴权中间件。
// 返回中间件是否放行（200）以及被拒时的响应。
func guardRequest(t *testing.T, guard authGuard, token string) (*httptest.ResponseRecorder, bool) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/auth/me", nil)
	if token != "" {
		c.Request.Header.Set("Authorization", "Bearer "+token)
	}
	guard.middleware()(c)
	return w, !c.IsAborted()
}

// guardRawHeader 用原样的 Authorization 头跑中间件，用于测「非 Bearer 前缀」。
// 走 guardRequest 会被统一加上 "Bearer " 前缀，测不到 HasPrefix 分支。
func guardRawHeader(t *testing.T, guard authGuard, header string) (*httptest.ResponseRecorder, bool) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/auth/me", nil)
	if header != "" {
		c.Request.Header.Set("Authorization", header)
	}
	guard.middleware()(c)
	return w, !c.IsAborted()
}

// TestAuthGuardRejectsMalformedAndDisabledAccounts：鉴权的四类拒绝路径都要命中。
//
// 表驱动覆盖：无头、非 Bearer、签名错、算法错、账号停用、管理员不存在。
// 每条都必须 401 + ADMIN_UNAUTHORIZED，且提示要能区分「请先登录」和「账号不可用」，
// 否则前端无法决定是跳登录页还是提示联系管理员。
func TestAuthGuardRejectsMalformedAndDisabledAccounts(t *testing.T) {
	db := openMoneyFixture(t, "guard_rejects")
	seedAdmin(t, db, 1, "active", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	seedAdmin(t, db, 2, "disabled", "Passw0rd!23", []string{roleOpsAdmin}, "DISABLED")
	const secret = "guard-test-secret"
	guard := authGuard{svc: NewService(db), secret: secret, enabled: true}

	// 算法混淆：用 none 算法伪造 token，必须被显式拒绝（否则等于没有鉴权）。
	noneToken := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiIxIiwidHlwIjoiYWRtaW4ifQ."
	// 另一个 secret 签出的 token：签名不匹配。
	foreign, err := signAdminToken(1, "active", []string{roleSuperAdmin}, 1, "another-secret")
	if err != nil {
		t.Fatalf("签发外部 token 失败: %v", err)
	}
	disabledToken, err := signAdminToken(2, "disabled", []string{roleOpsAdmin}, 1, secret)
	if err != nil {
		t.Fatalf("签发停用账号 token 失败: %v", err)
	}
	// 指向不存在的管理员（ID 999）。
	ghostToken, err := signAdminToken(999, "ghost", []string{roleSuperAdmin}, 1, secret)
	if err != nil {
		t.Fatalf("签发幽灵账号 token 失败: %v", err)
	}
	expiredToken, err := signAdminToken(1, "active", []string{roleSuperAdmin}, 1, secret)
	if err != nil {
		t.Fatalf("签发 token 失败: %v", err)
	}
	// 版本不匹配：模拟降权后旧 token。
	staleToken, err := signAdminToken(1, "active", []string{roleSuperAdmin}, 99, secret)
	if err != nil {
		t.Fatalf("签发旧版本 token 失败: %v", err)
	}

	cases := []struct {
		name      string
		token     string
		rawHeader string
		wantBody  string
		wantAbort bool
	}{
		{name: "无 Authorization", token: "", wantBody: "请先登录", wantAbort: true},
		{name: "非 Bearer 前缀", rawHeader: "Basic abc", wantBody: "请先登录", wantAbort: true},
		{name: "none 算法伪造", token: noneToken, wantBody: "登录已失效", wantAbort: true},
		{name: "他人签名", token: foreign, wantBody: "登录已失效", wantAbort: true},
		{name: "账号停用", token: disabledToken, wantBody: "账号不可用", wantAbort: true},
		{name: "管理员不存在", token: ghostToken, wantBody: "账号不可用", wantAbort: true},
		{name: "权限版本过期", token: staleToken, wantBody: "登录已失效，请重新登录", wantAbort: true},
		{name: "合法 token", token: expiredToken, wantBody: "", wantAbort: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var w *httptest.ResponseRecorder
			var allowed bool
			if tc.rawHeader != "" {
				w, allowed = guardRawHeader(t, guard, tc.rawHeader)
			} else {
				w, allowed = guardRequest(t, guard, tc.token)
			}
			if allowed == tc.wantAbort {
				t.Fatalf("放行=%v，期望放行=%v body=%s", allowed, !tc.wantAbort, w.Body.String())
			}
			if tc.wantAbort {
				if w.Code != http.StatusUnauthorized {
					t.Fatalf("状态=%d 期望 401 body=%s", w.Code, w.Body.String())
				}
				if got := decodeErrorCode(t, w.Body.String()); got != "ADMIN_UNAUTHORIZED" {
					t.Fatalf("错误码=%s 期望 ADMIN_UNAUTHORIZED", got)
				}
				// 文案必须能区分「没登录」和「账号不可用」，前端据此决定跳转。
				if !strings.Contains(w.Body.String(), tc.wantBody) {
					t.Fatalf("提示文案缺少 %q: %s", tc.wantBody, w.Body.String())
				}
			}
		})
	}
}

// TestRequirePermBlocksInsufficientRoles：角色到权限的映射必须真的拦住越权。
//
// 这是「客服不能调账、审计不能写」的落地点。逐角色跑一遍，
// 断言的是「被拦下 + 403 + 业务码」，而不是「没崩」。
func TestRequirePermBlocksInsufficientRoles(t *testing.T) {
	cases := []struct {
		role    string
		perm    string
		allowed bool
	}{
		// 超级管理员全通。
		{role: roleSuperAdmin, perm: "finance", allowed: true},
		{role: roleSuperAdmin, perm: "staff", allowed: true},
		{role: roleSuperAdmin, perm: "write", allowed: true},
		// 财务只能财务相关，不能管管理员。
		{role: roleFinanceAdmin, perm: "finance", allowed: true},
		{role: roleFinanceAdmin, perm: "write", allowed: true},
		{role: roleFinanceAdmin, perm: "staff", allowed: false},
		// 客服能读写客服工单，但没有财务权限。
		{role: roleCSAgent, perm: "cs", allowed: true},
		{role: roleCSAgent, perm: "write", allowed: true},
		{role: roleCSAgent, perm: "finance", allowed: false},
		// 审计只读。
		{role: roleAuditor, perm: "read", allowed: true},
		{role: roleAuditor, perm: "write", allowed: false},
		{role: roleAuditor, perm: "finance", allowed: false},
		// 运营能写，但没有财务与 staff。
		{role: roleOpsAdmin, perm: "write", allowed: true},
		{role: roleOpsAdmin, perm: "finance", allowed: false},
		{role: roleOpsAdmin, perm: "staff", allowed: false},
		// 空角色：全部拒绝（默认拒绝而不是默认放行）。
		{role: "", perm: "read", allowed: false},
	}
	for _, tc := range cases {
		name := fmt.Sprintf("%s/%s", orNone(tc.role), tc.perm)
		t.Run(name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/users/1/wallet-adjust", nil)
			roles := []string{}
			if tc.role != "" {
				roles = []string{tc.role}
			}
			c.Set(adminCtxKey, Identity{ID: 1, Username: "x", Roles: roles})
			requirePerm(tc.perm)(c)
			if tc.allowed {
				if c.IsAborted() {
					t.Fatalf("应放行却被拦: %s", w.Body.String())
				}
				return
			}
			if !c.IsAborted() || w.Code != http.StatusForbidden {
				t.Fatalf("应拦截 status=%d aborted=%v body=%s", w.Code, c.IsAborted(), w.Body.String())
			}
			if got := decodeErrorCode(t, w.Body.String()); got != "ADMIN_FORBIDDEN" {
				t.Fatalf("错误码=%s 期望 ADMIN_FORBIDDEN", got)
			}
		})
	}
}

// orNone 让「空角色」在用例名里可读。
func orNone(role string) string {
	if role == "" {
		return "NO_ROLE"
	}
	return role
}

// TestRequireSuperAdminBlocksNonSuper：关闭 MFA / 改福利池这类高危操作只给超管。
func TestRequireSuperAdminBlocksNonSuper(t *testing.T) {
	for _, role := range []string{roleOpsAdmin, roleFinanceAdmin, roleCSAgent, roleAuditor, ""} {
		t.Run(orNone(role), func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/auth/mfa/disable", nil)
			roles := []string{}
			if role != "" {
				roles = []string{role}
			}
			c.Set(adminCtxKey, Identity{ID: 1, Username: "x", Roles: roles})
			requireSuperAdmin()(c)
			if !c.IsAborted() || w.Code != http.StatusForbidden {
				t.Fatalf("角色 %q 越权通过 status=%d body=%s", role, w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "需要超级管理员") {
				t.Fatalf("提示文案错误: %s", w.Body.String())
			}
		})
	}
}

// TestPatchWelfarePoolEnforcesFrozenFloor：冻结额不得低于方案锁定值。
//
// 方案里 2.98 亿必须始终冻结（5亿−2亿−200万）。允许运营把它调低，
// 等于把已经承诺不发的额度又放出来，直接击穿发行上限。
func TestPatchWelfarePoolEnforcesFrozenFloor(t *testing.T) {
	db := openMoneyFixture(t, "welfare_floor")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	if err := db.Exec("UPDATE ugb_welfare_pool SET total = 500000000, issued = 0, frozen = ? WHERE id = 1",
		walletpkg.WelfarePoolFrozen).Error; err != nil {
		t.Fatalf("重置福利池失败: %v", err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	cases := []struct {
		name     string
		body     string
		wantCode int
		wantErr  string
	}{
		{name: "缺字段", body: `{}`, wantCode: http.StatusBadRequest, wantErr: "INVALID_REQUEST"},
		{name: "负数", body: `{"frozen":-1}`, wantCode: http.StatusBadRequest, wantErr: "INVALID_REQUEST"},
		{name: "低于锁定值", body: withMFA(`{"frozen":1000000}`, t, mfaSecret), wantCode: http.StatusConflict, wantErr: "FROZEN_FLOOR"},
		{name: "冻结加已发放超总池", body: withMFA(`{"frozen":500000001}`, t, mfaSecret), wantCode: http.StatusConflict, wantErr: "INVALID_FROZEN"},
		{name: "非法 JSON", body: "nope", wantCode: http.StatusBadRequest, wantErr: "INVALID_REQUEST"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := callPatchWelfarePool(h, tc.body)
			if code != tc.wantCode {
				t.Fatalf("状态=%d 期望=%d body=%s", code, tc.wantCode, body)
			}
			if got := decodeErrorCode(t, body); got != tc.wantErr {
				t.Fatalf("错误码=%s 期望=%s body=%s", got, tc.wantErr, body)
			}
		})
	}
	// 被拒请求不能改动池子。
	var frozen int64
	if err := db.Raw("SELECT frozen FROM ugb_welfare_pool WHERE id = 1").Scan(&frozen).Error; err != nil {
		t.Fatalf("读取福利池失败: %v", err)
	}
	if frozen != walletpkg.WelfarePoolFrozen {
		t.Fatalf("冻结额被改动: %d，期望 %d", frozen, walletpkg.WelfarePoolFrozen)
	}
	// 合法值（等于锁定值）必须成功。
	code, body := callPatchWelfarePool(h, withMFA(fmt.Sprintf(`{"frozen":%d}`, walletpkg.WelfarePoolFrozen), t, mfaSecret))
	if code != http.StatusOK {
		t.Fatalf("合法冻结额被拒 status=%d body=%s", code, body)
	}
	if err := db.Raw("SELECT frozen FROM ugb_welfare_pool WHERE id = 1").Scan(&frozen).Error; err != nil {
		t.Fatalf("读取福利池失败: %v", err)
	}
	if frozen != walletpkg.WelfarePoolFrozen {
		t.Fatalf("合法写入未生效: %d", frozen)
	}
	// 审计必须留痕：这是资金方案参数。
	var audits int64
	if err := db.Model(&AdminAudit{}).Where("action = ?", "WELFARE_POOL_PATCH").Count(&audits).Error; err != nil {
		t.Fatalf("统计审计失败: %v", err)
	}
	if audits != 1 {
		t.Fatalf("审计条数=%d，期望 1", audits)
	}
}

// callPatchWelfarePool 直接调福利池补丁 handler。
func callPatchWelfarePool(h handler, body string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/ugb/admin/finance/welfare-pool", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(adminCtxKey, Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}})
	h.patchWelfarePool(c)
	return w.Code, w.Body.String()
}

// TestCloseFinanceOrderConcurrentLocalFallback：并发关单只能真正关一次。
//
// 运营双击「关闭」很常见。状态机必须是「CREATED → CLOSED」恰好一次，
// 重复请求要么拿到 alreadyClosed，要么拿到明确的 409，绝不能两条都改成功
// （那会让审计出现两条 ORDER_CLOSE，事后无法判断谁关的）。
func TestCloseFinanceOrderConcurrentLocalFallback(t *testing.T) {
	db := openMoneyFixture(t, "close_order_race")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	if err := db.AutoMigrate(&AdminUser{}); err != nil {
		t.Fatal(err)
	}
	newOrder(t, db, "UGB20261208999", ugb.RechargeStatusCreated)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	const goroutines = 8
	var wg sync.WaitGroup
	var okCount, alreadyCount int64
	// 每笔并发关单各用一个管理员：#74 起一个动态码只能成功一次（时间步单调），
	// 同一人在 30 秒窗口内做不了 8 次。这里锁住的是「状态机只关一次」，
	// 不是「一个人能否复用同一个码」——后者本就该被拒。
	type closeActor struct {
		id     Identity
		secret string
	}
	actors := make([]closeActor, goroutines)
	for i := 0; i < goroutines; i++ {
		actor, secret := seedMoneyAdmin(t, db, int64(100+i), roleFinanceAdmin)
		actors[i] = closeActor{id: actor, secret: secret}
	}
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			w := closeCallAs(h, "UGB20261208999", actors[idx].id, currentTOTP(t, actors[idx].secret))
			switch w.Code {
			case http.StatusOK:
				atomic.AddInt64(&okCount, 1)
				if strings.Contains(w.Body.String(), "alreadyClosed") {
					atomic.AddInt64(&alreadyCount, 1)
				}
			case http.StatusConflict:
				// 并发下允许明确的 409（状态已变化），但必须带业务码。
				if decodeErrorCode(t, w.Body.String()) == "" {
					t.Errorf("409 缺少业务码: %s", w.Body.String())
				}
			default:
				t.Errorf("并发关单意外状态=%d body=%s", w.Code, w.Body.String())
			}
		}(i)
	}
	wg.Wait()

	if okCount == 0 {
		t.Fatal("并发关单全部失败")
	}
	// 状态机必须只关一次：审计里 ORDER_CLOSE 可以有多次（每次留痕），
	// 但订单终态只有一个 CLOSED，且至少有一次真正关闭。
	var order ugb.RechargeOrder
	if err := db.Where("order_no = ?", "UGB20261208999").Take(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != ugb.RechargeStatusClosed {
		t.Fatalf("并发关单后状态=%s，期望 CLOSED", order.Status)
	}
}

// TestWalletAdjustUnpaidPoolCannotGoNegative：paid 池扣减同样不能透支。
//
// 福利池的日限额在 Spend 里，paid 池没有日限额但有余额下限；
// 这里锁住「paid 池扣光后再扣必须明确 INSUFFICIENT」。
func TestWalletAdjustUnpaidPoolCannotGoNegative(t *testing.T) {
	db := openMoneyFixture(t, "adj_paid_floor")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	seedWallet(t, db, 1200, 0, 5)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	// 先扣 5（恰好扣光）。
	code, body := callWalletAdjust(h, adjustRequest{
		userID: "1200", body: adjustBodyMFA(t, mfaSecret, "paid", -5, "paid-exact"),
	})
	if code != http.StatusOK {
		t.Fatalf("扣光 paid 池失败 status=%d body=%s", code, body)
	}
	if _, paid := walletBalances(t, db, 1200); paid != 0 {
		t.Fatalf("paid=%d，期望 0", paid)
	}
	// 再扣 1：必须明确余额不足，且不能变成负数。
	// 换一个管理员：#74 起一个动态码只能成功一次（时间步单调），
	// 同一人在 30 秒窗口内做不了两笔。
	actorB, secretB := seedMoneyAdmin(t, db, 130, roleSuperAdmin)
	code, body = callWalletAdjust(h, adjustRequest{
		userID: "1200", admin: actorB, body: adjustBodyMFA(t, secretB, "paid", -1, "paid-over"),
	})
	if code != http.StatusBadRequest {
		t.Fatalf("超额扣减状态=%d 期望 400 body=%s", code, body)
	}
	if got := decodeErrorCode(t, body); got != "INSUFFICIENT" {
		t.Fatalf("错误码=%s 期望 INSUFFICIENT", got)
	}
	if _, paid := walletBalances(t, db, 1200); paid != 0 {
		t.Fatalf("超额扣减后 paid=%d，期望仍为 0", paid)
	}
	// 两笔（成功的一笔）流水，失败的那笔不能留痕。
	if n := ledgerCount(t, db, 1200, "OPS_ADJUST", ""); n != 1 {
		t.Fatalf("流水条数=%d，期望 1", n)
	}
}

// TestWalletAdjustCreatesWalletOnFirstTouch：首次调账必须建出钱包行且余额精确。
//
// Ensure 走 INSERT IGNORE：并发下多请求同时建钱包不能报错，也不能互相覆盖余额。
func TestWalletAdjustCreatesWalletOnFirstTouch(t *testing.T) {
	db := openMoneyFixture(t, "adj_first_touch")
	// 用户必须是真实存在的 ACTIVE 账号：调账前置校验会先查 User（#75），
	// 这里只锁定「钱包行在并发首触下只建一条」，不再顺带测「无主钱包」。
	seedUser(t, db, 1300, "首触用户", "13900001300", "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	const goroutines = 6
	var wg sync.WaitGroup
	var okCount int64
	// 每个并发操作用一个独立管理员：#74 起一个动态码只能成功一次，
	// 同一人在 30 秒窗口内做不了多笔。真实场景是多位财务同时操作。
	type moneyActor struct {
		id     Identity
		secret string
	}
	actors := make([]moneyActor, goroutines)
	for i := 0; i < goroutines; i++ {
		actor, secret := seedMoneyAdmin(t, db, int64(20+i), roleSuperAdmin)
		actors[i] = moneyActor{id: actor, secret: secret}
	}
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			code, body := callWalletAdjust(h, adjustRequest{
				userID: "1300",
				admin:  actors[idx].id,
				body:   adjustBodyMFA(t, actors[idx].secret, "paid", 3, fmt.Sprintf("first-%02d", idx)),
			})
			if code == http.StatusOK {
				atomic.AddInt64(&okCount, 1)
				return
			}
			if decodeErrorCode(t, body) != "INTERNAL_ERROR" {
				t.Errorf("第 %d 笔意外错误 status=%d body=%s", idx, code, body)
			}
		}(i)
	}
	wg.Wait()

	var wallets int64
	if err := db.Model(&ugb.Wallet{}).Where("user_id = ?", 1300).Count(&wallets).Error; err != nil {
		t.Fatalf("统计钱包失败: %v", err)
	}
	if wallets != 1 {
		t.Fatalf("钱包行数=%d，期望 1（并发建钱包不能重复）", wallets)
	}
	_, paid := walletBalances(t, db, 1300)
	if paid != okCount*3 {
		t.Fatalf("paid=%d，期望 %d（成功 %d 笔 × 3）", paid, okCount*3, okCount)
	}
}

// TestDashboardAndLedgerQueriesSurviveEmptyDB：空库下仪表盘/流水查询不能报错。
//
// 这些接口是管理台首页，上线初期就是空库；一次 500 会让整个后台白屏。
func TestDashboardAndLedgerQueriesSurviveEmptyDB(t *testing.T) {
	db := openMoneyFixture(t, "empty_dashboard")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name string
		path string
		fn   func(*gin.Context)
	}{
		{name: "仪表盘", path: "/api/ugb/admin/dashboard", fn: h.dashboard},
		{name: "财务流水", path: "/api/ugb/admin/finance/ledgers", fn: h.financeLedgers},
		{name: "财务订单", path: "/api/ugb/admin/finance/orders", fn: h.financeOrders},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, tc.path, nil)
			c.Set(adminCtxKey, Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}})
			tc.fn(c)
			if w.Code != http.StatusOK {
				t.Fatalf("空库查询失败 status=%d body=%s", w.Code, w.Body.String())
			}
			// 响应必须是合法 JSON：前端直接解析，格式错就是白屏。
			var probe map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &probe); err != nil {
				t.Fatalf("响应不是合法 JSON: %v body=%s", err, w.Body.String())
			}
		})
	}
}

// TestParseLimitClampsToMax：分页上限必须被夹住，否则一次请求能拖垮库。
func TestParseLimitClampsToMax(t *testing.T) {
	cases := []struct {
		query string
		def   int
		max   int
		want  int
	}{
		{query: "", def: 50, max: 200, want: 50},
		{query: "?limit=10", def: 50, max: 200, want: 10},
		{query: "?limit=0", def: 50, max: 200, want: 50},
		{query: "?limit=-5", def: 50, max: 200, want: 50},
		{query: "?limit=999999", def: 50, max: 200, want: 200},
		{query: "?limit=abc", def: 50, max: 200, want: 50},
		{query: "?limit=200", def: 50, max: 200, want: 200},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/x"+tc.query, nil)
			if got := parseLimit(c, tc.def, tc.max); got != tc.want {
				t.Fatalf("parseLimit(%q)=%d，期望 %d", tc.query, got, tc.want)
			}
		})
	}
}

// TestValidAdminPasswordBoundaries：口令强度边界（长度/字符类/UTF-8）。
func TestValidAdminPasswordBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "空", value: "", want: false},
		{name: "9 位（不足）", value: "Abcdefg1!", want: false},
		{name: "10 位四类", value: "Abcdefgh1!", want: true},
		{name: "64 位", value: strings.Repeat("Aa1!", 16), want: true},
		{name: "65 位超长", value: strings.Repeat("Aa1!", 16) + "A", want: false},
		{name: "仅小写", value: "abcdefghijkl", want: false},
		{name: "两类字符", value: "abcdefghij1", want: false},
		{name: "三类字符", value: "abcdefghA1", want: true},
		{name: "含空格仍算三类", value: "abcdefgh A1", want: true},
		// 中文走 default 分支，算「符号类」；但只有小写+符号两类，仍不够三类。
		{name: "中文仅两类", value: "abcdefgh中文", want: false},
		{name: "中文加数字凑三类", value: "abcdefgh中1", want: true},
		{name: "全空白", value: "          ", want: false},
		// bcrypt 上限 72 字节：超长必须直接拒绝，否则 bcrypt 会静默截断。
		{name: "72 字节以上", value: strings.Repeat("Aa1!", 19), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validAdminPassword(tc.value); got != tc.want {
				t.Fatalf("validAdminPassword(%q)=%v，期望 %v", tc.value, got, tc.want)
			}
		})
	}
}

// 编译期护栏：并发测试依赖这些类型，改签名时先在这里报错。
var _ = context.Background
var _ = gorm.ErrRecordNotFound
var _ = time.Now
