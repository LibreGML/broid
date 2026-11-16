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
// SecurityHeaders applies browser-hostile defaults. Native Android ignores most of
// these; they harden any accidental browser / WebView access to the API.
// SecurityHeaders 安全响应头中间件（HSTS/CORP/nosniff/no-store 等，防浏览器/WebView 误访）。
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
// trustedProxyIPs 可信代理 IP 列表。
func trustedProxyIPs() []string {
	ips := []string{"127.0.0.1", "::1"}
	for _, raw := range strings.Split(os.Getenv("UGB_TRUSTED_PROXY_IPS"), ",") {
		if ip := net.ParseIP(strings.TrimSpace(raw)); ip != nil {
			ips = append(ips, ip.String())
		}
	}
	return ips
}
// isHTTPSRequest 判断请求是否 HTTPS（可信代理 X-Forwarded-Proto）。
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
// IPRateLimit is a process-local sliding counter. Sufficient for the single
// ugb-server container behind OpenResty; keys expire after window.
// IPRateLimit 进程内 IP 限流器（单实例降级用）。
type IPRateLimit struct {
	mu      sync.Mutex
	window  time.Duration
	maximum int
	hits    map[string]*ipBucket
}
// ipBucket 单 IP 计数桶。
type ipBucket struct {
	count   int
	resetAt time.Time
}
// NewIPRateLimit 构造进程内限流器。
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
// Middleware 限流中间件（429 + Retry-After）。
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
// allow 窗口内放行判定。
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
// retryAfter 剩余等待秒数。
func (l *IPRateLimit) retryAfter(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if bucket := l.hits[key]; bucket != nil {
		return int(math.Max(1, math.Ceil(time.Until(bucket.resetAt).Seconds())))
	}
	return int(math.Max(1, math.Ceil(l.window.Seconds())))
}
// gc 过期桶回收。
func (l *IPRateLimit) gc(now time.Time) {
	for k, b := range l.hits {
		if now.After(b.resetAt) {
			delete(l.hits, k)
		}
	}
}
