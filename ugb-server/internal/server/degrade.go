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
