package fight

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// Register freezes 标枪对决: removed from 一起玩; historical invites must not enter.
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	_ = service
	_ = currentUser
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
