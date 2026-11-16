package server

import (
	"net/http"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// 文件 ugb-server/internal/server/metrics.go — 本文件职责：metrics（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/metrics.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针 IncMySQLWait IncRedisError Metrics NewMetrics ObserveRequest
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Metrics 结构体：Metrics（见实现）。
type Metrics struct {
	startedUnix int64

	requests  atomic.Int64
	errors5xx atomic.Int64
	authFail  atomic.Int64
	redisErr  atomic.Int64
	mysqlWait atomic.Int64

	mu        sync.Mutex
	latencies []int64
	cap       int
	idx       int
	filled    bool
}

// NewMetrics 构造器（类似构造方法 / Bean 工厂）。
func NewMetrics() *Metrics {
	return &Metrics{
		startedUnix: time.Now().Unix(),
		latencies:   make([]int64, 2048),
		cap:         2048,
	}
}

// ObserveRequest：ObserveRequest（见实现）。
func (m *Metrics) ObserveRequest(status int, latencyMs int64) {
	if m == nil {
		return
	}
	m.requests.Add(1)
	if status >= 500 {
		m.errors5xx.Add(1)
	}
	if status == http.StatusUnauthorized {
		m.authFail.Add(1)
	}
	m.recordLatency(latencyMs)
}

// IncRedisError：IncRedis错误。
func (m *Metrics) IncRedisError() {
	if m != nil {
		m.redisErr.Add(1)
	}
}

// IncMySQLWait：IncMySQLWait（见实现）。
func (m *Metrics) IncMySQLWait() {
	if m != nil {
		m.mysqlWait.Add(1)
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

// latencySnapshot 结构体：latencySnapshot（见实现）。
type latencySnapshot struct {
	Samples int   `json:"samples"`
	P50     int64 `json:"p50"`
	P95     int64 `json:"p95"`
	P99     int64 `json:"p99"`
}

// sloHints 结构体：sloHints（见实现）。
type sloHints struct {
	L1ReadP95Ms  int64   `json:"l1ReadP95Ms"`
	L1WriteP95Ms int64   `json:"l1WriteP95Ms"`
	L1ErrorRate  float64 `json:"l1ErrorRate"`
	L2Max5xxRate float64 `json:"l2Max5xxRate"`
}

// metricsSnapshot 结构体：metricsSnapshot（见实现）。
type metricsSnapshot struct {
	Status      string          `json:"status"`
	UptimeSec   int64           `json:"uptimeSec"`
	Requests    int64           `json:"requests"`
	QPS         float64         `json:"qps"`
	Errors5xx   int64           `json:"errors5xx"`
	AuthFail    int64           `json:"authFail"`
	RedisErrors int64           `json:"redisErrors"`
	MySQLWait   int64           `json:"mysqlWait"`
	LatencyMs   latencySnapshot `json:"latencyMs"`
	SLO         sloHints        `json:"slo"`
}

// snapshot：snapshot（见实现）。
func (m *Metrics) snapshot() metricsSnapshot {
	now := time.Now().Unix()
	uptime := now - m.startedUnix
	if uptime < 1 {
		uptime = 1
	}
	reqs := m.requests.Load()
	samples := m.copyLatencies()
	return metricsSnapshot{
		Status:      "ok",
		UptimeSec:   uptime,
		Requests:    reqs,
		QPS:         float64(reqs) / float64(uptime),
		Errors5xx:   m.errors5xx.Load(),
		AuthFail:    m.authFail.Load(),
		RedisErrors: m.redisErr.Load(),
		MySQLWait:   m.mysqlWait.Load(),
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

// metricsHandler：metricsHandler（见实现）。
func (s *Server) metricsHandler(c *gin.Context) {
	format := c.Query("format")
	snap := s.metrics.snapshot()
	c.Header("Cache-Control", "no-store")
	if format == "prometheus" {
		c.Header("Content-Type", "text/plain; version=0.0.4")
		body := "" +
			"# HELP ugb_http_requests_total Total HTTP requests observed\n" +
			"# TYPE ugb_http_requests_total counter\n" +
			"ugb_http_requests_total " + strconv.FormatInt(snap.Requests, 10) + "\n" +
			"ugb_http_errors_5xx_total " + strconv.FormatInt(snap.Errors5xx, 10) + "\n" +
			"ugb_http_auth_fail_total " + strconv.FormatInt(snap.AuthFail, 10) + "\n" +
			"ugb_redis_errors_total " + strconv.FormatInt(snap.RedisErrors, 10) + "\n" +
			"ugb_http_latency_ms{quantile=\"0.5\"} " + strconv.FormatInt(snap.LatencyMs.P50, 10) + "\n" +
			"ugb_http_latency_ms{quantile=\"0.95\"} " + strconv.FormatInt(snap.LatencyMs.P95, 10) + "\n" +
			"ugb_http_latency_ms{quantile=\"0.99\"} " + strconv.FormatInt(snap.LatencyMs.P99, 10) + "\n"
		c.String(http.StatusOK, body)
		return
	}
	c.JSON(http.StatusOK, snap)
}
