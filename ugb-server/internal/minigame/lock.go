package minigame

import (
	"context"
	"encoding/json"
	"errors"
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

// DATETIME(3) is the existing board-game revision column. Ensure strict
// monotonicity even when two commits occur within the same millisecond.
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
func RevisionFrom(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(versionKey{}).(string)
	return value, ok && value != ""
}
