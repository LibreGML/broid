package drawguess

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

type GameView struct {
	ID               string   `json:"id"`
	ConversationID   string   `json:"conversationId"`
	HostUserID       string   `json:"hostUserId"`
	GuestUserID      string   `json:"guestUserId"`
	Status           string   `json:"status"`
	WinnerUserID     *string  `json:"winnerUserId"`
	Round            int      `json:"round"`
	DrawerUserID     string   `json:"drawerUserId"`
	Phase            string   `json:"phase"`
	PendingGuess     string   `json:"pendingGuess,omitempty"`
	GuessAttempts    int      `json:"guessAttempts"`
	MaxGuessAttempts int      `json:"maxGuessAttempts"`
	Guessed          bool     `json:"guessed"`
	HostScore        int      `json:"hostScore"`
	GuestScore       int      `json:"guestScore"`
	Strokes          []stroke `json:"strokes,omitempty"`
	CanvasEpoch      int      `json:"canvasEpoch"`
	SecondsLeft      int      `json:"secondsLeft"`
	RoundDeadline    string   `json:"roundDeadline"`
	UpdatedAt        string   `json:"updatedAt"`
}

func viewOf(g *ugb.DrawGuessGame, me int64, st gameState, strokes []stroke) GameView {
	var winner *string
	if g.WinnerUserID != nil {
		s := strconv.FormatInt(*g.WinnerUserID, 10)
		winner = &s
	}
	pending := ""
	if g.Status == "PLAYING" && st.Phase == phaseJudging {
		pending = st.PendingGuess
	}
	deadline := ""
	now := time.Now().UTC()
	left := 0
	if st.Started && !st.RoundStart.IsZero() && st.Phase != "" {
		deadline = st.RoundStart.Add(roundTimeout).UTC().Format(time.RFC3339Nano)
		left = secondsLeft(st, now)
	}
	return GameView{
		ID:               strconv.FormatInt(g.ID, 10),
		ConversationID:   strconv.FormatInt(g.ConversationID, 10),
		HostUserID:       strconv.FormatInt(g.HostUserID, 10),
		GuestUserID:      strconv.FormatInt(g.GuestUserID, 10),
		Status:           g.Status,
		WinnerUserID:     winner,
		Round:            st.Round,
		DrawerUserID:     strconv.FormatInt(st.DrawerUserID, 10),
		Phase:            st.Phase,
		PendingGuess:     pending,
		GuessAttempts:    st.GuessAttempts,
		MaxGuessAttempts: maxGuessAttempts,
		Guessed:          st.Guessed,
		HostScore:        st.HostScore,
		GuestScore:       st.GuestScore,
		Strokes:          strokes,
		CanvasEpoch:      st.CanvasEpoch,
		SecondsLeft:      left,
		RoundDeadline:    deadline,
		UpdatedAt:        g.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (s *Service) findActive(ctx context.Context, me, peer, conversationID int64) (*ugb.DrawGuessGame, error) {
	var existing ugb.DrawGuessGame
	err := s.db.WithContext(ctx).
		Where("conversation_id = ? AND status IN ?", conversationID, []string{"WAITING", "PLAYING"}).
		Where("(host_user_id = ? AND guest_user_id = ?) OR (host_user_id = ? AND guest_user_id = ?)", me, peer, peer, me).
		Order("id DESC").
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &existing, err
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
		v := viewOf(existing, me, st, st.Strokes)
		return &v, nil
	}
	st := emptyState(me)
	game := &ugb.DrawGuessGame{
		ConversationID: conversationID,
		HostUserID:     me,
		GuestUserID:    peer,
		Status:         "WAITING",
		StateJSON:      marshalState(st),
	}
	if err := s.db.WithContext(ctx).Create(game).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me, st, st.Strokes)
	return &v, nil
}

func (s *Service) processTimeout(game *ugb.DrawGuessGame, st gameState) (gameState, *int64, string) {
	if game.Status != "PLAYING" || st.Phase == "" {
		return st, nil, game.Status
	}
	if !roundTimedOut(st, time.Now().UTC()) {
		return st, nil, game.Status
	}
	return s.applyAdvance(game, st, false, 0)
}

func (s *Service) applyAdvance(game *ugb.DrawGuessGame, st gameState, won bool, guesser int64) (gameState, *int64, string) {
	adv := advanceAfterRound(st, game.HostUserID, game.GuestUserID, won, guesser)
	st = adv.State
	if !adv.GameOver {
		return st, nil, "PLAYING"
	}
	if adv.Draw {
		return st, nil, "DRAW"
	}
	if adv.WinnerHost {
		id := game.HostUserID
		return st, &id, "FINISHED"
	}
	if adv.WinnerGuest {
		id := game.GuestUserID
		return st, &id, "FINISHED"
	}
	return st, nil, "DRAW"
}

func (s *Service) save(ctx context.Context, game *ugb.DrawGuessGame, st gameState, winner *int64, status string) error {
	updates := map[string]any{
		"state_json": marshalState(st),
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if status != "" && status != game.Status {
		game.Status = status
		updates["status"] = status
	}
	if winner != nil {
		game.WinnerUserID = winner
		updates["winner_user_id"] = *winner
	}
	if status == "DRAW" {
		updates["winner_user_id"] = nil
		game.WinnerUserID = nil
	}
	return s.db.WithContext(ctx).Model(game).Updates(updates).Error
}

func (s *Service) getLocked(ctx context.Context, me, gameID int64, afterSeq int) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	st := parseState(game.StateJSON)
	before := marshalState(st)
	st, winner, newStatus := s.processTimeout(game, st)
	if marshalState(st) != before || winner != nil || newStatus != game.Status {
		if err := s.save(ctx, game, st, winner, newStatus); err != nil {
			return nil, err
		}
	}
	strokes := strokesAfter(st, afterSeq)
	v := viewOf(game, me, st, strokes)
	return &v, nil
}

func (s *Service) acceptLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	st := parseState(game.StateJSON)
	if game.Status == "WAITING" && me == game.GuestUserID {
		st.Started = true
		st = beginRound(st, game.HostUserID)
		game.Status = "PLAYING"
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status": "PLAYING", "state_json": marshalState(st), "updated_at": minigame.NextRevision(game.UpdatedAt), "version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
	}
	v := viewOf(game, me, st, st.Strokes)
	return &v, nil
}

func (s *Service) strokesLocked(ctx context.Context, me, gameID int64, batch []stroke) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" {
		return nil, minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	st := parseState(game.StateJSON)
	if me != st.DrawerUserID {
		return nil, minigame.Failure(403, "FORBIDDEN", "只有画手可以绘画")
	}
	if st.Phase != phaseDrawing {
		return nil, minigame.Failure(409, "WRONG_PHASE", "当前阶段不能继续作画")
	}
	maxBefore := 0
	for _, s := range st.Strokes {
		if s.Seq > maxBefore {
			maxBefore = s.Seq
		}
	}
	next, ok := appendStrokes(st, batch)
	if !ok {
		return nil, minigame.Failure(400, "VALIDATION_FAILED", "笔画数据不合法")
	}
	st = next
	accepted := strokesAfter(st, maxBefore)
	if len(accepted) > 0 {
		if err := s.save(ctx, game, st, nil, game.Status); err != nil {
			return nil, err
		}
	}
	v := viewOf(game, me, st, accepted)
	return &v, nil
}

func (s *Service) confirmLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" {
		return nil, minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	st := parseState(game.StateJSON)
	next, ok := confirmDrawing(st, me)
	if !ok {
		return nil, minigame.Failure(400, "INVALID_CONFIRM", "请先画一些内容再确认")
	}
	st = next
	if err := s.save(ctx, game, st, nil, game.Status); err != nil {
		return nil, err
	}
	v := viewOf(game, me, st, nil)
	return &v, nil
}

func (s *Service) guessLocked(ctx context.Context, me, gameID int64, text string) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" {
		return nil, minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	st := parseState(game.StateJSON)
	next, ok := submitGuess(st, me, text)
	if !ok {
		return nil, minigame.Failure(400, "INVALID_GUESS", "现在不能提交答案")
	}
	st = next
	if err := s.save(ctx, game, st, nil, game.Status); err != nil {
		return nil, err
	}
	v := viewOf(game, me, st, nil)
	return &v, nil
}

func (s *Service) judgeLocked(ctx context.Context, me, gameID int64, correct bool) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" {
		return nil, minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	st := parseState(game.StateJSON)
	guesser := game.HostUserID
	if me == game.HostUserID {
		guesser = game.GuestUserID
	}
	next, ok, won := judgeGuess(st, me, correct)
	if !ok {
		return nil, minigame.Failure(400, "INVALID_JUDGE", "现在不能判定")
	}
	st = next
	var winner *int64
	status := game.Status
	if won || st.Phase == "" {
		// Correct, or attempts exhausted after wrong.
		st, winner, status = s.applyAdvance(game, st, won, guesser)
	}
	if err := s.save(ctx, game, st, winner, status); err != nil {
		return nil, err
	}
	v := viewOf(game, me, st, nil)
	return &v, nil
}

func (s *Service) clearLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" {
		return nil, minigame.Failure(409, "GAME_ENDED", "对局已结束")
	}
	st := parseState(game.StateJSON)
	if me != st.DrawerUserID {
		return nil, minigame.Failure(403, "FORBIDDEN", "只有画手可以清空")
	}
	next, ok := clearCanvas(st)
	if !ok {
		return nil, minigame.Failure(409, "WRONG_PHASE", "当前阶段不能清空画布")
	}
	st = next
	if err := s.save(ctx, game, st, nil, game.Status); err != nil {
		return nil, err
	}
	v := viewOf(game, me, st, nil)
	return &v, nil
}

func (s *Service) resignLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if game.Status != "PLAYING" && game.Status != "WAITING" {
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st, nil)
		return &v, nil
	}
	winner := game.GuestUserID
	if me == game.GuestUserID {
		winner = game.HostUserID
	}
	st := parseState(game.StateJSON)
	game.Status = "FINISHED"
	game.WinnerUserID = &winner
	if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
		"status": "FINISHED", "winner_user_id": winner, "updated_at": minigame.NextRevision(game.UpdatedAt), "version": gorm.Expr("version + 1"),
	}).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me, st, nil)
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
	st := emptyState(old.HostUserID)
	st.Started = true
	st = beginRound(st, old.HostUserID)
	if err := s.db.WithContext(ctx).Model(old).Updates(map[string]any{
		"status": "PLAYING", "winner_user_id": nil, "state_json": marshalState(st), "updated_at": minigame.NextRevision(old.UpdatedAt), "version": gorm.Expr("version + 1"),
	}).Error; err != nil {
		return nil, err
	}
	old.Status = "PLAYING"
	old.WinnerUserID = nil
	v := viewOf(old, me, st, nil)
	return &v, nil
}

func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.DrawGuessGame, error) {
	var game ugb.DrawGuessGame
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

func InviteText(gameID int64) string { return minigame.InviteText(minigame.DrawGuess, gameID) }

func withLockedView(s *Service, ctx context.Context, gameID int64, me int64, checkRev bool, fn func(*Service) (*GameView, error)) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_drawguess_game", gameID, me, checkRev, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := fn(scoped)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_drawguess_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

func (s *Service) Get(ctx context.Context, me, gameID int64, afterSeq int) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, false, func(scoped *Service) (*GameView, error) {
		return scoped.getLocked(ctx, me, gameID, afterSeq)
	})
}

func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.acceptLocked(ctx, me, gameID)
	})
}

func (s *Service) Strokes(ctx context.Context, me, gameID int64, batch []stroke) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.strokesLocked(ctx, me, gameID, batch)
	})
}

func (s *Service) Confirm(ctx context.Context, me, gameID int64) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.confirmLocked(ctx, me, gameID)
	})
}

func (s *Service) Guess(ctx context.Context, me, gameID int64, text string) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.guessLocked(ctx, me, gameID, text)
	})
}

func (s *Service) Judge(ctx context.Context, me, gameID int64, correct bool) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.judgeLocked(ctx, me, gameID, correct)
	})
}

func (s *Service) Clear(ctx context.Context, me, gameID int64) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.clearLocked(ctx, me, gameID)
	})
}

func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.resignLocked(ctx, me, gameID)
	})
}

func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	return withLockedView(s, ctx, gameID, me, true, func(scoped *Service) (*GameView, error) {
		return scoped.rematchLocked(ctx, me, gameID)
	})
}
