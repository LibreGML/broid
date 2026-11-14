package fight

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// Register keeps /api/ugb/fight routes as Gone stubs so old clients/deep-links
// get a stable 410 instead of 404. The gameplay engine was removed.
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
