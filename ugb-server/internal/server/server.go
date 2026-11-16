package server

import (
	"context"
	"crypto/rand"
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

type HealthChecker interface {
	Health(context.Context) error
}

type Server struct {
	logger      *slog.Logger
	mysql       HealthChecker
	redis       HealthChecker
	redisClient redis.UniversalClient
	redisPrefix string
	metrics     *Metrics
	register    []func(*gin.Engine)
}

type Options struct {
	RedisClient redis.UniversalClient
	RedisPrefix string
	Metrics     *Metrics
}

// New 构造本包服务实例（类似构造方法）。
func New(logger *slog.Logger, mysql, redis HealthChecker, register ...func(*gin.Engine)) *Server {
	return NewWithOptions(logger, mysql, redis, Options{}, register...)
}

// NewWithOptions 构造器（类似构造方法 / Bean 工厂）。
func NewWithOptions(logger *slog.Logger, mysql, redisHealth HealthChecker, opts Options, register ...func(*gin.Engine)) *Server {
	metrics := opts.Metrics
	if metrics == nil {
		metrics = NewMetrics()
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

func (s *Server) Metrics() *Metrics { return s.metrics }

func (s *Server) Router() *gin.Engine {
	router := gin.New()
	// OpenResty terminates TLS on the same host and proxies to 127.0.0.1:8080.
	// Trust loopback and explicitly configured proxy IPs, including Docker DNAT.
	_ = router.SetTrustedProxies(trustedProxyIPs())
	router.HandleMethodNotAllowed = true
	router.Use(SecurityHeaders(), s.requestID(), s.requestLogger(), gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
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

func (s *Server) mountIPRateLimits(router *gin.Engine) {
	type limitSpec struct {
		path    string
		maximum int
	}
	specs := []limitSpec{
		{"/api/auth", 60},
		{"/api/ugb/cs/ai/stream", 8},
		{"/api/ugb/cs", 30},
		{"/api/ugb/office/download-click", 30},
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

func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		latency := time.Since(started).Milliseconds()
		status := c.Writer.Status()
		s.metrics.ObserveRequest(status, latency)
		s.logger.Info("http request",
			"requestId", response.RequestID(c),
			"method", c.Request.Method,
			"path", loggedRoute(c),
			"status", status,
			"latencyMs", latency,
		)
	}
}

func newRequestID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err == nil {
		return hex.EncodeToString(bytes)
	}
	return time.Now().UTC().Format("20060102T150405.000000000Z")
}

func methodNotAllowed(c *gin.Context) {
	response.Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不支持")
}

// Capability media names and arbitrary unmatched URLs must not become log credentials.
func loggedRoute(c *gin.Context) string {
	if route := c.FullPath(); route != "" {
		return route
	}
	return "/<unmatched>"
}
