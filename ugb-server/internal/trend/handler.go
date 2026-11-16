// Package trend — 动态（帖子）赞评。
//
// 【Java对照】Feed/Post Service。
// 【路由】/api/ugb/trends
// 【入口】handler.go → comment_*.go
// 【表】ugb_trend / comment / like
// 【排查】删评：归属校验 + 计数；搜 DeleteComment。
package trend

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"

	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/trend/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/trend/handler.go
// 搜: 动态 帖子 评论 点赞 Register /api/ugb/trends AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/trends
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/trends。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/trends")
	group.Use(authMiddleware)
	group.GET("", h.feed)
	group.GET("/quota", h.quota)
	group.GET("/topics", h.topics)
	group.GET("/topic", h.topicFeed)
	group.GET("/topic-info", h.topicInfo)
	group.POST("", h.publish)
	group.GET("/:id", h.detail)
	group.DELETE("/:id", h.delete)
	group.POST("/:id/like", h.like)
	group.DELETE("/:id/like", h.unlike)
	group.GET("/:id/likers", h.likers)
	group.GET("/:id/comments", h.comments)
	group.POST("/:id/comments", h.comment)
	group.DELETE("/:id/comments/:commentId", h.deleteComment)
}

// identity：identity（见实现）。
func (h handler) identity(c *gin.Context) (int64, bool) {
	id, ok := h.currentUser(c)
	return id, ok && id > 0
}

// feed：feed（见实现）。
func (h handler) feed(c *gin.Context) {
	viewerID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 1 && parsed <= 50 {
			limit = parsed
		} else {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "limit 不合法")
			return
		}
	}
	var beforeID int64
	if raw := c.Query("beforeId"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			beforeID = parsed
		}
	}
	var authorID int64
	if raw := c.Query("userId"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			authorID = parsed
		} else {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "userId 不合法")
			return
		}
	}
	city := ""
	if authorID == 0 {
		city = c.Query("city")
	}
	items, err := h.service.Feed(c.Request.Context(), viewerID, beforeID, int64(limit), authorID, city)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// topics：话题。
func (h handler) topics(c *gin.Context) {
	if _, ok := h.identity(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Topics(c.Request.Context(), 20)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// topicFeed：话题Feed。
func (h handler) topicFeed(c *gin.Context) {
	viewerID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	topic := c.Query("name")
	if topic == "" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "话题名不能为空")
		return
	}
	var beforeID int64
	if raw := c.Query("beforeId"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			beforeID = parsed
		}
	}
	items, err := h.service.TopicFeed(c.Request.Context(), viewerID, topic, beforeID, 20, c.Query("sort") == "hot")
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// topicInfo：话题Info。
func (h handler) topicInfo(c *gin.Context) {
	if _, ok := h.identity(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	topic := c.Query("name")
	if topic == "" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "话题名不能为空")
		return
	}
	info, err := h.service.TopicInfo(c.Request.Context(), topic)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, info)
}

// quota：quota（见实现）。
func (h handler) quota(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	quota, err := h.service.Quota(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, quota)
}

// publish：publish（见实现）。
func (h handler) publish(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body struct {
		Content   string `json:"content"`
		MediaJSON string `json:"mediaJson"`
		City      string `json:"city"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		writeTrendError(c, errTrendText)
		return
	}
	item, err := h.service.Publish(c.Request.Context(), userID, body.Content, body.MediaJSON, body.City)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, item)
}

// parseTrendID：解析动态ID。
func (h handler) parseTrendID(c *gin.Context) (int64, bool) {
	raw := c.Param("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "动态 ID 不合法")
		return 0, false
	}
	return int64(id), true
}

// detail：detail（见实现）。
func (h handler) detail(c *gin.Context) {
	viewerID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	item, comments, err := h.service.Detail(c.Request.Context(), viewerID, trendID)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"trend": item, "comments": comments})
}

// delete：删除。
func (h handler) delete(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	if err := h.service.Delete(c.Request.Context(), userID, trendID); err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"deleted": true})
}

// like：点赞。
func (h handler) like(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	count, err := h.service.Like(c.Request.Context(), userID, trendID)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"liked": true, "likesCount": count})
}

// unlike：unlike（见实现）。
func (h handler) unlike(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	count, err := h.service.Unlike(c.Request.Context(), userID, trendID)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"liked": false, "likesCount": count})
}

// likers：likers（见实现）。
func (h handler) likers(c *gin.Context) {
	if _, ok := h.identity(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	items, err := h.service.Likers(c.Request.Context(), trendID, 40)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// comments：comments（见实现）。
func (h handler) comments(c *gin.Context) {
	if _, ok := h.identity(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	items, err := h.service.Comments(c.Request.Context(), trendID)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// comment：评论。
func (h handler) comment(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	var body struct {
		Content  string        `json:"content"`
		ParentID string        `json:"parentId"`
		Media    *CommentMedia `json:"media"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		writeTrendError(c, errComment)
		return
	}
	var parentID int64
	if raw := strings.TrimSpace(body.ParentID); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "parentId 不合法")
			return
		}
		parentID = parsed
	}
	item, err := h.service.CommentWithMedia(c.Request.Context(), userID, trendID, body.Content, parentID, body.Media)
	if err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, item)
}

// writeTrendError：写入动态错误。
func writeTrendError(c *gin.Context, err error) {
	var domain *serviceError
	if e, ok := err.(*serviceError); ok {
		domain = e
	} else {
		slog.Error("trend request failed", "error", err)
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Error(c, domain.status, domain.errorCode, domain.message)
}

// deleteComment：删除评论。
func (h handler) deleteComment(c *gin.Context) {
	actor, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	trendID, valid := h.parseTrendID(c)
	if !valid {
		return
	}
	commentID, err := strconv.ParseInt(c.Param("commentId"), 10, 64)
	if err != nil || commentID <= 0 {
		writeTrendError(c, errCommentAbsent)
		return
	}
	if err = h.service.DeleteComment(c.Request.Context(), actor, trendID, commentID); err != nil {
		writeTrendError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]bool{"deleted": true})
}
