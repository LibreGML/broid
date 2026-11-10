package pool

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

type GameView struct {
	ID             string  `json:"id"`
	ConversationID string  `json:"conversationId"`
	HostUserID     string  `json:"hostUserId"`
	GuestUserID    string  `json:"guestUserId"`
	TurnUserID     string  `json:"turnUserId"`
	Status         string  `json:"status"`
	WinnerUserID   *string `json:"winnerUserId"`
	MySeat         int     `json:"mySeat"`
	CanShoot       bool    `json:"canShoot"`
	StateJSON      string  `json:"stateJson"`
	UpdatedAt      string  `json:"updatedAt"`
}

func viewOf(g *ugb.PoolGame, me int64, st gameState) GameView {
	var winner *string
	if g.WinnerUserID != nil {
		s := strconv.FormatInt(*g.WinnerUserID, 10)
		winner = &s
	}
	mySeat := 0
	if me == g.GuestUserID {
		mySeat = 1
	}
	tableJSON := ""
	if st.Table != nil {
		if b, err := json.Marshal(st.Table); err == nil {
			tableJSON = string(b)
		}
	}
	return GameView{
		ID:             strconv.FormatInt(g.ID, 10),
		ConversationID: strconv.FormatInt(g.ConversationID, 10),
		HostUserID:     strconv.FormatInt(g.HostUserID, 10),
		GuestUserID:    strconv.FormatInt(g.GuestUserID, 10),
		TurnUserID:     strconv.FormatInt(g.TurnUserID, 10),
		Status:         g.Status,
		WinnerUserID:   winner,
		MySeat:         mySeat,
		CanShoot:       g.Status == "PLAYING" && g.TurnUserID == me,
		StateJSON:      tableJSON,
		UpdatedAt:      g.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (s *Service) findActive(ctx context.Context, me, peer, conversationID int64) (*ugb.PoolGame, error) {
	var existing ugb.PoolGame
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
	game := &ugb.PoolGame{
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

func (s *Service) shotLocked(ctx context.Context, me, gameID int64, aimDeg, power, spinX, spinY float64, stateRaw string) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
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
	if game.TurnUserID != me {
		return nil, minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
	}
	table, err := parseClientTable(stateRaw)
	if err != nil {
		return nil, minigame.Failure(400, "INVALID_MOVE", "台面状态不合法")
	}
	table.LastAimDeg = aimDeg
	table.LastPower = power
	table.LastSpinX = spinX
	table.LastSpinY = spinY
	table.LastShooter = me

	nextTurn := game.HostUserID
	if table.CurrentSeat == 1 {
		nextTurn = game.GuestUserID
	} else {
		nextTurn = game.HostUserID
	}

	updates := map[string]any{
		"status":       "PLAYING",
		"turn_user_id": nextTurn,
		"state_json":   marshalState(gameState{Schema: stateSchema, Table: table}),
		"updated_at":   minigame.NextRevision(game.UpdatedAt),
		"version":      gorm.Expr("version + 1"),
	}
	if table.Finished {
		updates["status"] = "FINISHED"
		var wid *int64
		switch table.WinnerSeat {
		case 0:
			id := game.HostUserID
			wid = &id
		case 1:
			id := game.GuestUserID
			wid = &id
		}
		updates["winner_user_id"] = wid
		game.Status = "FINISHED"
		game.WinnerUserID = wid
	} else {
		game.Status = "PLAYING"
		game.WinnerUserID = nil
	}
	game.TurnUserID = nextTurn
	if err := s.db.WithContext(ctx).Model(game).Updates(updates).Error; err != nil {
		return nil, err
	}
	st := gameState{Schema: stateSchema, Table: table}
	game.StateJSON = marshalState(st)
	v := viewOf(game, me, st)
	return &v, nil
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

func opponentUser(me, host, guest int64) int64 {
	if me == host {
		return guest
	}
	return host
}

func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.PoolGame, error) {
	var game ugb.PoolGame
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

func InviteText(gameID int64) string { return minigame.InviteText(minigame.Pool, gameID) }

func (s *Service) Get(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_pool_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.getLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_pool_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_pool_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.acceptLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_pool_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Shot(ctx context.Context, me, gameID int64, aimDeg, power, spinX, spinY float64, stateRaw string) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_pool_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.shotLocked(ctx, me, gameID, aimDeg, power, spinX, spinY, stateRaw)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_pool_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_pool_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.resignLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_pool_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_pool_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_pool_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}
