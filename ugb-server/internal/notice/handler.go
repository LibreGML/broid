// notice HTTP surface: published notice list + personal system feed.
package notice

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ service *Service }

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc) {
	h := &handler{service: service}
	group := router.Group("/api/ugb")
	group.Use(authMiddleware)
	group.GET("/notice/list", h.list)
	group.GET("/notice/system-feed", h.systemFeed)
	group.GET("/user-notices/unread-count", h.unreadCount)
	group.POST("/user-notices/read-all", h.readAll)
}

func (h handler) list(c *gin.Context) {
	page, limit, ok := parsePageLimit(c)
	if !ok {
		return
	}
	noticeType := c.Query("noticeType")
	list, err := h.service.List(c.Request.Context(), page, limit, noticeType)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, list)
}

func (h handler) systemFeed(c *gin.Context) {
	page, limit, ok := parsePageLimit(c)
	if !ok {
		return
	}
	userID := auth.CurrentUser(c).ID
	list, err := h.service.SystemFeed(c.Request.Context(), userID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, list)
}

func (h handler) unreadCount(c *gin.Context) {
	userID := auth.CurrentUser(c).ID
	out, err := h.service.UnreadCount(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, out)
}

func (h handler) readAll(c *gin.Context) {
	userID := auth.CurrentUser(c).ID
	if err := h.service.ReadAll(c.Request.Context(), userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

func parsePageLimit(c *gin.Context) (page, limit int, ok bool) {
	page = 1
	if raw := c.Query("page"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, errInvalidPage.Code, errInvalidPage.Message)
			return 0, 0, false
		}
		page = parsed
	}
	limit = 20
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 50 {
			response.Error(c, http.StatusBadRequest, errInvalidPage.Code, errInvalidPage.Message)
			return 0, 0, false
		}
		limit = parsed
	}
	return page, limit, true
}
