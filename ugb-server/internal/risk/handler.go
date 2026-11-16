package risk

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/request"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// Report deliberately has no free-form device identifiers, paths or logs.
// Client observations are advisory and never authorize an account or asset action.
type Report struct {
	Version          int  `json:"version"`
	Debuggable       bool `json:"debuggable"`
	DebuggerAttached bool `json:"debuggerAttached"`
	TestKeys         bool `json:"testKeys"`
}

// Handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type Handler struct {
	Mode   string
	Logger *slog.Logger
	Allow  func(context.Context, int64) (bool, error)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/security/risk。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, requireAuth gin.HandlerFunc, client redis.UniversalClient, prefix, mode string, logger *slog.Logger) {
	h := Handler{Mode: mode, Logger: logger, Allow: func(ctx context.Context, userID int64) (bool, error) {
		return client.SetNX(ctx, prefix+"risk:report:"+strconv.FormatInt(userID, 10), "1", time.Minute).Result()
	}}
	router.POST("/api/ugb/security/risk", requireAuth, h.Handle)
}

// Handle 风控上报：按 mode 记录或拦截。
func (h Handler) Handle(c *gin.Context) {
	if h.Mode == "off" {
		response.Data(c, http.StatusAccepted, gin.H{"accepted": false, "mode": "off"})
		return
	}
	allowed, err := h.Allow(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		response.Error(c, 503, "RISK_UNAVAILABLE", "风险上报暂不可用")
		return
	}
	if !allowed {
		c.Header("Retry-After", "60")
		response.Error(c, 429, "RATE_LIMITED", "请稍后再上报")
		return
	}
	var report Report
	if request.DecodeJSON(c, &report, 1024) != nil || report.Version != 1 {
		response.Error(c, 400, "VALIDATION_ERROR", "风险报告格式不正确")
		return
	}
	// Only bounded booleans and a server trace ID reach the log. No raw body,
	// user identifier, token or hardware fingerprint is retained.
	h.Logger.Info("client risk observation", "requestId", response.RequestID(c),
		"debuggable", report.Debuggable, "debuggerAttached", report.DebuggerAttached, "testKeys", report.TestKeys)
	// limit only adds the abuse package's short cooldown after repeated,
	// independently server-confirmed budget violations. These client booleans
	// never establish that state or restrict normal actions.
	response.Data(c, http.StatusAccepted, gin.H{"accepted": true, "mode": h.Mode})
}
