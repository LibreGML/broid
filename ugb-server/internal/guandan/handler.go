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
// handler 掼蛋 HTTP 处理器。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}
// Register mounts /api/ugb/guandan/* (spec §5.2). All routes RequireAuth.
// Register 挂载 /api/ugb/guandan 路由（鉴权）。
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
// practice POST 练习场建局（人机）。
func (h handler) practice(c *gin.Context) {
	me, ok := h.currentUser(c)
	if !ok || me <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	h.write(c)(h.service.Practice(c.Request.Context(), me))
}
// get GET 对局视图。
func (h handler) get(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	// ?wait=<updatedAt>：长轮询，对局有变化立即返回，最多挂 MaxLongPoll。
	h.write(c)(h.service.GetWait(c.Request.Context(), me, id, c.Query("wait")))
}
// ready POST 就绪。
func (h handler) ready(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	h.write(c)(h.service.Ready(c.Request.Context(), me, id))
}
// play POST 出牌。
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
// pass POST 过牌。
func (h handler) pass(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	h.write(c)(h.service.Pass(c.Request.Context(), me, id))
}
// hosting: body {"on": true|false} — 一键托管 / 取消托管。
// hosting POST 托管开关。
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
// resign POST 逃跑判负。
func (h handler) resign(c *gin.Context) {
	me, id, ok := h.meAndID(c)
	if !ok {
		return
	}
	h.write(c)(h.service.Resign(c.Request.Context(), me, id))
}
// write 返回统一视图响应闭包。
func (h handler) write(c *gin.Context) func(*View, error) {
	return func(view *View, err error) {
		if err != nil {
			WriteError(c, err)
			return
		}
		response.Data(c, http.StatusOK, view)
	}
}
// meAndID 取当前用户与对局 ID。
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
// WriteError maps domain errors to the standard error envelope.
// WriteError 统一错误响应（导出供匹配服务复用）。
func WriteError(c *gin.Context, err error) {
	var domain *minigame.Error
	if errors.As(err, &domain) {
		response.Error(c, domain.Status, domain.Code, domain.Message)
		return
	}
	response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
}
