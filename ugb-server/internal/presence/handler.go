// Package presence — 在线心跳。
//
// 【Java对照】在线状态缓存（Redis TTL，DB 兜底）。
// 【路由】/api/ugb/presence
// 【入口】handler.go → presence.go
// 【表】Redis key + DB 兜底
// 【排查】显示离线：心跳 TTL；Redis 故障降级路径。
package presence

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/vip"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/presence/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/presence/handler.go
// 搜: 在线 心跳 离线 TTL Redis 降级 DB Register /api/ugb/presence PRESENCE_UNAVAILABLE
// API: /api/ugb/presence
// ERR: PRESENCE_UNAVAILABLE
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	tracker       *Tracker
	db            *gorm.DB
	authenticate  func(context.Context, string) (auth.Identity, error)
	onlinePrivacy func(context.Context, []int64) (map[int64]time.Time, error)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/presence。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, tracker *Tracker, db *gorm.DB, authMiddleware gin.HandlerFunc,
	authenticate func(context.Context, string) (auth.Identity, error),
) {
	if tracker == nil {
		return
	}
	h := &handler{tracker: tracker, db: db, authenticate: authenticate,
		onlinePrivacy: func(ctx context.Context, ids []int64) (map[int64]time.Time, error) {
			return vip.OnlineHiddenUntil(ctx, db, ids)
		},
	}
	g := router.Group("/api/ugb/presence")
	g.Use(authMiddleware)
	g.POST("/heartbeat", h.heartbeat)
	g.POST("/leave", h.leave)
	g.GET("", h.batch)
	g.GET("/stream", h.stream)
}

// heartbeat：心跳。
func (h handler) heartbeat(c *gin.Context) {
	me := auth.CurrentUser(c).ID
	if err := h.tracker.Heartbeat(c.Request.Context(), me); err != nil {
		response.Error(c, http.StatusServiceUnavailable, "PRESENCE_UNAVAILABLE", "在线状态暂不可用")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true, "ttlSec": int(TTL.Seconds())})
}

// leave：离开。
func (h handler) leave(c *gin.Context) {
	me := auth.CurrentUser(c).ID
	if err := h.tracker.Leave(c.Request.Context(), me); err != nil {
		response.Error(c, http.StatusServiceUnavailable, "PRESENCE_UNAVAILABLE", "在线状态暂不可用")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// batch：批量。
func (h handler) batch(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("ids"))
	if raw == "" {
		response.Data(c, http.StatusOK, gin.H{"items": []any{}})
		return
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		ids = append(ids, id)
		if len(ids) >= 100 {
			break
		}
	}
	onlineMap := h.tracker.OnlineMany(c.Request.Context(), ids)
	items := make([]gin.H, 0, len(ids))
	ctx := c.Request.Context()
	me := auth.CurrentUser(c).ID
	for _, id := range ids {
		rawOnline := onlineMap[id]
		appears := rawOnline
		if id != me {
			appears = vip.AppearsOnline(ctx, h.db, id, rawOnline)
		}
		items = append(items, gin.H{
			"id":     strconv.FormatInt(id, 10),
			"online": appears,
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}
