// Package guandan — 掼蛋对局与练习场。
//
// 【Java对照】GuandanService + 规则引擎。
// 【路由】/api/ugb/guandan
// 【入口】handler.go → 同包；规则 engine/
// 【表】ugb_guandan_game / ugb_guandan_player
// 【排查】出牌非法：engine 枚举；练习场 Practice / BotAct。
package guandan

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/guandan/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/handler.go
// 搜: 掼蛋 出牌 练习场 机器人 BotAct Practice guandan tick failed live hosting 托管 Register WriteError /api/ugb/guandan AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/guandan
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/guandan。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/guandan")
	group.Use(authMiddleware, minigame.RevisionMiddleware())
	// /practice must be registered before /:id or gin treats "practice" as an id.
	group.POST("/practice", h.practice)
	group.GET("/:id", h.get)
	group.POST("/:id/ready", h.ready)
	group.POST("/:id/play", h.play)
	group.POST("/:id/pass", h.pass)
	group.POST("/:id/resign", h.resign)
	group.POST("/:id/hosting", h.hosting)
}

// practice：练习场。
func (h handler) practice(c *gin.Context) {
	me, ok := h.currentUser(c)
	if !ok || me <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	h.write(c)(h.service.Practice(c.Request.Context(), me))
}

// get：获取。
func (h handler) get(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	// ?wait=<updatedAt>：长轮询，对局有变化立即返回，最多挂 MaxLongPoll。
	h.write(c)(h.service.GetWait(c.Request.Context(), me, id, c.Query("wait")))
}

// ready：就绪。
func (h handler) ready(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	h.write(c)(h.service.Ready(c.Request.Context(), me, id))
}

// play：出牌/行动。
func (h handler) play(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		CardIDs []string `json:"cardIds"`
	}
	if err := securejson.Bind(c, &body); err != nil || len(body.CardIDs) == 0 || len(body.CardIDs) > 10 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	h.write(c)(h.service.Play(c.Request.Context(), me, id, body.CardIDs))
}

// pass：过牌。
func (h handler) pass(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	h.write(c)(h.service.Pass(c.Request.Context(), me, id))
}

// hosting: body {"on": true|false} — 一键托管 / 取消托管。
// hosting：托管。
func (h handler) hosting(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	var body struct {
		On *bool `json:"on"`
	}
	if err := securejson.Bind(c, &body); err != nil || body.On == nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	h.write(c)(h.service.SetHosting(c.Request.Context(), me, id, *body.On))
}

// resign：认输。
func (h handler) resign(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	h.write(c)(h.service.Resign(c.Request.Context(), me, id))
}

// write：写入。
func (h handler) write(c *gin.Context) func(*View, error) {
	return func(view *View, err error) {
		if err != nil {
			WriteError(c, err)
			return
		}
		response.Data(c, http.StatusOK, view)
	}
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

// WriteError：写入错误。
func WriteError(c *gin.Context, err error) {
	var domain *minigame.Error
	if errors.As(err, &domain) {
		response.Error(c, domain.Status, domain.Code, domain.Message)
		return
	}
	response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
}
