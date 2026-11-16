// Package drawguess — 你画我猜。
//
// 【Java对照】双人小游戏 Service。
// 【路由】/api/ugb/drawguess
// 【入口】handler.go
// 【表】ugb_drawguess_game
// 【排查】词底私密字段勿下发给非参与者。
package drawguess

import (
	"errors"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/drawguess/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/drawguess/handler.go
// 搜: 你画我猜 画板 猜词 Register /api/ugb/drawguess AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/drawguess
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/drawguess。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/drawguess")
	group.Use(authMiddleware, minigame.RevisionMiddleware())
	group.POST("/invite", h.invite)
	group.GET("/:id", h.get)
	group.POST("/:id/accept", h.accept)
	group.POST("/:id/strokes", h.strokes)
	group.POST("/:id/confirm", h.confirm)
	group.POST("/:id/guess", h.guess)
	group.POST("/:id/judge", h.judge)
	group.POST("/:id/clear", h.clear)
	group.POST("/:id/resign", h.resign)
	group.POST("/:id/rematch", h.rematch)
	group.POST("/:id/leave", h.leave)
}

// invite：邀请。
func (h handler) invite(c *gin.Context) {
	me, ok := h.currentUser(c)
	if !ok || me <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body struct {
		PeerUserID     string `json:"peerUserId"`
		ConversationID string `json:"conversationId"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	peer, _ := strconv.ParseInt(body.PeerUserID, 10, 64)
	var conv int64
	if body.ConversationID != "" {
		parsed, parseErr := strconv.ParseInt(body.ConversationID, 10, 64)
		if parseErr != nil || parsed < 0 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
			return
		}
		conv = parsed
	}
	game, err := h.service.Invite(c.Request.Context(), me, peer, conv)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"game": game, "inviteText": InviteText(mustID(game.ID))})
}

// get：获取。
func (h handler) get(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	afterSeq, _ := strconv.Atoi(c.Query("afterSeq"))
	game, err := h.service.Get(c.Request.Context(), me, id, afterSeq)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// accept：接受。
func (h handler) accept(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Accept(c.Request.Context(), me, id)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// strokes：笔划。
func (h handler) strokes(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		Strokes []stroke `json:"strokes"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Strokes(c.Request.Context(), me, id, body.Strokes)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// confirm：confirm（见实现）。
func (h handler) confirm(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Confirm(c.Request.Context(), me, id)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// guess：猜。
func (h handler) guess(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Guess(c.Request.Context(), me, id, body.Text)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// judge：judge（见实现）。
func (h handler) judge(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		Correct bool `json:"correct"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Judge(c.Request.Context(), me, id, body.Correct)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// clear：清空。
func (h handler) clear(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Clear(c.Request.Context(), me, id)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// resign：认输。
func (h handler) resign(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Resign(c.Request.Context(), me, id)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// rematch：再来一局。
func (h handler) rematch(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Rematch(c.Request.Context(), me, id)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// leave：离开。
func (h handler) leave(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Leave(c.Request.Context(), me, id)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// meAndID：当前用户AndID。
func (h handler) meAndID(c *gin.Context) (int64, int64, bool) {
	me, ok := h.currentUser(c)
	if !ok || me <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return 0, 0, false
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "对局 ID 不合法")
		return 0, 0, false
	}
	return me, id, true
}

// writeErr：写入Err。
func (h handler) writeErr(c *gin.Context, err error) {
	var domain *minigame.Error
	if errors.As(err, &domain) {
		response.Error(c, domain.Status, domain.Code, domain.Message)
		return
	}
	response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
}

// mustID：mustID（见实现）。
func mustID(s string) int64 {
	id, _ := strconv.ParseInt(s, 10, 64)
	return id
}
