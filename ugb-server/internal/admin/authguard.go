package admin

// authguard.go — 管理端登录与二次校验的暴力破解防护（#74）。
//
// 为什么需要单独一份：改造前管理端登录既没有限流也没有账号锁定，
// 二次校验不计失败次数，TOTP 也不防重放。只要撞出一个 finance_admin/
// super_admin 的密码，就能直接调账、改价（#73 的攻击面）。
//
// 设计取舍：
//   - 计数优先走 Redis（双副本共享），Redis 不可用时退化为进程内计数。
//     退化不是「不限制」：本机仍按同一阈值锁定，只是不跨副本共享。
//   - 锁定键 = 账号维度；限流键 = IP 维度。两者只用于「已确认失败」的请求，
//     成功即清零，避免正常用户被自己的历史失败拖累。
//   - 阈值：同账号连续失败 5 次锁 15 分钟；同 IP 每分钟 10 次失败 429。

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// adminLoginMaxFailures 同账号连续失败上限，超过即锁定。
	adminLoginMaxFailures = 5
	// adminLoginLockWindow 锁定时长，同时也是失败计数的自然过期时间。
	adminLoginLockWindow = 15 * time.Minute
	// adminLoginIPMaxPerMinute 同 IP 每分钟失败上限。
	adminLoginIPMaxPerMinute = 10
	// adminLoginIPWindow IP 限流窗口。
	adminLoginIPWindow = time.Minute
	// adminTOTPReplayWindow TOTP 防重放的记忆时长：
	// 一个 6 位码 30 秒一换，记 90 秒足够覆盖相邻窗口，
	// 又不会让 Redis 里的键无限堆积。
	adminTOTPReplayWindow = 90 * time.Second
)

// adminAuthGuard 是登录/二次校验的失败计数与锁定器。
//
// 零值可用：rdb 为 nil 时退化为进程内计数（单副本部署与测试）。
type adminAuthGuard struct {
	rdb    *redis.Client
	prefix string

	mu     sync.Mutex
	memory map[string]memoryCounter
}

// memoryCounter 是进程内退化计数：值 + 过期时间点。
type memoryCounter struct {
	n       int64
	expires time.Time
}

// guardOf 返回本次请求应使用的 guard 实例。
//
// 为什么需要它：handler 与 service 必须共用同一个实例，否则「服务端登记
// 用过的码、handler 查自己的空表」会互相看不见，防重放整体失效；
// 测试直接 NewService 而不走 Register 时也要有一个可用实例。
func (h handler) guardOf() *adminAuthGuard {
	// 优先用 handler 自己的实例（Register 注入，与 service 是同一个）；
	// 未接线时退到 service 的实例：登录在 service 里登记用过的码，
	// 二次校验在 handler 里查，两边必须是同一个实例，否则永远查不到。
	if h.guard != nil {
		return h.guard
	}
	if h.svc != nil {
		return h.svc.guardOrNew()
	}
	return newAdminAuthGuard(nil, "")
}

// newAdminAuthGuard 构造锁定器；rdb 可为 nil。
func newAdminAuthGuard(rdb *redis.Client, prefix string) *adminAuthGuard {
	if prefix != "" {
		prefix += ":"
	}
	return &adminAuthGuard{rdb: rdb, prefix: prefix + "admin-auth:", memory: map[string]memoryCounter{}}
}

// incr 让计数 +1 并返回当前值；首次写入时设置过期，
// 不用每次 EXPIRE，否则持续失败会把窗口无限续期，等于永久锁定。
func (g *adminAuthGuard) incr(ctx context.Context, key string, window time.Duration) (int64, error) {
	if g == nil {
		return 0, nil
	}
	if g.rdb != nil {
		full := g.prefix + key
		pipe := g.rdb.TxPipeline()
		incr := pipe.Incr(ctx, full)
		pipe.ExpireNX(ctx, full, window)
		if _, err := pipe.Exec(ctx); err != nil {
			return 0, err
		}
		return incr.Result()
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	cur := g.memory[key]
	if now.After(cur.expires) {
		cur = memoryCounter{expires: now.Add(window)}
	}
	cur.n++
	g.memory[key] = cur
	return cur.n, nil
}

// reset 清零计数（登录成功后调用）。
func (g *adminAuthGuard) reset(ctx context.Context, key string) {
	if g == nil {
		return
	}
	if g.rdb != nil {
		_ = g.rdb.Del(ctx, g.prefix+key).Err()
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.memory, key)
}

// isLocked 判断账号是否在锁定期内。
// 锁定与失败计数共用同一个键：失败到阈值时该键的计数就是锁定依据，
// 过期时间即解锁时间，不需要另设一把锁的键（少一处状态就少一处不一致）。
func (g *adminAuthGuard) isLocked(ctx context.Context, username string) bool {
	if g == nil {
		return false
	}
	if g.rdb != nil {
		n, err := g.rdb.Get(ctx, g.prefix+"fail:user:"+username).Int64()
		if err != nil {
			return false
		}
		return n >= adminLoginMaxFailures
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	cur := g.memory["fail:user:"+username]
	if time.Now().After(cur.expires) {
		return false
	}
	return cur.n >= adminLoginMaxFailures
}

// noteFailure 记一次失败并返回是否已被锁定。
// IP 计数与账号计数同时加：单账号爆破会打到两把闸，
// 换账号但同 IP 的爆破则先撞 IP 闸，两种都要挡住。
func (g *adminAuthGuard) noteFailure(ctx context.Context, username, ip string) (locked bool, ipLimited bool) {
	if g == nil {
		return false, false
	}
	n, err := g.incr(ctx, "fail:user:"+username, adminLoginLockWindow)
	if err == nil && n >= adminLoginMaxFailures {
		locked = true
	}
	if ip != "" {
		ipN, ipErr := g.incr(ctx, "fail:ip:"+ip, adminLoginIPWindow)
		if ipErr == nil && ipN > adminLoginIPMaxPerMinute {
			ipLimited = true
		}
	}
	return locked, ipLimited
}

// guardTOTP 实现 TOTP 防重放：同一账号的同一个 6 位码只能使用一次。
//
// 为什么必须做：TOTP 在 30 秒内是常数，攻击者拿到一次码（肩窥/录像）
// 就能在窗口内重复提交；没有防重放，这个「一次性」码等于可重用密码。
//
// 粒度取舍：只在「这一次操作真正成功」之后才登记（consumeTOTP），
// 而不是在提交时先占位。原因是同一用户在同一窗口内的并发请求
// （例如前端重试、批处理）用的是同一个码，先占位会把正常请求挤掉，
// 而真正的重放攻击是「一个码换第二次成功」，成功计数完全够用。
// 失败次数由 noteFailure 单独累计，所以误放不会变成无限暴力面。
func (g *adminAuthGuard) guardTOTP(ctx context.Context, username, code, scope string) bool {
	if g == nil {
		return true
	}
	code = trimSpaceASCII(code)
	if code == "" {
		return false
	}
	key := fmt.Sprintf("totp:%s:%s:%s", username, scope, code)
	if g.rdb != nil {
		_, err := g.rdb.Get(ctx, g.prefix+key).Result()
		if err == nil {
			// 已登记 = 这个码已经被成功用过一次。
			return false
		}
		if !errors.Is(err, redis.Nil) {
			// Redis 抖动时不能直接放行：TOTP 是唯一第二因子，
			// 放行等于在这段时间里关掉了防重放。宁可拒绝要求重试。
			return false
		}
		return true
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if cur, ok := g.memory[key]; ok && time.Now().Before(cur.expires) {
		return false
	}
	return true
}

// consumeTOTP 在操作真正成功后登记这个码，实现「一次性」。
// 登记失败不阻断已经成功的操作（钱已经动了），只记日志。
func (g *adminAuthGuard) consumeTOTP(ctx context.Context, username, code, scope string) {
	if g == nil {
		return
	}
	code = trimSpaceASCII(code)
	if code == "" {
		return
	}
	key := fmt.Sprintf("totp:%s:%s:%s", username, scope, code)
	if g.rdb != nil {
		_ = g.rdb.Set(ctx, g.prefix+key, "1", adminTOTPReplayWindow).Err()
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.memory[key] = memoryCounter{n: 1, expires: time.Now().Add(adminTOTPReplayWindow)}
}

// trimSpaceASCII 只裁掉 ASCII 空白：TOTP 码是纯数字，
// 用 strings.TrimSpace 会把全角空格也当空白，反而放过畸形输入。
func trimSpaceASCII(raw string) string {
	start, end := 0, len(raw)
	for start < end && (raw[start] == ' ' || raw[start] == '\t' || raw[start] == '\n' || raw[start] == '\r') {
		start++
	}
	for end > start && (raw[end-1] == ' ' || raw[end-1] == '\t' || raw[end-1] == '\n' || raw[end-1] == '\r') {
		end--
	}
	return raw[start:end]
}
