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

const (
	// Online = client currently in foreground (RESUMED) and heartbeating.
	// Client heartbeat ≈20s, server TTL ≈45s (≈2× beat). Leave must clear Redis immediately;
	// TTL is only for kill / leave-failed safety — keep short so false-online dies fast.
	TTL = 45 * time.Second
	// Throttle MySQL lastActiveAt writes used for discovery ranking.
	dbBumpMin = 60 * time.Second
)
// Tracker stores per-user presence keys under the shared ugb Redis prefix.
// Tracker Redis 在线状态跟踪器（心跳/离开/查询；DB 兜底）。
type Tracker struct {
	rdb    redis.UniversalClient
	prefix string
	db     *gorm.DB
}
// New 构造 Tracker（Redis 不可用时降级 DB 查询）。
func New(rdb redis.UniversalClient, prefix string, db *gorm.DB) *Tracker {
	return &Tracker{rdb: rdb, prefix: prefix, db: db}
}

func (t *Tracker) key(userID int64) string {
	return t.prefix + "presence:user:" + strconv.FormatInt(userID, 10)
}

func (t *Tracker) bumpKey(userID int64) string {
	return t.prefix + "presence:bump:" + strconv.FormatInt(userID, 10)
}
// Heartbeat marks the user online for TTL and optionally bumps User.lastActiveAt.
// Heartbeat 记录用户心跳（刷新 TTL 窗口）。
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
// Leave clears presence immediately (app background / logout).
// Leave 用户主动离线（移除在线标记）。
func (t *Tracker) Leave(ctx context.Context, userID int64) error {
	if t == nil || t.rdb == nil || userID <= 0 {
		return nil
	}
	return t.rdb.Del(ctx, t.key(userID)).Err()
}
// Online reports whether the user currently has a live presence key.
// Online 单人在线查询。
func (t *Tracker) Online(ctx context.Context, userID int64) bool {
	if t == nil || t.rdb == nil || userID <= 0 {
		return false
	}
	n, err := t.rdb.Exists(ctx, t.key(userID)).Result()
	return err == nil && n > 0
}
// OnlineMany batch-checks presence for discover/chat lists.
// OnlineMany 批量在线查询（列表页一次取回）。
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
