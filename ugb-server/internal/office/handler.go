// Package office：办公/内部小工具类接口。
package office

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ service *Service }

// Register 把本域路由挂到 Router（类似注册 Controller 映射）。
func Register(router *gin.Engine, service *Service) {
	h := &handler{service: service}
	group := router.Group("/api/ugb/office")
	group.GET("/download-stats", h.stats)
	group.POST("/download-click", h.click)
}

func (h handler) stats(c *gin.Context) {
	out, err := h.service.Stats(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, out)
}

func (h handler) click(c *gin.Context) {
	out, err := h.service.RecordUniqueIPClick(c.Request.Context(), requestIP(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, out)
}

func requestIP(c *gin.Context) string {
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := strings.TrimSpace(c.GetHeader("X-Real-IP")); xri != "" {
		return xri
	}
	return c.ClientIP()
}
