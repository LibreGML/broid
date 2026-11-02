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

type dependencyStatus struct {
	Status string `json:"status"`
}

type readyData struct {
	Status       string                      `json:"status"`
	Dependencies map[string]dependencyStatus `json:"dependencies"`
}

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
