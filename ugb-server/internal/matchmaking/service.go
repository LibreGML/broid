// Package matchmaking is the shared queue / party / private-room skeleton
// (ADR 0007). Guandan is the first consumer; FIGHT is reserved.
package matchmaking

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/guandan"
	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/matchmaking/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/matchmaking/service.go
// 搜: 匹配 排队 组队 私房 房间码 Enqueue CreateRoom Cancel New Service Status Ticket
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	GameGuandan = "GUANDAN"
	GameFight   = "FIGHT"

	ModeSolo  = "SOLO"
	ModeParty = "PARTY"

	TicketQueued    = "QUEUED"
	TicketMatched   = "MATCHED"
	TicketCancelled = "CANCELLED"
	TicketExpired   = "EXPIRED"

	PartyOpen      = "OPEN"
	PartyQueued    = "QUEUED"
	PartyMatched   = "MATCHED"
	PartyDisbanded = "DISBANDED"

	MemberInvited = "INVITED"
	MemberJoined  = "JOINED"
	MemberLeft    = "LEFT"

	RoomOpen    = "OPEN"
	RoomStarted = "STARTED"
	RoomClosed  = "CLOSED"

	// QueueTimeout: tickets older than this expire (spec §3.2 建议 120s).
	QueueTimeout = 120 * time.Second
	// StaleAfter: a ticket whose owner stopped polling is skipped by pairing.
	StaleAfter = 15 * time.Second
	// pollMatchAfter: polls only retry pairing for tickets older than this.
	pollMatchAfter = 4 * time.Second
	partySize      = 2
	tableSize      = 4
)

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service { return &Service{db: db, now: time.Now} }

// fail：失败构造。
func fail(status int, code, msg string) error { return minigame.Failure(status, code, msg) }

// validateGameType：校验游戏Type。
func validateGameType(gameType string) error {
	switch gameType {
	case GameGuandan:
		return nil
	case GameFight:
		return fail(400, "GAME_TYPE_UNSUPPORTED", "标枪匹配暂未开放，请通过私聊邀请")
	default:
		return fail(400, "VALIDATION_FAILED", "玩法类型不合法")
	}
}

// ensureNotInGame 已有进行中的掼蛋局则拒绝再进匹配。
func (s *Service) ensureNotInGame(tx *gorm.DB, me int64) error {
	id, err := guandan.ActiveGameID(context.Background(), tx, me)
	if err != nil {
		return err
	}
	if id > 0 {
		return fail(409, "ALREADY_IN_GAME", "你有进行中的掼蛋对局，请先回到牌桌")
	}
	return nil
}

// lockQueue：锁Queue。
func (s *Service) lockQueue(tx *gorm.DB, gameType string) error {
	var row struct{ GameType string }
	err := tx.Table("ugb_match_queue_lock").Select("game_type").
		Clauses(clause.Locking{Strength: "UPDATE"}).Where("game_type = ?", gameType).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fail(400, "VALIDATION_FAILED", "玩法类型不合法")
	}
	return err
}

// ---- status / ticket --------------------------------------------------------

// Status is the single resume point for the lobby (断线重连): it tells the
// client whether it is in a game, queued, seated in a room or in a party.
// Status 结构体：状态。
type Status struct {
	Status         string  `json:"status"` // IDLE | QUEUED | MATCHED | IN_GAME | IN_ROOM | IN_PARTY
	TicketID       *string `json:"ticketId"`
	GameType       string  `json:"gameType"`
	Mode           string  `json:"mode"`
	GameID         *string `json:"gameId"`
	RoomID         *string `json:"roomId"`
	PartyID        *string `json:"partyId"`
	QueuedSeconds  int     `json:"queuedSeconds"`
	TimeoutSeconds int     `json:"timeoutSeconds"`
}

// strPtr：strPtr（见实现）。
func strPtr(id int64) *string {
	if id <= 0 {
		return nil
	}
	s := strconv.FormatInt(id, 10)
	return &s
}

// Ticket：Ticket（见实现）。
func (s *Service) Ticket(ctx context.Context, me int64) (*Status, error) {
	var out *Status
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := s.now()
		var ticket ugb.MatchTicket
		err := tx.Where("user_id = ? AND status IN ?", me, []string{TicketQueued, TicketMatched}).
			Order("id DESC").Take(&ticket).Error
		hasTicket := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if hasTicket && ticket.Status == TicketQueued {
			if now.Sub(ticket.CreatedAt) > QueueTimeout {
				if err := s.lockQueue(tx, ticket.GameType); err != nil {
					return err
				}
				if err := s.cancelTickets(tx, ticket, TicketExpired); err != nil {
					return err
				}
				hasTicket = false
			} else {
				if err := tx.Model(&ugb.MatchTicket{}).Where("id = ?", ticket.ID).
					Update("last_seen_at", now).Error; err != nil {
					return err
				}
				if now.Sub(ticket.CreatedAt) > pollMatchAfter {
					if err := s.lockQueue(tx, ticket.GameType); err != nil {
						return err
					}
					if err := s.tryMatch(tx, ticket.GameType, ticket.Mode, now); err != nil {
						return err
					}
					if err := tx.Where("id = ?", ticket.ID).Take(&ticket).Error; err != nil {
						return err
					}
				}
			}
		}
		st, err := s.statusOf(tx, me, now)
		if err != nil {
			return err
		}
		out = st
		return nil
	})
	return out, err
}

// statusOf：状态Of。
func (s *Service) statusOf(tx *gorm.DB, me int64, now time.Time) (*Status, error) {
	st := &Status{Status: "IDLE", GameType: GameGuandan, TimeoutSeconds: int(QueueTimeout.Seconds())}
	if gameID, err := guandan.ActiveGameID(context.Background(), tx, me); err != nil {
		return nil, err
	} else if gameID > 0 {
		st.Status = "IN_GAME"
		st.GameID = strPtr(gameID)
	}
	var ticket ugb.MatchTicket
	err := tx.Where("user_id = ? AND status = ?", me, TicketQueued).Order("id DESC").Take(&ticket).Error
	if err == nil {
		st.TicketID = strPtr(ticket.ID)
		st.Mode = ticket.Mode
		st.GameType = ticket.GameType
		st.QueuedSeconds = int(now.Sub(ticket.CreatedAt).Seconds())
		if ticket.PartyID != nil {
			st.PartyID = strPtr(*ticket.PartyID)
		}
		if st.Status == "IDLE" {
			st.Status = "QUEUED"
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if roomID, err := s.openRoomOf(tx, me); err != nil {
		return nil, err
	} else if roomID > 0 {
		st.RoomID = strPtr(roomID)
		if st.Status == "IDLE" {
			st.Status = "IN_ROOM"
		}
	}
	if st.PartyID == nil {
		if partyID, err := s.openPartyOf(tx, me); err != nil {
			return nil, err
		} else if partyID > 0 {
			st.PartyID = strPtr(partyID)
			if st.Status == "IDLE" {
				st.Status = "IN_PARTY"
			}
		}
	}
	return st, nil
}


// ---- queue -------------------------------------------------------------------
// Enqueue 入队（单人或整队）；会先退出其它队伍。
func (s *Service) Enqueue(ctx context.Context, me int64, gameType, mode string, partyID int64) (*Status, error) {
	if err := validateGameType(gameType); err != nil {
		return nil, err
	}
	if mode != ModeSolo && mode != ModeParty {
		return nil, fail(400, "VALIDATION_FAILED", "匹配模式不合法")
	}
	var out *Status
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := s.now()
		if err := s.lockQueue(tx, gameType); err != nil {
			return err
		}
		if err := s.ensureNotInGame(tx, me); err != nil {
			return err
		}
		var existing ugb.MatchTicket
		err := tx.Where("user_id = ? AND status = ?", me, TicketQueued).Take(&existing).Error
		if err == nil {
			if existing.Mode == mode && (mode == ModeSolo || (existing.PartyID != nil && *existing.PartyID == partyID)) {
				st, err := s.statusOf(tx, me, now)
				out = st
				return err
			}
			return fail(409, "ALREADY_QUEUED", "你已在其他队列中，请先取消")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if roomID, err := s.openRoomOf(tx, me); err != nil {
			return err
		} else if roomID > 0 {
			return fail(409, "ALREADY_IN_ROOM", "你在私人房间中，请先退出房间")
		}
		if mode == ModeSolo {
			if err := tx.Create(&ugb.MatchTicket{UserID: me, GameType: gameType, Mode: ModeSolo, Status: TicketQueued, LastSeenAt: now}).Error; err != nil {
				return err
			}
		} else {
			if err := s.enqueueParty(tx, me, gameType, partyID, now); err != nil {
				return err
			}
		}
		if err := s.tryMatch(tx, gameType, mode, now); err != nil {
			return err
		}
		st, err := s.statusOf(tx, me, now)
		out = st
		return err
	})
	return out, err
}

// enqueueParty：入队派对/语聊房。
func (s *Service) enqueueParty(tx *gorm.DB, me int64, gameType string, partyID int64, now time.Time) error {
	party, members, err := s.lockParty(tx, partyID, me)
	if err != nil {
		return err
	}
	if party.LeaderID != me {
		return fail(403, "PARTY_FORBIDDEN", "只有队长可以开始匹配")
	}
	if party.GameType != gameType {
		return fail(400, "VALIDATION_FAILED", "玩法类型与队伍不一致")
	}
	if party.Status != PartyOpen {
		return fail(409, "PARTY_STATE", "队伍当前状态不能排队")
	}
	joined := joinedMembers(members)
	if len(joined) != partySize {
		return fail(409, "PARTY_NOT_FULL", "需要两名队员才能组队匹配")
	}
	for _, m := range joined {
		if !m.Ready {
			return fail(409, "PARTY_NOT_READY", "队员尚未准备")
		}
		if m.UserID != me {
			if err := s.ensureNotInGame(tx, m.UserID); err != nil {
				return fail(409, "ALREADY_IN_GAME", "队友有进行中的对局")
			}
			var n int64
			if err := tx.Model(&ugb.MatchTicket{}).Where("user_id = ? AND status = ?", m.UserID, TicketQueued).Count(&n).Error; err != nil {
				return err
			}
			if n > 0 {
				return fail(409, "ALREADY_QUEUED", "队友已在其他队列中")
			}
		}
	}
	pid := party.ID
	for _, m := range joined {
		if err := tx.Create(&ugb.MatchTicket{UserID: m.UserID, GameType: gameType, Mode: ModeParty, PartyID: &pid, Status: TicketQueued, LastSeenAt: now}).Error; err != nil {
			return err
		}
	}
	return tx.Model(&ugb.MatchParty{}).Where("id = ?", party.ID).Update("status", PartyQueued).Error
}

// Cancel 退队并作废排队票。
func (s *Service) Cancel(ctx context.Context, me int64) (*Status, error) {
	var out *Status
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := s.now()
		var ticket ugb.MatchTicket
		err := tx.Where("user_id = ? AND status = ?", me, TicketQueued).Order("id DESC").Take(&ticket).Error
		if err == nil {
			if err := s.lockQueue(tx, ticket.GameType); err != nil {
				return err
			}
			if err := s.cancelTickets(tx, ticket, TicketCancelled); err != nil {
				return err
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		st, err := s.statusOf(tx, me, now)
		out = st
		return err
	})
	return out, err
}

// cancelTickets：取消Tickets。
func (s *Service) cancelTickets(tx *gorm.DB, ticket ugb.MatchTicket, status string) error {
	q := tx.Model(&ugb.MatchTicket{}).Where("status = ?", TicketQueued)
	if ticket.PartyID != nil {
		q = q.Where("party_id = ?", *ticket.PartyID)
	} else {
		q = q.Where("id = ?", ticket.ID)
	}
	if err := q.Update("status", status).Error; err != nil {
		return err
	}
	if ticket.PartyID == nil {
		return nil
	}
	if err := tx.Model(&ugb.MatchParty{}).Where("id = ? AND status = ?", *ticket.PartyID, PartyQueued).
		Update("status", PartyOpen).Error; err != nil {
		return err
	}
	return tx.Model(&ugb.MatchPartyMember{}).Where("party_id = ?", *ticket.PartyID).Update("ready", false).Error
}

// tryMatch：try匹配。
func (s *Service) tryMatch(tx *gorm.DB, gameType, mode string, now time.Time) error {
	if gameType != GameGuandan {
		return nil
	}
	freshSince := now.Add(-StaleAfter)
	bornSince := now.Add(-QueueTimeout)
	var tickets []ugb.MatchTicket
	if err := tx.Where("game_type = ? AND mode = ? AND status = ? AND last_seen_at >= ? AND created_at >= ?",
		gameType, mode, TicketQueued, freshSince, bornSince).Order("id").Limit(200).Find(&tickets).Error; err != nil {
		return err
	}
	if mode == ModeSolo {
		for len(tickets) >= tableSize {
			group := tickets[:tableSize]
			tickets = tickets[tableSize:]
			order := rand.Perm(tableSize) // 随机洗座位；对家即队友
			var seats [4]int64
			for i, idx := range order {
				seats[i] = group[idx].UserID
			}
			if err := s.seatGame(tx, seats, group, nil, "solo", now); err != nil {
				return err
			}
		}
		return nil
	}
	// PARTY: only complete two-member parties, matched party vs party.
	byParty := map[int64][]ugb.MatchTicket{}
	var orderIDs []int64
	for _, t := range tickets {
		if t.PartyID == nil {
			continue
		}
		if _, ok := byParty[*t.PartyID]; !ok {
			orderIDs = append(orderIDs, *t.PartyID)
		}
		byParty[*t.PartyID] = append(byParty[*t.PartyID], t)
	}
	var ready [][]ugb.MatchTicket
	for _, id := range orderIDs {
		if len(byParty[id]) == partySize {
			ready = append(ready, byParty[id])
		}
	}
	for len(ready) >= 2 {
		a, b := ready[0], ready[1]
		ready = ready[2:]
		if rand.IntN(2) == 1 {
			a, b = b, a
		}
		seats := [4]int64{a[0].UserID, b[0].UserID, a[1].UserID, b[1].UserID}
		group := append(append([]ugb.MatchTicket{}, a...), b...)
		if err := s.seatGame(tx, seats, group, []int64{*a[0].PartyID, *b[0].PartyID}, "party", now); err != nil {
			return err
		}
	}
	return nil
}

// seatGame：座位游戏。
func (s *Service) seatGame(tx *gorm.DB, seats [4]int64, tickets []ugb.MatchTicket, parties []int64, ref string, now time.Time) error {
	gameID, err := guandan.CreateGame(tx, seats, ref, false, now)
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(tickets))
	for _, t := range tickets {
		ids = append(ids, t.ID)
	}
	if err := tx.Model(&ugb.MatchTicket{}).Where("id IN ?", ids).
		Updates(map[string]any{"status": TicketMatched, "game_id": gameID}).Error; err != nil {
		return err
	}
	if len(parties) > 0 {
		if err := tx.Model(&ugb.MatchParty{}).Where("id IN ?", parties).
			Updates(map[string]any{"status": PartyMatched, "game_id": gameID}).Error; err != nil {
			return err
		}
	}
	return nil
}

// randomCode：randomCode（见实现）。
func randomCode() string { return fmt.Sprintf("%06d", rand.IntN(1000000)) }
