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

type versionKey struct{}
type roundKey struct{}
// Updated-at is the compatible revision token for older game tables. New
// clients can send If-Match with the exact updatedAt from their last snapshot.
// RevisionMiddleware 读取请求头中的乐观锁 revision 存入上下文。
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
// WithGameLock holds one database row lock for the complete read/decide/write
// operation, including polling-driven timeout advancement and nested actions.
// WithGameLock 按对局行加锁执行（SELECT FOR UPDATE + revision 校验 + 参与者校验）。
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
// WithPairLock serializes Invite/Rematch for one pair (+ conversation) so
// SupersedeOpen+Create cannot race Accept or a second Invite into dual WAITING/PLAYING.
// Uses MySQL GET_LOCK (empty open-set) plus FOR UPDATE on all open rows for the pair.
// WithPairLock 锁定某组合在会话内的全部开放对局（防重复开局）。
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
// DATETIME(3) is the existing board-game revision column. Ensure strict
// monotonicity even when two commits occur within the same millisecond.
// NextRevision 生成下一个 revision 时间戳（保证严格递增）。
func NextRevision(previous time.Time) time.Time {
	now := time.Now().UTC().Truncate(time.Millisecond)
	if !now.After(previous) {
		return previous.Add(time.Millisecond)
	}
	return now
}
// RevisionFrom exposes the If-Match / X-Game-Revision value captured by
// RevisionMiddleware so newer game packages (guandan) can enforce it with
// their own row locks.
// RevisionFrom 取请求携带的 revision（中间件注入）。
func RevisionFrom(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(versionKey{}).(string)
	return value, ok && value != ""
}
