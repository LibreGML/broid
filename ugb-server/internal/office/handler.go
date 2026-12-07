// Package office — 内部办公小接口。
//
// 【Java对照】内部工具 Controller。
// 【路由】/api/ugb/office
// 【入口】handler.go
// 【表】—
// 【排查】按 Register 路由下钻。
package office

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/office/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/office/handler.go
// 搜: 办公 内部 Register /api/ugb/office INTERNAL_ERROR INVALID_REQUEST contact
// API: /api/ugb/office
// ERR: INTERNAL_ERROR INVALID_REQUEST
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
	// 官网联系表单：公开提交，落表后由运营在后台/库里跟进；限流在 server.go 的 IP 限流里挂。
	group.POST("/contact", h.contact)
}

// contact：官网联系表单。
//
// 成功、失败、重复提交三种结果要能区分：前端据此分别提示「已提交」「稍后重试」
// 「已提交，请勿重复提交」，而不是一律显示成功。
func (h handler) contact(c *gin.Context) {
	var body struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	out, err := h.service.SubmitContact(c.Request.Context(), ContactInput{
		Name:     body.Name,
		Email:    body.Email,
		Subject:  body.Subject,
		Message:  body.Message,
		ClientIP: requestIP(c),
	})
	if errors.Is(err, ErrInvalidContact) {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, out)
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
