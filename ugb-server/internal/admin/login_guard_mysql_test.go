package admin

// login_guard_mysql_test.go — #74 管理端登录与二次校验的暴力破解防护。
//
// 覆盖：账号连续失败锁定、锁定按账号隔离、同 IP 每分钟超限、失败响应
// 不可区分、二次校验与登录共用锁定、资金角色未绑 MFA 不得动钱。
//
// TOTP 时间步重放、登录码跨接口复用、并发同码、Redis fail closed 与
// 锁定过期恢复见 totp_step_mysql_test.go（那边用真实 Redis 路径）。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// callLogin 以给定用户名/密码/动态码与客户端 IP 调用登录 handler。
func callLogin(h handler, username, password, mfaCode, ip string) (int, string) {
	gin.SetMode(gin.TestMode)
	raw, _ := json.Marshal(map[string]any{"username": username, "password": password, "mfaCode": mfaCode})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/auth/login", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.RemoteAddr = ip + ":45000"
	h.login(c)
	return w.Code, w.Body.String()
}

// seedGuardFixture 建一个带登录防护的管理端夹具（进程内计数）。
//
// 为什么这里用进程内：这一组用例验证的是「阈值、锁定、同码不可用」的业务
// 语义，不需要跨进程；Redis 路径（原子时间步、fail closed）在
// totp_step_mysql_test.go 里用 miniredis 单独覆盖。
func seedGuardFixture(t *testing.T, name string, roles []string) (*gorm.DB, handler, string) {
	t.Helper()
	db := openMoneyFixture(t, name)
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", roles, "ACTIVE")
	h := handler{
		svc:   NewService(db),
		opts:  RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey},
		guard: newAdminAuthGuard(nil, ""),
	}
	h.svc.guard = h.guard
	return db, h, "ops"
}

// TestLoginLocksAccountAfterRepeatedFailures 锁定 #74 F3：连续失败 5 次锁定。
func TestLoginLocksAccountAfterRepeatedFailures(t *testing.T) {
	_, h, username := seedGuardFixture(t, "login_lock", []string{roleSuperAdmin})

	for i := 0; i < adminLoginMaxFailures; i++ {
		code, body := callLogin(h, username, "WrongPass1!", "", "10.0.0.1")
		// 达到阈值的那一次就按锁定处理（返回 429），也是合法行为：
		// 关键是「第 5 次之后一定锁」，而不是第 5 次必须回 401。
		if code != http.StatusUnauthorized && code != http.StatusTooManyRequests {
			t.Fatalf("第 %d 次失败状态=%d 期望 401/429 body=%s", i+1, code, body)
		}
	}
	// 第 6 次即使密码正确也必须被锁定：否则锁定只是「失败时换一个提示」。
	code, body := callLogin(h, username, "Passw0rd!23", "", "10.0.0.1")
	if code != http.StatusTooManyRequests {
		t.Fatalf("锁定后状态=%d 期望 429 body=%s", code, body)
	}
	if !containsAll(body, "ADMIN_LOCKED") {
		t.Fatalf("期望 ADMIN_LOCKED body=%s", body)
	}
}

// TestLoginLockIsPerAccount 锁定：#74 要求锁定按账号，不牵连其它管理员。
func TestLoginLockIsPerAccount(t *testing.T) {
	db, h, username := seedGuardFixture(t, "login_lock_scope", []string{roleSuperAdmin})
	seedAdmin(t, db, 2, "other", "Passw0rd!23", []string{roleOpsAdmin}, "ACTIVE")

	for i := 0; i < adminLoginMaxFailures; i++ {
		callLogin(h, username, "WrongPass1!", "", "10.0.0.1")
	}
	// 另一个账号、另一个 IP：必须仍然能登录，锁不能扩散成全局。
	code, body := callLogin(h, "other", "Passw0rd!23", "", "10.0.0.2")
	if code != http.StatusOK {
		t.Fatalf("其它账号被连带锁定 status=%d body=%s", code, body)
	}
}

// TestLoginRateLimitsPerIP 锁定 #74：同 IP 每分钟超过 10 次失败即 429。
//
// 换用户名继续爆破必须先撞 IP 闸，否则换名就能绕过单账号锁定。
func TestLoginRateLimitsPerIP(t *testing.T) {
	db, h, _ := seedGuardFixture(t, "login_ip_limit", []string{roleSuperAdmin})
	for i := 2; i <= 20; i++ {
		seedAdmin(t, db, int64(i), "user"+string(rune('a'+i)), "Passw0rd!23", []string{roleOpsAdmin}, "ACTIVE")
	}

	limited := false
	for i := 0; i < adminLoginIPMaxPerMinute+3; i++ {
		code, body := callLogin(h, "nonexistent"+string(rune('a'+i)), "WrongPass1!", "", "10.9.9.9")
		if code == http.StatusTooManyRequests {
			if !containsAll(body, "RATE_LIMITED") {
				t.Fatalf("期望 RATE_LIMITED body=%s", body)
			}
			limited = true
			break
		}
	}
	if !limited {
		t.Fatalf("同 IP 失败 %d 次仍未触发限流", adminLoginIPMaxPerMinute+3)
	}
}

// TestLoginResponsesAreIndistinguishable 锁定 #74 F11：三种失败不可区分。
//
// 用户名不存在、账号停用、密码错误必须同码同文案，否则可以先用响应差异
// 筛出一份「存在的用户名」再做定向爆破。
func TestLoginResponsesAreIndistinguishable(t *testing.T) {
	db, h, _ := seedGuardFixture(t, "login_enum", []string{roleSuperAdmin})
	seedAdmin(t, db, 2, "disabled", "Passw0rd!23", []string{roleOpsAdmin}, "DISABLED")

	cases := []struct{ name, username, password, ip string }{
		{name: "账号不存在", username: "ghost", password: "WrongPass1!", ip: "10.1.0.1"},
		{name: "账号停用", username: "disabled", password: "Passw0rd!23", ip: "10.1.0.2"},
		{name: "密码错误", username: "ops", password: "WrongPass1!", ip: "10.1.0.3"},
	}
	var firstCode int
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := callLogin(h, tc.username, tc.password, "", tc.ip)
			if code != http.StatusUnauthorized {
				t.Fatalf("状态=%d 期望 401 body=%s", code, body)
			}
			if !containsAll(body, "ADMIN_LOGIN_FAILED") {
				t.Fatalf("期望统一文案 ADMIN_LOGIN_FAILED body=%s", body)
			}
			if i == 0 {
				firstCode = code
				return
			}
			if code != firstCode {
				t.Fatalf("状态码与「账号不存在」不一致: %d vs %d", code, firstCode)
			}
		})
	}
}

// TestLoginTOTPCannotBeReplayed 锁定 #74：同一个动态码不能成功两次。
func TestLoginTOTPCannotBeReplayed(t *testing.T) {
	db, h, username := seedGuardFixture(t, "login_totp_replay", []string{roleSuperAdmin})
	secret := bindAdminMFA(t, db, 1)
	code := currentTOTP(t, secret)

	status, body := callLogin(h, username, "Passw0rd!23", code, "10.2.0.1")
	if status != http.StatusOK {
		t.Fatalf("首次登录状态=%d 期望 200 body=%s", status, body)
	}
	// 同一个码再登录一次：本来就是「一次性」凭证，必须被拒。
	status, body = callLogin(h, username, "Passw0rd!23", code, "10.2.0.2")
	if status == http.StatusOK {
		t.Fatalf("同一个 TOTP 码被成功用了两次 body=%s", body)
	}
}

// TestMoneyRolesRequireBoundMFA 锁定 #74：资金角色未绑 MFA 不能动钱。
func TestMoneyRolesRequireBoundMFA(t *testing.T) {
	db := openMoneyFixture(t, "money_mfa_required")
	seedAdmin(t, db, 1, "fin", "Passw0rd!23", []string{roleFinanceAdmin}, "ACTIVE")
	seedWallet(t, db, 1800, 0, 0)
	h := handler{
		svc:   NewService(db),
		opts:  RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey},
		guard: newAdminAuthGuard(nil, ""),
	}

	// 未绑 MFA 的资金角色调账：必须 403 ADMIN_MFA_REQUIRED，且一分钱不动。
	code, body := callWalletAdjust(h, adjustRequest{
		userID: "1800",
		admin:  Identity{ID: 1, Username: "fin", Roles: []string{roleFinanceAdmin}},
		body:   adjustBody("paid", 10, "mfa-required-key", "Passw0rd!23"),
	})
	if code != http.StatusForbidden {
		t.Fatalf("状态=%d 期望 403 body=%s", code, body)
	}
	if !containsAll(body, "ADMIN_MFA_REQUIRED") {
		t.Fatalf("期望 ADMIN_MFA_REQUIRED body=%s", body)
	}
	if _, paid := walletBalances(t, db, 1800); paid != 0 {
		t.Fatalf("未绑 MFA 仍改了余额: %d", paid)
	}
}

// TestReauthFailuresAreCounted 锁定 #74 F3b：二次校验也计失败并锁定。
//
// 只锁登录不锁二次校验，持会话的攻击者仍可在调账接口上无限试动态码。
func TestReauthFailuresAreCounted(t *testing.T) {
	db, h, _ := seedGuardFixture(t, "reauth_lock", []string{roleSuperAdmin})
	bindAdminMFA(t, db, 1)
	seedWallet(t, db, 1900, 0, 0)
	actor := Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}

	locked := false
	for i := 0; i < adminLoginMaxFailures+2; i++ {
		code, body := callWalletAdjust(h, adjustRequest{
			userID: "1900", admin: actor,
			body: fmt.Sprintf(`{"pool":"paid","delta":1,"confirm":true,"idempotencyKey":"reauth-lock-%s","mfaCode":"000000"}`, string(rune('a'+i))),
		})
		if code == http.StatusTooManyRequests {
			if !containsAll(body, "ADMIN_REAUTH_LOCKED") {
				t.Fatalf("期望 ADMIN_REAUTH_LOCKED body=%s", body)
			}
			locked = true
			break
		}
	}
	if !locked {
		t.Fatal("二次校验连续失败未触发锁定")
	}
	if _, paid := walletBalances(t, db, 1900); paid != 0 {
		t.Fatalf("锁定期间改了余额: %d", paid)
	}
}
