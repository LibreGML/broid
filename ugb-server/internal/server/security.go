package server

import (
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/server/security.go — 本文件职责：安全（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/security.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针 IPRateLimit Middleware NewIPRateLimit SecurityHeaders RATE_LIMITED
// API: （本文件无直接路由字符串）
// ERR: RATE_LIMITED
// SecurityHeaders 下发安全响应头（HSTS、nosniff 等）。
func SecurityHeaders() gin.HandlerFunc {
	proxies := trustedProxyIPs()
	maxAge := int64(86400)
	if raw := strings.TrimSpace(os.Getenv("UGB_SECURITY_HSTS_MAX_AGE")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed >= 0 && parsed <= 31536000 {
			maxAge = parsed
		}
	}
	return func(c *gin.Context) {
		if isHTTPSRequest(c.Request, proxies) {
			// No includeSubDomains/preload: this shared hostname has other applications.
			// max-age=0 is an explicit rollback, rather than omitting a cached policy.
			c.Header("Strict-Transport-Security", "max-age="+strconv.FormatInt(maxAge, 10))
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-XSS-Protection", "0")
		c.Header("Cache-Control", "no-store")
		c.Header("Pragma", "no-cache")
		// Cross-origin isolation for API (native clients ignore).
		c.Header("Cross-Origin-Resource-Policy", "same-site")
		c.Next()
	}
}

// trustedProxyIPs：trustedProxyIPs（见实现）。
func trustedProxyIPs() []string {
	ips := []string{"127.0.0.1", "::1"}
	for _, raw := range strings.Split(os.Getenv("UGB_TRUSTED_PROXY_IPS"), ",") {
		if ip := net.ParseIP(strings.TrimSpace(raw)); ip != nil {
			ips = append(ips, ip.String())
		}
	}
	return ips
}

// isHTTPSRequest：isHTTPSRequest（见实现）。
func isHTTPSRequest(r *http.Request, proxies []string) bool {
	if r.TLS != nil {
		return true
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	peer := net.ParseIP(host)
	for _, proxy := range proxies {
		if peer != nil && peer.Equal(net.ParseIP(proxy)) {
			return true
		}
	}
	return false
}

// IPRateLimit 结构体：IPRateLimit（见实现）。
type IPRateLimit struct {
	mu      sync.Mutex
	window  time.Duration
	maximum int
	hits    map[string]*ipBucket
}

// ipBucket 结构体：ipBucket（见实现）。
type ipBucket struct {
	count   int
	resetAt time.Time
}

// NewIPRateLimit 构造器（类似构造方法 / Bean 工厂）。
func NewIPRateLimit(maximum int, window time.Duration) *IPRateLimit {
	if maximum < 1 {
		maximum = 60
	}
	if window < time.Second {
		window = time.Minute
	}
	return &IPRateLimit{
		window:  window,
		maximum: maximum,
		hits:    make(map[string]*ipBucket),
	}
}

// Middleware：中间件。
func (l *IPRateLimit) Middleware(pathPrefix string) gin.HandlerFunc {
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
		key := ip + "|" + pathPrefix
		if !l.allow(key) {
			c.Header("Retry-After", strconv.Itoa(l.retryAfter(key)))
			response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}

// allow：允许。
func (l *IPRateLimit) allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.hits[key]
	if !ok || now.After(b.resetAt) {
		if !ok && len(l.hits) >= 50_000 {
			l.gc(now)
			if len(l.hits) >= 50_000 {
				return false
			}
		}
		l.hits[key] = &ipBucket{count: 1, resetAt: now.Add(l.window)}
		if len(l.hits) > 50_000 {
			l.gc(now)
		}
		return true
	}
	b.count++
	return b.count <= l.maximum
}

// retryAfter：retryAfter（见实现）。
func (l *IPRateLimit) retryAfter(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if bucket := l.hits[key]; bucket != nil {
		return int(math.Max(1, math.Ceil(time.Until(bucket.resetAt).Seconds())))
	}
	return int(math.Max(1, math.Ceil(l.window.Seconds())))
}

// gc：gc（见实现）。
func (l *IPRateLimit) gc(now time.Time) {
	for k, b := range l.hits {
		if now.After(b.resetAt) {
			delete(l.hits, k)
		}
	}
}
