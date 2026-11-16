// Package server：HTTP 引擎组装、中间件、限流、降级、指标。
// 对 Java：类似 WebMvcConfigurer + Filter 链 + Actuator 的一小撮。
// Go 对照 Java（读本仓库够用）：
//   package ≈ Java package；type Foo struct ≈ class Foo（值类型，*Foo 才像对象引用）。
//   func (s *Service) Bar(...) (T, error) ≈ 实例方法；error!=nil 即失败（不靠抛异常）。
//   context.Context ≈ 请求上下文（超时/取消），要一路往下传。
//   *gin.Context ≈ HttpServletRequest + Response；Handler ≈ @RestController。
//   Service ≈ @Service；结构体标签 json/gorm ≈ Jackson / JPA @Column。
package server

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// NonCriticalWriteDegrade optionally rejects selected high-volume non-critical writes
// during extreme stress windows. Default OFF in production.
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
