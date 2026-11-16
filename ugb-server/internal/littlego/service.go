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

// 文件 ugb-server/internal/littlego/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/littlego/service.go
// 搜: 小围棋 Accept GameView Get Invite InviteText Leave Move New Rematch Resign Service GAME_ACTIVE GAME_NOT_FOUND GAME_NOT_READY INVALID_MOVE NOT_YOUR_TURN VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: GAME_ACTIVE GAME_NOT_FOUND GAME_NOT_READY INVALID_MOVE NOT_YOUR_TURN VALIDATION_FAILED
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service { return &Service{db: db} }

// GameView 结构体：游戏View。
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

// viewOf：viewOf（见实现）。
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

// littleGoSession：littleGo会话/对局。
func littleGoSession(g *ugb.LittleGoGame) *minigame.Session {
	return minigame.NewSession(g.ID, g.Status, g.CreatedAt, g.UpdatedAt, g.HostUserID, g.GuestUserID,
		g.HostLastSeenAt, g.GuestLastSeenAt, g.HostAbsent, g.GuestAbsent, g.SoftCloseAt)
}

// writeLittleGoSession：写入LittleGo会话/对局。
func writeLittleGoSession(g *ugb.LittleGoGame, sess *minigame.Session) {
	sess.WriteBack(&g.Status, &g.HostLastSeenAt, &g.GuestLastSeenAt, &g.HostAbsent, &g.GuestAbsent, &g.SoftCloseAt)
}

// findHotPlaying：findHotPlaying（见实现）。
func (s *Service) findHotPlaying(ctx context.Context, me, peer, conversationID int64, now time.Time) (*ugb.LittleGoGame, error) {
	q := s.db.WithContext(ctx).
		Where("status = ?", minigame.StatusPlaying).
		Where("(host_user_id = ? AND guest_user_id = ?) OR (host_user_id = ? AND guest_user_id = ?)", me, peer, peer, me).
		Order("id DESC").Limit(8)
	if conversationID > 0 {
		q = q.Where("conversation_id = ?", conversationID)
	}
	var rows []ugb.LittleGoGame
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		g := &rows[i]
		sess := littleGoSession(g)
		if err := minigame.ApplyEnsureFresh(ctx, s.db, "ugb_littlego_game", sess, now); err != nil {
			return nil, err
		}
		writeLittleGoSession(g, sess)
		if minigame.IsHotPlaying(sess, now) {
			return g, nil
		}
	}
	return nil, nil
}

// refreshLifecycle：刷新令牌Lifecycle。
func (s *Service) refreshLifecycle(ctx context.Context, game *ugb.LittleGoGame, me int64, touch bool) error {
	now := time.Now().UTC()
	sess := littleGoSession(game)
	if err := minigame.ApplyEnsureFresh(ctx, s.db, "ugb_littlego_game", sess, now); err != nil {
		return err
	}
	writeLittleGoSession(game, sess)
	if touch && !minigame.IsTerminal(game.Status) {
		if err := minigame.TouchPresence(ctx, s.db, "ugb_littlego_game", sess, me, now); err != nil {
			return err
		}
		writeLittleGoSession(game, sess)
	}
	return nil
}

// ensurePlaying：确保Playing。
func (s *Service) ensurePlaying(ctx context.Context, game *ugb.LittleGoGame, me int64) error {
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
	return minigame.WithPairLock(ctx, s.db, "ugb_littlego_game", minigame.HostGuestPair, me, peer, conversationID, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		now := time.Now().UTC()
		if hot, err := scoped.findHotPlaying(ctx, me, peer, conversationID, now); err != nil {
			return nil, err
		} else if hot != nil {
			v := viewOf(hot, me)
			return &v, nil
		}
		if err := minigame.SupersedeOpen(ctx, tx, "ugb_littlego_game", minigame.HostGuestPair, me, peer, conversationID, now); err != nil {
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
			Status:         minigame.StatusWaiting,
			KoRow:          -1,
			KoCol:          -1,
			LastRow:        -1,
			LastCol:        -1,
		}
		if err := tx.WithContext(ctx).Create(game).Error; err != nil {
			return nil, err
		}
		v := viewOf(game, me)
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
	v := viewOf(game, me)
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
		v := viewOf(game, me)
		return &v, nil
	}
	if game.Status != minigame.StatusWaiting {
		v := viewOf(game, me)
		return &v, nil
	}
	if me == game.GuestUserID {
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     minigame.StatusPlaying,
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
		game.Status = minigame.StatusPlaying
	}
	v := viewOf(game, me)
	return &v, nil
}

// moveLocked：落子/移动Locked。
func (s *Service) moveLocked(ctx context.Context, me, gameID int64, row, col int) (*GameView, error) {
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
		if me != game.BlackUserID && me != game.WhiteUserID {
			return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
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
		v := viewOf(game, me)
		out = &v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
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
		v := viewOf(game, me)
		return &v, nil
	}
	var winner int64
	if me == game.BlackUserID {
		winner = game.WhiteUserID
	} else {
		winner = game.BlackUserID
	}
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
	v := viewOf(game, me)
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
	if err := minigame.SupersedeOpen(ctx, s.db, "ugb_littlego_game", minigame.HostGuestPair, old.HostUserID, old.GuestUserID, old.ConversationID, now); err != nil {
		return nil, err
	}
	black, white := old.WhiteUserID, old.BlackUserID
	game := &ugb.LittleGoGame{
		ConversationID: old.ConversationID,
		HostUserID:     old.HostUserID,
		GuestUserID:    old.GuestUserID,
		BlackUserID:    black,
		WhiteUserID:    white,
		Board:          openingBoard(),
		TurnUserID:     black,
		Status:         minigame.StatusPlaying,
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

// leaveLocked：离开Locked。
func (s *Service) leaveLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sess := littleGoSession(game)
	if err := minigame.ApplyLeave(ctx, s.db, "ugb_littlego_game", sess, me, now); err != nil {
		return nil, err
	}
	writeLittleGoSession(game, sess)
	v := viewOf(game, me)
	return &v, nil
}

// loadParticipant：加载Participant。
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

// InviteText：邀请Text。
func InviteText(gameID int64) string {
	return minigame.InviteText(minigame.LittleGo, gameID)
}

// Get：获取。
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

// Accept：接受。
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

// Move：落子/移动。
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

// Resign：认输。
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

// Rematch：再来一局。
func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	old, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
	}
	return minigame.WithPairLock(ctx, s.db, "ugb_littlego_game", minigame.HostGuestPair, old.HostUserID, old.GuestUserID, old.ConversationID, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		id, _ := strconv.ParseInt(view.ID, 10, 64)
		var updated time.Time
		if err := tx.Table("ugb_littlego_game").Select("updated_at").Where("id=?", id).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Leave：离开。
func (s *Service) Leave(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_littlego_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.leaveLocked(ctx, me, gameID)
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
