package fight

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

type ThrowView struct {
	ThrowerUserID string      `json:"throwerUserId"`
	AngleDeg      float64     `json:"angleDeg"`
	Power         float64     `json:"power"`
	HitZone       string      `json:"hitZone"`
	Damage        int         `json:"damage"`
	Path          []pathPoint `json:"path"`
	FlightMs      int64       `json:"flightMs"`
	ThrownAt      string      `json:"thrownAt"`
}

type GameView struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversationId"`
	HostUserID     string     `json:"hostUserId"`
	GuestUserID    string     `json:"guestUserId"`
	TurnUserID     string     `json:"turnUserId"`
	Status         string     `json:"status"`
	WinnerUserID   *string    `json:"winnerUserId"`
	HostHP         int        `json:"hostHp"`
	GuestHP        int        `json:"guestHp"`
	Round          int        `json:"round"`
	Phase          string     `json:"phase"`
	AimDeadline    string     `json:"aimDeadline"`
	MatchDeadline  string     `json:"matchDeadline"`
	CanThrow       bool       `json:"canThrow"`
	SchemaOK       bool       `json:"schemaOk"`
	LastThrow      *ThrowView `json:"lastThrow,omitempty"`
	LastHostThrow  *ThrowView `json:"lastHostThrow,omitempty"`
	LastGuestThrow *ThrowView `json:"lastGuestThrow,omitempty"`
	UpdatedAt      string     `json:"updatedAt"`
	// Legacy field kept so old clients don't crash on missing keys.
	MyMoveLocked  bool   `json:"myMoveLocked"`
	RoundDeadline string `json:"roundDeadline"`
}

func throwViewOf(lt *lastThrow) *ThrowView {
	if lt == nil {
		return nil
	}
	return &ThrowView{
		ThrowerUserID: strconv.FormatInt(lt.ThrowerUserID, 10),
		AngleDeg:      lt.AngleDeg,
		Power:         lt.Power,
		HitZone:       string(lt.HitZone),
		Damage:        lt.Damage,
		Path:          lt.Path,
		FlightMs:      lt.FlightMs,
		ThrownAt:      lt.ThrownAt.UTC().Format(time.RFC3339Nano),
	}
}

func viewOf(g *ugb.FightGame, me int64, st gameState) GameView {
	var winner *string
	if g.WinnerUserID != nil {
		s := strconv.FormatInt(*g.WinnerUserID, 10)
		winner = &s
	}
	ok := isV4(st)
	// Realtime: both may throw freely while PLAYING (personal reload is server-side only).
	canThrow := ok && g.Status == "PLAYING" && st.Phase == phaseAiming
	match := ""
	if !st.MatchDeadline.IsZero() {
		match = st.MatchDeadline.UTC().Format(time.RFC3339Nano)
	}
	phase := string(st.Phase)
	if phase == "" {
		phase = string(phaseAiming)
	}
	return GameView{
		ID:             strconv.FormatInt(g.ID, 10),
		ConversationID: strconv.FormatInt(g.ConversationID, 10),
		HostUserID:     strconv.FormatInt(g.HostUserID, 10),
		GuestUserID:    strconv.FormatInt(g.GuestUserID, 10),
		TurnUserID:     "",
		Status:         g.Status,
		WinnerUserID:   winner,
		HostHP:         st.HostHP,
		GuestHP:        st.GuestHP,
		Round:          st.Round,
		Phase:          phase,
		AimDeadline:    "",
		MatchDeadline:  match,
		CanThrow:       canThrow,
		SchemaOK:       ok,
		LastThrow:      throwViewOf(st.LastThrow),
		LastHostThrow:  throwViewOf(st.LastHostThrow),
		LastGuestThrow: throwViewOf(st.LastGuestThrow),
		UpdatedAt:      g.UpdatedAt.UTC().Format(time.RFC3339Nano),
		MyMoveLocked:   !canThrow,
		RoundDeadline:  "",
	}
}

func fightSession(g *ugb.FightGame) *minigame.Session {
	return minigame.NewSession(g.ID, g.Status, g.CreatedAt, g.UpdatedAt, g.HostUserID, g.GuestUserID,
		g.HostLastSeenAt, g.GuestLastSeenAt, g.HostAbsent, g.GuestAbsent, g.SoftCloseAt)
}

func writeFightSession(g *ugb.FightGame, sess *minigame.Session) {
	sess.WriteBack(&g.Status, &g.HostLastSeenAt, &g.GuestLastSeenAt, &g.HostAbsent, &g.GuestAbsent, &g.SoftCloseAt)
}

func (s *Service) findHotPlaying(ctx context.Context, me, peer, conversationID int64, now time.Time) (*ugb.FightGame, error) {
	q := s.db.WithContext(ctx).
		Where("status = ?", minigame.StatusPlaying).
		Where("(host_user_id = ? AND guest_user_id = ?) OR (host_user_id = ? AND guest_user_id = ?)", me, peer, peer, me).
		Order("id DESC").Limit(8)
	if conversationID > 0 {
		q = q.Where("conversation_id = ?", conversationID)
	}
	var rows []ugb.FightGame
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		g := &rows[i]
		sess := fightSession(g)
		if err := minigame.ApplyEnsureFresh(ctx, s.db, "ugb_fight_game", sess, now); err != nil {
			return nil, err
		}
		writeFightSession(g, sess)
		if minigame.IsHotPlaying(sess, now) {
			return g, nil
		}
	}
	return nil, nil
}

func (s *Service) refreshLifecycle(ctx context.Context, game *ugb.FightGame, me int64, touch bool) error {
	now := time.Now().UTC()
	sess := fightSession(game)
	if err := minigame.ApplyEnsureFresh(ctx, s.db, "ugb_fight_game", sess, now); err != nil {
		return err
	}
	writeFightSession(game, sess)
	if touch && !minigame.IsTerminal(game.Status) {
		if err := minigame.TouchPresence(ctx, s.db, "ugb_fight_game", sess, me, now); err != nil {
			return err
		}
		writeFightSession(game, sess)
	}
	return nil
}

func (s *Service) ensurePlaying(ctx context.Context, game *ugb.FightGame, me int64) error {
	if err := s.refreshLifecycle(ctx, game, me, true); err != nil {
		return err
	}
	if game.Status == minigame.StatusWaiting {
		return minigame.Failure(409, "GAME_NOT_READY", "对方尚未进入对局")
	}
	if game.Status != minigame.StatusPlaying {
		return minigame.ErrNotPlayable(game.Status)
	}
	return nil
}

func (s *Service) Invite(ctx context.Context, me, peer, conversationID int64) (*GameView, error) {
	if me <= 0 || peer <= 0 || me == peer {
		return nil, minigame.Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	if err := minigame.ValidateInviteParticipants(ctx, s.db, me, peer, conversationID); err != nil {
		return nil, err
	}
	return minigame.WithPairLock(ctx, s.db, "ugb_fight_game", minigame.HostGuestPair, me, peer, conversationID, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		now := time.Now().UTC()
		if hot, err := scoped.findHotPlaying(ctx, me, peer, conversationID, now); err != nil {
			return nil, err
		} else if hot != nil {
			st := parseState(hot.StateJSON)
			v := viewOf(hot, me, st)
			return &v, nil
		}
		if err := minigame.SupersedeOpen(ctx, tx, "ugb_fight_game", minigame.HostGuestPair, me, peer, conversationID, now); err != nil {
			return nil, err
		}
		st := emptyState()
		game := &ugb.FightGame{
			ConversationID: conversationID,
			HostUserID:     me,
			GuestUserID:    peer,
			Status:         minigame.StatusWaiting,
			StateJSON:      marshalState(st),
		}
		if err := tx.WithContext(ctx).Create(game).Error; err != nil {
			return nil, err
		}
		v := viewOf(game, me, st)
		return &v, nil
	})
}

func (s *Service) tick(st gameState, game *ugb.FightGame, now time.Time) (gameState, *int64, bool) {
	if game.Status != "PLAYING" {
		return st, nil, false
	}
	if !isV4(st) {
		// Legacy turn/volley schemas: force finish so rematch opens realtime v4.
		st.Phase = phaseFinished
		return st, nil, true
	}
	if matchTimedOut(st, now) {
		res := resolveMatchTimeout(st)
		st = res.State
		if res.Draw {
			return st, nil, true
		}
		wid := game.GuestUserID
		if res.WinnerHost {
			wid = game.HostUserID
		}
		return st, &wid, false
	}
	return st, nil, false
}

func (s *Service) persistState(ctx context.Context, game *ugb.FightGame, st gameState, winner *int64, draw bool) error {
	updates := map[string]any{
		"state_json": marshalState(st),
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if draw {
		game.Status = "DRAW"
		game.WinnerUserID = nil
		updates["status"] = "DRAW"
		updates["winner_user_id"] = nil
	} else if winner != nil {
		game.Status = "FINISHED"
		game.WinnerUserID = winner
		updates["status"] = "FINISHED"
		updates["winner_user_id"] = *winner
	}
	return s.db.WithContext(ctx).Model(game).Updates(updates).Error
}

func (s *Service) getLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.refreshLifecycle(ctx, game, me, true); err != nil {
		return nil, err
	}
	st := parseState(game.StateJSON)
	before := marshalState(st)
	now := time.Now().UTC()
	st, winner, draw := s.tick(st, game, now)
	if marshalState(st) != before || winner != nil || draw {
		if err := s.persistState(ctx, game, st, winner, draw); err != nil {
			return nil, err
		}
		game.StateJSON = marshalState(st)
	}
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) acceptLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.refreshLifecycle(ctx, game, me, true); err != nil {
		return nil, err
	}
	if minigame.IsTerminal(game.Status) {
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st)
		return &v, nil
	}
	st := parseState(game.StateJSON)
	now := time.Now().UTC()
	if game.Status == minigame.StatusWaiting && me == game.GuestUserID {
		st = beginMatch(emptyState(), game.HostUserID, game.GuestUserID, now)
		game.Status = minigame.StatusPlaying
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     minigame.StatusPlaying,
			"state_json": marshalState(st),
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
	} else if game.Status == minigame.StatusWaiting && me == game.HostUserID {
		// Host waiting for guest — keep WAITING
	} else if game.Status == minigame.StatusPlaying && !isV2(st) {
		return nil, minigame.Failure(409, "GAME_VERSION_CONFLICT", "旧版对局已失效，请再来一局")
	}
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) throwLocked(ctx context.Context, me, gameID int64, angleDeg, power float64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.ensurePlaying(ctx, game, me); err != nil {
		return nil, err
	}
	st := parseState(game.StateJSON)
	now := time.Now().UTC()
	st, winner, draw := s.tick(st, game, now)
	if draw || winner != nil {
		if err := s.persistState(ctx, game, st, winner, draw); err != nil {
			return nil, err
		}
		game.StateJSON = marshalState(st)
		v := viewOf(game, me, st)
		return &v, nil
	}
	if !isV2(st) {
		return nil, minigame.Failure(409, "GAME_VERSION_CONFLICT", "旧版对局已失效，请再来一局")
	}
	res, ok := applyThrow(st, me, game.HostUserID, game.GuestUserID, angleDeg, power, now)
	if !ok {
		return nil, minigame.Failure(400, "INVALID_MOVE", "现在不能投掷")
	}
	st = res.State
	var wid *int64
	draw = false
	if res.Finished {
		if res.Draw {
			draw = true
		} else {
			w := game.GuestUserID
			if res.WinnerHost {
				w = game.HostUserID
			}
			wid = &w
		}
	}
	if err := s.persistState(ctx, game, st, wid, draw); err != nil {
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
	if err := s.refreshLifecycle(ctx, game, me, false); err != nil {
		return nil, err
	}
	if minigame.IsClosedSession(game.Status) {
		return nil, minigame.ErrNotPlayable(game.Status)
	}
	if game.Status != minigame.StatusPlaying && game.Status != minigame.StatusWaiting {
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st)
		return &v, nil
	}
	winner := game.GuestUserID
	if me == game.GuestUserID {
		winner = game.HostUserID
	}
	game.Status = minigame.StatusFinished
	game.WinnerUserID = &winner
	st := parseState(game.StateJSON)
	st.Phase = phaseFinished
	if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
		"status": minigame.StatusFinished, "winner_user_id": winner, "state_json": marshalState(st),
		"updated_at": minigame.NextRevision(game.UpdatedAt), "version": gorm.Expr("version + 1"),
	}).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) rematchLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	old, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if old.Status != minigame.StatusFinished && old.Status != minigame.StatusDraw {
		return nil, minigame.Failure(409, "GAME_ACTIVE", "当前对局尚未结束")
	}
	now := time.Now().UTC()
	if err := minigame.SupersedeOpen(ctx, s.db, "ugb_fight_game", minigame.HostGuestPair, old.HostUserID, old.GuestUserID, old.ConversationID, now); err != nil {
		return nil, err
	}
	st := beginMatch(emptyState(), old.HostUserID, old.GuestUserID, now)
	game := &ugb.FightGame{
		ConversationID: old.ConversationID,
		HostUserID:     old.HostUserID,
		GuestUserID:    old.GuestUserID,
		Status:         minigame.StatusPlaying,
		StateJSON:      marshalState(st),
	}
	if err := s.db.WithContext(ctx).Create(game).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) leaveLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sess := fightSession(game)
	if err := minigame.ApplyLeave(ctx, s.db, "ugb_fight_game", sess, me, now); err != nil {
		return nil, err
	}
	writeFightSession(game, sess)
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.FightGame, error) {
	var game ugb.FightGame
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

func InviteText(gameID int64) string { return minigame.InviteText(minigame.Fight, gameID) }

func (s *Service) Get(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_fight_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.getLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_fight_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_fight_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.acceptLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_fight_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Throw ignores X-Game-Revision: the duel is realtime and every throw from
// either side bumps updated_at, so a revision check would reject most throws
// with GAME_VERSION_CONFLICT. The row lock plus the personal reload in
// applyThrow already serialize concurrent throws.
func (s *Service) Throw(ctx context.Context, me, gameID int64, angleDeg, power float64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_fight_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.throwLocked(ctx, me, gameID, angleDeg, power)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_fight_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_fight_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.resignLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_fight_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	old, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	return minigame.WithPairLock(ctx, s.db, "ugb_fight_game", minigame.HostGuestPair, old.HostUserID, old.GuestUserID, old.ConversationID, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		id, _ := strconv.ParseInt(view.ID, 10, 64)
		var updated time.Time
		if err := tx.Table("ugb_fight_game").Select("updated_at").Where("id=?", id).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Leave(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_fight_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.leaveLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_fight_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}
