package server

import (
	"database/sql"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"

	"github.com/yougeban/ugb-server/internal/async"
)

// 文件 ugb-server/internal/server/metrics.go — 本文件职责：指标（Prometheus 文本 + JSON 汇总）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/metrics.go
// 搜: 指标 Prometheus metrics client_golang promhttp ObserveRequest NewMetrics wantsPrometheusText 直方图 histogram 标签基数 route 探针 /ready unauthorized rateLimitRedisErrors 连接池 pool
// API: /metrics
// ERR: （本文件无直接 response.Error/Failure 码）

// latencyBuckets：0.3s / 0.8s 是 docs/specs/high-concurrency.md 的读、写 P95 目标。
// 桶边界落在目标上，才能直接算「达标占比」：
//
//	sum(rate(ugb_http_request_duration_seconds_bucket{le="0.3"}[5m]))
//	/ sum(rate(ugb_http_request_duration_seconds_count[5m]))
var latencyBuckets = []float64{0.01, 0.025, 0.05, 0.1, 0.2, 0.3, 0.5, 0.8, 1.3, 2, 3, 5, 10, 30}

// 限流器的三种结果，作为 ugb_http_rate_limit_total 的 outcome 标签值。
const (
	rateLimitAllowed    = "allowed"
	rateLimitLimited    = "limited"
	rateLimitRedisError = "redis_error"
)

// probeRoutes：探活与指标端点自身。Prometheus 输出带 route 标签照常计入，JSON 汇总不计入。
var probeRoutes = map[string]struct{}{
	"/ready":   {},
	"/metrics": {},
}

// Metrics 结构体：进程内指标。同一份数据两个出口：Prometheus 文本给抓取方，JSON 汇总给人看。
type Metrics struct {
	startedUnix int64
	registry    *prometheus.Registry
	exposition  http.Handler

	// Dashboard: rate(ugb_http_requests_total[5m])
	// Dashboard: sum by (route) (rate(ugb_http_requests_total[5m]))
	// Dashboard: topk(10, sum by (route) (rate(ugb_http_requests_total{status=~"5.."}[5m])))
	// Alert:     sum(rate(ugb_http_requests_total{status=~"5.."}[5m])) / sum(rate(ugb_http_requests_total[5m])) > 0.01
	// route 是路由模板（未匹配记 /<unmatched>），不是原始路径，否则标签基数不可控。
	requests *prometheus.CounterVec
	// Dashboard: histogram_quantile(0.95, sum by (le) (rate(ugb_http_request_duration_seconds_bucket[5m])))
	// Dashboard: histogram_quantile(0.95, sum by (le, route) (rate(ugb_http_request_duration_seconds_bucket[5m])))
	duration *prometheus.HistogramVec
	// Dashboard: ugb_http_requests_in_flight
	inFlight prometheus.Gauge
	// Alert: increase(ugb_http_panics_total[10m]) > 0
	panics *prometheus.CounterVec
	// Alert: increase(ugb_http_rate_limit_total{outcome="redis_error"}[10m]) > 0
	// redis_error 期间限流器是 fail open 的，等于没有限流。
	rateLimit *prometheus.CounterVec

	// 上传/提交审核失败只写日志时媒体会永久停在 AUDITING（不会有人再看到它）。
	// 对账扫描把「仍卡住的条数」暴露出来，告警看它是否长期大于 0：
	// Alert: min_over_time(ugb_media_auditing_stuck[1h]) > 0
	mediaAuditingStuck prometheus.Gauge
	// 审核结论写库/落对象失败会让人工裁决或回调静默丢失：
	// Alert: increase(ugb_media_audit_apply_errors_total[10m]) > 0
	mediaAuditApplyErrors prometheus.Counter

	// JSON 汇总，只含业务请求（不含 probeRoutes）。
	businessRequests   atomic.Int64
	errors5xx          atomic.Int64
	unauthorized       atomic.Int64
	rateLimitRedisErrs atomic.Int64

	mu        sync.Mutex
	latencies []int64
	cap       int
	idx       int
	filled    bool
}

// NewMetrics 构造器：只含 HTTP 指标与 Go 运行时指标，不含连接池指标。
func NewMetrics() *Metrics {
	return newMetrics(nil, nil)
}

// NewMetricsWithPools 构造器：除 HTTP/运行时指标外，再注册 MySQL/Redis 连接池指标。
// main 需要先拿到 *Metrics 再注入后台对账与 admin 域，所以不能只靠 Options 的隐式创建。
func NewMetricsWithPools(db *sql.DB, redisClient redis.UniversalClient) *Metrics {
	return newMetrics(db, redisClient)
}

// newMetrics：db 与 redisClient 可为 nil，为 nil 时不注册对应的连接池指标。
func newMetrics(db *sql.DB, redisClient redis.UniversalClient) *Metrics {
	// 每个实例一个独立 registry：测试里反复构造不会撞「重复注册」，也不碰全局默认 registry。
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	m := &Metrics{
		startedUnix: time.Now().Unix(),
		registry:    registry,
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ugb_http_requests_total",
			Help: "HTTP requests by method, route template and status code.",
		}, []string{"method", "route", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "ugb_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds by method and route template.",
			Buckets: latencyBuckets,
		}, []string{"method", "route"}),
		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "ugb_http_requests_in_flight",
			Help: "HTTP requests currently being processed.",
		}),
		panics: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ugb_http_panics_total",
			Help: "Recovered HTTP handler panics by route template.",
		}, []string{"route"}),
		rateLimit: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ugb_http_rate_limit_total",
			Help: "IP rate limiter decisions by path prefix and outcome (allowed, limited, redis_error).",
		}, []string{"scope", "outcome"}),
		mediaAuditingStuck: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "ugb_media_auditing_stuck",
			Help: "Media rows still AUDITING after the reconcile grace period.",
		}),
		mediaAuditApplyErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ugb_media_audit_apply_errors_total",
			Help: "Media audit verdicts that failed to apply to media rows.",
		}),
		latencies: make([]int64, 2048),
		cap:       2048,
	}
	registry.MustRegister(m.requests, m.duration, m.inFlight, m.panics, m.rateLimit,
		m.mediaAuditingStuck, m.mediaAuditApplyErrors)
	if db != nil {
		registry.MustRegister(mysqlPoolCollectors(db)...)
	}
	if redisClient != nil {
		registry.MustRegister(redisPoolCollectors(redisClient)...)
	}
	// 自动回复执行器：队列深度、在途、丢弃与 panic，便于发现「发送已落库但自动回复积压」。
	registry.MustRegister(async.AutoReplyMetrics()...)
	m.exposition = promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	return m
}

// mysqlPoolCollectors：连接池状态在抓取时现读 sql.DBStats，进程内不留副本。
// Dashboard: ugb_mysql_pool_in_use_connections / ugb_mysql_pool_max_open_connections
// Alert:     increase(ugb_mysql_pool_wait_count_total[5m]) > 0
func mysqlPoolCollectors(db *sql.DB) []prometheus.Collector {
	return []prometheus.Collector{
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_mysql_pool_max_open_connections",
			Help: "MySQL connection pool upper bound (0 means unlimited).",
		}, func() float64 { return float64(db.Stats().MaxOpenConnections) }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_mysql_pool_open_connections",
			Help: "MySQL connections currently established, idle and in use.",
		}, func() float64 { return float64(db.Stats().OpenConnections) }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_mysql_pool_in_use_connections",
			Help: "MySQL connections currently in use.",
		}, func() float64 { return float64(db.Stats().InUse) }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_mysql_pool_idle_connections",
			Help: "MySQL connections currently idle in the pool.",
		}, func() float64 { return float64(db.Stats().Idle) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_mysql_pool_wait_count_total",
			Help: "Times a request had to wait for a MySQL pool connection, since process start.",
		}, func() float64 { return float64(db.Stats().WaitCount) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_mysql_pool_wait_duration_seconds_total",
			Help: "Total time requests spent waiting for a MySQL pool connection.",
		}, func() float64 { return db.Stats().WaitDuration.Seconds() }),
	}
}

// redisPoolCollectors：数值来自 go-redis 自身的连接池统计。
// Alert: increase(ugb_redis_pool_timeouts_total[5m]) > 0
func redisPoolCollectors(client redis.UniversalClient) []prometheus.Collector {
	return []prometheus.Collector{
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_redis_pool_open_connections",
			Help: "Redis connections currently established, total in the pool.",
		}, func() float64 { return float64(client.PoolStats().TotalConns) }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_redis_pool_idle_connections",
			Help: "Redis connections currently idle in the pool.",
		}, func() float64 { return float64(client.PoolStats().IdleConns) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_redis_pool_hits_total",
			Help: "Times an idle Redis connection was reused.",
		}, func() float64 { return float64(client.PoolStats().Hits) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_redis_pool_misses_total",
			Help: "Times no idle Redis connection was available and a new one had to be established.",
		}, func() float64 { return float64(client.PoolStats().Misses) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_redis_pool_timeouts_total",
			Help: "Times waiting for a Redis connection timed out.",
		}, func() float64 { return float64(client.PoolStats().Timeouts) }),
	}
}

// ObserveRequest：每个请求结束时调用一次。route 必须是路由模板（loggedRoute），不能是原始路径。
func (m *Metrics) ObserveRequest(
	method string,
	route string,
	status int,
	duration time.Duration,
) {
	if m == nil {
		return
	}
	label := methodLabel(method)
	m.requests.WithLabelValues(label, route, strconv.Itoa(status)).Inc()
	m.duration.WithLabelValues(label, route).Observe(duration.Seconds())
	if isProbeRoute(route) {
		return
	}
	m.businessRequests.Add(1)
	switch {
	case status >= http.StatusInternalServerError:
		m.errors5xx.Add(1)
	case status == http.StatusUnauthorized:
		m.unauthorized.Add(1)
	}
	m.recordLatency(duration.Milliseconds())
}

// beginRequest / endRequest：成对调用，放在 c.Next() 两侧。
func (m *Metrics) beginRequest() {
	if m != nil {
		m.inFlight.Inc()
	}
}

// endRequest：见 beginRequest。
func (m *Metrics) endRequest() {
	if m != nil {
		m.inFlight.Dec()
	}
}

// observePanic：被恢复中间件接住的 panic。
func (m *Metrics) observePanic(route string) {
	if m != nil {
		m.panics.WithLabelValues(route).Inc()
	}
}

// observeRateLimit：scope 是限流前缀（如 /api/auth），outcome 取 rateLimit* 常量。
func (m *Metrics) observeRateLimit(scope, outcome string) {
	if m == nil {
		return
	}
	m.rateLimit.WithLabelValues(scope, outcome).Inc()
	if outcome == rateLimitRedisError {
		m.rateLimitRedisErrs.Add(1)
	}
}

// SetMediaAuditingStuck：对账扫描发现仍卡在 AUDITING 的媒体条数。
func (m *Metrics) SetMediaAuditingStuck(n int) {
	if m == nil {
		return
	}
	if n < 0 {
		n = 0
	}
	m.mediaAuditingStuck.Set(float64(n))
}

// ObserveMediaAuditApplyError：审核结论没能写进媒体表（放行/隔离失败）时累加。
func (m *Metrics) ObserveMediaAuditApplyError() {
	if m == nil {
		return
	}
	m.mediaAuditApplyErrors.Inc()
}

// methodLabel：method 只认标准方法。任意方法名会进标签，不设白名单等于把标签基数交给调用方。
func methodLabel(method string) string {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodHead, http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

// isProbeRoute：见 probeRoutes。
func isProbeRoute(route string) bool {
	_, ok := probeRoutes[route]
	return ok
}

// servePrometheus：输出 Prometheus 文本。promhttp 按 Accept 头在 text 0.0.4 与 OpenMetrics 之间选格式。
func (m *Metrics) servePrometheus(w http.ResponseWriter, r *http.Request) {
	if m == nil || m.exposition == nil {
		http.Error(w, "metrics unavailable", http.StatusServiceUnavailable)
		return
	}
	m.exposition.ServeHTTP(w, r)
}

// wantsPrometheusText：Prometheus 抓取时带 version 参数的 text/plain，或 OpenMetrics 的 Accept 头。
// 浏览器和 curl 的 Accept（text/html…、*/*）不算，所以同一个 /metrics 对人是 JSON、对 Prometheus 是文本，
// 抓取方用默认的 metrics_path 就能工作。
func wantsPrometheusText(accept string) bool {
	for _, part := range strings.Split(accept, ",") {
		mediaType, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		switch strings.TrimSpace(mediaType) {
		case "application/openmetrics-text":
			return true
		case "text/plain":
			if strings.Contains(params, "version=") {
				return true
			}
		}
	}
	return false
}

// metricsSnapshot 结构体：GET /metrics 的 JSON 汇总，只统计业务请求（不含 probeRoutes）。
type metricsSnapshot struct {
	Status               string          `json:"status"`
	UptimeSec            int64           `json:"uptimeSec"`
	Requests             int64           `json:"requests"`
	QPS                  float64         `json:"qps"`
	Errors5xx            int64           `json:"errors5xx"`
	Unauthorized         int64           `json:"unauthorized"`
	RateLimitRedisErrors int64           `json:"rateLimitRedisErrors"`
	LatencyMs            latencySnapshot `json:"latencyMs"`
	SLO                  sloHints        `json:"slo"`
}

// sloHints 结构体：sloHints（见实现）。
type sloHints struct {
	L1ReadP95Ms  int64   `json:"l1ReadP95Ms"`
	L1WriteP95Ms int64   `json:"l1WriteP95Ms"`
	L1ErrorRate  float64 `json:"l1ErrorRate"`
	L2Max5xxRate float64 `json:"l2Max5xxRate"`
}

// latencySnapshot 结构体：latencySnapshot（见实现）。
type latencySnapshot struct {
	Samples int   `json:"samples"`
	P50     int64 `json:"p50"`
	P95     int64 `json:"p95"`
	P99     int64 `json:"p99"`
}

// snapshot：snapshot（见实现）。分位数取最近 2048 个业务请求，不是进程启动以来的全量。
func (m *Metrics) snapshot() metricsSnapshot {
	now := time.Now().Unix()
	uptime := now - m.startedUnix
	if uptime < 1 {
		uptime = 1
	}
	reqs := m.businessRequests.Load()
	samples := m.copyLatencies()
	return metricsSnapshot{
		Status:               "ok",
		UptimeSec:            uptime,
		Requests:             reqs,
		QPS:                  float64(reqs) / float64(uptime),
		Errors5xx:            m.errors5xx.Load(),
		Unauthorized:         m.unauthorized.Load(),
		RateLimitRedisErrors: m.rateLimitRedisErrs.Load(),
		LatencyMs: latencySnapshot{
			Samples: len(samples),
			P50:     percentile(samples, 50),
			P95:     percentile(samples, 95),
			P99:     percentile(samples, 99),
		},
		SLO: sloHints{
			L1ReadP95Ms:  300,
			L1WriteP95Ms: 800,
			L1ErrorRate:  0.005,
			L2Max5xxRate: 0.01,
		},
	}
}

// recordLatency：recordLatency（见实现）。
func (m *Metrics) recordLatency(ms int64) {
	if ms < 0 {
		ms = 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latencies[m.idx] = ms
	m.idx = (m.idx + 1) % m.cap
	if m.idx == 0 {
		m.filled = true
	}
}

// copyLatencies：copyLatencies（见实现）。
func (m *Metrics) copyLatencies() []int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.cap
	if !m.filled {
		n = m.idx
	}
	out := make([]int64, n)
	copy(out, m.latencies[:n])
	return out
}

// percentile：percentile（见实现）。
func percentile(samples []int64, p int) int64 {
	if len(samples) == 0 {
		return 0
	}
	sorted := append([]int64(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	idx := (len(sorted) - 1) * p / 100
	return sorted[idx]
}

// metricsHandler：GET /metrics。Prometheus 默认配置直接抓就是文本；format=prometheus 强制文本；
// 其余客户端拿到 JSON 汇总。
func (s *Server) metricsHandler(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	forceText := c.Query("format") == "prometheus"
	if forceText || wantsPrometheusText(c.GetHeader("Accept")) {
		s.metrics.servePrometheus(c.Writer, c.Request)
		return
	}
	c.JSON(http.StatusOK, s.metrics.snapshot())
}
