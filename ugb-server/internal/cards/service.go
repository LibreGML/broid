package cards

import (
	"context"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/cards/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cards/service.go
// 搜: 卡牌 Accept GameView Get Invite InviteText New Pass Play Rematch Resign Service GAME_ACTIVE GAME_ENDED GAME_NOT_FOUND INVALID_MOVE NOT_YOUR_TURN VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: GAME_ACTIVE GAME_ENDED GAME_NOT_FOUND INVALID_MOVE NOT_YOUR_TURN VALIDATION_FAILED
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service { return &Service{db: db} }

// GameView 结构体：游戏View。
type GameView struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	HostUserID     string    `json:"hostUserId"`
	GuestUserID    string    `json:"guestUserId"`
	TurnUserID     string    `json:"turnUserId"`
	Status         string    `json:"status"`
	WinnerUserID   *string   `json:"winnerUserId"`
	MyHand         []card    `json:"myHand"`
	MyHandCount    int       `json:"myHandCount"`
	OppHandCount   int       `json:"oppHandCount"`
	LastPlay       *lastPlay `json:"lastPlay"`
	UpdatedAt      string    `json:"updatedAt"`
}

// viewOf：viewOf（见实现）。
func viewOf(g *ugb.CardsGame, me int64, st gameState) GameView {
	var winner *string
	if g.WinnerUserID != nil {
		s := strconv.FormatInt(*g.WinnerUserID, 10)
		winner = &s
	}
	myHand := st.GuestHand
	oppCount := len(st.HostHand)
	if me == g.HostUserID {
		myHand = st.HostHand
		oppCount = len(st.GuestHand)
	}
	// 空手牌必须是 [] 而非 null，否则 Android kotlinx 反序列化 List 失败 →「服务响应异常」
	if myHand == nil {
		myHand = []card{}
	}
	return GameView{
		ID:             strconv.FormatInt(g.ID, 10),
		ConversationID: strconv.FormatInt(g.ConversationID, 10),
		HostUserID:     strconv.FormatInt(g.HostUserID, 10),
		GuestUserID:    strconv.FormatInt(g.GuestUserID, 10),
		TurnUserID:     strconv.FormatInt(g.TurnUserID, 10),
		Status:         g.Status,
		WinnerUserID:   winner,
		MyHand:         myHand,
		MyHandCount:    len(myHand),
		OppHandCount:   oppCount,
		LastPlay:       st.LastPlay,
		UpdatedAt:      g.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

// findActive：findActive（见实现）。
func (s *Service) findActive(ctx context.Context, me, peer, conversationID int64) (*ugb.CardsGame, error) {
	var existing ugb.CardsGame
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

// Invite：邀请。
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
	game := &ugb.CardsGame{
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

// startIfNeeded：启动IfNeeded。
func (s *Service) startIfNeeded(game *ugb.CardsGame, st gameState) gameState {
	if st.Dealt {
		return st
	}
	st = deal()
	game.Status = "PLAYING"
	return st
}

// getLocked：获取Locked。
func (s *Service) getLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	game, err := s.loadParticipant(ctx, me, gameID)
	if err != nil {
		return nil, err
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
	st := parseState(game.StateJSON)
	if game.Status == "WAITING" && me == game.GuestUserID {
		st = s.startIfNeeded(game, st)
		if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
			"status":     "PLAYING",
			"state_json": marshalState(st),
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}).Error; err != nil {
			return nil, err
		}
		game.Status = "PLAYING"
		game.StateJSON = marshalState(st)
	}
	v := viewOf(game, me, st)
	return &v, nil
}

// playLocked：出牌/行动Locked。
func (s *Service) playLocked(ctx context.Context, me, gameID int64, cardID string) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var game ugb.CardsGame
		if err := tx.Where("id = ?", gameID).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		if me != game.HostUserID && me != game.GuestUserID {
			return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		st := parseState(game.StateJSON)
		if game.Status == "WAITING" {
			st = s.startIfNeeded(&game, st)
			game.Status = "PLAYING"
		}
		if game.Status != "PLAYING" {
			return minigame.Failure(409, "GAME_ENDED", "对局已结束")
		}
		if game.TurnUserID != me {
			return minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
		}
		res, ok := playCard(st, me, game.HostUserID, game.GuestUserID, cardID)
		if !ok {
			return minigame.Failure(400, "INVALID_MOVE", "不能出这张牌")
		}
		st = res.State
		updates := map[string]any{
			"state_json": marshalState(st),
			"status":     game.Status,
			"updated_at": minigame.NextRevision(game.UpdatedAt),
			"version":    gorm.Expr("version + 1"),
		}
		if res.Win {
			game.Status = "FINISHED"
			game.WinnerUserID = &res.Winner
			updates["status"] = "FINISHED"
			updates["winner_user_id"] = res.Winner
		} else {
			game.TurnUserID = otherPlayer(me, game.HostUserID, game.GuestUserID)
			updates["turn_user_id"] = game.TurnUserID
		}
		if err := tx.Model(&ugb.CardsGame{}).Where("id = ?", game.ID).Updates(updates).Error; err != nil {
			return err
		}
		game.StateJSON = marshalState(st)
		v := viewOf(&game, me, st)
		out = &v
		return nil
	})
	return out, err
}

// passLocked：过牌Locked。
func (s *Service) passLocked(ctx context.Context, me, gameID int64) (*GameView, error) {
	var out *GameView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var game ugb.CardsGame
		if err := tx.Where("id = ?", gameID).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		if me != game.HostUserID && me != game.GuestUserID {
			return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		if game.Status != "PLAYING" {
			return minigame.Failure(409, "GAME_ENDED", "对局已结束")
		}
		if game.TurnUserID != me {
			return minigame.Failure(409, "NOT_YOUR_TURN", "还没轮到你")
		}
		st := parseState(game.StateJSON)
		next, ok := passTurn(st, me)
		if !ok {
			return minigame.Failure(400, "INVALID_MOVE", "现在不能过牌")
		}
		st = next
		game.TurnUserID = otherPlayer(me, game.HostUserID, game.GuestUserID)
		if err := tx.Model(&ugb.CardsGame{}).Where("id = ?", game.ID).Updates(map[string]any{
			"state_json":   marshalState(st),
			"turn_user_id": game.TurnUserID,
			"updated_at":   minigame.NextRevision(game.UpdatedAt),
			"version":      gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		game.StateJSON = marshalState(st)
		v := viewOf(&game, me, st)
		out = &v
		return nil
	})
	return out, err
}

// otherPlayer：otherPlayer（见实现）。
func otherPlayer(me, host, guest int64) int64 {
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
	if game.Status != "PLAYING" && game.Status != "WAITING" {
		st := parseState(game.StateJSON)
		v := viewOf(game, me, st)
		return &v, nil
	}
	winner := otherPlayer(me, game.HostUserID, game.GuestUserID)
	game.Status = "FINISHED"
	game.WinnerUserID = &winner
	if err := s.db.WithContext(ctx).Model(game).Updates(map[string]any{
		"status": "FINISHED", "winner_user_id": winner, "updated_at": minigame.NextRevision(game.UpdatedAt), "version": gorm.Expr("version + 1"),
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
	if old.Status != "FINISHED" && old.Status != "DRAW" {
		return nil, minigame.Failure(409, "GAME_ACTIVE", "当前对局尚未结束")
	}
	st := deal()
	turn := old.GuestUserID
	if err := s.db.WithContext(ctx).Model(old).Updates(map[string]any{
		"turn_user_id": turn, "status": "PLAYING", "winner_user_id": nil,
		"state_json": marshalState(st), "updated_at": minigame.NextRevision(old.UpdatedAt), "version": gorm.Expr("version + 1"),
	}).Error; err != nil {
		return nil, err
	}
	old.TurnUserID = turn
	old.Status = "PLAYING"
	old.WinnerUserID = nil
	v := viewOf(old, me, st)
	return &v, nil
}

// loadParticipant：加载Participant。
func (s *Service) loadParticipant(ctx context.Context, me, gameID int64) (*ugb.CardsGame, error) {
	var game ugb.CardsGame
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
func InviteText(gameID int64) string { return minigame.InviteText(minigame.Cards, gameID) }

// Get：获取。
func (s *Service) Get(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_cards_game", gameID, me, false, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.getLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_cards_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Accept：接受。
func (s *Service) Accept(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_cards_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.acceptLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_cards_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Play：出牌/行动。
func (s *Service) Play(ctx context.Context, me, gameID int64, cardID string) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_cards_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.playLocked(ctx, me, gameID, cardID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_cards_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Pass：过牌。
func (s *Service) Pass(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_cards_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.passLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_cards_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Resign：认输。
func (s *Service) Resign(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_cards_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.resignLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_cards_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}

// Rematch：再来一局。
func (s *Service) Rematch(ctx context.Context, me, gameID int64) (*GameView, error) {
	return minigame.WithGameLock(ctx, s.db, "ugb_cards_game", gameID, me, true, func(tx *gorm.DB) (*GameView, error) {
		scoped := &Service{db: tx}
		view, err := scoped.rematchLocked(ctx, me, gameID)
		if err != nil || view == nil {
			return view, err
		}
		var updated time.Time
		if err := tx.Table("ugb_cards_game").Select("updated_at").Where("id=?", gameID).Scan(&updated).Error; err != nil {
			return nil, err
		}
		view.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
		return view, nil
	})
}
