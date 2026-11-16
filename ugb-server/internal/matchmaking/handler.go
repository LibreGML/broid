// Package matchmaking — 排队 / 组队 / 六位码私房（ADR 0007）。
//
// 【Java对照】MatchService；状态在 ugb_match_*。
// 【路由】/api/ugb/matchmaking
// 【入口】handler.go → service.go / party.go / room.go
// 【表】ugb_match_ticket / party / room / seat
// 【排查】匹配不上：Enqueue/ensureNotInGame；私房码 CreateRoom。掼蛋已接入，标枪预留。
package matchmaking

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/guandan"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/matchmaking/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/matchmaking/handler.go
// 搜: 匹配 排队 组队 私房 房间码 Enqueue CreateRoom Register /api/ugb/matchmaking AUTH_UNAUTHORIZED VALIDATION_FAILED
// API: /api/ugb/matchmaking
// ERR: AUTH_UNAUTHORIZED VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/matchmaking。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	g := router.Group("/api/ugb/matchmaking")
	g.Use(authMiddleware)
	g.POST("/queue", h.enqueue)
	g.DELETE("/queue", h.cancel)
	g.GET("/ticket", h.ticket)
	g.POST("/party", h.createParty)
	g.GET("/party/:id", h.getParty)
	g.POST("/party/:id/invite", h.inviteParty)
	g.POST("/party/:id/ready", h.readyParty)
	g.POST("/party/:id/leave", h.leaveParty)
	g.POST("/rooms", h.createRoom)
	g.GET("/rooms/:ref", h.getRoom)
	g.POST("/rooms/:ref/join", h.joinRoom)
	g.POST("/rooms/:ref/ready", h.readyRoom)
	g.POST("/rooms/:ref/start", h.startRoom)
	g.POST("/rooms/:ref/leave", h.leaveRoom)
}

// me：当前用户。
func (h handler) me(c *gin.Context) (int64, bool) {
	me, ok := h.currentUser(c)
	if !ok || me <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return 0, false
	}
	return me, true
}

// pathID：pathID（见实现）。
func (h handler) pathID(c *gin.Context, name, label string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", label+" ID 不合法")
		return 0, false
	}
	return id, true
}

func respond[T any](c *gin.Context, v *T, err error) {
	if err != nil {
		guandan.WriteError(c, err)
		return
	}
	response.Data(c, http.StatusOK, v)
}

// enqueue：入队。
func (h handler) enqueue(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	var body struct {
		GameType string `json:"gameType"`
		Mode     string `json:"mode"`
		PartyID  string `json:"partyId"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	var partyID int64
	if body.Mode == ModeParty {
		parsed, err := strconv.ParseInt(body.PartyID, 10, 64)
		if err != nil || parsed <= 0 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "组队匹配需要 partyId")
			return
		}
		partyID = parsed
	}
	v, err := h.service.Enqueue(c.Request.Context(), me, body.GameType, body.Mode, partyID)
	respond(c, v, err)
}

// cancel：取消。
func (h handler) cancel(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	v, err := h.service.Cancel(c.Request.Context(), me)
	respond(c, v, err)
}

// ticket：ticket（见实现）。
func (h handler) ticket(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	v, err := h.service.Ticket(c.Request.Context(), me)
	respond(c, v, err)
}

// createParty：创建派对/语聊房。
func (h handler) createParty(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	var body struct {
		GameType string `json:"gameType"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	v, err := h.service.CreateParty(c.Request.Context(), me, body.GameType)
	respond(c, v, err)
}

// getParty：获取派对/语聊房。
func (h handler) getParty(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "id", "队伍")
	if !ok {
		return
	}
	v, err := h.service.GetParty(c.Request.Context(), me, id)
	respond(c, v, err)
}

// inviteParty：邀请派对/语聊房。
func (h handler) inviteParty(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "id", "队伍")
	if !ok {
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
	peer, err := strconv.ParseInt(body.PeerUserID, 10, 64)
	if err != nil || peer <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "被邀请人不合法")
		return
	}
	var conv int64
	if body.ConversationID != "" {
		conv, err = strconv.ParseInt(body.ConversationID, 10, 64)
		if err != nil || conv < 0 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "会话 ID 不合法")
			return
		}
	}
	v, err := h.service.InviteParty(c.Request.Context(), me, id, peer, conv)
	respond(c, v, err)
}

// readyParty：就绪派对/语聊房。
func (h handler) readyParty(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "id", "队伍")
	if !ok {
		return
	}
	var body struct {
		Ready *bool `json:"ready"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	ready := body.Ready == nil || *body.Ready
	v, err := h.service.ReadyParty(c.Request.Context(), me, id, ready)
	respond(c, v, err)
}

// leaveParty：离开派对/语聊房。
func (h handler) leaveParty(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "id", "队伍")
	if !ok {
		return
	}
	v, err := h.service.LeaveParty(c.Request.Context(), me, id)
	respond(c, v, err)
}

// createRoom：创建房间。
func (h handler) createRoom(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	var body struct {
		GameType string `json:"gameType"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	v, err := h.service.CreateRoom(c.Request.Context(), me, body.GameType)
	respond(c, v, err)
}

// getRoom：获取房间。
func (h handler) getRoom(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "ref", "房间")
	if !ok {
		return
	}
	v, err := h.service.GetRoom(c.Request.Context(), me, id)
	respond(c, v, err)
}

// joinRoom：加入房间。
func (h handler) joinRoom(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	v, err := h.service.JoinRoom(c.Request.Context(), me, c.Param("ref"))
	respond(c, v, err)
}

// readyRoom：就绪房间。
func (h handler) readyRoom(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "ref", "房间")
	if !ok {
		return
	}
	var body struct {
		Ready *bool `json:"ready"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	ready := body.Ready == nil || *body.Ready
	v, err := h.service.ReadyRoom(c.Request.Context(), me, id, ready)
	respond(c, v, err)
}

// startRoom：启动房间。
func (h handler) startRoom(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "ref", "房间")
	if !ok {
		return
	}
	v, err := h.service.StartRoom(c.Request.Context(), me, id)
	respond(c, v, err)
}

// leaveRoom：离开房间。
func (h handler) leaveRoom(c *gin.Context) {
	me, ok := h.me(c)
	if !ok {
		return
	}
	id, ok := h.pathID(c, "ref", "房间")
	if !ok {
		return
	}
	v, err := h.service.LeaveRoom(c.Request.Context(), me, id)
	respond(c, v, err)
}
