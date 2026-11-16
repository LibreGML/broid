// Package abuse contains reversible, authenticated resource budgets.
package abuse

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/abuse/limits.go — 本文件职责：limits（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/abuse/limits.go
// 搜: 限流 429 冷却 RATE_LIMITED abuse budget unavailable UGB_ABUSE_LIMITS fail-open Apply /api/conversations/ /api/party/rooms/ /api/ugb/gift/send /api/ugb/media
// API: /api/conversations/ /api/party/rooms/ /api/ugb/gift/send /api/ugb/media
// ERR: RATE_LIMITED
// budget 结构体：budget（见实现）。
type budget struct {
	name    string
	maximum int
	seconds int
}

// budgets：budgets（见实现）。
func budgets(method, path, resource string) []budget {
	if method == http.MethodPost && path == "/api/ugb/media" {
		return []budget{{"upload", 30, 600}}
	}
	if method == http.MethodPost && (strings.HasSuffix(path, "/messages/text") || strings.HasSuffix(path, "/messages/outbound")) {
		return []budget{{"chat", 120, 60}}
	}
	if method == http.MethodPatch && strings.HasPrefix(path, "/api/conversations/") && strings.Contains(path, "/messages/") && strings.HasSuffix(path, "/text") {
		return []budget{{"chat", 120, 60}}
	}
	if method != http.MethodGet && (strings.Contains(path, "/wallet/") || path == "/api/ugb/gift/send" || strings.Contains(path, "/purchase") || strings.HasSuffix(path, "/buy") || strings.Contains(path, "/pay/recharge")) {
		return []budget{{"asset", 120, 60}, {"asset-burst", 10, 1}}
	}
	game := false
	for _, name := range []string{"gomoku", "littlego", "mines", "cards", "fight", "drawguess"} {
		if strings.Contains(path, "/"+name+"/") {
			game = true
			break
		}
	}
	if strings.Contains(path, "/drawguess/") && strings.HasSuffix(path, "/strokes") && method == http.MethodPost {
		return []budget{{"draw:" + resource, 120, 60}, {"draw-burst:" + resource, 10, 1}}
	}
	if method == http.MethodGet && (game || strings.HasPrefix(path, "/api/party/rooms/")) {
		return []budget{{"read:" + resource, 5, 2}}
	}
	return nil
}

var counter = redis.NewScript(`
local n=redis.call('INCR',KEYS[1])
if n==1 then redis.call('EXPIRE',KEYS[1],ARGV[1]) end
if n>tonumber(ARGV[2]) then return math.max(1,redis.call('TTL',KEYS[1])) end
return 0`)

var acquire = redis.NewScript(`
redis.call('ZREMRANGEBYSCORE',KEYS[1],'-inf',ARGV[1])
if redis.call('ZCARD',KEYS[1])>=3 then return 0 end
redis.call('ZADD',KEYS[1],ARGV[2],ARGV[3]);redis.call('EXPIRE',KEYS[1],180);return 1`)

var readBucket = redis.NewScript(`
local previous=redis.call('HMGET',KEYS[1],'tokens','time')
local tokens=tonumber(previous[1]) or 10
local last=tonumber(previous[2]) or tonumber(ARGV[1])
tokens=math.min(10,tokens+math.max(0,tonumber(ARGV[1])-last)*0.005)
local retry=0
if tokens<1 then retry=1 else tokens=tokens-1 end
redis.call('HSET',KEYS[1],'tokens',tokens,'time',ARGV[1]);redis.call('PEXPIRE',KEYS[1],4000)
return retry`)

// Apply 认证后限额：超限拒绝；Redis 故障时对该接口失败放行。
func Apply(c *gin.Context, client redis.UniversalClient, prefix string, userID int64) (func(), bool) {
	noop := func() {}
	if strings.EqualFold(os.Getenv("UGB_ABUSE_LIMITS"), "off") {
		return noop, true
	}
	resource := c.FullPath() + ":" + c.Param("id") + ":" + c.Param("roomId") + ":" + c.Param("gameId")
	if c.Param("roomId") != "" {
		resource = "room:" + c.Param("roomId")
	}
	if strings.Contains(c.FullPath(), "/drawguess/") && strings.HasSuffix(c.FullPath(), "/strokes") && c.Request.Method == http.MethodPost {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	}
	base := prefix + "abuse:" + strconv.FormatInt(userID, 10) + ":"
	for _, b := range budgets(c.Request.Method, c.FullPath(), resource) {
		if retry := currentCooldown(c.Request.Context(), client, base, b.name); retry > 0 {
			reject(c, retry)
			return noop, false
		}
		var retry int
		var err error
		if strings.HasPrefix(b.name, "read:") {
			retry, err = readBucket.Run(c.Request.Context(), client, []string{base + b.name}, time.Now().UnixMilli()).Int()
		} else {
			retry, err = counter.Run(c.Request.Context(), client, []string{base + b.name}, b.seconds, b.maximum).Int()
		}
		if err != nil {
			slog.Warn("abuse budget unavailable", "requestId", response.RequestID(c))
			return noop, true
		}
		if retry > 0 {
			noteViolation(c.Request.Context(), client, base, b.name)
			reject(c, retry)
			return noop, false
		}
	}
	if c.Request.Method != http.MethodPost || c.FullPath() != "/api/ugb/media" {
		return noop, true
	}
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return noop, true
	}
	lease := hex.EncodeToString(bytes[:])
	key := base + "upload-inflight"
	now := time.Now().UnixMilli()
	allowed, err := acquire.Run(c.Request.Context(), client, []string{key}, now, now+180_000, lease).Int()
	if err != nil {
		return noop, true
	}
	if allowed != 1 {
		reject(c, 1)
		return noop, false
	}
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = client.ZRem(ctx, key, lease).Err()
	}, true
}

// reject：驳回。
func reject(c *gin.Context, seconds int) {
	c.Header("Retry-After", strconv.Itoa(seconds))
	response.Error(c, 429, "RATE_LIMITED", "请求较频繁，请稍后重试")
	c.Abort()
}
