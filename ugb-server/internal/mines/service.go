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

// 文件 ugb-server/internal/mines/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mines/service.go
// 搜: 扫雷 Accept CellView Chord Flag GameView Get Invite InviteText Leave New Rematch Resign GAME_ACTIVE GAME_NOT_FOUND GAME_NOT_READY INVALID_MOVE NOT_YOUR_TURN VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: GAME_ACTIVE GAME_NOT_FOUND GAME_NOT_READY INVALID_MOVE NOT_YOUR_TURN VALIDATION_FAILED
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service { return &Service{db: db} }

// CellView 结构体：CellView（见实现）。
type CellView struct {
	Revealed bool `json:"revealed"`
	Mine     bool `json:"mine,omitempty"`
	Flagged  bool `json:"flagged,omitempty"`
	AdjMines int  `json:"adjMines"`
}

// GameView 结构体：游戏View。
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

// viewOf：viewOf（见实现）。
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

// minesSession：mines会话/对局。
func minesSession(g *ugb.MinesGame) *minigame.Session {
	return minigame.NewSession(g.ID, g.Status, g.CreatedAt, g.UpdatedAt, g.HostUserID, g.GuestUserID,
		g.HostLastSeenAt, g.GuestLastSeenAt, g.HostAbsent, g.GuestAbsent, g.SoftCloseAt)
}

// writeMinesSession：写入Mines会话/对局。
func writeMinesSession(g *ugb.MinesGame, sess *minigame.Session) {
	sess.WriteBack(&g.Status, &g.HostLastSeenAt, &g.GuestLastSeenAt, &g.HostAbsent, &g.GuestAbsent, &g.SoftCloseAt)
}

// findHotPlaying：findHotPlaying（见实现）。
func (s *Service) findHotPlaying(ctx context.Context, me, peer, conversationID int64, now time.Time) (*ugb.MinesGame, error) {
	q := s.db.WithContext(ctx).
		Where("status = ?", minigame.StatusPlaying).
		Where("(host_user_id = ? AND guest_user_id = ?) OR (host_user_id = ? AND guest_user_id = ?)", me, peer, peer, me).
		Order("id DESC").Limit(8)
	if conversationID > 0 {
		q = q.Where("conversation_id = ?", conversationID)
	}
	var rows []ugb.MinesGame
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		g := &rows[i]
		sess := minesSession(g)
		if err := minigame.ApplyEnsureFresh(ctx, s.db, "ugb_mines_game", sess, now); err != nil {
			return nil, err
		}
		writeMinesSession(g, sess)
		if minigame.IsHotPlaying(sess, now) {
			return g, nil
		}
	}
	return nil, nil
}

// refreshLifecycle：刷新令牌Lifecycle。
func (s *Service) refreshLifecycle(ctx context.Context, game *ugb.MinesGame, me int64, touch bool) error {
	now := time.Now().UTC()
	sess := minesSession(game)
	if err := minigame.ApplyEnsureFresh(ctx, s.db, "ugb_mines_game", sess, now); err != nil {
		return err
	}
	writeMinesSession(game, sess)
	if touch && !minigame.IsTerminal(game.Status) {
		if err := minigame.TouchPresence(ctx, s.db, "ugb_mines_game", sess, me, now); err != nil {
			return err
		}
		writeMinesSession(game, sess)
	}
	return nil
}

// ensurePlaying：确保Playing。
func (s *Service) ensurePlaying(ctx context.Context, game *ugb.MinesGame, me int64) error {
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

// Invite：邀请。
func (s *Service) Invite(ctx context.Context, me, peer, conversationID int64) (*GameView, error) {
	if me <= 0 || peer <= 0 || me == peer {
		return nil, minigame.Failure(400, "VALIDATION_FAILED", "对局对象不合法")
	}
	if err := minigame.ValidateInviteParticipants(ctx, s.db, me, peer, conversationID); err != nil {
		return nil, err
	}
	return minigame.WithPairLock(ctx, s.db, "ugb_mines_game", minigame.HostGuestPair, me, peer, conversationID, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		now := time.Now().UTC()
		if hot, err := scoped.findHotPlaying(ctx, me, peer, conversationID, now); err != nil {
			return nil, err
		} else if hot != nil {
			st := parseState(hot.StateJSON)
			v := viewOf(hot, me, st)
			return &v, nil
		}
		if err := minigame.SupersedeOpen(ctx, tx, "ugb_mines_game", minigame.HostGuestPair, me, peer, conversationID, now); err != nil {
			return nil, err
		}
		game := &ugb.MinesGame{
			ConversationID: conversationID,
			HostUserID:     me,
			GuestUserID:    peer,
			TurnUserID:     me,
			Status:         minigame.StatusWaiting,
			StateJSON:      marshalState(emptyState()),
		}
		if err := tx.WithContext(ctx).Create(game).Error; err != nil {
			return nil, err
		}
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st)
		return &v, nil
	})
}

// getLocked：获取Locked。
func (s *Service) getLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.refreshLifecycle(ctx, game, me, true); err != nil {
		return nil, err
	}
	if minigame.IsClosedSession(game.Status) {
		return nil, minigame.ErrNotPlayable(game.Status)
	}
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

// acceptLocked：接受Locked。
func (s *Service) acceptLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := s.refreshLifecycle(ctx, game, me, true); err != nil {
		return nil, err
	}
	if minigame.IsClosedSession(game.Status) {
		return nil, minigame.ErrNotPlayable(game.Status)
	}
	if minigame.IsTerminal(game.Status) {
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st)
		return &v, nil
	}
	if game.Status == minigame.StatusWaiting && me == game.GuestUserID {
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     minigame.StatusPlaying,
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
		game.Status = minigame.StatusPlaying
	}
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

// loadPlayingForAct：loadPlayingForAct：加载/Playing/For/Act。
func (s *Service) loadPlayingForAct(ctx context.Context, tx *gorm.DB, me, gameID int64, requireTurn bool) (*ugb.MinesGame, error) {
	scoped := &Service{db: tx}
	game, err := scoped.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if err := scoped.ensurePlaying(ctx, game, me); err != nil {
		return nil, err
	}
	if requireTurn && game.TurnUserID != me {
		return nil, minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
	}
	return game, nil
}

// applyRevealOutcome：应用翻开Outcome。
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

// revealLocked：翻开Locked。
func (s *Service) revealLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		game, err := s.loadPlayingForAct(ctx, tx, me, gameID, true)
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

// flagLocked：插旗Locked。
func (s *Service) flagLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		scoped := &Service{db: tx}
		game, err := scoped.loadParticipant(ctx, me, gameID)
		if err != nil {
			return err
		}
		if err := scoped.ensurePlaying(ctx, game, me); err != nil {
			return err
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
		v := viewOf(game, me, next)
		out = &v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// chordLocked：chordLocked（见实现）。
func (s *Service) chordLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		game, err := s.loadPlayingForAct(ctx, tx, me, gameID, true)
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

// opponentUser：opponent用户。
func opponentUser(me, host, guest int64) int64 {
	if me == host {
		return guest
	}
	return host
}

// resignLocked：认输Locked。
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
	winner := opponentUser(me, game.HostUserID, game.GuestUserID)
	game.Status = minigame.StatusFinished
	game.WinnerUserID = &winner
	if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
		"status":         minigame.StatusFinished,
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

// rematchLocked：再来一局Locked。
func (s *Service) rematchLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	old, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	if old.Status != minigame.StatusFinished && old.Status != minigame.StatusDraw {
		return nil, minigame.Failure(409, "GAME_ACTIVE", "当前对局尚未结束")
	}
	now := time.Now().UTC()
	if err := minigame.SupersedeOpen(ctx, s.db, "ugb_mines_game", minigame.HostGuestPair, old.HostUserID, old.GuestUserID, old.ConversationID, now); err != nil {
		return nil, err
	}
	turn := old.GuestUserID
	if me == old.GuestUserID {
		turn = old.HostUserID
	}
	st := emptyState()
	game := &ugb.MinesGame{
		ConversationID: old.ConversationID,
		HostUserID:     old.HostUserID,
		GuestUserID:    old.GuestUserID,
		TurnUserID:     turn,
		Status:         minigame.StatusPlaying,
		StateJSON:      marshalState(st),
	}
	if err := s.db.WithContext(ctx).Create(game).Error; err != nil {
		return nil, err
	}
	v := viewOf(game, me, st)
	return &v, nil
}

// leaveLocked：离开Locked。
func (s *Service) leaveLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sess := minesSession(game)
	if err := minigame.ApplyLeave(ctx, s.db, "ugb_mines_game", sess, me, now); err != nil {
		return nil, err
	}
	writeMinesSession(game, sess)
	st := parseState(game.StateJSON)
	v := viewOf(game, me, st)
	return &v, nil
}

// loadParticipant：加载Participant。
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

// InviteText：邀请Text。
func InviteText(gameID int64) string {
	return minigame.InviteText(minigame.Mines, gameID)
}

// Get：获取。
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

// Accept：接受。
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

// Reveal：翻开。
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

// Flag：插旗。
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

// Chord：Chord（见实现）。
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

// Resign：认输。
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

// Rematch：再来一局。
func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	old, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	return minigame.WithPairLock(ctx, s.db, "ugb_mines_game", minigame.HostGuestPair, old.HostUserID, old.GuestUserID, old.ConversationID, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		id, _ := strconv.ParseInt(view.ID, 10, 64)
		var updated time.Time
		if err := tx.Table("ugb_mines_game").Select("updated_at").Where("id=?", id).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Leave：离开。
func (s *Service) Leave(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_mines_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.leaveLocked(ctx, me, gameID)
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
