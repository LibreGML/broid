package admin

// authguard.go — #74 登录 / 二次校验防护的兼容入口。
//
// 改造前这里承担「失败计数 + 带 scope 的 TOTP 防重放」。scope 维度本身是错的：
// 调账的 scope 是幂等键，换一个键同一个码就能再用一次，登录用过的码也能直接
// 拿去调账；而 Redis 报错时这里直接放行。现在计数、锁定与一次性判断统一由
// credgate.go 的 adminCredentialGate 实现，本文件只保留调用方已在用的旧入口
// （register.go / handlers.go / service.go），避免为了改名而同时改动三个文件。
//
// 旧入口一律委托新实现；其中 isLocked / noteFailure 没有 error 返回值，
// 只能按 fail closed 的「保守版本」降级：读不到或记不上就当作已锁定 /
// 已限流。真正的 503 由 credentialGate().Precheck 在调用方给出。

import (
	"context"
	"strings"

	"github.com/redis/go-redis/v9"
)

// adminAuthGuard 是 adminCredentialGate 的旧名字；类型别名让 handler/service
// 的字段声明（*adminAuthGuard）与 register.go 的 newAdminAuthGuard 调用保持不变。
type adminAuthGuard = adminCredentialGate

// newAdminAuthGuard 构造闸门；rdb 可为 nil（仅测试/本地开发）。
func newAdminAuthGuard(rdb *redis.Client, prefix string) *adminCredentialGate {
	return newAdminCredentialGate(rdb, prefix)
}

// guardOf 返回本次请求应使用的闸门实例。
//
// 为什么需要它：handler 与 service 必须共用同一个实例，否则登录在 service 里
// 登记的「码已用过」和 handler 里的查询各算各的，防重放整体失效；
// 测试直接 NewService 而不走 Register 时也要有一个可用实例。
func (h handler) guardOf() *adminAuthGuard {
	return h.credentialGate()
}

// credentialGate 返回已绑定账号数据源的闸门（#74 的契约入口）。
//
// 绑定 db 与 MFA 加密密钥是必须的：CheckTOTPStep 要自己读该账号的
// mfa_secret 并解密，才能把「码」换算成「时间步」。
func (h handler) credentialGate() *adminCredentialGate {
	g := h.guard
	if g == nil && h.svc != nil {
		g = h.svc.guardOrNew()
	}
	if g == nil {
		g = newAdminCredentialGate(nil, "")
	}
	if h.svc != nil && h.svc.db != nil {
		g.bindStore(h.svc.db, h.opts.MFAEncryptionKey)
	}
	return g
}

// credentialGateFor 是 service 侧的取闸门入口（登录流程用）。
// 与 handler 侧共用同一个实例，登录登记的码二次校验立刻能看见。
func (s *Service) credentialGateFor(encKey string) *adminCredentialGate {
	g := s.guardOrNew()
	if s.db != nil {
		g.bindStore(s.db, encKey)
	}
	return g
}

// isLocked 是 handlers.go 旧入口的兼容包装。
//
// 没有 error 返回值，读不到锁状态时只能按「已锁定」处理：返回 false
// 等于 Redis 一抖就放行。要区分 429/503 的调用方请用 Precheck。
func (g *adminCredentialGate) isLocked(ctx context.Context, username string) bool {
	locked, err := g.Locked(ctx, username)
	if err != nil {
		return true
	}
	return locked
}

// noteFailure 是 handlers.go 旧入口的兼容包装。
// 计数或锁级别写入失败时按「已锁定 + 已超限」处理，理由同上：宁可拒绝。
func (g *adminCredentialGate) noteFailure(ctx context.Context, username, ip string) (bool, bool) {
	locked, ipLimited, err := g.NoteFailure(ctx, username, ip)
	if err != nil {
		return true, true
	}
	return locked, ipLimited
}

// reset 兼容 handlers.go 的 reset(ctx, "fail:user:"+username) 调用。
// 账号成功后要清的是「失败计数 + 锁定级别」，所以带前缀的键也走 Reset。
func (g *adminCredentialGate) reset(ctx context.Context, key string) {
	if g == nil {
		return
	}
	if strings.HasPrefix(key, "fail:user:") {
		g.Reset(ctx, strings.TrimPrefix(key, "fail:user:"))
		return
	}
	// 其它键（IP 等）只删自身：IP 计数没有锁定级别，删掉即可。
	if g.rdb != nil {
		_ = g.rdb.Del(ctx, g.prefix+key).Err()
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.memory, key)
}
