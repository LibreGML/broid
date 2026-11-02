package littlego

import (
	"context"
	"errors"
	"math/rand/v2"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

type GameView struct {
	ID             string   `json:"id"`
	ConversationID string   `json:"conversationId"`
	HostUserID     string   `json:"hostUserId"`
	GuestUserID    string   `json:"guestUserId"`
	BlackUserID    string   `json:"blackUserId"`
	WhiteUserID    string   `json:"whiteUserId"`
	Board          []string `json:"board"`
	TurnUserID     string   `json:"turnUserId"`
	BlackCaptures  int      `json:"blackCaptures"`
	WhiteCaptures  int      `json:"whiteCaptures"`
	KoRow          int      `json:"koRow"`
	KoCol          int      `json:"koCol"`
	Status         string   `json:"status"`
	WinnerUserID   *string  `json:"winnerUserId"`
	LastRow        int      `json:"lastRow"`
	LastCol        int      `json:"lastCol"`
	MoveCount      int      `json:"moveCount"`
	MyColor        string   `json:"myColor"`
	UpdatedAt      string   `json:"updatedAt"`
}

func viewOf(g *ugb.LittleGoGame, me int64) GameView {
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
		HostUserID:     strconv.FormatInt(g.HostUserID, 10),
		GuestUserID:    strconv.FormatInt(g.GuestUserID, 10),
		BlackUserID:    strconv.FormatInt(g.BlackUserID, 10),
		WhiteUserID:    strconv.FormatInt(g.WhiteUserID, 10),
		Board:          boardRows(g.Board),
		TurnUserID:     strconv.FormatInt(g.TurnUserID, 10),
		BlackCaptures:  g.BlackCaptures,
		WhiteCaptures:  g.WhiteCaptures,
		KoRow:          g.KoRow,
		KoCol:          g.KoCol,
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
		return nil, minigame.Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	if err := minigame.ValidateInviteParticipants(ctx, s.db, me, peer, conversationID); err != nil {
		return nil, err
	}
	var existing ugb.LittleGoGame
	err := s.db.WithContext(ctx).
		Where("conversation_id = ? AND status IN ?", conversationID, []string{"WAITING", "PLAYING"}).
		Where("(host_user_id = ? AND guest_user_id = ?) OR (host_user_id = ? AND guest_user_id = ?)", me, peer, peer, me).
		Order("id DESC").
		First(&existing).Error
	if err == nil {
		v := viewOf(&existing, me)
		return &v, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	black, white := me, peer
	if rand.IntN(2) == 0 {
		black, white = peer, me
	}
	game := &ugb.LittleGoGame{
		ConversationID: conversationID,
		HostUserID:     me,
		GuestUserID:    peer,
		BlackUserID:    black,
		WhiteUserID:    white,
		Board:          openingBoard(),
		TurnUserID:     black,
		Status:         "WAITING",
		KoRow:          -1,
		KoCol:          -1,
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
	if me == game.GuestUserID {
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     "PLAYING",
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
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
		var game ugb.LittleGoGame
		if err := tx.Where("id = ?", gameID).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		if me != game.BlackUserID && me != game.WhiteUserID {
			return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		if game.Status == "WAITING" {
			if me != game.BlackUserID {
				return minigame.Failure(409, "GAME_NOT_READY", "对方尚未进入对局")
			}
			game.Status = "PLAYING"
		}
		if game.Status != "PLAYING" {
			return minigame.Failure(409, "GAME_ENDED", "对局已结束")
		}
		if game.TurnUserID != me {
			return minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
		}
		stone := stoneFor(me, game.BlackUserID, game.WhiteUserID)
		res, ok := applyMove(game.Board, row, col, stone, game.KoRow, game.KoCol, game.BlackCaptures, game.WhiteCaptures)
		if !ok {
			msg := "不能落在这里"
			switch res.Reason {
			case "occupied":
				msg = "该点已有棋子"
			case "ko":
				msg = "打劫禁着，请先在别处落子"
			case "suicide":
				msg = "禁着点（自杀），不能落子"
			}
			return minigame.Failure(400, "INVALID_MOVE", msg)
		}
		game.Board = res.Board
		game.BlackCaptures = res.BlackCaptures
		game.WhiteCaptures = res.WhiteCaptures
		game.KoRow = res.KoRow
		game.KoCol = res.KoCol
		game.LastRow = row
		game.LastCol = col
		game.MoveCount++
		updates := map[string]any{
			"board":          game.Board,
			"black_captures": game.BlackCaptures,
			"white_captures": game.WhiteCaptures,
			"ko_row":         game.KoRow,
			"ko_col":         game.KoCol,
			"last_row":       row,
			"last_col":       col,
			"move_count":     game.MoveCount,
			"status":         game.Status,
			"updated_at":     minigame.NextRevision(game.UpdatedAt),
			"version":        gorm.Expr("version + 1"),
		}
		var winner int64
		if stone == cellBlack && game.BlackCaptures >= captureWin {
			game.Status = "FINISHED"
			winner = game.BlackUserID
		} else if stone == cellWhite && game.WhiteCaptures >= captureWin {
			game.Status = "FINISHED"
			winner = game.WhiteUserID
		}
		if game.Status == "FINISHED" {
			game.WinnerUserID = &winner
			updates["status"] = "FINISHED"
			updates["winner_user_id"] = winner
			updates["turn_user_id"] = me
			game.TurnUserID = me
		} else {
			if me == game.BlackUserID {
				game.TurnUserID = game.WhiteUserID
			} else {
				game.TurnUserID = game.BlackUserID
			}
			updates["turn_user_id"] = game.TurnUserID
		}
		if err := tx.Model(&ugb.LittleGoGame{}).Where("id = ?", game.ID).Updates(updates).Error; err != nil {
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
		"version":        gorm.Expr("version + 1"),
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
		return nil, minigame.Failure(409, "GAME_ACTIVE", "当前对局尚未结束")
	}
	black, white := old.WhiteUserID, old.BlackUserID
	if err := s.db.WithContext(ctx).Model(old).Updates(map[string]any{
		"black_user_id":  black,
		"white_user_id":  white,
		"board":          openingBoard(),
		"turn_user_id":   black,
		"status":         "PLAYING",
		"winner_user_id": nil,
		"black_captures": 0,
		"white_captures": 0,
		"ko_row":         -1,
		"ko_col":         -1,
		"last_row":       -1,
		"last_col":       -1,
		"move_count":     0,
		"updated_at":     minigame.NextRevision(old.UpdatedAt),
		"version":        gorm.Expr("version + 1"),
	}).Error; err != nil {
		return nil, err
	}
	old.BlackUserID = black
	old.WhiteUserID = white
	old.Board = openingBoard()
	old.TurnUserID = black
	old.Status = "PLAYING"
	old.WinnerUserID = nil
	old.BlackCaptures = 0
	old.WhiteCaptures = 0
	old.KoRow = -1
	old.KoCol = -1
	old.LastRow = -1
	old.LastCol = -1
	old.MoveCount = 0
	v := viewOf(old, me)
	return &v, nil
}

func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.LittleGoGame, error) {
	var game ugb.LittleGoGame
	if err := s.db.WithContext(ctx).Where("id = ?", gameID).Take(&game).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		return nil, err
	}
	if me != game.HostUserID && me != game.GuestUserID {
		return nil, minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
	}
	return &game, nil
}

func InviteText(gameID int64) string {
	return minigame.InviteText(minigame.LittleGo, gameID)
}

func (s *Service) Get(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_littlego_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.getLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_littlego_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_littlego_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.acceptLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_littlego_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Move(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_littlego_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.moveLocked(ctx, me, gameID, row, col)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_littlego_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_littlego_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.resignLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_littlego_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_littlego_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_littlego_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}
