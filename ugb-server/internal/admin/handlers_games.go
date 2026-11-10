package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
)

func (h handler) listGameSessions(c *gin.Context) {
	limit := parseLimit(c, 30, 100)
	ctx := c.Request.Context()
	type sess struct {
		Kind      string    `json:"kind"`
		ID        int64     `json:"id"`
		Status    string    `json:"status"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	items := make([]sess, 0, limit*6)
	tables := []string{"ugb_gomoku_game", "ugb_littlego_game", "ugb_mines_game", "ugb_cards_game", "ugb_fight_game", "ugb_drawguess_game", "ugb_pool_game"}
	kinds := []string{"gomoku", "littlego", "mines", "cards", "fight", "drawguess", "pool"}
	for i, tbl := range tables {
		var rows []struct {
			ID        int64     `gorm:"column:id"`
			Status    string    `gorm:"column:status"`
			UpdatedAt time.Time `gorm:"column:updated_at"`
		}
		if err := h.svc.db.WithContext(ctx).Table(tbl).Select("id, status, updated_at").
			Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
			continue
		}
		for _, r := range rows {
			items = append(items, sess{Kind: kinds[i], ID: r.ID, Status: r.Status, UpdatedAt: r.UpdatedAt})
		}
	}
	if len(items) > limit*2 {
		items = items[:limit*2]
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

func (h handler) forceEndGame(c *gin.Context) {
	kind := strings.ToLower(c.Param("kind"))
	gid, err := parseInt64Param(c.Param("id"))
	if err != nil || gid <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效 ID")
		return
	}
	table := gameTable(kind)
	if table == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_KIND", "未知游戏类型")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Table(table).Where("id = ?", gid).
		Updates(map[string]any{"status": "FINISHED", "updated_at": time.Now().UTC()})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "对局不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

func gameTable(kind string) string {
	switch kind {
	case "gomoku":
		return "ugb_gomoku_game"
	case "littlego":
		return "ugb_littlego_game"
	case "mines":
		return "ugb_mines_game"
	case "cards":
		return "ugb_cards_game"
	case "fight":
		return "ugb_fight_game"
	case "drawguess":
		return "ugb_drawguess_game"
	case "pool":
		return "ugb_pool_game"
	default:
		return ""
	}
}

func parseInt64Param(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}
