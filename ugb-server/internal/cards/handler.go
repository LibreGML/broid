// Package cards — 卡牌对局骨架。
//
// 【Java对照】游戏 Service 骨架。
// 【路由】/api/ugb/cards
// 【入口】handler.go
// 【表】ugb_cards_game
// 【排查】按 Register 路由下钻。
package cards

import (
	"errors"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/cards/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cards/handler.go
// 搜: 卡牌 Register /api/ugb/cards AUTH_UNAUTHORIZED GAME_MIGRATED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/cards
// ERR: AUTH_UNAUTHORIZED GAME_MIGRATED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/cards。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/cards")
	group.Use(authMiddleware, minigame.RevisionMiddleware())
	// 冻结只读兼容一期（ADR 0007）：新局一律走 matchmaking + guandan。
	group.POST("/invite", migrated)
	group.GET("/:id", h.get)
	group.POST("/:id/accept", migrated)
	group.POST("/:id/play", h.play)
	group.POST("/:id/pass", h.pass)
	group.POST("/:id/resign", h.resign)
	group.POST("/:id/rematch", migrated)
}

// migrated：migrated（见实现）。
func migrated(c *gin.Context) {
	response.Error(c, http.StatusGone, "GAME_MIGRATED", "掼蛋已升级为四人 2v2 对局，请更新到最新版本后从匹配大厅进入")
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

// play：出牌/行动。
func (h handler) play(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		CardID string `json:"cardId"`
	}
	if err := securejson.Bind(c, &body); err != nil || body.CardID == "" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	game, err := h.service.Play(c.Request.Context(), me, id, body.CardID)
	if err != nil {
		h.writeErr(c, err)
		return
	}
	response.Data(c, http.StatusOK, game)
}

// pass：过牌。
func (h handler) pass(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	game, err := h.service.Pass(c.Request.Context(), me, id)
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
