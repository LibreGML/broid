package pool

import (
	"context"
	"encoding/json"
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
	ID             string  `json:"id"`
	ConversationID string  `json:"conversationId"`
	HostUserID     string  `json:"hostUserId"`
	GuestUserID    string  `json:"guestUserId"`
	TurnUserID     string  `json:"turnUserId"`
	Status         string  `json:"status"`
	WinnerUserID   *string `json:"winnerUserId"`
	MySeat         int     `json:"mySeat"`
	CanShoot       bool    `json:"canShoot"`
	Phase          string  `json:"phase"`
	LiveSeq        int64   `json:"liveSeq"`
	AimDx          float64 `json:"aimDx"`
	AimDy          float64 `json:"aimDy"`
	AimOffsetDeg   float64 `json:"aimOffsetDeg"`
	Power          float64 `json:"power"`
	SpinX          float64 `json:"spinX"`
	SpinY          float64 `json:"spinY"`
	ShooterUserID  string  `json:"shooterUserId"`
	Placing        bool    `json:"placing"`
	CueNx          float64 `json:"cueNx"`
	CueNy          float64 `json:"cueNy"`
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
	phase := st.Phase
	if phase == "" {
		phase = phaseIdle
	}
	shooter := ""
	if st.ShooterUserID > 0 {
		shooter = strconv.FormatInt(st.ShooterUserID, 10)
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
		CanShoot:       g.Status == "PLAYING" && g.TurnUserID == me && st.Phase != phaseRolling,
		Phase:          phase,
		LiveSeq:        st.LiveSeq,
		AimDx:          st.AimDx,
		AimDy:          st.AimDy,
		AimOffsetDeg:   st.AimOffsetDeg,
		Power:          st.Power,
		SpinX:          st.SpinX,
		SpinY:          st.SpinY,
		ShooterUserID:  shooter,
		Placing:        st.Placing,
		CueNx:          st.CueNx,
		CueNy:          st.CueNy,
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
		// 完全随机先手：接受时在主持/客队间掷硬币，不再固定发起方后手。
		turn := game.HostUserID
		if rand.IntN(2) == 1 {
			turn = game.GuestUserID
		}
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":       "PLAYING",
			"turn_user_id": turn,
			"updated_at":   minigame.NextRevision(game.UpdatedAt),
			"version":      gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
		game.Status = "PLAYING"
		game.TurnUserID = turn
	}
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) ensurePlaying(game *ugb.PoolGame, me int64) error {
	if game.Status == "WAITING" {
		// 先手在对方接受时随机决定；接受前任何一方都不能出杆/瞄准，
		// 否则发起方会把状态提前推成 PLAYING，绕过随机先手。
		return minigame.Failure(409, "GAME_NOT_READY", "对方尚未进入对局")
	}
	if game.Status != "PLAYING" {
		return minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	return nil
}

// AimInput is one realtime aim/placement sample from the shooter.
type AimInput struct {
	AimDx, AimDy, AimOffsetDeg, Power, SpinX, SpinY float64
	// Placing: ball-in-hand drag preview; CueNx/CueNy are table-normalised (0..1).
	Placing      bool
	CueNx, CueNy float64
}

func clamp01(v float64) float64 {
	if v != v || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (s *Service) aimLocked(ctx context.Context, me, gameID int64, in AimInput) (*GameView, error) {
	aimDx, aimDy, aimOffset, power, spinX, spinY := in.AimDx, in.AimDy, in.AimOffsetDeg, in.Power, in.SpinX, in.SpinY
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.ensurePlaying(game, me); err != nil {
		return nil, err
	}
	if game.TurnUserID != me {
		return nil, minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
	}
	prev := parseState(game.StateJSON)
	if prev.Phase == phaseRolling {
		return nil, minigame.Failure(409, "BALLS_MOVING", "球还在运动")
	}
	st := prev
	st.Schema = stateSchema
	st.Phase = phaseAiming
	st.LiveSeq = prev.LiveSeq + 1
	st.AimDx = aimDx
	st.AimDy = aimDy
	st.AimOffsetDeg = aimOffset
	st.Power = power
	st.SpinX = spinX
	st.SpinY = spinY
	st.ShooterUserID = me
	st.Placing = in.Placing
	if in.Placing {
		st.CueNx = clamp01(in.CueNx)
		st.CueNy = clamp01(in.CueNy)
	} else {
		st.CueNx, st.CueNy = 0, 0
	}
	updates := map[string]any{
		"status":     "PLAYING",
		"state_json": marshalState(st),
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if err := s.db.WithContext(ctx).Model(game).Updates(updates).Error; err != nil {
		return nil, err
	}
	game.Status = "PLAYING"
	game.StateJSON = marshalState(st)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) strikeLocked(ctx context.Context, me, gameID int64, aimDx, aimDy, aimOffset, power, spinX, spinY float64, stateRaw string) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.ensurePlaying(game, me); err != nil {
		return nil, err
	}
	if game.TurnUserID != me {
		return nil, minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
	}
	prev := parseState(game.StateJSON)
	if prev.Phase == phaseRolling {
		return nil, minigame.Failure(409, "BALLS_MOVING", "球还在运动")
	}
	table, err := parseClientTable(stateRaw)
	if err != nil {
		return nil, minigame.Failure(400, "INVALID_MOVE", "台面状态不合法")
	}
	st := gameState{
		Schema:        stateSchema,
		Phase:         phaseRolling,
		LiveSeq:       prev.LiveSeq + 1,
		AimDx:         aimDx,
		AimDy:         aimDy,
		AimOffsetDeg:  aimOffset,
		Power:         power,
		SpinX:         spinX,
		SpinY:         spinY,
		ShooterUserID: me,
		Table:         table,
	}
	updates := map[string]any{
		"status":     "PLAYING",
		"state_json": marshalState(st),
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if err := s.db.WithContext(ctx).Model(game).Updates(updates).Error; err != nil {
		return nil, err
	}
	game.Status = "PLAYING"
	game.StateJSON = marshalState(st)
	v := viewOf(game, me, st)
	return &v, nil
}

// frameLocked：滚动中上传球位帧；不改回合，仅 liveSeq++ 与 table。
func (s *Service) frameLocked(ctx context.Context, me, gameID int64, stateRaw string) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.ensurePlaying(game, me); err != nil {
		return nil, err
	}
	if game.TurnUserID != me {
		return nil, minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
	}
	prev := parseState(game.StateJSON)
	if prev.Phase != phaseRolling {
		return nil, minigame.Failure(409, "NOT_ROLLING", "当前不在滚动阶段")
	}
	if prev.ShooterUserID != 0 && prev.ShooterUserID != me {
		return nil, minigame.Failure(409, "NOT_SHOOTER", "只有出杆方能上传帧")
	}
	table, err := parseClientTable(stateRaw)
	if err != nil {
		return nil, minigame.Failure(400, "INVALID_MOVE", "台面状态不合法")
	}
	st := prev
	st.Schema = stateSchema
	st.Phase = phaseRolling
	st.LiveSeq = prev.LiveSeq + 1
	st.ShooterUserID = me
	st.Table = table
	updates := map[string]any{
		"status":     "PLAYING",
		"state_json": marshalState(st),
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if err := s.db.WithContext(ctx).Model(game).Updates(updates).Error; err != nil {
		return nil, err
	}
	game.Status = "PLAYING"
	game.StateJSON = marshalState(st)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) shotLocked(ctx context.Context, me, gameID int64, aimDeg, power, spinX, spinY float64, stateRaw string) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.ensurePlaying(game, me); err != nil {
		return nil, err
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

	prev := parseState(game.StateJSON)
	st := gameState{
		Schema:        stateSchema,
		Phase:         phaseSettled,
		LiveSeq:       prev.LiveSeq + 1,
		AimDx:         prev.AimDx,
		AimDy:         prev.AimDy,
		AimOffsetDeg:  aimDeg,
		Power:         power,
		SpinX:         spinX,
		SpinY:         spinY,
		ShooterUserID: me,
		Table:         table,
	}
	updates := map[string]any{
		"status":       "PLAYING",
		"turn_user_id": nextTurn,
		"state_json":   marshalState(st),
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
	// 再战同样随机先手，避免固定「对方先开」。
	turn := old.HostUserID
	if rand.IntN(2) == 1 {
		turn = old.GuestUserID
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

func (s *Service) withView(ctx context.Context, me, gameID int64, write bool, fn func(*Service) (*GameView, error)) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_pool_game", gameID, me, write, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := fn(scoped)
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

func (s *Service) Aim(ctx context.Context, me, gameID int64, in AimInput) (*GameView, error) {
	return s.withView(ctx, me, gameID, true, func(scoped *Service) (*GameView, error) {
		return scoped.aimLocked(ctx, me, gameID, in)
	})
}

func (s *Service) Strike(ctx context.Context, me, gameID int64, aimDx, aimDy, aimOffset, power, spinX, spinY float64, stateRaw string) (*GameView, error) {
	return s.withView(ctx, me, gameID, true, func(scoped *Service) (*GameView, error) {
		return scoped.strikeLocked(ctx, me, gameID, aimDx, aimDy, aimOffset, power, spinX, spinY, stateRaw)
	})
}

func (s *Service) Frame(ctx context.Context, me, gameID int64, stateRaw string) (*GameView, error) {
	return s.withView(ctx, me, gameID, true, func(scoped *Service) (*GameView, error) {
		return scoped.frameLocked(ctx, me, gameID, stateRaw)
	})
}

func (s *Service) Shot(ctx context.Context, me, gameID int64, aimDeg, power, spinX, spinY float64, stateRaw string) (*GameView, error) {
	return s.withView(ctx, me, gameID, true, func(scoped *Service) (*GameView, error) {
		return scoped.shotLocked(ctx, me, gameID, aimDeg, power, spinX, spinY, stateRaw)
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
