package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/redis/go-redis/v9"

	_ "github.com/go-sql-driver/mysql"
)

// labels：写断言用的标签集合，参数成对出现：labels("method", "GET", "route", "/ready")。
func labels(pairs ...string) map[string]string {
	out := map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		out[pairs[i]] = pairs[i+1]
	}
	return out
}

// prometheusFamilies：按 Prometheus 抓取时的 Accept 头请求 handler，用官方文本解析器解析输出。
// 解析失败说明输出不是合法的 Prometheus 文本。
func prometheusFamilies(t *testing.T, handler http.Handler) map[string]*dto.MetricFamily {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	req.Header.Set("Accept", "text/plain;version=0.0.4")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, body: %s", recorder.Code, recorder.Body.String())
	}
	// 用 Legacy 校验方案解析：顺带断言所有指标名都是传统合法字符，只认传统命名的工具也能读。
	parser := expfmt.NewTextParser(model.LegacyValidation)
	families, err := parser.TextToMetricFamilies(recorder.Body)
	if err != nil {
		t.Fatalf("exposition is not valid Prometheus text: %v", err)
	}
	return families
}

// counterValue：取指标里标签完全匹配的那一条计数；找不到返回 -1。
func counterValue(family *dto.MetricFamily, want map[string]string) float64 {
	if family == nil {
		return -1
	}
	for _, metric := range family.Metric {
		if len(metric.Label) != len(want) {
			continue
		}
		matched := true
		for _, pair := range metric.Label {
			value, ok := want[pair.GetName()]
			if !ok || value != pair.GetValue() {
				matched = false
				break
			}
		}
		if matched {
			return metric.GetCounter().GetValue()
		}
	}
	return -1
}

// gaugeValue：读无标签 Gauge 的当前值；找不到或带标签返回 -1。
func gaugeValue(family *dto.MetricFamily) float64 {
	if family == nil || len(family.Metric) != 1 {
		return -1
	}
	return family.Metric[0].GetGauge().GetValue()
}

// sumByLabel：把某个标签取值等于 value 的所有序列加起来，其余标签不限。
func sumByLabel(family *dto.MetricFamily, name, value string) float64 {
	var total float64
	for _, metric := range family.Metric {
		for _, pair := range metric.Label {
			if pair.GetName() == name && pair.GetValue() == value {
				total += metric.GetCounter().GetValue()
				break
			}
		}
	}
	return total
}

func newTestRouter(t *testing.T, register func(router *gin.Engine)) *gin.Engine {
	t.Helper()
	app := New(slog.New(slog.NewJSONHandler(io.Discard, nil)), healthStub{}, healthStub{})
	router := app.Router()
	register(router)
	return router
}

func serveRequest(router http.Handler, method, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func histogramHasUpperBound(family *dto.MetricFamily, bound float64) bool {
	for _, metric := range family.Metric {
		for _, bucket := range metric.GetHistogram().GetBucket() {
			if bucket.GetUpperBound() == bound {
				return true
			}
		}
	}
	return false
}

func TestMetricsExpositionIsStandardPrometheusText(t *testing.T) {
	router := newTestRouter(t, func(router *gin.Engine) {
		router.GET("/api/ugb/trends", func(c *gin.Context) { c.Status(http.StatusOK) })
		router.GET("/api/ugb/boom", func(c *gin.Context) { c.Status(http.StatusInternalServerError) })
	})
	serveRequest(router, http.MethodGet, "/api/ugb/trends")
	serveRequest(router, http.MethodGet, "/api/ugb/trends")
	serveRequest(router, http.MethodGet, "/api/ugb/boom")
	// 任意方法名不能进标签，否则标签基数由调用方决定。
	serveRequest(router, "PROPFIND", "/api/ugb/trends")
	serveRequest(router, "PROPFIND", "/api/ugb/other")
	// 原始路径不能进标签：未匹配的路径只记 /<unmatched>。
	serveRequest(router, http.MethodGet, "/no-such-private-path")
	serveRequest(router, http.MethodGet, "/ready")

	families := prometheusFamilies(t, router)

	requests := families["ugb_http_requests_total"]
	if requests.GetType() != dto.MetricType_COUNTER {
		t.Fatalf("ugb_http_requests_total type = %s, want COUNTER", requests.GetType())
	}
	for _, tc := range []struct {
		labels map[string]string
		want   float64
	}{
		{labels("method", "GET", "route", "/api/ugb/trends", "status", "200"), 2},
		{labels("method", "GET", "route", "/api/ugb/boom", "status", "500"), 1},
		{labels("method", "GET", "route", "/<unmatched>", "status", "404"), 1},
		{labels("method", "GET", "route", "/ready", "status", "200"), 1},
	} {
		if got := counterValue(requests, tc.labels); got != tc.want {
			t.Errorf("ugb_http_requests_total%v = %v, want %v", tc.labels, got, tc.want)
		}
	}
	if got := sumByLabel(requests, "method", "OTHER"); got != 2 {
		t.Errorf("requests with method=OTHER = %v, want 2", got)
	}
	if got := sumByLabel(requests, "method", "PROPFIND"); got != 0 {
		t.Errorf("raw method name leaked into labels: %v", got)
	}
	for _, family := range families {
		for _, metric := range family.Metric {
			for _, pair := range metric.Label {
				if strings.Contains(pair.GetValue(), "no-such-private-path") {
					t.Errorf("raw request path leaked into %s{%s}", family.GetName(), pair.GetName())
				}
			}
		}
	}

	duration := families["ugb_http_request_duration_seconds"]
	if duration.GetType() != dto.MetricType_HISTOGRAM {
		t.Fatalf("ugb_http_request_duration_seconds type = %s, want HISTOGRAM", duration.GetType())
	}
	if !histogramHasUpperBound(duration, 0.3) || !histogramHasUpperBound(duration, 0.8) {
		t.Error("latency histogram is missing the 0.3s / 0.8s SLO bucket boundaries")
	}
	if families["go_goroutines"] == nil {
		t.Error("Go runtime metrics are not exported")
	}
}

func TestMetricsNegotiateFormatFromAcceptHeader(t *testing.T) {
	router := newTestRouter(t, func(router *gin.Engine) {
		router.GET("/api/ugb/trends", func(c *gin.Context) { c.Status(http.StatusOK) })
	})
	serveRequest(router, http.MethodGet, "/api/ugb/trends")

	cases := []struct {
		name     string
		accept   string
		query    string
		wantType string
	}{
		{
			name:     "prometheus-text",
			accept:   "text/plain;version=0.0.4",
			wantType: "text/plain",
		},
		{
			// 客户端库默认不开启 OpenMetrics，Prometheus 发来它的 Accept 头时也回 text 0.0.4，Prometheus 照常能读。
			name:     "prometheus-real-accept-header",
			accept:   "application/openmetrics-text; version=1.0.0,application/openmetrics-text;version=0.0.1,text/plain;version=0.0.4;q=0.5,*/*;q=0.1",
			wantType: "text/plain",
		},
		{
			name:     "force-with-query",
			accept:   "*/*",
			query:    "?format=prometheus",
			wantType: "text/plain",
		},
		{
			name:     "curl-default",
			accept:   "*/*",
			wantType: "application/json",
		},
		{
			name:     "no-accept-header",
			wantType: "application/json",
		},
		{
			name:     "browser",
			accept:   "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			wantType: "application/json",
		},
		{
			name:     "text-plain-without-version-is-not-prometheus",
			accept:   "application/json, text/plain, */*",
			wantType: "application/json",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/metrics"+tc.query, nil)
			if tc.accept != "" {
				req.Header.Set("Accept", tc.accept)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			contentType := recorder.Header().Get("Content-Type")
			if !strings.HasPrefix(contentType, tc.wantType) {
				t.Fatalf("Content-Type = %q, want prefix %q", contentType, tc.wantType)
			}
			body := recorder.Body.String()
			if tc.wantType == "application/json" {
				if !strings.Contains(body, `"uptimeSec"`) {
					t.Fatalf("JSON snapshot missing: %s", body)
				}
				return
			}
			if !strings.Contains(body, "# TYPE ugb_http_requests_total counter") {
				t.Fatalf("Prometheus text missing: %s", body)
			}
		})
	}
}

func TestMetricsJSONCountsBusinessRequestsOnly(t *testing.T) {
	router := newTestRouter(t, func(router *gin.Engine) {
		router.GET("/api/ugb/trends", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })
		router.GET("/api/ugb/boom", func(c *gin.Context) { c.Status(http.StatusInternalServerError) })
	})
	// 探活和指标端点自身不计入 JSON 汇总。
	serveRequest(router, http.MethodGet, "/ready")
	serveRequest(router, http.MethodGet, "/metrics")
	serveRequest(router, http.MethodGet, "/api/ugb/trends")
	serveRequest(router, http.MethodGet, "/api/ugb/trends")
	serveRequest(router, http.MethodGet, "/api/ugb/boom")

	recorder := serveRequest(router, http.MethodGet, "/metrics")
	body := recorder.Body.String()
	for _, retired := range []string{"authFail", "redisErrors", "mysqlWait", "ugb_http_latency_ms"} {
		if strings.Contains(body, retired) {
			t.Errorf("JSON snapshot still exposes retired field %q: %s", retired, body)
		}
	}
	var snapshot metricsSnapshot
	if err := json.Unmarshal(recorder.Body.Bytes(), &snapshot); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if snapshot.Requests != 3 || snapshot.Unauthorized != 2 || snapshot.Errors5xx != 1 {
		t.Fatalf("unexpected snapshot counters: %+v", snapshot)
	}
	if snapshot.LatencyMs.Samples != 3 {
		t.Fatalf("latency samples = %d, want 3", snapshot.LatencyMs.Samples)
	}
}

func TestMetricsCountPanicsAndInFlight(t *testing.T) {
	app := New(slog.New(slog.NewJSONHandler(io.Discard, nil)), healthStub{}, healthStub{})
	router := app.Router()
	var inFlightDuring float64
	router.GET("/api/ugb/slow", func(c *gin.Context) {
		inFlightDuring = testutil.ToFloat64(app.Metrics().inFlight)
	})
	router.GET("/api/ugb/panic", func(c *gin.Context) { panic("boom-secret") })

	serveRequest(router, http.MethodGet, "/api/ugb/slow")
	if inFlightDuring != 1 {
		t.Fatalf("requests in flight during handler = %v, want 1", inFlightDuring)
	}
	if got := testutil.ToFloat64(app.Metrics().inFlight); got != 0 {
		t.Fatalf("requests in flight after handler = %v, want 0", got)
	}

	recorder := serveRequest(router, http.MethodGet, "/api/ugb/panic")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("panic status = %d, want 500", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "boom-secret") {
		t.Error("panic value leaked into the response body")
	}
	families := prometheusFamilies(t, router)
	panics := counterValue(families["ugb_http_panics_total"], labels("route", "/api/ugb/panic"))
	if panics != 1 {
		t.Errorf("ugb_http_panics_total = %v, want 1", panics)
	}
	asError := counterValue(
		families["ugb_http_requests_total"],
		labels("method", "GET", "route", "/api/ugb/panic", "status", "500"),
	)
	if asError != 1 {
		t.Errorf("panicking request not counted as 500: %v", asError)
	}
}

func TestRedisRateLimitCountsOutcomes(t *testing.T) {
	mini := miniredis.RunT(t)
	// 关掉重试：Redis 停掉后请求要立刻失败，而不是先退避几次。
	client := redis.NewClient(&redis.Options{Addr: mini.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })
	metrics := NewMetrics()
	router := gin.New()
	router.Use(NewRedisIPRateLimit(client, "test", 1, time.Minute, metrics).Middleware("/api/auth"))
	router.GET("/api/auth/ping", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	// 第三次请求前停掉 Redis：限流器 fail open，这次记为 redis_error。
	statuses := []int{
		serveRequest(router, http.MethodGet, "/api/auth/ping").Code,
		serveRequest(router, http.MethodGet, "/api/auth/ping").Code,
	}
	mini.Close()
	statuses = append(statuses, serveRequest(router, http.MethodGet, "/api/auth/ping").Code)
	want := []int{http.StatusNoContent, http.StatusTooManyRequests, http.StatusNoContent}
	for i := range want {
		if statuses[i] != want[i] {
			t.Fatalf("request %d status = %d, want %d", i+1, statuses[i], want[i])
		}
	}

	families := prometheusFamilies(t, http.HandlerFunc(metrics.servePrometheus))
	outcomes := families["ugb_http_rate_limit_total"]
	for outcome, want := range map[string]float64{
		rateLimitAllowed:    1,
		rateLimitLimited:    1,
		rateLimitRedisError: 1,
	} {
		if got := counterValue(outcomes, labels("scope", "/api/auth", "outcome", outcome)); got != want {
			t.Errorf("ugb_http_rate_limit_total{outcome=%s} = %v, want %v", outcome, got, want)
		}
	}
	if got := metrics.snapshot().RateLimitRedisErrors; got != 1 {
		t.Errorf("snapshot RateLimitRedisErrors = %d, want 1", got)
	}
}

func TestMetricsExposePoolStatsPerInstance(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Fatalf("ping miniredis: %v", err)
	}
	// sql.Open 不建连接，这里只验证连接池指标已注册。
	db, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:1)/db")
	if err != nil {
		t.Fatalf("open sql handle: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// 反复构造不应 panic：registry 是每个实例独立的，不碰全局默认 registry。
	for range 2 {
		app := NewWithOptions(
			slog.New(slog.NewJSONHandler(io.Discard, nil)),
			healthStub{},
			healthStub{},
			Options{MySQLDB: db, RedisClient: client},
		)
		families := prometheusFamilies(t, app.Router())
		for _, name := range []string{
			"ugb_mysql_pool_max_open_connections",
			"ugb_mysql_pool_open_connections",
			"ugb_mysql_pool_in_use_connections",
			"ugb_mysql_pool_idle_connections",
			"ugb_mysql_pool_wait_count_total",
			"ugb_mysql_pool_wait_duration_seconds_total",
			"ugb_redis_pool_open_connections",
			"ugb_redis_pool_idle_connections",
			"ugb_redis_pool_hits_total",
			"ugb_redis_pool_misses_total",
			"ugb_redis_pool_timeouts_total",
		} {
			if families[name] == nil {
				t.Errorf("pool metric %s is not exported", name)
			}
		}
		if got := gaugeValue(families["ugb_redis_pool_open_connections"]); got != 1 {
			t.Errorf("ugb_redis_pool_open_connections = %v, want 1 after one ping", got)
		}
	}
}
