// Package sticker：聊天收藏表情。
package sticker

import (
	"errors"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 把本域路由挂到 Router（类似注册 Controller 映射）。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/stickers")
	group.Use(authMiddleware)
	group.GET("", h.list)
	group.POST("", h.add)
	group.DELETE("/:id", h.remove)
}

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
