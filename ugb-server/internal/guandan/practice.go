package guandan

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/guandan/engine"
	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/guandan/practice.go — 本文件职责：练习场（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/practice.go
// 搜: 掼蛋 出牌 练习场 机器人 BotAct Practice guandan tick failed live hosting 托管 AUTH_UNAUTHORIZED
// API: （本文件无直接路由字符串）
// ERR: AUTH_UNAUTHORIZED
const practiceBotBase int64 = 8888000001

// isPracticeBot：is练习场Bot。
func isPracticeBot(uid int64) bool {
	return uid >= practiceBotBase && uid < practiceBotBase+10
}

// isPracticeMatch：is练习场匹配。
func isPracticeMatch(ref string) bool {
	return strings.HasPrefix(ref, "practice:")
}

// practiceBotNickname：练习场BotNickname。
func practiceBotNickname(seat int) string {
	switch seat {
	case 1:
		return "练习·下家"
	case 2:
		return "练习·对家"
	case 3:
		return "练习·上家"
	default:
		return "练习机器人"
	}
}

// Practice starts a solo debug/practice hand: caller + 3 bots, dealt immediately.
// Bots auto-act on each poll/play so the table UI can be driven with one account.
// Tapping 练习局 always deals a fresh table; a leftover practice mid-hand is
// resigned first so the player is not stuck in a late 1v1 “一直我先出” endgame.
// Real (non-practice) active matches still reconnect via Get.
// Practice 练习场：1 人 + 3 机器人。
func (s *Service) Practice(ctx context.Context, me int64) (*View, error) {
	if me <= 0 {
		return nil, minigame.Failure(401, "AUTH_UNAUTHORIZED", "请先登录")
	}
	if active, err := ActiveGameID(ctx, s.db, me); err != nil {
		return nil, err
	} else if active > 0 {
		var ref string
		if err := s.db.WithContext(ctx).Table("ugb_guandan_game").
			Select("match_ref").Where("id = ?", active).Scan(&ref).Error; err != nil {
			return nil, err
		}
		if !isPracticeMatch(ref) {
			return s.Get(ctx, me, active)
		}
		if _, err := s.Resign(ctx, me, active); err != nil {
			return nil, err
		}
	}

	now := s.now()
	var gameID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Drop any leftover solo queue so ticket status does not fight IN_GAME.
		if err := tx.Model(&ugb.MatchTicket{}).
			Where("user_id = ? AND status = ?", me, "QUEUED").
			Updates(map[string]any{"status": "CANCELLED"}).Error; err != nil {
			return err
		}
		seats := [4]int64{me, practiceBotBase, practiceBotBase + 1, practiceBotBase + 2}
		id, err := CreateGame(tx, seats, fmt.Sprintf("practice:%d", me), true, now)
		if err != nil {
			return err
		}
		gameID = id
		return nil
	})
	if err != nil {
		return nil, err
	}
	// First paint without resolving bots — if seat1 (下家 B1) leads, the UI
	// must show「出牌中」before a poll steps them; Get would eat that turn.
	return s.withGame(ctx, me, gameID, false, false, func(*engine.State, int) error { return nil })
}

// resolveBots advances bot seats: practice bots (so UI debug does not wait
// for the normal 30s turn timeout) and any 托管 seat in every match. Only one
// step per call so the client can paint each bot play/pass — collapsing 48
// steps made every response look like "always my lead" with an empty trick.
// resolveBots：resolveBots（见实现）。
func resolveBots(st *engine.State, players []ugb.GuandanPlayer, matchRef string, rng *rand.Rand, now time.Time) {
	practice := isPracticeMatch(matchRef)
	seatUser := map[int]int64{}
	for _, p := range players {
		seatUser[p.Seat] = p.UserID
	}
	// Bot must keep the turn briefly; otherwise a Get right after Play/Pass eats
	// B1's turn before the client can show it.
	const botTurnPaintMs int64 = 1600
	switch st.Phase {
	case engine.PhasePlaying:
		if st.Hosted[st.Turn] {
			st.StepHosted(rng, now)
			return
		}
		if !practice || !isPracticeBot(seatUser[st.Turn]) {
			return
		}
		remain := st.DeadlineMs - now.UnixMilli()
		elapsed := engine.TurnTimeout.Milliseconds() - remain
		if elapsed < botTurnPaintMs {
			return
		}
		st.BotActForced(rng, now)
	case engine.PhaseReady, engine.PhaseSettling:
		if !practice {
			return
		}
		st.DeadlineMs = now.UnixMilli() - 1
		st.Advance(rng, now)
	}
}
