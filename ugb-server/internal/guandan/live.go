package guandan

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/guandan/engine"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/guandan/live.go — 本文件职责：live（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/live.go
// 搜: 掼蛋 出牌 练习场 机器人 BotAct Practice guandan tick failed live hosting 托管 GetWait Run Tick
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 服务端主动推进 + 长轮询：
//   - hub.due 记录每局下一次需要推进的时刻（超时 / 托管思考 / 练习机器人），
//     Run 里的定时器到点就推进，不再依赖有人轮询（四家都离线也能打完）。
//   - hub.waiters 让 GET ?wait=<revision> 在本实例有写入时立刻醒来；跨实例
//     写入靠每 waitPollInterval 查一次 updated_at 兜底。
const (
	tickInterval     = 250 * time.Millisecond
	sweepInterval    = 10 * time.Second
	waitPollInterval = 400 * time.Millisecond
	// MaxLongPoll stays below the client read timeout (20s) and the
	// OpenResty / http.Server 30s timeouts.
	MaxLongPoll = 15 * time.Second
	// botPaintDelay mirrors resolveBots: practice bots keep the turn this long.
	botPaintDelay = 1600 * time.Millisecond
)

// hub 结构体：hub（见实现）。
type hub struct {
	mu      sync.Mutex
	due     map[int64]int64 // game id → unix ms
	waiters map[int64]chan struct{}
}

// newHub：构造Hub。
func newHub() *hub {
	return &hub{due: map[int64]int64{}, waiters: map[int64]chan struct{}{}}
}

// schedule：schedule（见实现）。
func (h *hub) schedule(id, atMs int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if atMs <= 0 {
		delete(h.due, id)
		return
	}
	h.due[id] = atMs
}

// takeDue：takeDue（见实现）。
func (h *hub) takeDue(nowMs int64) []int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []int64
	for id, at := range h.due {
		if at <= nowMs {
			out = append(out, id)
			delete(h.due, id)
		}
	}
	return out
}

// waitCh：waitCh（见实现）。
func (h *hub) waitCh(id int64) <-chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.waiters[id]
	if !ok {
		ch = make(chan struct{})
		h.waiters[id] = ch
	}
	return ch
}

// notify：回调/通知。
func (h *hub) notify(id int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.waiters[id]; ok {
		close(ch)
		delete(h.waiters, id)
	}
}

// nextDue is when the server must next advance st without any client poll.
// Practice tables: bots (seats 1–3) are always driven so long-polling clients
// see them play; the human's own timeout is only driven while 托管, so an
// abandoned practice game parks on the human's turn instead of playing out.
// nextDue：nextDue（见实现）。
func nextDue(st *engine.State, matchRef string) int64 {
	if st.Phase == engine.PhaseFinished || st.DeadlineMs <= 0 {
		return 0
	}
	practice := isPracticeMatch(matchRef)
	turnStart := st.DeadlineMs - engine.TurnTimeout.Milliseconds()
	if st.Phase == engine.PhasePlaying {
		if st.Hosted[st.Turn] {
			return turnStart + engine.HostedThinkDelay.Milliseconds()
		}
		if practice {
			if st.Turn != 0 {
				return turnStart + botPaintDelay.Milliseconds()
			}
			return 0
		}
		return st.DeadlineMs
	}
	return st.DeadlineMs
}

// Run drives deadlines and 托管 seats until ctx ends. Safe on several API
// instances at once: every step runs under the game row lock.
// Run 启动前检查表结构、归属、迁移版本；不对就拒绝启动。
func (s *Service) Run(ctx context.Context) {
	s.sweep(ctx)
	tick := time.NewTicker(tickInterval)
	sweep := time.NewTicker(sweepInterval)
	defer tick.Stop()
	defer sweep.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sweep.C:
			s.sweep(ctx)
		case <-tick.C:
			for _, id := range s.hub.takeDue(s.now().UnixMilli()) {
				stepCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
				if err := s.Tick(stepCtx, id); err != nil && ctx.Err() == nil {
					slog.Warn("guandan tick failed", "game", id, "error", err)
				}
				cancel()
			}
		}
	}
}

// sweep：sweep（见实现）。
func (s *Service) sweep(ctx context.Context) {
	var rows []struct {
		ID        int64  `gorm:"column:id"`
		MatchRef  string `gorm:"column:match_ref"`
		StateJSON string `gorm:"column:state_json"`
	}
	qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.db.WithContext(qctx).Model(&ugb.GuandanGame{}).
		Select("id, match_ref, state_json").
		Where("status IN ?", ActiveStatuses).
		Order("id DESC").Limit(2000).Scan(&rows).Error; err != nil {
		return
	}
	for _, r := range rows {
		var st engine.State
		if json.Unmarshal([]byte(r.StateJSON), &st) != nil {
			continue
		}
		s.hub.schedule(r.ID, nextDue(&st, r.MatchRef))
	}
}

// Tick advances one game server-side (timeouts, 托管, next hand).
// Tick：Tick（见实现）。
func (s *Service) Tick(ctx context.Context, id int64) error {
	var changed bool
	var due int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var game ugb.GuandanGame
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		var players []ugb.GuandanPlayer
		if err := tx.Where("game_id = ?", id).Order("seat").Find(&players).Error; err != nil {
			return err
		}
		if len(players) != engine.PlayersPerGame {
			return nil
		}
		var st engine.State
		if err := json.Unmarshal([]byte(game.StateJSON), &st); err != nil {
			return err
		}
		now := s.now()
		rng := rand.New(rand.NewPCG(uint64(now.UnixNano()), uint64(id)))
		if !isPracticeMatch(game.MatchRef) {
			st.Advance(rng, now)
		}
		resolveBots(&st, players, game.MatchRef, rng, now)
		due = nextDue(&st, game.MatchRef)
		raw, err := json.Marshal(st)
		if err != nil {
			return err
		}
		if string(raw) == game.StateJSON {
			return nil
		}
		changed = true
		return s.persist(tx, &game, players, &st, string(raw))
	})
	if err != nil {
		return err
	}
	s.hub.schedule(id, due)
	if changed {
		s.hub.notify(id)
	}
	return nil
}

// GetWait：获取Wait。
func (s *Service) GetWait(ctx context.Context, me, id int64, wait string) (*View, error) {
	view, err := s.Get(ctx, me, id)
	if err != nil || wait == "" || view.UpdatedAt != wait {
		return view, err
	}
	deadline := time.NewTimer(MaxLongPoll)
	defer deadline.Stop()
	for {
		ch := s.hub.waitCh(id)
		select {
		case <-ctx.Done():
			return view, nil
		case <-deadline.C:
			return s.Get(ctx, me, id)
		case <-ch:
		case <-time.After(waitPollInterval):
		}
		var updated time.Time
		if err := s.db.WithContext(ctx).Model(&ugb.GuandanGame{}).
			Select("updated_at").Where("id = ?", id).Scan(&updated).Error; err != nil {
			return view, nil
		}
		if updated.UTC().Format(time.RFC3339Nano) != wait {
			return s.Get(ctx, me, id)
		}
	}
}
