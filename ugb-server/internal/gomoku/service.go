package gomoku

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// Keep the public gomoku error name while sharing permission errors with all games.
type Error = minigame.Error

func failure(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

type GameView struct {
	ID             string   `json:"id"`
	ConversationID string   `json:"conversationId"`
	BlackUserID    string   `json:"blackUserId"`
	WhiteUserID    string   `json:"whiteUserId"`
	Board          []string `json:"board"`
	TurnUserID     string   `json:"turnUserId"`
	Status         string   `json:"status"`
	WinnerUserID   *string  `json:"winnerUserId"`
	LastRow        int      `json:"lastRow"`
	LastCol        int      `json:"lastCol"`
	MoveCount      int      `json:"moveCount"`
	MyColor        string   `json:"myColor"`
	UpdatedAt      string   `json:"updatedAt"`
}

func viewOf(g *ugb.GomokuGame, me int64) GameView {
	var winner *string
	if g.WinnerUserID != nil {
		s := strconv.FormatInt(*g.WinnerUserID, 10)
		winner = &s
	}
	color := "NONE"
	switch me {
	case g.BlackUserID:
		color = "BLACK"
	case g.WhiteUserID:
		color = "WHITE"
	}
	return GameView{
		ID:             strconv.FormatInt(g.ID, 10),
		ConversationID: strconv.FormatInt(g.ConversationID, 10),
		BlackUserID:    strconv.FormatInt(g.BlackUserID, 10),
		WhiteUserID:    strconv.FormatInt(g.WhiteUserID, 10),
		Board:          boardRows(g.Board),
		TurnUserID:     strconv.FormatInt(g.TurnUserID, 10),
		Status:         g.Status,
		WinnerUserID:   winner,
		LastRow:        g.LastRow,
		LastCol:        g.LastCol,
		MoveCount:      g.MoveCount,
		MyColor:        color,
		UpdatedAt:      g.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (s *Service) Invite(ctx context.Context, me, peer, conversationID int64) (*GameView, error) {
	if me <= 0 || peer <= 0 || me == peer {
		return nil, failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	if err := minigame.ValidateInviteParticipants(ctx, s.db, me, peer, conversationID); err != nil {
		return nil, err
	}
	game := &ugb.GomokuGame{
		ConversationID: conversationID,
		BlackUserID:    me,
		WhiteUserID:    peer,
		Board:          emptyBoard(),
		TurnUserID:     me,
		Status:         "WAITING",
		LastRow:        -1,
		LastCol:        -1,
	}
	if err := s.db.WithContext(ctx).Create(game).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me)
	return &v, nil
}

func (s *Service) getLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	v := viewOf(game, me)
	return &v, nil
}

func (s *Service) acceptLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "WAITING" {
		v := viewOf(game, me)
		return &v, nil
	}
	if me != game.WhiteUserID && me != game.BlackUserID {
		return nil, failure(404, "GAME_NOT_FOUND", "对局不存在")
	}
	// 白方点进即开局；黑方（邀请方）进入也允许停留在等待。
	if me == game.WhiteUserID {
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     "PLAYING",
			"updated_at": minigame.NextRevision(game.UpdatedAt),
		}).Error; err != nil {
			return nil, err
		}
		game.Status = "PLAYING"
	}
	v := viewOf(game, me)
	return &v, nil
}

func (s *Service) moveLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var game ugb.GomokuGame
		if err := tx.Where("id = ?", gameID).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		if me != game.BlackUserID && me != game.WhiteUserID {
			return failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		if game.Status == "WAITING" {
			// 首步前若白方尚未 accept，黑方落子时自动开局（邀请方先手）
			if me != game.BlackUserID {
				return failure(409, "GAME_NOT_READY", "对方尚未进入对局")
			}
			game.Status = "PLAYING"
		}
		if game.Status != "PLAYING" {
			return failure(409, "GAME_ENDED", "对局已结束")
		}
		if game.TurnUserID != me {
			return failure(409, "NOT_YOUR_TURN", "还没轮到你")
		}
		stone := stoneFor(me, game.BlackUserID, game.WhiteUserID)
		next, ok := place(game.Board, row, col, stone)
		if !ok {
			return failure(400, "INVALID_MOVE", "不能落在这里")
		}
		game.Board = next
		game.LastRow = row
		game.LastCol = col
		game.MoveCount++
		updates := map[string]any{
			"board":      game.Board,
			"last_row":   row,
			"last_col":   col,
			"move_count": game.MoveCount,
			"status":     game.Status,
			"updated_at": minigame.NextRevision(game.UpdatedAt),
		}
		if wins(game.Board, row, col, stone) {
			game.Status = "FINISHED"
			wid := me
			game.WinnerUserID = &wid
			updates["status"] = "FINISHED"
			updates["winner_user_id"] = me
			updates["turn_user_id"] = me
		} else if isFull(game.Board) {
			game.Status = "DRAW"
			updates["status"] = "DRAW"
			updates["winner_user_id"] = nil
		} else {
			if me == game.BlackUserID {
				game.TurnUserID = game.WhiteUserID
			} else {
				game.TurnUserID = game.BlackUserID
			}
			updates["turn_user_id"] = game.TurnUserID
		}
		if err := tx.Model(&ugb.GomokuGame{}).Where("id = ?", game.ID).Updates(updates).Error; err != nil {
			return err
		}
		v := viewOf(&game, me)
		out = &v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) resignLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" && game.Status != "WAITING" {
		v := viewOf(game, me)
		return &v, nil
	}
	var winner int64
	if me == game.BlackUserID {
		winner = game.WhiteUserID
	} else {
		winner = game.BlackUserID
	}
	game.Status = "FINISHED"
	game.WinnerUserID = &winner
	if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
		"status":         "FINISHED",
		"winner_user_id": winner,
		"updated_at":     minigame.NextRevision(game.UpdatedAt),
	}).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me)
	return &v, nil
}

func (s *Service) rematchLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	old, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if old.Status != "FINISHED" && old.Status != "DRAW" {
		return nil, failure(409, "GAME_ACTIVE", "当前对局尚未结束")
	}
	// 同局重置并换边，双方继续轮询同一 gameId。
	black, white := old.WhiteUserID, old.BlackUserID
	if err := s.db.WithContext(ctx).Model(old).Select(
		"black_user_id", "white_user_id", "board", "turn_user_id", "status",
		"winner_user_id", "last_row", "last_col", "move_count", "updated_at",
	).Updates(map[string]any{
		"black_user_id":  black,
		"white_user_id":  white,
		"board":          emptyBoard(),
		"turn_user_id":   black,
		"status":         "PLAYING",
		"winner_user_id": nil,
		"last_row":       -1,
		"last_col":       -1,
		"move_count":     0,
		"updated_at":     minigame.NextRevision(old.UpdatedAt),
	}).Error; err != nil {
		return nil, err
	}
	old.BlackUserID = black
	old.WhiteUserID = white
	old.Board = emptyBoard()
	old.TurnUserID = black
	old.Status = "PLAYING"
	old.WinnerUserID = nil
	old.LastRow = -1
	old.LastCol = -1
	old.MoveCount = 0
	v := viewOf(old, me)
	return &v, nil
}

func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.GomokuGame, error) {
	var game ugb.GomokuGame
	if err := s.db.WithContext(ctx).Where("id = ?", gameID).Take(&game).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		return nil, err
	}
	if me != game.BlackUserID && me != game.WhiteUserID {
		return nil, failure(404, "GAME_NOT_FOUND", "对局不存在")
	}
	return &game, nil
}

func InviteText(gameID int64) string {
	return minigame.InviteText(minigame.Gomoku, gameID)
}

func ParseGameID(content string) (int64, bool) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ugb_gomoku:") {
			id, err := strconv.ParseInt(strings.TrimPrefix(line, "ugb_gomoku:"), 10, 64)
			if err == nil && id > 0 {
				return id, true
			}
		}
	}
	return 0, false
}

func (s *Service) Get(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_gomoku_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.getLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_gomoku_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_gomoku_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.acceptLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_gomoku_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Move(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_gomoku_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.moveLocked(ctx, me, gameID, row, col)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_gomoku_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_gomoku_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.resignLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_gomoku_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_gomoku_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_gomoku_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}
