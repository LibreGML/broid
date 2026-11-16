// Package pool — 台球对局。
//
// 【Java对照】双人小游戏 Service。
// 【路由】/api/ugb/pool
// 【入口】handler.go
// 【表】ugb_pool_game
// 【排查】结算快照与击球帧不同步时对 revision。
package pool

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/pool/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/pool/handler.go
// 搜: 台球 Register /api/ugb/pool AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/pool
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/pool。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/pool")
	group.Use(authMiddleware, minigame.RevisionMiddleware())
	group.POST("/invite", h.invite)
	group.GET("/:id", h.get)
	group.POST("/:id/accept", h.accept)
	group.POST("/:id/aim", h.aim)
	group.POST("/:id/strike", h.strike)
	group.POST("/:id/frame", h.frame)
	group.POST("/:id/shot", h.shot)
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
	game, err := h.service.Get(c.Request.Context(), me, id)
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

// aim：瞄准。
func (h handler) aim(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		AimDx        float64 `json:"aimDx"`
		AimDy        float64 `json:"aimDy"`
		AimOffsetDeg float64 `json:"aimOffsetDeg"`
		Power        float64 `json:"power"`
		SpinX        float64 `json:"spinX"`
		SpinY        float64 `json:"spinY"`
		Placing      bool    `json:"placing"`
		CueNx        float64 `json:"cueNx"`
		CueNy        float64 `json:"cueNy"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Aim(c.Request.Context(), me, id, AimInput{
		AimDx: body.AimDx, AimDy: body.AimDy, AimOffsetDeg: body.AimOffsetDeg,
		Power: body.Power, SpinX: body.SpinX, SpinY: body.SpinY,
		Placing: body.Placing, CueNx: body.CueNx, CueNy: body.CueNy,
	})
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// strike：击打。
func (h handler) strike(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		AimDx        float64 `json:"aimDx"`
		AimDy        float64 `json:"aimDy"`
		AimOffsetDeg float64 `json:"aimOffsetDeg"`
		Power        float64 `json:"power"`
		SpinX        float64 `json:"spinX"`
		SpinY        float64 `json:"spinY"`
		StateJSON    string  `json:"stateJson"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Strike(c.Request.Context(), me, id, body.AimDx, body.AimDy, body.AimOffsetDeg, body.Power, body.SpinX, body.SpinY, body.StateJSON)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// frame：帧。
func (h handler) frame(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		StateJSON string `json:"stateJson"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Frame(c.Request.Context(), me, id, body.StateJSON)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// shot：击球。
func (h handler) shot(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		AimDeg    float64 `json:"aimDeg"`
		Power     float64 `json:"power"`
		SpinX     float64 `json:"spinX"`
		SpinY     float64 `json:"spinY"`
		StateJSON string  `json:"stateJson"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Shot(c.Request.Context(), me, id, body.AimDeg, body.Power, body.SpinX, body.SpinY, body.StateJSON)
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
