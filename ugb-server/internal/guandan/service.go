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

// 文件 ugb-server/internal/guandan/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/service.go
// 搜: 掼蛋 出牌 练习场 机器人 BotAct Practice guandan tick failed live hosting 托管 ActiveGameID CreateGame Get New Pass Play Ready Resign Service SetHosting GAME_NOT_FOUND GAME_VERSION_CONFLICT
// API: （本文件无直接路由字符串）
// ERR: GAME_NOT_FOUND GAME_VERSION_CONFLICT
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	db  *gorm.DB
	now func() time.Time
	hub *hub
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service { return &Service{db: db, now: time.Now, hub: newHub()} }

// ActiveStatuses are the game statuses that still hold the players.
var ActiveStatuses = []string{engine.PhaseReady, engine.PhasePlaying, engine.PhaseSettling}

// CreateGame：创建游戏。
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
// ActiveGameID：Active游戏ID。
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
// Get：获取。
func (s *Service) Get(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, false, true, func(*engine.State, int) error { return nil })
}

// Ready：就绪。
func (s *Service) Ready(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, false, true, func(st *engine.State, seat int) error {
		return st.SetReady(nil, seat, s.now())
	})
}

// Play：出牌/行动。
func (s *Service) Play(ctx context.Context, me, id int64, cardIDs []string) (*View, error) {
	// advanceBots=false: keep turn on the next seat so the client can paint it
	// (下家 B1 etc.) before the following Get steps the bot.
	return s.withGame(ctx, me, id, true, false, func(st *engine.State, seat int) error {
		return st.PlayCards(seat, cardIDs, s.now())
	})
}

// Pass：过牌。
func (s *Service) Pass(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, true, false, func(st *engine.State, seat int) error {
		return st.Pass(seat, s.now())
	})
}

// SetHosting toggles 托管 for the caller. Turning it on during the caller's
// turn lets the bot act right away (advanceBots=true).
// SetHosting：设置托管。
func (s *Service) SetHosting(ctx context.Context, me, id int64, on bool) (*View, error) {
	return s.withGame(ctx, me, id, false, true, func(st *engine.State, seat int) error {
		return st.SetHosted(seat, on)
	})
}

// Resign：认输。
func (s *Service) Resign(ctx context.Context, me, id int64) (*View, error) {
	return s.withGame(ctx, me, id, false, true, func(st *engine.State, seat int) error {
		return st.Resign(seat, s.now())
	})
}

// withGame locks the row for the whole read/advance/decide/write cycle.
// Deadlines (ready / turn / settle) advance lazily here, driven by polling.
// advanceBots runs one practice-bot / 托管 step per call; false on Play/Pass
// and the initial Practice snapshot so each seat's turn is visible on the table.
// withGame：with游戏。
func (s *Service) withGame(ctx context.Context, me, id int64, checkRevision, advanceBots bool, fn func(*engine.State, int) error) (*View, error) {
	var out *View
	var due int64
	changed := false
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
		now := s.now()
		rng := rand.New(rand.NewPCG(uint64(now.UnixNano()), uint64(id)))
		st.Advance(rng, now)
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
		if advanceBots {
			resolveBots(&st, players, game.MatchRef, rng, now)
		}
		raw, err := json.Marshal(st)
		if err != nil {
			return err
		}
		if string(raw) != before {
			if err := s.persist(tx, &game, players, &st, string(raw)); err != nil {
				return err
			}
			changed = true
		}
		due = nextDue(&st, game.MatchRef)
		out = buildView(&game, players, &st, seat, s.loadProfiles(tx, players))
		return nil
	})
	if err == nil {
		s.hub.schedule(id, due)
		if changed {
			s.hub.notify(id)
		}
	}
	return out, err
}

// persist：persist（见实现）。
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

// seatProfile 结构体：座位Profile。
type seatProfile struct {
	Nickname  string
	AvatarURL string
}

// loadProfiles：加载Profiles。
func (s *Service) loadProfiles(tx *gorm.DB, players []ugb.GuandanPlayer) map[int64]seatProfile {
	ids := make([]int64, 0, len(players))
	for _, p := range players {
		if isPracticeBot(p.UserID) {
			continue
		}
		ids = append(ids, p.UserID)
	}
	out := map[int64]seatProfile{}
	if len(ids) == 0 {
		return out
	}
	var rows []struct {
		ID               int64   `gorm:"column:id"`
		Nickname         string  `gorm:"column:nickname"`
		AvatarPath       *string `gorm:"column:avatarPath"`
		AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
	}
	// 与 /me、语聊房一致：上传头像覆盖平台预设；失败不阻断对局。
	err := tx.Table("`User` AS u").
		Select("u.id AS id, u.nickname AS nickname, avatar.path AS avatarPath, media.path AS avatarUploadPath").
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("u.id IN ?", ids).
		Scan(&rows).Error
	if err != nil {
		return out
	}
	for _, r := range rows {
		out[r.ID] = seatProfile{
			Nickname:  r.Nickname,
			AvatarURL: resolveSeatAvatarURL(r.AvatarPath, r.AvatarUploadPath),
		}
	}
	return out
}

// formatID：formatID（见实现）。
func formatID(id int64) string { return strconv.FormatInt(id, 10) }
