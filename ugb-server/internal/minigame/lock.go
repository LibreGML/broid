package minigame

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文件 ugb-server/internal/minigame/lock.go — 行锁/分布式锁相关。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/minigame/lock.go
// 搜: 小游戏 行锁 revision WithGameLock 乐观锁 冲突 GAME_BUSY GAME_SUPERSEDED GAME_EXPIRED GET_LOCK 参与者校验 NextRevision RevisionFrom RevisionMiddleware GAME_NOT_FOUND GAME_VERSION_CONFLICT VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: GAME_BUSY GAME_NOT_FOUND GAME_VERSION_CONFLICT VALIDATION_FAILED
// versionKey 结构体：versionKey（见实现）。
type versionKey struct{}
// roundKey 结构体：回合Key。
type roundKey struct{}

// RevisionMiddleware 把请求头里的 revision 放进上下文（乐观锁）。
func RevisionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		value := c.GetHeader("X-Game-Revision")
		if value == "" {
			value = c.GetHeader("If-Match")
		}
		if value != "" {
			if _, err := time.Parse(time.RFC3339Nano, value); err != nil {
				c.AbortWithStatusJSON(400, gin.H{"code": "INVALID_VERSION", "message": "对局版本不正确"})
				return
			}
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), versionKey{}, value))
		}
		if value := c.GetHeader("X-Game-Round"); value != "" {
			round, err := strconv.Atoi(value)
			if err != nil || round < 1 || round > 10000 {
				c.AbortWithStatusJSON(400, gin.H{"code": "INVALID_VERSION", "message": "对局轮次不正确"})
				return
			}
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), roundKey{}, round))
		}
		c.Next()
	}
}

// WithGameLock 锁对局行：SELECT FOR UPDATE + revision + 必须是参与者。
func WithGameLock[T any](ctx context.Context, db *gorm.DB, table string, id, actor int64, checkRevision bool, fn func(*gorm.DB) (*T, error)) (*T, error) {
	switch table {
	case "ugb_gomoku_game", "ugb_littlego_game", "ugb_mines_game", "ugb_cards_game", "ugb_fight_game", "ugb_drawguess_game", "ugb_pool_game":
	default:
		return nil, errors.New("unsupported game table")
	}
	var out *T
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ID        int64
			UpdatedAt time.Time
			StateJSON string
		}
		q := tx.Table(table).Select("id,updated_at").Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", id)
		if table == "ugb_gomoku_game" || table == "ugb_littlego_game" {
			q = q.Where("black_user_id=? OR white_user_id=?", actor, actor)
		} else {
			q = q.Where("host_user_id=? OR guest_user_id=?", actor, actor)
		}
		if table == "ugb_fight_game" || table == "ugb_drawguess_game" {
			q = q.Select("id,updated_at,state_json")
		}
		if err := q.Take(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return Failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		if expected, ok := ctx.Value(roundKey{}).(int); checkRevision && ok {
			var state struct {
				Round int `json:"round"`
			}
			if json.Unmarshal([]byte(row.StateJSON), &state) != nil || state.Round != expected {
				return Failure(409, "GAME_VERSION_CONFLICT", "本轮已结束，请刷新对局")
			}
		}
		if expected, ok := ctx.Value(versionKey{}).(string); checkRevision && ok {
			revision, err := time.Parse(time.RFC3339Nano, expected)
			if err != nil || !row.UpdatedAt.Equal(revision) {
				return Failure(409, "GAME_VERSION_CONFLICT", "对局已更新，请刷新后重试")
			}
		}
		var err error
		out, err = fn(tx)
		return err
	})
	return out, err
}

// WithPairLock 锁住该对手组合的开放对局，防止重复开局。
func WithPairLock[T any](ctx context.Context, db *gorm.DB, table string, layout PairLayout, me, peer, conversationID int64, fn func(*gorm.DB) (*T, error)) (*T, error) {
	switch table {
	case "ugb_gomoku_game", "ugb_littlego_game", "ugb_mines_game", "ugb_cards_game", "ugb_fight_game", "ugb_drawguess_game", "ugb_pool_game":
	default:
		return nil, errors.New("unsupported game table")
	}
	if me <= 0 || peer <= 0 || me == peer {
		return nil, Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	lo, hi := me, peer
	if lo > hi {
		lo, hi = hi, lo
	}
	lockName := fmt.Sprintf("ugb_dual:%s:%d:%d:%d", table, lo, hi, conversationID)
	if len(lockName) > 64 {
		lockName = lockName[:64]
	}
	var out *T
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var got int
		if err := tx.Raw("SELECT GET_LOCK(?, 10)", lockName).Scan(&got).Error; err != nil {
			return err
		}
		if got != 1 {
			return Failure(409, "GAME_BUSY", "对局正忙，请稍后重试")
		}
		defer func() {
			_ = tx.Exec("SELECT RELEASE_LOCK(?)", lockName).Error
		}()
		q := tx.Table(table).Select("id").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("status IN ?", []string{StatusWaiting, StatusPlaying}).
			Where("(("+layout.HostCol+" = ? AND "+layout.GuestCol+" = ?) OR ("+layout.HostCol+" = ? AND "+layout.GuestCol+" = ?))", me, peer, peer, me)
		if conversationID > 0 {
			q = q.Where("conversation_id = ?", conversationID)
		}
		var ids []int64
		if err := q.Find(&ids).Error; err != nil {
			return err
		}
		var err error
		out, err = fn(tx)
		return err
	})
	return out, err
}

// NextRevision：Next乐观锁版本。
func NextRevision(previous time.Time) time.Time {
	now := time.Now().UTC().Truncate(time.Millisecond)
	if !now.After(previous) {
		return previous.Add(time.Millisecond)
	}
	return now
}

// RevisionFrom：乐观锁版本From。
func RevisionFrom(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(versionKey{}).(string)
	return value, ok && value != ""
}
