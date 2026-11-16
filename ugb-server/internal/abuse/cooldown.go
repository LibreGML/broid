// Package abuse — 反滥用限额。
//
// 【Java对照】Rate limit / cooldown。
// 【路由】（中间件式，挂在认证后）
// 【入口】limits.go / cooldown.go
// 【表】Redis 计数
// 【排查】突然 429：Apply 限额；Redis 故障可能 fail-open。
package abuse

import (
	"context"
	"os"
	"strings"

	"github.com/redis/go-redis/v9"
)

// 文件 ugb-server/internal/abuse/cooldown.go — 本文件职责：cooldown（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/abuse/cooldown.go
// 搜: 限流 429 冷却 RATE_LIMITED abuse budget unavailable UGB_ABUSE_LIMITS fail-open
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// limitedAction：limitedAction（见实现）。
func limitedAction(name string) bool {
	return name == "chat" || name == "upload" || name == "asset" || name == "asset-burst" || strings.HasPrefix(name, "draw:") || strings.HasPrefix(name, "draw-burst:")
}

var confirmedCooldown = redis.NewScript(`
local n=redis.call('INCR',KEYS[1])
if n==1 then redis.call('EXPIRE',KEYS[1],60) end
if n>=2 then redis.call('SET',KEYS[2],'1','EX',2);return 2 end
return 0`)

// cooldownEnabled：cooldownEnabled（见实现）。
func cooldownEnabled(name string) bool {
	return strings.EqualFold(os.Getenv("UGB_RASP_MODE"), "limit") && limitedAction(name)
}

// cooldownKeys：cooldownKeys（见实现）。
func cooldownKeys(base, name string) []string {
	return []string{base + "confirmed:" + name, base + "cooldown:" + name}
}

// currentCooldown：currentCooldown（见实现）。
func currentCooldown(ctx context.Context, client redis.UniversalClient, base, name string) int {
	if !cooldownEnabled(name) {
		return 0
	}
	ttl, err := client.TTL(ctx, cooldownKeys(base, name)[1]).Result()
	if err != nil || ttl <= 0 {
		return 0
	}
	return int(ttl.Seconds()) + 1
}

// noteViolation：noteViolation（见实现）。
func noteViolation(ctx context.Context, client redis.UniversalClient, base, name string) {
	if cooldownEnabled(name) {
		// Failure of this additional control never bypasses the original budget.
		_ = confirmedCooldown.Run(ctx, client, cooldownKeys(base, name)).Err()
	}
}
