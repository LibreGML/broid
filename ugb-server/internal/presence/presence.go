// Package presence tracks real-time app foreground presence via Redis TTL.
// Online means the client recently sent heartbeat while the process was in foreground —
// not "sent a message recently" and not a stale User.lastActiveAt alone.
package presence

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/presence/presence.go — 本文件职责：presence（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/presence/presence.go
// 搜: 在线 心跳 离线 TTL Redis 降级 DB Heartbeat Leave New Online OnlineMany Tracker
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	// Online = client currently in foreground (RESUMED) and heartbeating.
	// Client heartbeat ≈20s, server TTL ≈45s (≈2× beat). Leave must clear Redis immediately;
	// TTL is only for kill / leave-failed safety — keep short so false-online dies fast.
	TTL = 45 * time.Second
	// Throttle MySQL lastActiveAt writes used for discovery ranking.
	dbBumpMin = 60 * time.Second
)

// Tracker 结构体：Tracker（见实现）。
type Tracker struct {
	rdb    redis.UniversalClient
	prefix string
	db     *gorm.DB
}

// New 构造本包服务实例（类似构造方法）。
func New(rdb redis.UniversalClient, prefix string, db *gorm.DB) *Tracker {
	return &Tracker{rdb: rdb, prefix: prefix, db: db}
}

// key：key（见实现）。
func (t *Tracker) key(userID int64) string {
	return t.prefix + "presence:user:" + strconv.FormatInt(userID, 10)
}

// bumpKey：bumpKey（见实现）。
func (t *Tracker) bumpKey(userID int64) string {
	return t.prefix + "presence:bump:" + strconv.FormatInt(userID, 10)
}

// Heartbeat：心跳。
func (t *Tracker) Heartbeat(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return nil
	}
	if t == nil || t.rdb == nil {
		return t.bumpLastActive(ctx, userID)
	}
	if err := t.rdb.Set(ctx, t.key(userID), "1", TTL).Err(); err != nil {
		_ = t.bumpLastActive(ctx, userID)
		return err
	}
	ok, err := t.rdb.SetNX(ctx, t.bumpKey(userID), "1", dbBumpMin).Result()
	if err != nil || !ok {
		return nil
	}
	return t.bumpLastActive(ctx, userID)
}

// Leave：离开。
func (t *Tracker) Leave(ctx context.Context, userID int64) error {
	if t == nil || t.rdb == nil || userID <= 0 {
		return nil
	}
	return t.rdb.Del(ctx, t.key(userID)).Err()
}

// Online：在线。
func (t *Tracker) Online(ctx context.Context, userID int64) bool {
	if t == nil || t.rdb == nil || userID <= 0 {
		return false
	}
	n, err := t.rdb.Exists(ctx, t.key(userID)).Result()
	return err == nil && n > 0
}

// OnlineMany：在线Many。
func (t *Tracker) OnlineMany(ctx context.Context, ids []int64) map[int64]bool {
	out := make(map[int64]bool, len(ids))
	if t == nil || t.rdb == nil || len(ids) == 0 {
		return out
	}
	pipe := t.rdb.Pipeline()
	cmds := make([]*redis.IntCmd, len(ids))
	for i, id := range ids {
		if id <= 0 {
			continue
		}
		cmds[i] = pipe.Exists(ctx, t.key(id))
	}
	_, _ = pipe.Exec(ctx)
	for i, id := range ids {
		if id <= 0 || cmds[i] == nil {
			continue
		}
		n, err := cmds[i].Result()
		out[id] = err == nil && n > 0
	}
	return out
}

// bumpLastActive：bumpLastActive（见实现）。
func (t *Tracker) bumpLastActive(ctx context.Context, userID int64) error {
	if t == nil || t.db == nil || userID <= 0 {
		return nil
	}
	now := time.Now().UTC()
	return t.db.WithContext(ctx).Exec(
		"UPDATE `User` SET `lastActiveAt` = ? WHERE `id` = ?",
		now, userID,
	).Error
}
