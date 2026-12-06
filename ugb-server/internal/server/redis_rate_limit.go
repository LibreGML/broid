package server

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/server/redis_rate_limit.go — 本文件职责：redis_rate_limit（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/redis_rate_limit.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针 Middleware NewRedisIPRateLimit RedisIPRateLimit RATE_LIMITED
// API: （本文件无直接路由字符串）
// ERR: RATE_LIMITED
// RedisIPRateLimit 结构体：RedisIPRateLimit（见实现）。
type RedisIPRateLimit struct {
	client  redis.UniversalClient
	prefix  string
	window  time.Duration
	maximum int
	metrics *Metrics
}

// NewRedisIPRateLimit 构造器（类似构造方法 / Bean 工厂）。
func NewRedisIPRateLimit(client redis.UniversalClient, prefix string, maximum int, window time.Duration, metrics *Metrics) *RedisIPRateLimit {
	if maximum < 1 {
		maximum = 60
	}
	if window < time.Second {
		window = time.Minute
	}
	if !strings.HasSuffix(prefix, ":") {
		prefix += ":"
	}
	return &RedisIPRateLimit{
		client:  client,
		prefix:  prefix + "iplimit:",
		window:  window,
		maximum: maximum,
		metrics: metrics,
	}
}

// Middleware：中间件。
func (l *RedisIPRateLimit) Middleware(pathPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if pathPrefix != "" && !strings.HasPrefix(path, pathPrefix) {
			c.Next()
			return
		}
		ip := c.ClientIP()
		if ip == "" {
			ip = "unknown"
		}
		allowed, retryAfter, err := l.allow(c.Request.Context(), ip+"|"+pathPrefix)
		if err != nil {
			l.metrics.observeRateLimit(pathPrefix, rateLimitRedisError)
			// Fail open on Redis errors so a cache blip does not take auth offline.
			c.Next()
			return
		}
		if !allowed {
			l.metrics.observeRateLimit(pathPrefix, rateLimitLimited)
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		l.metrics.observeRateLimit(pathPrefix, rateLimitAllowed)
		c.Next()
	}
}

// allow：允许。
func (l *RedisIPRateLimit) allow(ctx context.Context, key string) (bool, int, error) {
	full := l.prefix + key
	// 过期只在窗口首次计数时设置：每次 INCR 都 EXPIRE 会把窗口无限续期，
	// 持续访问的 IP 永远不会复位，等于永久封禁。
	pipe := l.client.TxPipeline()
	incr := pipe.Incr(ctx, full)
	pipe.ExpireNX(ctx, full, l.window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, 0, err
	}
	n, err := incr.Result()
	if err != nil {
		return false, 0, err
	}
	if n > int64(l.maximum) {
		ttl, ttlErr := l.client.TTL(ctx, full).Result()
		retry := int(math.Max(1, math.Ceil(ttl.Seconds())))
		if ttlErr != nil || ttl <= 0 {
			retry = int(math.Max(1, math.Ceil(l.window.Seconds())))
		}
		return false, retry, nil
	}
	return true, 0, nil
}
