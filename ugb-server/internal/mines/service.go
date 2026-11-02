package mines

import (
	"context"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

type CellView struct {
	Revealed bool `json:"revealed"`
	Mine     bool `json:"mine,omitempty"`
	Flagged  bool `json:"flagged,omitempty"`
	AdjMines int  `json:"adjMines"`
}

type GameView struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversationId"`
	HostUserID     string     `json:"hostUserId"`
	GuestUserID    string     `json:"guestUserId"`
	TurnUserID     string     `json:"turnUserId"`
	Status         string     `json:"status"`
	WinnerUserID   *string    `json:"winnerUserId"`
	Grid           []CellView `json:"grid"`
	MinesLeft      int        `json:"minesLeft"`
	MineTotal      int        `json:"mineTotal"`
	MyRole         string     `json:"myRole"`
	UpdatedAt      string     `json:"updatedAt"`
}

func viewOf(g *ugb.MinesGame, me int64, st gameState) GameView {
	var winner *string
	if g.WinnerUserID != nil {
		s := strconv.FormatInt(*g.WinnerUserID, 10)
		winner = &s
	}
	role := "NONE"
	switch me {
	case g.HostUserID:
		role = "HOST"
	case g.GuestUserID:
		role = "GUEST"
	}
	showMines := g.Status == "FINISHED" || g.Status == "DRAW"
	grid := make([]CellView, boardSize*boardSize)
	for i := 0; i < boardSize*boardSize; i++ {
		cell := st.Grid[i]
		cv := CellView{Revealed: cell.Revealed, Flagged: cell.Flagged && !cell.Revealed}
		if cell.Revealed && !cell.Mine {
			r, c := i/boardSize, i%boardSize
			cv.AdjMines = neighborMineCount(st.Grid, r, c)
		}
		if showMines && cell.Mine {
			cv.Mine = true
		} else if cell.Revealed && cell.Mine {
			cv.Mine = true
		}
		grid[i] = cv
	}
	left := mineCount - flagCount(st)
	return GameView{
		ID:             strconv.FormatInt(g.ID, 10),
		ConversationID: strconv.FormatInt(g.ConversationID, 10),
		HostUserID:     strconv.FormatInt(g.HostUserID, 10),
		GuestUserID:    strconv.FormatInt(g.GuestUserID, 10),
		TurnUserID:     strconv.FormatInt(g.TurnUserID, 10),
		Status:         g.Status,
		WinnerUserID:   winner,
		Grid:           grid,
		MinesLeft:      left,
		MineTotal:      mineCount,
		MyRole:         role,
		UpdatedAt:      g.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (s *Service) findActive(ctx context.Context, me, peer, conversationID int64) (*ugb.MinesGame, error) {
	var existing ugb.MinesGame
	err := s.db.WithContext(ctx).
		Where("conversation_id = ? AND status IN ?", conversationID, []string{"WAITING", "PLAYING"}).
		Where("(host_user_id = ? AND guest_user_id = ?) OR (host_user_id = ? AND guest_user_id = ?)", me, peer, peer, me).
		Order("id DESC").
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &existing, nil
}

func (s *Service) Invite(ctx context.Context, me, peer, conversationID int64) (*GameView, error) {
	if me <= 0 || peer <= 0 || me == peer {
		return nil, minigame.Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	if err := minigame.ValidateInviteParticipants(ctx, s.db, me, peer, conversationID); err != nil {
		return nil, err
	}
	if existing, err := s.findActive(ctx, me, peer, conversationID); err != nil {
		return nil, err
	} else if existing != nil {
		st := parseState(existing.StateJSON)
		v := viewOf(existing, me, st)
		return &v, nil
	}
	game := &ugb.MinesGame{
		ConversationID: conversationID,
		HostUserID:     me,
		GuestUserID:    peer,
		TurnUserID:     me,
		Status:         "WAITING",
		StateJSON:      marshalState(emptyState()),
	}
	if err := s.db.WithContext(ctx).Create(game).Error; err != nil {
		return nil, err
	}
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) getLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) acceptLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status == "WAITING" && me == game.GuestUserID {
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     "PLAYING",
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
		game.Status = "PLAYING"
	}
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) loadPlayingForAct(tx *gorm.DB, me, gameID int64, requireTurn bool) (*ugb.MinesGame, error) {
	var game ugb.MinesGame
	if err := tx.Where("id = ?", gameID).Take(&game).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		return nil, err
	}
	if me != game.HostUserID && me != game.GuestUserID {
		return nil, minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
	}
	if game.Status == "WAITING" {
		if me == game.HostUserID {
			game.Status = "PLAYING"
		} else {
			return nil, minigame.Failure(409, "GAME_NOT_READY", "对方尚未进入对局")
		}
	}
	if game.Status != "PLAYING" {
		return nil, minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	if requireTurn && game.TurnUserID != me {
		return nil, minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
	}
	return &game, nil
}

func (s *Service) applyRevealOutcome(tx *gorm.DB, game *ugb.MinesGame, me int64, res revealResult) (*GameView, error) {
	st := res.State
	updates := map[string]any{
		"state_json": marshalState(st),
		"status":     game.Status,
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if res.HitMine {
		game.Status = "FINISHED"
		winner := opponentUser(me, game.HostUserID, game.GuestUserID)
		game.WinnerUserID = &winner
		updates["status"] = "FINISHED"
		updates["winner_user_id"] = winner
	} else if res.Won {
		game.Status = "FINISHED"
		winner := me
		game.WinnerUserID = &winner
		updates["status"] = "FINISHED"
		updates["winner_user_id"] = me
	} else {
		game.TurnUserID = opponentUser(me, game.HostUserID, game.GuestUserID)
		updates["turn_user_id"] = game.TurnUserID
	}
	if err := tx.Model(&ugb.MinesGame{}).Where("id = ?", game.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) revealLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		game, err := s.loadPlayingForAct(tx, me, gameID, true)
		if err != nil {
			return err
		}
		st := parseState(game.StateJSON)
		res, ok := reveal(st, row, col)
		if !ok {
			return minigame.Failure(400, "INVALID_MOVE", "不能翻开这里（已翻开或已插旗）")
		}
		v, err := s.applyRevealOutcome(tx, game, me, res)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) flagLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 协同插旗：双方在 PLAYING 时可标，不占回合；不因插旗自动开局
		var game ugb.MinesGame
		if err := tx.Where("id = ?", gameID).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		if me != game.HostUserID && me != game.GuestUserID {
			return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		if game.Status == "WAITING" {
			return minigame.Failure(409, "GAME_NOT_READY", "对局尚未开始")
		}
		if game.Status != "PLAYING" {
			return minigame.Failure(409, "GAME_ENDED", "对局已结束")
		}
		st := parseState(game.StateJSON)
		next, ok := toggleFlag(st, row, col)
		if !ok {
			return minigame.Failure(400, "INVALID_MOVE", "这里不能插旗")
		}
		if err := tx.Model(&ugb.MinesGame{}).Where("id = ?", game.ID).Updates(map[string]any{
			"state_json": marshalState(next),
			"status":     game.Status,
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		v := viewOf(&game, me, next)
		out = &v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) chordLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		game, err := s.loadPlayingForAct(tx, me, gameID, true)
		if err != nil {
			return err
		}
		st := parseState(game.StateJSON)
		res, ok := chord(st, row, col)
		if !ok {
			return minigame.Failure(400, "INVALID_MOVE", "无法快速展开（旗数需等于数字）")
		}
		v, err := s.applyRevealOutcome(tx, game, me, res)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func opponentUser(me, host, guest int64) int64 {
	if me == host {
		return guest
	}
	return host
}

func (s *Service) resignLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" && game.Status != "WAITING" {
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st)
		return &v, nil
	}
	winner := opponentUser(me, game.HostUserID, game.GuestUserID)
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
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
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
	turn := old.GuestUserID
	if me == old.GuestUserID {
		turn = old.HostUserID
	}
	st := emptyState()
	if err := s.db.WithContext(ctx).Model(old).Updates(map[string]any{
		"turn_user_id":   turn,
		"status":         "PLAYING",
		"winner_user_id": nil,
		"state_json":     marshalState(st),
		"updated_at":     minigame.NextRevision(old.UpdatedAt),
		"version":        gorm.Expr("version + 1"),
	}).Error; err != nil {
		return nil, err
	}
	old.TurnUserID = turn
	old.Status = "PLAYING"
	old.WinnerUserID = nil
	old.StateJSON = marshalState(st)
	v := viewOf(old, me, st)
	return &v, nil
}

func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.MinesGame, error) {
	var game ugb.MinesGame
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
	return minigame.InviteText(minigame.Mines, gameID)
}

func (s *Service) Get(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.getLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.acceptLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Reveal(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.revealLocked(ctx, me, gameID, row, col)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Flag(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.flagLocked(ctx, me, gameID, row, col)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Chord(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.chordLocked(ctx, me, gameID, row, col)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.resignLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}
