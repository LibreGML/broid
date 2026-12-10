package admin

// credgate.go — #74 管理端凭据闸门：账号锁定、IP 限流、TOTP 时间步防重放。
//
// 为什么不能沿用改造前的实现（authguard.go 的旧逻辑）：
//   - TOTP 防重放键里带 scope，而调账的 scope 是幂等键：换一个幂等键，
//     同一个 6 位码就能再过一次；登录用过的码也能直接拿去调账。
//   - IP 计数只在「密码比对失败之后」才检查，第 11 次及以后的请求照样跑
//     bcrypt，猜到密码就能登录；换用户名撞库也不受单账号锁定影响。
//   - 读取锁状态或计数时 Redis 报错就直接放行，等于 Redis 一挂就能无限试。
//
// 现在的语义：
//   - TOTP 一次性按「时间步单调递增」：只看 unix/30，不看 scope、不看幂等键。
//     登录、二次校验、任何资金操作共用一个账号级的计数器；登记用 Lua 原子完成，
//     并发的两个请求只有一个能拿到同一个时间步。
//   - 登录先过「账号锁 + IP 闸」两把闸，再比对密码；超限直接 429，不再碰 bcrypt。
//   - Fail closed：锁读取、失败计数、TOTP 登记只要 Redis 报错就返回错误，
//     由 handler 映射成 503（AUTH_UNAVAILABLE）。后台用户少、操作低频，
//     宁可这几分钟不可用，也不能退化成「Redis 挂了反而能无限试」。
//     这与 C 端限流的 fail-open 取舍相反，是刻意的。
//   - 进程内计数只在 rdb == nil 时使用：单测与未接 Redis 的本地开发。
//     生产由 Register 注入 Redis，不存在「线上悄悄走进程内」的分支。

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	// adminLoginMaxFailures 同账号连续失败上限，达到即锁定。
	adminLoginMaxFailures = 5
	// adminLoginLockWindow 首次锁定时长；之后每次再锁翻倍。
	adminLoginLockWindow = 15 * time.Minute
	// adminLoginMaxLockWindow 锁定时长上限：24 小时。
	adminLoginMaxLockWindow = 24 * time.Hour
	// adminLoginIPMaxPerMinute 同 IP 每分钟允许的失败次数。
	adminLoginIPMaxPerMinute = 10
	// adminLoginIPWindow IP 限流窗口。
	adminLoginIPWindow = time.Minute
	// adminTOTPStepTTL 时间步登记键的存活时间。
	// 120 秒覆盖 TOTP 的 ±1 窗口容差（90 秒）；再短会让「更早的码」
	// 在容差结束前失去记录，再长只是堆无用的键。
	adminTOTPStepTTL = 2 * time.Minute
	// adminTOTPStepSeconds TOTP 时间步长度（秒），与 30 秒一换的码一致。
	adminTOTPStepSeconds = 30
)

// errAuthUnavailable 表示凭据闸门依赖的 Redis（或账号数据）不可用。
// 上层必须映射成 503 而不是放行：这是 fail closed 的唯一出口。
var errAuthUnavailable = errors.New("admin auth unavailable")

// IsAuthUnavailable 供 handler 层判断「应回 503」而不必引用内部哨兵名。
// 用 errors.Is 语义，包装过的错误也能识别。
func IsAuthUnavailable(err error) bool { return errors.Is(err, errAuthUnavailable) }

// credentialCounter 是进程内退化计数：值 + 过期时间点。
type credentialCounter struct {
	n       int64
	expires time.Time
}

// adminCredentialGate 是登录 / 二次校验 / 资金写接口共用的凭据闸门。
//
// 零值不可用（memory 未初始化），一律经 newAdminCredentialGate 构造。
type adminCredentialGate struct {
	rdb    *redis.Client
	prefix string

	mu      sync.Mutex
	db      *gorm.DB
	encKey  string
	memory  map[string]credentialCounter
	memStep map[string]int64
}

// newAdminCredentialGate 构造闸门；rdb 可为 nil（仅测试/本地开发）。
func newAdminCredentialGate(rdb *redis.Client, prefix string) *adminCredentialGate {
	if prefix != "" {
		prefix += ":"
	}
	return &adminCredentialGate{
		rdb:     rdb,
		prefix:  prefix + "admin-auth:",
		memory:  map[string]credentialCounter{},
		memStep: map[string]int64{},
	}
}

// bindStore 绑定账号数据源与 MFA 加密密钥，供 CheckTOTPStep 自己读 secret。
//
// 为什么是「绑定」而不是构造参数：闸门实例在 Register 里创建时只有 Redis，
// db 与 encKey 在 handler/service 两侧都拿得到；由 credentialGate() 在每次
// 返回前补齐，避免为了一个参数同时改 register.go 与 service.go。
func (g *adminCredentialGate) bindStore(db *gorm.DB, encKey string) {
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.db = db
	g.encKey = encKey
}

// store 取回绑定好的账号数据源与加密密钥（与 bindStore 共用一把锁，避免竞态）。
func (g *adminCredentialGate) store() (*gorm.DB, string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.db, g.encKey
}

// adminLockWindowFor 按「已连续锁定次数」算本次锁定时长：15 分钟起，每次翻倍，封顶 24 小时。
//
// 为什么指数退避：撞库是持续行为，固定 15 分钟等于给攻击者一个稳定的
// 「每 15 分钟 5 次」的速率；翻倍把长期成本抬到不可行，又不至于把
// 一次手误的运营永久锁死（成功一次即清零）。
func adminLockWindowFor(level int) time.Duration {
	if level <= 0 {
		return adminLoginLockWindow
	}
	window := adminLoginLockWindow
	for i := 0; i < level; i++ {
		window *= 2
		if window >= adminLoginMaxLockWindow {
			return adminLoginMaxLockWindow
		}
	}
	return window
}

// adminLockLevelScript 原子地把锁定级别 +1 并保持 24 小时。
// 级别只用来说明「下一次锁多久」，不参与「是否锁定」的判断。
var adminLockLevelScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return n
`)

// adminFailureIncrScript 原子地 +1 并在首次（或刚达到阈值）时设置窗口。
//
// 为什么不在每次失败都 EXPIRE：持续失败会把窗口无限续期，等于永久锁定；
// 只在首次与「刚达到阈值」时设置窗口，锁定时长才是从第 5 次失败起算的完整窗口。
var adminFailureIncrScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 or n == tonumber(ARGV[2]) then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return n
`)

// adminTOTPStepScript 原子地比较并登记时间步（#74 的核心）。
//
// 为什么必须是 Lua：GET 与 SET 分开做时，两个并发请求可以同时读到
// 「还没登记」然后各自 SET 成功，同一个码就被成功用了两次。
// 单调（last >= step 一律拒绝）还顺带挡住「用更早窗口的旧码」。
var adminTOTPStepScript = redis.NewScript(`
local last = redis.call('GET', KEYS[1])
if last and tonumber(last) >= tonumber(ARGV[1]) then
  return 0
end
redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2])
return 1
`)

// Locked 判断账号是否在锁定期内。Redis 出错必须返回 err（上层 503），
// 不能返回 false：返回 false 等于「Redis 一抖就放行」。
func (g *adminCredentialGate) Locked(ctx context.Context, username string) (bool, error) {
	if g == nil {
		return true, errAuthUnavailable
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return false, nil
	}
	if g.rdb == nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		cur := g.memory["fail:user:"+username]
		if cur.expires.IsZero() || time.Now().After(cur.expires) {
			return false, nil
		}
		return cur.n >= adminLoginMaxFailures, nil
	}
	n, err := g.rdb.Get(ctx, g.prefix+"fail:user:"+username).Int64()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n >= adminLoginMaxFailures, nil
}

// RateLimited 判断同一 IP 在当前分钟内是否已超过允许的失败次数。
// 同样是 fail closed：读不到计数就返回 err，由 handler 回 503。
func (g *adminCredentialGate) RateLimited(ctx context.Context, ip string) (bool, error) {
	if g == nil {
		return true, errAuthUnavailable
	}
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return false, nil
	}
	if g.rdb == nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		cur := g.memory["fail:ip:"+ip]
		if cur.expires.IsZero() || time.Now().After(cur.expires) {
			return false, nil
		}
		return cur.n >= adminLoginIPMaxPerMinute, nil
	}
	n, err := g.rdb.Get(ctx, g.prefix+"fail:ip:"+ip).Int64()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n >= adminLoginIPMaxPerMinute, nil
}

// Precheck 是登录闸门前置：先查 IP 闸与账号锁，再决定要不要比对密码。
//
// 为什么必须在 bcrypt 之前：改造前 IP 计数在比对失败之后才查，第 11 次
// 请求照样跑 bcrypt，猜到密码就登录成功；这里把两把闸搬到最前面，
// 超限直接 429，密码根本不会被比对。
func (g *adminCredentialGate) Precheck(ctx context.Context, username, ip string) (accountLocked, ipLimited bool, err error) {
	if g == nil {
		return true, true, errAuthUnavailable
	}
	ipLimited, err = g.RateLimited(ctx, ip)
	if err != nil {
		return false, false, err
	}
	accountLocked, err = g.Locked(ctx, username)
	if err != nil {
		return false, false, err
	}
	return accountLocked, ipLimited, nil
}

// NoteFailure 记一次失败并返回「账号是否被锁」「IP 是否超限」。
//
// 任何一步出错都返回 err（不返回「记上了但没有锁」）：计数没记上时
// 放行，等于给攻击者一个「Redis 抖动期间无限试」的窗口。
func (g *adminCredentialGate) NoteFailure(ctx context.Context, username, ip string) (accountLocked, ipLimited bool, err error) {
	if g == nil {
		return false, false, errAuthUnavailable
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return false, false, nil
	}
	level, err := g.lockLevel(ctx, username)
	if err != nil {
		return false, false, err
	}
	window := adminLockWindowFor(level)
	n, err := g.incrFailure(ctx, "fail:user:"+username, window, adminLoginMaxFailures)
	if err != nil {
		return false, false, err
	}
	if n >= adminLoginMaxFailures {
		accountLocked = true
		// 达到阈值就抬一级：下次再锁是 2 倍时长，直到成功一次清零。
		if bumpErr := g.bumpLockLevel(ctx, username); bumpErr != nil {
			return false, false, bumpErr
		}
	}
	if ip != "" {
		ipN, ipErr := g.incrFailure(ctx, "fail:ip:"+ip, adminLoginIPWindow, adminLoginIPMaxPerMinute)
		if ipErr != nil {
			return false, false, ipErr
		}
		// 「超过 10 次」：第 11 次起算超限，第 10 次本身仍返回普通凭据错误。
		if ipN > adminLoginIPMaxPerMinute {
			ipLimited = true
		}
	}
	return accountLocked, ipLimited, nil
}

// Reset 清零账号的失败计数与锁定级别（登录或二次校验成功后调用）。
//
// 没有 error 返回值是契约要求的：调用点已经成功，清零失败不能让
// 成功变成失败；这里记日志，让「清了但没清掉」在出事时看得见。
func (g *adminCredentialGate) Reset(ctx context.Context, username string) {
	if g == nil {
		return
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return
	}
	if g.rdb != nil {
		if err := g.rdb.Del(ctx, g.prefix+"fail:user:"+username, g.prefix+"lock:user:"+username).Err(); err != nil {
			slog.Warn("admin credential gate reset failed", "username", username, "err", err)
		}
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.memory, "fail:user:"+username)
	delete(g.memory, "lock:user:"+username)
}

// CheckTOTPStep 判断 code 是否合法、且它所属的时间步还没被这个账号消费。
//
// 只判断不登记：并发请求会同时通过 Check，由 ConsumeTOTPStep 的 Lua
// 原子比较决定谁真正拿到这个时间步（只有一个能拿到）。
// 返回的 step 就是 unix/30；「同一个码以及更早的码」都按 last >= step 拒绝。
func (g *adminCredentialGate) CheckTOTPStep(ctx context.Context, username, code string) (step int64, ok bool, err error) {
	if g == nil {
		return 0, false, errAuthUnavailable
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return 0, false, nil
	}
	db, encKey := g.store()
	if db == nil {
		// 没有账号数据源就没法知道 secret，无法判断一次性：按不可用处理。
		return 0, false, errAuthUnavailable
	}
	var row AdminUser
	qErr := db.WithContext(ctx).Select("username", "mfa_secret").Where("username = ?", username).Take(&row).Error
	if errors.Is(qErr, gorm.ErrRecordNotFound) {
		// 账号不存在：不命中即可，不能把「不存在」变成 503（那会泄露账号是否存在）。
		return 0, false, nil
	}
	if qErr != nil {
		return 0, false, qErr
	}
	if !isMFAConfirmed(row.MFASecret) {
		return 0, false, nil
	}
	step, ok = matchTOTPStep(loadMFASecret(*row.MFASecret, encKey), code)
	if !ok {
		return 0, false, nil
	}
	last, err := g.lastStep(ctx, username)
	if err != nil {
		return 0, false, err
	}
	if last >= step {
		// 这个码（或更早窗口的码）已经成功用过一次：按重放拒绝。
		return step, false, nil
	}
	return step, true, nil
}

// ConsumeTOTPStep 原子登记一个时间步，返回是否由本次调用拿到。
//
// 只有 Check 通过、且这一次操作真正成功之后才调用；登记失败或已被
// 别的并发请求抢先，都返回 false，调用方必须把这次操作按失败处理。
func (g *adminCredentialGate) ConsumeTOTPStep(ctx context.Context, username string, step int64) (bool, error) {
	if g == nil {
		return false, errAuthUnavailable
	}
	if step <= 0 {
		return false, nil
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return false, nil
	}
	if g.rdb != nil {
		got, err := adminTOTPStepScript.Run(ctx, g.rdb,
			[]string{g.prefix + "totp-step:" + username},
			step, int64(adminTOTPStepTTL.Seconds())).Int64()
		if err != nil {
			return false, err
		}
		return got == 1, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if last, seen := g.memStep[username]; seen && last >= step {
		return false, nil
	}
	g.memStep[username] = step
	return true, nil
}

// lastStep 读已消费的最大时间步；没消费过返回 0（时间步恒为正）。
func (g *adminCredentialGate) lastStep(ctx context.Context, username string) (int64, error) {
	if g.rdb == nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.memStep[username], nil
	}
	v, err := g.rdb.Get(ctx, g.prefix+"totp-step:"+username).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return v, nil
}

// lockLevel 读「已连续锁定次数」，用于计算下一次的锁定时长。
func (g *adminCredentialGate) lockLevel(ctx context.Context, username string) (int, error) {
	key := "lock:user:" + username
	if g.rdb == nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		cur := g.memory[key]
		if cur.expires.IsZero() || time.Now().After(cur.expires) {
			return 0, nil
		}
		return int(cur.n), nil
	}
	v, err := g.rdb.Get(ctx, g.prefix+key).Int()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return v, nil
}

// bumpLockLevel 把锁定级别 +1（24 小时内有效），为下一次锁定翻倍做准备。
func (g *adminCredentialGate) bumpLockLevel(ctx context.Context, username string) error {
	key := "lock:user:" + username
	if g.rdb == nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		now := time.Now()
		cur := g.memory[key]
		if cur.expires.IsZero() || now.After(cur.expires) {
			cur = credentialCounter{expires: now.Add(adminLoginMaxLockWindow)}
		}
		// 封顶 16 级：窗口早已封顶 24 小时，再涨只会让整数无意义地变大。
		if cur.n < 16 {
			cur.n++
		}
		g.memory[key] = cur
		return nil
	}
	_, err := adminLockLevelScript.Run(ctx, g.rdb,
		[]string{g.prefix + key}, int64(adminLoginMaxLockWindow.Seconds())).Int64()
	return err
}

// incrFailure 原子地把失败计数 +1；limit 是「刚达到阈值的次数」，
// 到阈值时把窗口重设为完整时长（见 adminFailureIncrScript 的说明）。
func (g *adminCredentialGate) incrFailure(ctx context.Context, key string, window time.Duration, limit int64) (int64, error) {
	if g.rdb != nil {
		n, err := adminFailureIncrScript.Run(ctx, g.rdb,
			[]string{g.prefix + key}, int64(window.Seconds()), limit).Int64()
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	cur := g.memory[key]
	if cur.expires.IsZero() || now.After(cur.expires) {
		cur = credentialCounter{expires: now.Add(window)}
	}
	cur.n++
	if cur.n >= limit {
		cur.expires = now.Add(window)
	}
	g.memory[key] = cur
	return cur.n, nil
} // trimSpaceASCII 只裁掉 ASCII 空白：TOTP 码是纯数字，
// 用 strings.TrimSpace 会把全角空格也当空白，反而放过畸形输入。
// 用字节值而不是 rune 字面量比较，避免源码里出现转义字符带来的歧义。
func trimSpaceASCII(raw string) string {
	start, end := 0, len(raw)
	for start < end && isASCIIBlank(raw[start]) {
		start++
	}
	for end > start && isASCIIBlank(raw[end-1]) {
		end--
	}
	return raw[start:end]
}

// isASCIIBlank 只认 ASCII 空白：空格、制表、换行、回车。
func isASCIIBlank(b byte) bool {
	return b == 0x20 || b == 0x09 || b == 0x0a || b == 0x0d
}
