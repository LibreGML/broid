package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
	mysqlstore "github.com/yougeban/ugb-server/internal/store/mysql"
	redisstore "github.com/yougeban/ugb-server/internal/store/redis"
)

// 文件 ugb-server/internal/server/ready.go — 本文件职责：就绪（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/ready.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针 SERVICE_UNAVAILABLE
// API: （本文件无直接路由字符串）
// ERR: SERVICE_UNAVAILABLE
// dependencyStatus 结构体：dependency状态。
type dependencyStatus struct {
	Status string `json:"status"`
}

// readyData 结构体：就绪Data。
type readyData struct {
	Status       string                      `json:"status"`
	Dependencies map[string]dependencyStatus `json:"dependencies"`
}

// ready：就绪。
func (s *Server) ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	mysqlStatus, mysqlReady := checkDependency(ctx, s.mysql, mysqlstore.ErrUnconfigured)
	redisStatus, redisReady := checkDependency(ctx, s.redis, redisstore.ErrUnconfigured)
	ready := mysqlReady && redisReady
	data := readyData{
		Status: map[bool]string{true: "ready", false: "not_ready"}[ready],
		Dependencies: map[string]dependencyStatus{
			"mysql": {Status: mysqlStatus},
			"redis": {Status: redisStatus},
		},
	}
	if !ready {
		response.Error(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "服务依赖尚未就绪",
			response.ErrorDetail{Field: "mysql", Reason: mysqlStatus},
			response.ErrorDetail{Field: "redis", Reason: redisStatus})
		return
	}
	response.Data(c, http.StatusOK, data)
}

// checkDependency：检查Dependency。
func checkDependency(ctx context.Context, dependency HealthChecker, unconfigured error) (string, bool) {
	if dependency == nil {
		return "unconfigured", false
	}
	err := dependency.Health(ctx)
	if err == nil {
		return "connected", true
	}
	if errors.Is(err, unconfigured) {
		return "unconfigured", false
	}
	return "unavailable", false
}
