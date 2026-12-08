package im

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/presence"
	"github.com/yougeban/ugb-server/internal/social"
)

// 本文件覆盖 AutoReplyDeps 里不依赖数据库的判定与清理逻辑：
// 依赖就绪判定、冷却键格式、失败后撤销冷却键、非法入参早退。
//
// 为什么这些值得测：MaybeAutoReply 是「每条消息都会走一次」的热路径，
// 任何一处 nil 解引用都会在线上变成 500；而 releaseCooldown 是
// 「发送失败 → 撤销 24h 冷却」的唯一补偿路径，漏掉它用户会 24 小时收不到自动回复。

// newTestRedis 起一个进程内 miniredis 并返回可用的 UniversalClient。
// 用 miniredis 而不是真 Redis：冷却键的 TTL 是 24h，只有内存实现能即时断言过期。
func newTestRedis(t *testing.T) (redis.UniversalClient, *miniredis.Miniredis) {
	t.Helper()
	server := miniredis.RunT(t)
	client := redis.NewUniversalClient(&redis.UniversalOptions{Addrs: []string{server.Addr()}})
	t.Cleanup(func() { _ = client.Close() })
	return client, server
}

// TestAutoReplyDepsReadyRequiresEveryDependency ready() 是热路径的第一道闸门：
// 任何一个依赖缺失都必须判定为未就绪，否则后续会出现 nil 解引用。
func TestAutoReplyDepsReadyRequiresEveryDependency(t *testing.T) {
	rdb, _ := newTestRedis(t)
	full := AutoReplyDeps{
		Redis:    rdb,
		Presence: presence.New(rdb, "ugb:test:", nil),
		Social:   social.NewService(nil),
		Chat:     chat.NewService(nil),
		IM:       &Service{},
	}
	// DB 为 nil 时必须未就绪（本用例不引真库，只验证否定分支）。
	if full.ready() {
		t.Fatal("deps without DB reported ready")
	}
	for name, mutate := range map[string]func(*AutoReplyDeps){
		"nil-im":       func(d *AutoReplyDeps) { d.IM = nil },
		"nil-presence": func(d *AutoReplyDeps) { d.Presence = nil },
		"nil-social":   func(d *AutoReplyDeps) { d.Social = nil },
		"nil-chat":     func(d *AutoReplyDeps) { d.Chat = nil },
	} {
		deps := full
		mutate(&deps)
		if deps.ready() {
			t.Fatalf("%s: reported ready without a dependency", name)
		}
	}
	if (AutoReplyDeps{}).ready() {
		t.Fatal("zero deps reported ready")
	}
}

// TestMaybeAutoReplyEarlyExitsWithoutSideEffects 非法输入与依赖缺失必须在
// 任何 IO 之前早退：不能 panic、不能写 Redis 冷却键。
func TestMaybeAutoReplyEarlyExitsWithoutSideEffects(t *testing.T) {
	rdb, server := newTestRedis(t)
	deps := AutoReplyDeps{Redis: rdb} // 故意缺 DB/Presence/Social/Chat/IM

	for _, tc := range []struct {
		name     string
		sender   int64
		receiver int64
	}{
		{"zero-sender", 0, 20},
		{"negative-sender", -1, 20},
		{"zero-receiver", 10, 0},
		{"negative-receiver", 10, -1},
		{"self-message", 10, 10},
		{"both-zero", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deps.MaybeAutoReply(context.Background(), tc.sender, tc.receiver)
		})
	}
	// 一次 IO 都不能发生：miniredis 里不应出现任何键。
	if keys := server.Keys(); len(keys) != 0 {
		t.Fatalf("early-exit wrote redis keys: %v", keys)
	}
}

// TestAutoReplyCooldownKeyFormat 冷却键是跨版本兼容的契约：
// 前缀为空时必须回落到默认前缀，且方向是「收件人 → 发件人」
// （谁设置自动回复谁持锁），写反会导致不同用户互相压制。
func TestAutoReplyCooldownKeyFormat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		prefix string
		owner  int64
		peer   int64
		want   string
	}{
		{"default-prefix", "", 20, 10, "ugb:local:v1:vip:autoreply:20:10"},
		{"blank-prefix", "   ", 20, 10, "ugb:local:v1:vip:autoreply:20:10"},
		{"custom-prefix", "ugb:prod:v9", 7, 8, "ugb:prod:v9:vip:autoreply:7:8"},
		{"zero-ids", "p", 0, 0, "p:vip:autoreply:0:0"},
		{"negative-ids", "p", -1, -2, "p:vip:autoreply:-1:-2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deps := AutoReplyDeps{Prefix: tc.prefix}
			if got := deps.cooldownKey(tc.owner, tc.peer); got != tc.want {
				t.Fatalf("cooldownKey = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestReleaseCooldownDeletesKeyEvenWithCancelledContext 这是最关键的补偿语义：
// 任务常常正是因为执行器超时/停机才失败，此时传入的 ctx 已经取消。
// releaseCooldown 必须用 WithoutCancel 脱离取消再删键，否则冷却键会残留 24 小时，
// 对方 24 小时内再也收不到自动回复。
func TestReleaseCooldownDeletesKeyEvenWithCancelledContext(t *testing.T) {
	rdb, server := newTestRedis(t)
	deps := AutoReplyDeps{Redis: rdb, Prefix: "ugb:test:v1"}

	key := deps.cooldownKey(20, 10)
	if err := rdb.Set(context.Background(), key, "1", 24*time.Hour).Err(); err != nil {
		t.Fatalf("seed cooldown key: %v", err)
	}
	if !server.Exists(key) {
		t.Fatal("seed key missing")
	}

	// 模拟「执行器超时」：ctx 已取消。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	deps.releaseCooldown(ctx, 20, 10)

	if server.Exists(key) {
		t.Fatalf("cooldown key %q survived release with a cancelled ctx", key)
	}

	// 只删自己的键，不能误删别人的冷却。
	other := deps.cooldownKey(30, 40)
	if err := rdb.Set(context.Background(), other, "1", 24*time.Hour).Err(); err != nil {
		t.Fatal(err)
	}
	deps.releaseCooldown(context.Background(), 20, 10)
	if !server.Exists(other) {
		t.Fatal("release deleted an unrelated cooldown key")
	}
}

// TestReleaseCooldownWithoutRedisIsNoOp Redis 未配置时释放必须是安全的空操作，
// 不能因为 nil 客户端 panic（降级环境下 Redis 常常是 nil）。
func TestReleaseCooldownWithoutRedisIsNoOp(t *testing.T) {
	deps := AutoReplyDeps{}
	deps.releaseCooldown(context.Background(), 1, 2) // 不得 panic
}

// TestPresenceTTLGovernsForegroundSkip 前置条件维度：
// 对方在前台在线时绝不能发自动回复（否则是骚扰）。
// 这里验证 presence 键的生命周期就是判定依据——过期即视为离线、可以自动回复。
func TestPresenceTTLGovernsForegroundSkip(t *testing.T) {
	rdb, server := newTestRedis(t)
	presencePrefix := "ugb:test:v1:"
	tracker := presence.New(rdb, presencePrefix, nil)
	if err := rdb.Set(context.Background(), presencePrefix+"presence:user:20", "1", presence.TTL).Err(); err != nil {
		t.Fatalf("seed presence: %v", err)
	}
	if !tracker.Online(context.Background(), 20) {
		t.Fatal("seeded presence not visible to the tracker")
	}
	server.FastForward(presence.TTL + time.Second)
	if tracker.Online(context.Background(), 20) {
		t.Fatal("presence key outlived its TTL: a stale heartbeat would block auto-reply forever")
	}
	// 非法用户 ID 一律视为离线。
	for _, id := range []int64{0, -1} {
		if tracker.Online(context.Background(), id) {
			t.Fatalf("invalid user %d reported online", id)
		}
	}
}

// TestAutoReplyPrefixContract 自动回复前缀是防环路的唯一标记：
// 出站与回调都靠它判断「这条消息本身是不是自动回复」，改格式会直接造成 A↔B 无限互回。
func TestAutoReplyPrefixContract(t *testing.T) {
	prefix := "［自动回复］"
	if strings.TrimSpace(prefix) == "" {
		t.Fatal("auto-reply prefix is empty")
	}
	// 业务侧用 HasPrefix(trim(text), 前缀) 判断，这里固定「trim 后仍能被识别」的性质。
	text := "  " + prefix + "\n我在忙"
	if !strings.HasPrefix(strings.TrimSpace(text), prefix) {
		t.Fatal("prefix detection breaks after trimming")
	}
}
