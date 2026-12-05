package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/server/server.go — 本文件职责：server（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/server.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针 HealthChecker Metrics New NewWithOptions Options Router Server /api/auth /api/ugb/cs /api/ugb/cs/ai/stream /api/ugb/media /...
// API: /api/auth /api/ugb/cs /api/ugb/cs/ai/stream /api/ugb/media /api/ugb/office/download-click /api/ugb/office/download-stats /api/ugb/office/contact
// ERR: INTERNAL_ERROR METHOD_NOT_ALLOWED RESOURCE_NOT_FOUND
// HealthChecker 接口：健康检查Checker（≈ Java interface）。
type HealthChecker interface {
	Health(context.Context) error
}

// Server 结构体：Server（见实现）。
type Server struct {
	logger      *slog.Logger
	mysql       HealthChecker
	redis       HealthChecker
	redisClient redis.UniversalClient
	redisPrefix string
	metrics     *Metrics
	register    []func(*gin.Engine)
}

// Options 结构体：Options（见实现）。
type Options struct {
	RedisClient redis.UniversalClient
	RedisPrefix string
	// MySQLDB 只用于导出连接池指标，可为 nil。
	MySQLDB *sql.DB
	Metrics *Metrics
}

// New 构造本包服务实例（类似构造方法）。
func New(logger *slog.Logger, mysql, redis HealthChecker, register ...func(*gin.Engine)) *Server {
	return NewWithOptions(logger, mysql, redis, Options{}, register...)
}

// NewWithOptions 构造器（类似构造方法 / Bean 工厂）。
func NewWithOptions(logger *slog.Logger, mysql, redisHealth HealthChecker, opts Options, register ...func(*gin.Engine)) *Server {
	metrics := opts.Metrics
	if metrics == nil {
		metrics = newMetrics(opts.MySQLDB, opts.RedisClient)
	}
	prefix := strings.TrimSpace(opts.RedisPrefix)
	if prefix == "" {
		prefix = "ugb:local:v1"
	}
	return &Server{
		logger:      logger,
		mysql:       mysql,
		redis:       redisHealth,
		redisClient: opts.RedisClient,
		redisPrefix: prefix,
		metrics:     metrics,
		register:    register,
	}
}

// Metrics：Metrics（见实现）。
func (s *Server) Metrics() *Metrics { return s.metrics }

// Router：Router（见实现）。
func (s *Server) Router() *gin.Engine {
	router := gin.New()
	// OpenResty terminates TLS on the same host and proxies to 127.0.0.1:8080.
	// Trust loopback and explicitly configured proxy IPs, including Docker DNAT.
	_ = router.SetTrustedProxies(trustedProxyIPs())
	router.HandleMethodNotAllowed = true
	router.Use(SecurityHeaders(), s.requestID(), s.requestLogger(), gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		s.metrics.observePanic(loggedRoute(c))
		s.logger.Error("request panic", "requestId", response.RequestID(c))
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务暂时不可用")
		c.Abort()
	}))
	router.Use(NonCriticalWriteDegrade())
	// Default body cap 1 MiB. Multipart upload raises its own LimitReader.
	router.Use(func(c *gin.Context) {
		if c.Request.URL.Path == "/api/ugb/media" && c.Request.Method == http.MethodPost {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65<<20)
		} else {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		}
		c.Next()
	})
	s.mountIPRateLimits(router)
	router.NoRoute(func(c *gin.Context) { response.Error(c, 404, "RESOURCE_NOT_FOUND", "接口不存在") })
	router.NoMethod(methodNotAllowed)
	router.GET("/ready", s.ready)
	router.GET("/metrics", s.metricsHandler)
	for _, register := range s.register {
		register(router)
	}
	return router
}

// mountIPRateLimits：mountIPRateLimits（见实现）。
func (s *Server) mountIPRateLimits(router *gin.Engine) {
	// limitSpec 结构体：limitSpec（见实现）。
	type limitSpec struct {
		path    string
		maximum int
	}
	specs := []limitSpec{
		{"/api/auth", 60},
		{"/api/ugb/cs/ai/stream", 8},
		{"/api/ugb/cs", 30},
		{"/api/ugb/office/download-click", 30},
		// 官网下载统计是公开读接口：轮询改成「页面可见时共享一次」后仍要限流，
		// 否则脚本可以直接高频读库（#62.3）。
		{"/api/ugb/office/download-stats", 120},
		// 联系表单是公开写接口：10 次/分钟足够真人填写，重复提交另有指纹去重。
		{"/api/ugb/office/contact", 10},
	}
	if s.redisClient != nil {
		for _, spec := range specs {
			limiter := NewRedisIPRateLimit(s.redisClient, s.redisPrefix, spec.maximum, time.Minute, s.metrics)
			router.Use(limiter.Middleware(spec.path))
		}
		return
	}
	for _, spec := range specs {
		limiter := NewIPRateLimit(spec.maximum, time.Minute)
		router.Use(limiter.Middleware(spec.path))
	}
}

// requestID：requestID（见实现）。
func (s *Server) requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if !validRequestID(requestID) {
			requestID = newRequestID()
		}
		c.Set(response.RequestIDKey, requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// validRequestID：validRequestID（见实现）。
func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for _, ch := range id {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}

// requestLogger：requestLogger（见实现）。
func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		s.metrics.beginRequest()
		c.Next()
		s.metrics.endRequest()
		elapsed := time.Since(started)
		status := c.Writer.Status()
		route := loggedRoute(c)
		s.metrics.ObserveRequest(
			c.Request.Method,
			route,
			status,
			elapsed,
		)
		s.logger.Info("http request",
			"requestId", response.RequestID(c),
			"method", c.Request.Method,
			"path", route,
			"status", status,
			"latencyMs", elapsed.Milliseconds(),
		)
	}
}

// newRequestID：构造RequestID。
func newRequestID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err == nil {
		return hex.EncodeToString(bytes)
	}
	return time.Now().UTC().Format("20060102T150405.000000000Z")
}

// methodNotAllowed：methodNotAllowed（见实现）。
func methodNotAllowed(c *gin.Context) {
	response.Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不支持")
}

// loggedRoute：loggedRoute（见实现）。
func loggedRoute(c *gin.Context) string {
	if route := c.FullPath(); route != "" {
		return route
	}
	return "/<unmatched>"
}
