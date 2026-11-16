// Package fight：标枪/对战玩法预留。
package fight

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// Register 把本域路由挂到 Router（类似注册 Controller 映射）。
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

func removed(c *gin.Context) {
	response.Error(c, http.StatusGone, "GAME_REMOVED", "标枪对决已下线，请改用台球或其他玩法")
}
