package admin

// totp_step_mysql_test.go — #74 的 TOTP 时间步、IP 闸门前置与 Redis fail closed。
//
// 为什么单独一个文件：login_guard_mysql_test.go 用进程内计数验证业务阈值；
// 这一组必须走真实 Redis（miniredis）路径，才能覆盖 Lua 原子登记、跨请求
// 共享的时间步、以及「Redis 断开时不得退化为不限制」这三条验收。
//
// 每条用例都落到真实 MySQL 行（余额、管理员、MFA secret），不看「返回 200」
// 这种表面证据。

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// adjustMFA 构造带动态码的调账请求体。
func adjustMFA(pool string, delta int64, key, code string) string {
	return fmt.Sprintf(`{"pool":%q,"delta":%d,"confirm":true,"idempotencyKey":%q,"mfaCode":%q}`, pool, delta, key, code)
}

// seedRedisGuardFixture 建「真实 MySQL + miniredis」夹具。
//
// Redis 用 miniredis 而不是进程内：TOTP 一次性依赖 Lua 的原子比较，
// 进程内 map 测不出「并发只有一个能拿到」这条验收。
func seedRedisGuardFixture(t *testing.T, name string) (*gorm.DB, handler, string, *miniredis.Miniredis) {
	t.Helper()
	db := openMoneyFixture(t, name)
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("启动 miniredis 失败: %v", err)
	}
	// Close 可重复调用（内部 srv 置 nil 后直接返回），
	// 所以故障用例先手动 Close、cleanup 再 Close 一次也不会 panic。
	t.Cleanup(mr.Close)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	h := handler{
		svc: NewService(db),
		opts: RegisterOptions{
			Enabled: true, MFAEncryptionKey: moneyMFAEncKey,
		},
		guard: newAdminAuthGuard(rdb, ""),
	}
	h.svc.guard = h.guard
	return db, h, "ops", mr
}

// TestTOTPStepRejectedAcrossIdempotencyKeys 验收 1：同一个码换一个幂等键再调一次必须被拒。
//
// 改造前的防重放键含 scope（= 幂等键），换一个键就是「新码」，同一个码可以
// 反复调账。现在只看时间步，scope 不参与判断。
func TestTOTPStepRejectedAcrossIdempotencyKeys(t *testing.T) {
	db, h, username, _ := seedRedisGuardFixture(t, "totp_step_reuse")
	secret := bindAdminMFA(t, db, 1)
	seedWallet(t, db, 2000, 100, 0)
	actor := Identity{ID: 1, Username: username, Roles: []string{roleSuperAdmin}}
	code := currentTOTP(t, secret)

	status, body := callWalletAdjust(h, adjustRequest{
		userID: "2000", admin: actor,
		body: adjustMFA("welfare", 5, "reuse-key-1", code),
	})
	if status != http.StatusOK {
		t.Fatalf("首笔调账状态=%d 期望 200 body=%s", status, body)
	}
	// 换一个幂等键、同一个码：必须按 TOTP 重放拒绝，不能因为 scope 变了就放行。
	status, body = callWalletAdjust(h, adjustRequest{
		userID: "2000", admin: actor,
		body: adjustMFA("welfare", 5, "reuse-key-2", code),
	})
	if status != http.StatusForbidden {
		t.Fatalf("换幂等键重放状态=%d 期望 403 body=%s", status, body)
	}
	if !containsAll(body, "ADMIN_REAUTH_FAILED") {
		t.Fatalf("期望 ADMIN_REAUTH_FAILED body=%s", body)
	}
	if welfare, _ := walletBalances(t, db, 2000); welfare != 105 {
		t.Fatalf("余额=%d 期望 105：重放动了钱", welfare)
	}
}

// TestLoginCodeRejectedForWalletAdjust 验收 1：登录用过的码不能拿去调账。
//
// 登录与资金操作共用同一个「时间步 → 已消费」计数器；改造前登录登记在
// scope=login 下，调账查 scope=wallet-adjust:key，两边互相看不见。
func TestLoginCodeRejectedForWalletAdjust(t *testing.T) {
	db, h, username, _ := seedRedisGuardFixture(t, "totp_login_reuse")
	secret := bindAdminMFA(t, db, 1)
	seedWallet(t, db, 2001, 100, 0)
	code := currentTOTP(t, secret)

	if status, body := callLogin(h, username, "Passw0rd!23", code, "10.5.0.1"); status != http.StatusOK {
		t.Fatalf("登录状态=%d 期望 200 body=%s", status, body)
	}
	// 同一个码紧接着调账：必须被拒，否则「一次性」第二因子在接口之间可复用。
	actor := Identity{ID: 1, Username: username, Roles: []string{roleSuperAdmin}}
	status, body := callWalletAdjust(h, adjustRequest{
		userID: "2001", admin: actor,
		body: adjustMFA("welfare", 5, "login-reuse-key", code),
	})
	if status != http.StatusForbidden {
		t.Fatalf("登录码复用到调账状态=%d 期望 403 body=%s", status, body)
	}
	if welfare, _ := walletBalances(t, db, 2001); welfare != 100 {
		t.Fatalf("余额=%d 期望 100：登录码复用改了钱", welfare)
	}
}

// TestTOTPStepConcurrentOnlyOneWins 验收 1 的并发面：两个请求用同一个码，
// 只能有一个成功。
//
// 这是 CheckTOTPStep（只判断）与 ConsumeTOTPStep（Lua 原子登记）必须分成
// 两步的原因：Check 可以都通过，登记只允许一个拿到。
func TestTOTPStepConcurrentOnlyOneWins(t *testing.T) {
	db, h, username, _ := seedRedisGuardFixture(t, "totp_step_concurrent")
	secret := bindAdminMFA(t, db, 1)
	seedWallet(t, db, 2002, 100, 0)
	seedWallet(t, db, 2003, 100, 0)
	actor := Identity{ID: 1, Username: username, Roles: []string{roleSuperAdmin}}
	code := currentTOTP(t, secret)

	cases := []struct{ user, key string }{
		{"2002", "concurrent-key-a"},
		{"2003", "concurrent-key-b"},
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes, denies := 0, 0
	for _, tc := range cases {
		wg.Add(1)
		go func(user, key string) {
			defer wg.Done()
			status, _ := callWalletAdjust(h, adjustRequest{
				userID: user, admin: actor,
				body: adjustMFA("welfare", 5, key, code),
			})
			mu.Lock()
			defer mu.Unlock()
			switch status {
			case http.StatusOK:
				successes++
			case http.StatusForbidden:
				denies++
			}
		}(tc.user, tc.key)
	}
	wg.Wait()
	if successes != 1 || denies != 1 {
		t.Fatalf("并发同码成功=%d 拒绝=%d，期望恰好 1 成功 1 拒绝", successes, denies)
	}
	// 钱只能动一次：另一个请求必须一分没动。
	welfareA, _ := walletBalances(t, db, 2002)
	welfareB, _ := walletBalances(t, db, 2003)
	if welfareA+welfareB != 205 {
		t.Fatalf("两账户余额和=%d 期望 205：并发同码动了两次钱", welfareA+welfareB)
	}
}

// TestLoginIPRateLimitBlocksCorrectPassword 验收 2：IP 超限后即使密码正确也 429。
//
// 这条证明闸门前置：IP 计数已到 10，第 11 次请求必须在比对密码之前被拦住。
// 改造前 IP 计数在密码比对失败之后才查，第 11 次照样能登录成功。
func TestLoginIPRateLimitBlocksCorrectPassword(t *testing.T) {
	db, h, username, _ := seedRedisGuardFixture(t, "login_ip_precheck")
	seedWallet(t, db, 2010, 100, 0)

	// 10 次失败，换用户名避免撞到单账号锁，专打 IP 闸。
	for i := 0; i < adminLoginIPMaxPerMinute; i++ {
		callLogin(h, fmt.Sprintf("ghost%d", i), "WrongPass1!", "", "10.6.0.1")
	}
	status, body := callLogin(h, username, "Passw0rd!23", "", "10.6.0.1")
	if status != http.StatusTooManyRequests {
		t.Fatalf("IP 超限后正确密码状态=%d 期望 429 body=%s", status, body)
	}
	if !containsAll(body, "RATE_LIMITED") && !containsAll(body, "ADMIN_LOCKED") {
		t.Fatalf("期望 RATE_LIMITED/ADMIN_LOCKED body=%s", body)
	}
}

// TestAuthFailsClosedWhenRedisUnavailable 验收 3：Redis 断开必须 503，不得退化。
func TestAuthFailsClosedWhenRedisUnavailable(t *testing.T) {
	db, h, username, mr := seedRedisGuardFixture(t, "auth_fail_closed")
	secret := bindAdminMFA(t, db, 1)
	code := currentTOTP(t, secret)
	// 先把一个失败的计数写进 Redis，确认断开后读不到就必须报错而不是「当作没锁」。
	if _, _, err := h.credentialGate().NoteFailure(context.Background(), "ghost", "10.7.0.9"); err != nil {
		t.Fatalf("断开前写入失败计数失败: %v", err)
	}
	mr.Close()

	ctx := context.Background()
	gate := h.credentialGate()
	if _, err := gate.Locked(ctx, username); err == nil {
		t.Fatal("Redis 断开时 Locked 未报错：会退化成本地放行")
	}
	if _, _, err := gate.Precheck(ctx, username, "10.7.0.1"); err == nil {
		t.Fatal("Redis 断开时 Precheck 未报错：闸门被绕过")
	}
	if _, _, err := gate.NoteFailure(ctx, username, "10.7.0.1"); err == nil {
		t.Fatal("Redis 断开时 NoteFailure 未报错：失败不再计数")
	}
	if _, _, err := gate.CheckTOTPStep(ctx, username, code); err == nil {
		t.Fatal("Redis 断开时 CheckTOTPStep 未报错：无法判断一次性")
	}
	if _, err := gate.ConsumeTOTPStep(ctx, username, time.Now().Unix()/adminTOTPStepSeconds); err == nil {
		t.Fatal("Redis 断开时 ConsumeTOTPStep 未报错：会放行未登记的时间步")
	}
	// handler 层：登录必须 503 AUTH_UNAVAILABLE（不是 500，更不是 200）。
	status, body := callLogin(h, username, "Passw0rd!23", code, "10.7.0.1")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("Redis 断开时登录状态=%d 期望 503 body=%s", status, body)
	}
	if !containsAll(body, "AUTH_UNAVAILABLE") {
		t.Fatalf("期望 AUTH_UNAVAILABLE body=%s", body)
	}
}

// TestCredentialGateWithoutStoreFailsClosed 覆盖 rdb==nil 的另一条 fail closed 路径：
// 未接入 Redis 的闸门若连账号数据源都没绑定，CheckTOTPStep 不能返回「未命中」放行。
func TestCredentialGateWithoutStoreFailsClosed(t *testing.T) {
	gate := newAdminCredentialGate(nil, "")
	if _, _, err := gate.CheckTOTPStep(context.Background(), "ops", "123456"); err == nil {
		t.Fatal("未绑定账号数据源时 CheckTOTPStep 未报错：无法判断密码/动态码")
	}
	// 账号锁与 IP 闸不受影响（进程内），但也不能报「已通过」的错误值。
	if _, err := gate.Locked(context.Background(), "ops"); err != nil {
		t.Fatalf("进程内 Locked 不应报错: %v", err)
	}
}

// TestAccountLockExpiresAndRecovers 验收 6：锁定后成功密码也被拒；锁过期后恢复。
func TestAccountLockExpiresAndRecovers(t *testing.T) {
	_, h, username, mr := seedRedisGuardFixture(t, "login_lock_expiry")
	for i := 0; i < adminLoginMaxFailures; i++ {
		callLogin(h, username, "WrongPass1!", "", "10.8.0.1")
	}
	if status, body := callLogin(h, username, "Passw0rd!23", "", "10.8.0.1"); status != http.StatusTooManyRequests {
		t.Fatalf("锁定后正确密码状态=%d 期望 429 body=%s", status, body)
	}
	// 推进 16 分钟：15 分钟的锁定与 IP 计数都过期。
	mr.FastForward(16 * time.Minute)
	status, body := callLogin(h, username, "Passw0rd!23", "", "10.8.0.1")
	if status != http.StatusOK {
		t.Fatalf("锁过期后状态=%d 期望 200 body=%s", status, body)
	}
}
