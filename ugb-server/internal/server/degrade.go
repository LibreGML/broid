// Package server — HTTP 引擎、中间件、限流、降级、指标。
//
// 【Java对照】WebMvcConfigurer + Filter 链 + 简易 Actuator。
// 【路由】（全局中间件，无单一业务前缀）
// 【入口】server 包内 degrade/metrics/security；由 cmd/server 组装。
// 【表】—
// 【排查】5xx 先看中间件/限流；指标在 metrics。
//
// Go 对照 Java（速查）：
//   package≈Java package；type Foo struct≈class Foo（值类型；*Foo 才像引用）。
//   (T, error) 双返回值：error!=nil 即失败（不抛业务异常）。
//   context.Context=请求上下文；*gin.Context≈Request+Response。
//   Handler≈@RestController；Service≈@Service；json/gorm 标签≈Jackson/JPA。
//   上手指南：ugb-server/docs/JAVA-ONBOARDING.md
package server

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/server/degrade.go — 本文件职责：degrade（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/degrade.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针 NonCriticalWriteDegrade /api/ugb/home/room-visit /api/ugb/social/fans/read /api/ugb/social/visitors/read /api/ugb/user-noti...
// API: /api/ugb/home/room-visit /api/ugb/social/fans/read /api/ugb/social/visitors/read /api/ugb/user-notices/read-all
// ERR: DEGRADED
// NonCriticalWriteDegrade：NonCriticalWriteDegrade：Non/Critical/写入/Degrade。
func NonCriticalWriteDegrade() gin.HandlerFunc {
	enabled := strings.EqualFold(strings.TrimSpace(os.Getenv("UGB_DEGRADE_NONCRITICAL_WRITES")), "true")
	paths := []string{
		"/api/ugb/social/visitors/read",
		"/api/ugb/social/fans/read",
		"/api/ugb/user-notices/read-all",
		"/api/ugb/home/room-visit",
	}
	return func(c *gin.Context) {
		if !enabled || c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		for _, prefix := range paths {
			if strings.HasPrefix(path, prefix) {
				response.Error(c, http.StatusServiceUnavailable, "DEGRADED", "高峰降级中，请稍后重试")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
