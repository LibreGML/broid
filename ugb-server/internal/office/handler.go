// Package office — 内部办公小接口。
//
// 【Java对照】内部工具 Controller。
// 【路由】/api/ugb/office
// 【入口】handler.go
// 【表】—
// 【排查】按 Register 路由下钻。
package office

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/office/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/office/handler.go
// 搜: 办公 内部 Register /api/ugb/office INTERNAL_ERROR
// API: /api/ugb/office
// ERR: INTERNAL_ERROR
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ service *Service }

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/office。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service) {
	h := &handler{service: service}
	group := router.Group("/api/ugb/office")
	group.GET("/download-stats", h.stats)
	group.POST("/download-click", h.click)
}

// stats：stats（见实现）。
func (h handler) stats(c *gin.Context) {
	out, err := h.service.Stats(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, out)
}

// click：click（见实现）。
func (h handler) click(c *gin.Context) {
	out, err := h.service.RecordUniqueIPClick(c.Request.Context(), requestIP(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, out)
}

// requestIP：requestIP（见实现）。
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
