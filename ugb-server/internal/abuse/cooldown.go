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

// A client risk report never enables a penalty. Only repeated violations of an
// existing server budget can establish this short cooldown, in explicit limit
// mode. Reads, login and RTC are excluded; report/off retain existing budgets.
func limitedAction(name string) bool {
	return name == "chat" || name == "upload" || name == "asset" || name == "asset-burst" || strings.HasPrefix(name, "draw:") || strings.HasPrefix(name, "draw-burst:")
}

var confirmedCooldown = redis.NewScript(`
local n=redis.call('INCR',KEYS[1])
if n==1 then redis.call('EXPIRE',KEYS[1],60) end
if n>=2 then redis.call('SET',KEYS[2],'1','EX',2);return 2 end
return 0`)

func cooldownEnabled(name string) bool {
	return strings.EqualFold(os.Getenv("UGB_RASP_MODE"), "limit") && limitedAction(name)
}

func cooldownKeys(base, name string) []string {
	return []string{base + "confirmed:" + name, base + "cooldown:" + name}
}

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

func noteViolation(ctx context.Context, client redis.UniversalClient, base, name string) {
	if cooldownEnabled(name) {
		// Failure of this additional control never bypasses the original budget.
		_ = confirmedCooldown.Run(ctx, client, cooldownKeys(base, name)).Err()
	}
}
