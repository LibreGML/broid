package admin

// mfa_pending_mysql_test.go — 半绑定不锁死（#74 界面化后的回归护栏）。
//
// 为什么必须有：setup 一调用就写库，而登录曾是「有密钥就要动态码」。
// 用户在界面上点了绑定、没扫码就关掉页面，下次登录要码却拿不到码，
// 账号被自己锁在门外。引入 pending 前缀后必须锁住这条语义：
//   - setup 之后仍能用密码登录（不要求动态码）
//   - 未确认密钥不算「已绑定」，资金操作照旧被拦
//   - enable 用动态码确认后，登录才开始要求动态码
//   - disable 能清掉未确认状态

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
)

// TestMFASetupDoesNotLockAccount 锁定：只 setup 不 enable 不能把账号锁死。
func TestMFASetupDoesNotLockAccount(t *testing.T) {
	db := openMoneyFixture(t, "mfa_pending_lock")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{
		svc:  NewService(db),
		opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey},
	}
	actor := Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}

	// 只做 setup：等价于用户在界面上点了「绑定验证器」然后关掉页面。
	code, resp := callMFA(h, "setup", actor, "")
	if code != http.StatusOK {
		t.Fatalf("setup 失败 status=%d body=%s", code, resp)
	}

	// 1) 登录仍必须只要密码：不能要求动态码。
	token, _, _, _, _, err := NewService(db).login(context.Background(), "ops", "Passw0rd!23", "", "secret", moneyMFAEncKey)
	if err != nil {
		t.Fatalf("setup 后登录被要求动态码（账号被锁死）: err=%v", err)
	}
	if token == "" {
		t.Fatal("setup 后登录没有拿到 token")
	}

	// 2) me 的 mfaEnabled 必须是 false：界面上要还能提示绑定。
	if isMFAConfirmed(mustMFAStored(t, db, 1)) {
		t.Fatal("未确认的密钥被当成已绑定")
	}

	// 3) 资金操作仍必须被拦：未确认不算绑定。
	seedWallet(t, db, 2000, 0, 0)
	hew := handler{
		svc:  NewService(db),
		opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey},
	}
	adjustCode, adjustBody := callWalletAdjust(hew, adjustRequest{
		userID: "2000", admin: actor,
		body: `{"pool":"paid","delta":1,"confirm":true,"idempotencyKey":"pending-key","password":"Passw0rd!23"}`,
	})
	if adjustCode != http.StatusForbidden {
		t.Fatalf("未确认密钥时资金操作 status=%d 期望 403 body=%s", adjustCode, adjustBody)
	}
	if !containsAll(adjustBody, "ADMIN_MFA_REQUIRED") {
		t.Fatalf("期望 ADMIN_MFA_REQUIRED body=%s", adjustBody)
	}
}

// TestMFAEnableConfirmsAndThenRequiresCode 锁定：enable 之后才要求动态码。
func TestMFAEnableConfirmsAndThenRequiresCode(t *testing.T) {
	db := openMoneyFixture(t, "mfa_enable_confirm")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{
		svc:  NewService(db),
		opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey},
	}
	actor := Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}

	if code, resp := callMFA(h, "setup", actor, ""); code != http.StatusOK {
		t.Fatalf("setup 失败 status=%d body=%s", code, resp)
	}
	stored := mustMFAStored(t, db, 1)
	if stored == nil {
		t.Fatal("setup 没有写入密钥")
	}
	secret := loadPendingMFASecret(*stored, moneyMFAEncKey)
	if secret == "" {
		t.Fatal("待确认密钥无法解密")
	}
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	// 动态码正确才能完成绑定。
	status, resp := callMFA(h, "enable", actor, code)
	if status != http.StatusOK {
		t.Fatalf("enable 失败 status=%d body=%s", status, resp)
	}
	if !isMFAConfirmed(mustMFAStored(t, db, 1)) {
		t.Fatal("enable 之后密钥仍未确认")
	}

	// 确认之后：登录必须要求动态码。
	if _, _, _, _, _, err := NewService(db).login(context.Background(), "ops", "Passw0rd!23", "", "secret", moneyMFAEncKey); err != errNeedMFA {
		t.Fatalf("确认后登录应要求动态码，实际 err=%v", err)
	}
}

// TestMFADisableClearsPending 锁定：disable 能清掉未确认状态。
func TestMFADisableClearsPending(t *testing.T) {
	db := openMoneyFixture(t, "mfa_disable_pending")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{
		svc:  NewService(db),
		opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey},
	}
	actor := Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}

	if code, resp := callMFA(h, "setup", actor, ""); code != http.StatusOK {
		t.Fatalf("setup 失败 status=%d body=%s", code, resp)
	}
	// 未确认时 disable 不需要动态码：它本来就是「清掉半成品」。
	if code, resp := callMFA(h, "disable", actor, ""); code != http.StatusOK {
		t.Fatalf("disable 失败 status=%d body=%s", code, resp)
	}
	if stored := mustMFAStored(t, db, 1); stored != nil && *stored != "" {
		t.Fatalf("disable 之后残留密钥: %s", *stored)
	}
}

// mustMFAStored 读出管理员当前的密钥原值（含 pending 前缀）。
func mustMFAStored(t *testing.T, db *gorm.DB, adminID int64) *string {
	t.Helper()
	var row AdminUser
	if err := db.Take(&row, adminID).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	return row.MFASecret
}
