// Package guandan owns 2v2 掼蛋 games: persistence, per-seat views and the
// HTTP surface. Rules live in guandan/engine; seating comes from matchmaking.
package guandan

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/guandan/engine"
	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type Service struct {
	db  *gorm.DB
	now func() time.Time
}

func New(db *gorm.DB) *Service { return &Service{db: db, now: time.Now} }

// ActiveStatuses are the game statuses that still hold the players.
var ActiveStatuses = []string{engine.PhaseReady, engine.PhasePlaying, engine.PhaseSettling}

// CreateGame seats four users (index = seat; 0/2 team A, 1/3 team B) inside
// the caller's transaction. allReady skips the ready phase (private rooms).
func CreateGame(tx *gorm.DB, seats [4]int64, matchRef string, allReady bool, now time.Time) (int64, error) {
	seen := map[int64]bool{}
	for _, uid := range seats {
		if uid <= 0 || seen[uid] {
			return 0, errors.New("guandan: invalid seat assignment")
		}
		seen[uid] = true
	}
	st := engine.NewGame(nil, now, allReady)
	raw, err := json.Marshal(st)
	if err != nil {
		return 0, err
	}
	game := &ugb.GuandanGame{MatchRef: matchRef, LevelRank: st.Level, Status: st.Phase, StateJSON: string(raw)}
	if err := tx.Create(game).Error; err != nil {
		return 0, err
	}
	players := make([]ugb.GuandanPlayer, 0, 4)
	for seat, uid := range seats {
		players = append(players, ugb.GuandanPlayer{
			GameID: game.ID, Seat: seat, UserID: uid, Team: engine.TeamOf(seat),
			HandCount: len(st.Hands[seat]), Active: true,
		})
	}
	if err := tx.Create(&players).Error; err != nil {
		return 0, err
	}
	return game.ID, nil
}

// ActiveGameID returns the user's unfinished game (断线重连 entry), or 0.
func ActiveGameID(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	var id int64
	err := db.WithContext(ctx).Table("ugb_guandan_player AS p").
		Select("p.game_id").
		Joins("JOIN ugb_guandan_game g ON g.id = p.game_id").
		Where("p.user_id = ? AND p.active = 1 AND g.status IN ?", userID, ActiveStatuses).
		Order("p.game_id DESC").Limit(1).Scan(&id).Error
	return id, err
}

// ---- public operations -------------------------------------------------------

func (s *Service) Get(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, false, func(*engine.State, int) error { return nil })
}

func (s *Service) Ready(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, false, func(st *engine.State, seat int) error {
		return st.SetReady(nil, seat, s.now())
	})
}

func (s *Service) Play(ctx context.Context, me, id int64, cardIDs []string) (*View, error) {
	return s.withGame(ctx, me, id, true, func(st *engine.State, seat int) error {
		return st.PlayCards(seat, cardIDs, s.now())
	})
}

func (s *Service) Pass(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, true, func(st *engine.State, seat int) error {
		return st.Pass(seat, s.now())
	})
}

func (s *Service) Resign(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, false, func(st *engine.State, seat int) error {
		return st.Resign(seat, s.now())
	})
}

// withGame locks the row for the whole read/advance/decide/write cycle.
// Deadlines (ready / turn / settle) advance lazily here, driven by polling.
func (s *Service) withGame(ctx context.Context, me, id int64, checkRevision bool, fn func(*engine.State, int) error) (*View, error) {
	var out *View
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var game ugb.GuandanGame
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&game).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
			}
			return err
		}
		var players []ugb.GuandanPlayer
		if err := tx.Where("game_id = ?", id).Order("seat").Find(&players).Error; err != nil {
			return err
		}
		seat := -1
		for _, p := range players {
			if p.UserID == me {
				seat = p.Seat
			}
		}
		if seat < 0 || len(players) != engine.PlayersPerGame {
			return minigame.Failure(404, "GAME_NOT_FOUND", "对局不存在")
		}
		if expected, ok := minigame.RevisionFrom(ctx); checkRevision && ok {
			revision, err := time.Parse(time.RFC3339Nano, expected)
			if err != nil || !game.UpdatedAt.Equal(revision) {
				return minigame.Failure(409, "GAME_VERSION_CONFLICT", "对局已更新，请刷新后重试")
			}
		}
		var st engine.State
		if err := json.Unmarshal([]byte(game.StateJSON), &st); err != nil {
			return err
		}
		before := game.StateJSON
		rng := rand.New(rand.NewPCG(uint64(s.now().UnixNano()), uint64(id)))
		st.Advance(rng, s.now())
		if err := fn(&st, seat); err != nil {
			var rule *engine.RuleError
			if errors.As(err, &rule) {
				if rule.Code == "NOT_YOUR_TURN" || rule.Code == "GAME_NOT_PLAYING" {
					return minigame.Failure(409, rule.Code, rule.Message)
				}
				return minigame.Failure(400, rule.Code, rule.Message)
			}
			return err
		}
		raw, err := json.Marshal(st)
		if err != nil {
			return err
		}
		if string(raw) != before {
			if err := s.persist(tx, &game, players, &st, string(raw)); err != nil {
				return err
			}
		}
		out = buildView(&game, players, &st, seat, s.loadNames(tx, players))
		return nil
	})
	return out, err
}

func (s *Service) persist(tx *gorm.DB, game *ugb.GuandanGame, players []ugb.GuandanPlayer, st *engine.State, raw string) error {
	updates := map[string]any{
		"state_json": raw,
		"status":     st.Phase,
		"level_rank": st.Level,
		"updated_at": minigame.NextRevision(game.UpdatedAt),
		"version":    gorm.Expr("version + 1"),
	}
	if st.Phase == engine.PhaseFinished {
		updates["winner_team"] = st.WinnerTeam
	}
	if err := tx.Model(&ugb.GuandanGame{}).Where("id = ?", game.ID).Updates(updates).Error; err != nil {
		return err
	}
	if err := tx.Where("id = ?", game.ID).Take(game).Error; err != nil {
		return err
	}
	for i := range players {
		count := len(st.Hands[players[i].Seat])
		active := st.Phase != engine.PhaseFinished
		if players[i].HandCount == count && players[i].Active == active {
			continue
		}
		players[i].HandCount = count
		players[i].Active = active
		if err := tx.Model(&ugb.GuandanPlayer{}).
			Where("game_id = ? AND seat = ?", game.ID, players[i].Seat).
			Updates(map[string]any{"hand_count": count, "active": active}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) loadNames(tx *gorm.DB, players []ugb.GuandanPlayer) map[int64]string {
	ids := make([]int64, 0, len(players))
	for _, p := range players {
		ids = append(ids, p.UserID)
	}
	var rows []struct {
		ID       int64  `gorm:"column:id"`
		Nickname string `gorm:"column:nickname"`
	}
	names := map[int64]string{}
	if err := tx.Table("User").Select("id, nickname").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return names // names are cosmetic; never fail the game on them
	}
	for _, r := range rows {
		names[r.ID] = r.Nickname
	}
	return names
}

func formatID(id int64) string { return strconv.FormatInt(id, 10) }
