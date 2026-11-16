// Package fight — 标枪/对战预留。
//
// 【Java对照】预留 Controller。
// 【路由】/api/ugb/fight
// 【入口】handler.go
// 【表】ugb_fight_game
// 【排查】未开放玩法；匹配侧 FIGHT 预留。
package fight

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/fight/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/fight/handler.go
// 搜: 标枪 对战 Register /api/ugb/fight GAME_REMOVED
// API: /api/ugb/fight
// ERR: GAME_REMOVED
// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/fight。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	group := router.Group("/api/ugb/fight")
	group.Use(authMiddleware, minigame.RevisionMiddleware())
	group.POST("/invite", removed)
	group.GET("/:id", removed)
	group.POST("/:id/accept", removed)
	group.POST("/:id/throw", removed)
	group.POST("/:id/lock", removed)
	group.POST("/:id/resign", removed)
	group.POST("/:id/rematch", removed)
	group.POST("/:id/leave", removed)
}

// removed：removed（见实现）。
func removed(c *gin.Context) {
	response.Error(c, http.StatusGone, "GAME_REMOVED", "标枪对决已下线，请改用台球或其他玩法")
}
