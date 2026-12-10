package admin

import (
	"net/http"
	"testing"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// TestWalletAdjustRejectsMissingTargetUser 锁定 #75 F5：目标用户不存在必须 404。
//
// 原实现把 id 直接交给 Ensure，INSERT IGNORE 会给不存在的 ID 建一个空
// 钱包，钱落进了一个永远对不上的账户；福利池调增还会占用全局额度。
// 这里同时断言「没有钱包」「没有流水」「没有占额度」三件副作用为零。
func TestWalletAdjustRejectsMissingTargetUser(t *testing.T) {
	db := openMoneyFixture(t, "adj_missing_user")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	code, body := callWalletAdjust(h, adjustRequest{
		userID: "987654", body: adjustBodyMFA(t, mfaSecret, "welfare", 10, "missing-user-key"),
	})
	if code != http.StatusNotFound {
		t.Fatalf("状态=%d 期望 404 body=%s", code, body)
	}
	if !containsAll(body, "USER_NOT_FOUND") {
		t.Fatalf("期望 USER_NOT_FOUND 码 body=%s", body)
	}
	var wallets int64
	if err := db.Model(&ugb.Wallet{}).Where("user_id = ?", int64(987654)).Count(&wallets).Error; err != nil {
		t.Fatalf("统计钱包失败: %v", err)
	}
	if wallets != 0 {
		t.Fatalf("不存在用户被建出 %d 个钱包行", wallets)
	}
	if n := ledgerCount(t, db, 987654, "OPS_ADJUST", ""); n != 0 {
		t.Fatalf("不存在用户残留流水 %d 条", n)
	}
	if n := operationCount(t, db, 1, "missing-user-key"); n != 0 {
		t.Fatalf("被拒请求残留幂等回执 %d 行", n)
	}
}

// TestWalletAdjustRejectsInactiveTargetUser 锁定 #75：已注销用户同样不算存在。
// 停用账号虽然行还在，但收账等于给一个登不进来的账号打钱，一并拒绝。
func TestWalletAdjustRejectsInactiveTargetUser(t *testing.T) {
	db := openMoneyFixture(t, "adj_inactive_user")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	seedUser(t, db, 1500, "已注销", "13800001500", "DELETED")
	seedWallet(t, db, 1500, 0, 0)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	code, body := callWalletAdjust(h, adjustRequest{
		userID: "1500", body: adjustBodyMFA(t, mfaSecret, "welfare", 5, "inactive-user-key"),
	})
	if code != http.StatusNotFound {
		t.Fatalf("状态=%d 期望 404 body=%s", code, body)
	}
	if welfare, _ := walletBalances(t, db, 1500); welfare != 0 {
		t.Fatalf("已注销用户余额被改成 %d", welfare)
	}
}

// TestWalletAdjustRejectsOutOfRangeDelta 锁定 #75 F8：金额上下限。
//
// MinInt64 会在 -body.Delta 处溢出成负数，原实现最终返回 500；
// 单笔无上限则让一个财务账号一次就能写入任意额度。
// 这里要求两种都是 400，且一分钱都没落账。
func TestWalletAdjustRejectsOutOfRangeDelta(t *testing.T) {
	db := openMoneyFixture(t, "adj_delta_range")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	seedUser(t, db, 1600, "测试用户", "13800001600", "ACTIVE")
	seedWallet(t, db, 1600, 0, 0)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	cases := []struct {
		name  string
		delta int64
	}{
		{name: "MinInt64", delta: -9223372036854775808},
		{name: "超出单笔上限", delta: walletpkg.OpsAdjustMaxDelta + 1},
		{name: "负向超出单笔上限", delta: -(walletpkg.OpsAdjustMaxDelta + 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := callWalletAdjust(h, adjustRequest{
				userID: "1600", body: adjustBody("paid", tc.delta, "range-"+tc.name, "Passw0rd!23"),
			})
			if code != http.StatusBadRequest {
				t.Fatalf("状态=%d 期望 400 body=%s", code, body)
			}
			if !containsAll(body, "INVALID_DELTA") {
				t.Fatalf("期望 INVALID_DELTA body=%s", body)
			}
		})
	}
	if welfare, paid := walletBalances(t, db, 1600); welfare != 0 || paid != 0 {
		t.Fatalf("越界请求改了余额 welfare=%d paid=%d", welfare, paid)
	}
	if n := ledgerCount(t, db, 1600, "OPS_ADJUST", ""); n != 0 {
		t.Fatalf("越界请求残留流水 %d 条", n)
	}
}

// TestWalletAdjustReturnsTargetIdentity 锁定 #75：成功响应带回目标用户标识。
// 前端要靠这个回执核对「钱打给了谁」，手机号必须脱敏。
func TestWalletAdjustReturnsTargetIdentity(t *testing.T) {
	db := openMoneyFixture(t, "adj_identity")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	mfaSecret := bindAdminMFA(t, db, 1)
	seedUser(t, db, 1700, "阿狸", "13812341700", "ACTIVE")
	seedWallet(t, db, 1700, 0, 0)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}

	code, body := callWalletAdjust(h, adjustRequest{
		userID: "1700", body: adjustBodyMFA(t, mfaSecret, "welfare", 7, "identity-key"),
	})
	if code != http.StatusOK {
		t.Fatalf("状态=%d 期望 200 body=%s", code, body)
	}
	if !containsAll(body, `"targetUserId":"1700"`, `"targetNickname":"阿狸"`, `"targetPhone":"138****1700"`) {
		t.Fatalf("响应缺少目标用户标识或未脱敏 body=%s", body)
	}
	if containsAll(body, "13812341700") {
		t.Fatalf("响应泄露了完整手机号 body=%s", body)
	}
}
