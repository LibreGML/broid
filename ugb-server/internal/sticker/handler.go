// Package sticker — 聊天收藏表情。
//
// 【Java对照】StickerService。
// 【路由】/api/ugb/stickers
// 【入口】handler.go
// 【表】ugb_chat_sticker
// 【排查】重复收藏：url_hash 去重。
package sticker

import (
	"errors"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/sticker/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/sticker/handler.go
// 搜: 表情 收藏 Register /api/ugb/stickers AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/stickers
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/stickers。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/stickers")
	group.Use(authMiddleware)
	group.GET("", h.list)
	// 内置表情：平台预置资源，免审核、只带 id/url（客户端不再先上传再收藏）。
	group.GET("/builtin", h.builtin)
	group.POST("", h.add)
	group.DELETE("/:id", h.remove)
}

// list：列出。
func (h handler) list(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.List(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// add：添加。
func (h handler) add(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	item, err := h.service.Add(c.Request.Context(), userID, body.URL)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, item)
}

// remove：移除。
func (h handler) remove(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "表情 ID 不合法")
		return
	}
	if err := h.service.Delete(c.Request.Context(), userID, id); err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// builtin：内置表情列表。
func (h handler) builtin(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Builtin(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}
