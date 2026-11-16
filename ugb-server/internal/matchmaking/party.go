package matchmaking

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/matchmaking/party.go — 本文件职责：派对/语聊房（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/matchmaking/party.go
// 搜: 匹配 排队 组队 私房 房间码 Enqueue CreateRoom CreateParty GetParty InviteParty LeaveParty MemberView PartyInviteText PartyView ReadyParty
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// MemberView 结构体：成员View。
type MemberView struct {
	UserID   string `json:"userId"`
	Nickname string `json:"nickname"`
	Status   string `json:"status"`
	Ready    bool   `json:"ready"`
	IsLeader bool   `json:"isLeader"`
	IsMe     bool   `json:"isMe"`
}

// PartyView 结构体：派对/语聊房View。
type PartyView struct {
	ID           string       `json:"id"`
	GameType     string       `json:"gameType"`
	LeaderUserID string       `json:"leaderUserId"`
	Status       string       `json:"status"`
	GameID       *string      `json:"gameId"`
	Members      []MemberView `json:"members"`
	InviteText   string       `json:"inviteText,omitempty"`
}

// PartyInviteText: IM marker for 组队邀请 (`ugb_guandanparty:<partyId>`).
// PartyInviteText：派对/语聊房邀请Text。
func PartyInviteText(partyID int64) string {
	return minigame.InviteText(minigame.GuandanParty, partyID)
}

// joinedMembers：joined成员。
func joinedMembers(members []ugb.MatchPartyMember) []ugb.MatchPartyMember {
	out := make([]ugb.MatchPartyMember, 0, len(members))
	for _, m := range members {
		if m.Status == MemberJoined {
			out = append(out, m)
		}
	}
	return out
}

// lockParty：锁派对/语聊房。
func (s *Service) lockParty(tx *gorm.DB, partyID, me int64) (*ugb.MatchParty, []ugb.MatchPartyMember, error) {
	var party ugb.MatchParty
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", partyID).Take(&party).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, fail(404, "PARTY_NOT_FOUND", "队伍不存在")
		}
		return nil, nil, err
	}
	var members []ugb.MatchPartyMember
	if err := tx.Where("party_id = ? AND status IN ?", partyID, []string{MemberInvited, MemberJoined}).
		Order("created_at").Find(&members).Error; err != nil {
		return nil, nil, err
	}
	for _, m := range members {
		if m.UserID == me {
			return &party, members, nil
		}
	}
	return nil, nil, fail(404, "PARTY_NOT_FOUND", "队伍不存在")
}

// openPartyOf：打开派对/语聊房Of。
func (s *Service) openPartyOf(tx *gorm.DB, me int64) (int64, error) {
	var id int64
	err := tx.Table("ugb_match_party_member AS m").Select("m.party_id").
		Joins("JOIN ugb_match_party p ON p.id = m.party_id").
		Where("m.user_id = ? AND m.status = ? AND p.status IN ?", me, MemberJoined, []string{PartyOpen, PartyQueued}).
		Order("m.party_id DESC").Limit(1).Scan(&id).Error
	return id, err
}

// leaveOpenParties：离开打开Parties。
func (s *Service) leaveOpenParties(tx *gorm.DB, me, except int64) error {
	var ids []int64
	if err := tx.Table("ugb_match_party_member AS m").Select("m.party_id").
		Joins("JOIN ugb_match_party p ON p.id = m.party_id").
		Where("m.user_id = ? AND m.status = ? AND p.status = ? AND m.party_id <> ?", me, MemberJoined, PartyOpen, except).
		Scan(&ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.leavePartyLocked(tx, id, me); err != nil {
			return err
		}
	}
	return nil
}

// leavePartyLocked：离开派对/语聊房Locked。
func (s *Service) leavePartyLocked(tx *gorm.DB, partyID, me int64) error {
	var party ugb.MatchParty
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", partyID).Take(&party).Error; err != nil {
		return err
	}
	if party.LeaderID == me {
		if err := tx.Model(&ugb.MatchPartyMember{}).Where("party_id = ?", partyID).
			Updates(map[string]any{"status": MemberLeft, "ready": false}).Error; err != nil {
			return err
		}
		return tx.Model(&ugb.MatchParty{}).Where("id = ?", partyID).Update("status", PartyDisbanded).Error
	}
	if err := tx.Model(&ugb.MatchPartyMember{}).Where("party_id = ? AND user_id = ?", partyID, me).
		Updates(map[string]any{"status": MemberLeft, "ready": false}).Error; err != nil {
		return err
	}
	return tx.Model(&ugb.MatchPartyMember{}).Where("party_id = ?", partyID).Update("ready", false).Error
}

// CreateParty 建队（一人只能在一支队伍里）。
func (s *Service) CreateParty(ctx context.Context, me int64, gameType string) (*PartyView, error) {
	if err := validateGameType(gameType); err != nil {
		return nil, err
	}
	var out *PartyView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.ensureNotInGame(tx, me); err != nil {
			return err
		}
		var queued int64
		if err := tx.Model(&ugb.MatchTicket{}).Where("user_id = ? AND status = ?", me, TicketQueued).Count(&queued).Error; err != nil {
			return err
		}
		if queued > 0 {
			return fail(409, "ALREADY_QUEUED", "你正在排队，请先取消")
		}
		if err := s.leaveOpenParties(tx, me, 0); err != nil {
			return err
		}
		party := &ugb.MatchParty{GameType: gameType, LeaderID: me, Status: PartyOpen}
		if err := tx.Create(party).Error; err != nil {
			return err
		}
		if err := tx.Create(&ugb.MatchPartyMember{PartyID: party.ID, UserID: me, Status: MemberJoined}).Error; err != nil {
			return err
		}
		v, err := s.partyView(tx, party.ID, me)
		out = v
		return err
	})
	return out, err
}

// GetParty：获取派对/语聊房。
func (s *Service) GetParty(ctx context.Context, me, partyID int64) (*PartyView, error) {
	var out *PartyView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, _, err := s.lockParty(tx, partyID, me); err != nil {
			return err
		}
		v, err := s.partyView(tx, partyID, me)
		out = v
		return err
	})
	return out, err
}

// InviteParty：邀请派对/语聊房。
func (s *Service) InviteParty(ctx context.Context, me, partyID, peer, conversationID int64) (*PartyView, error) {
	var out *PartyView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		party, members, err := s.lockParty(tx, partyID, me)
		if err != nil {
			return err
		}
		if party.LeaderID != me {
			return fail(403, "PARTY_FORBIDDEN", "只有队长可以邀请")
		}
		if party.Status != PartyOpen {
			return fail(409, "PARTY_STATE", "队伍当前状态不能邀请")
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, me, peer, conversationID); err != nil {
			return err
		}
		for _, m := range members {
			if m.UserID == peer {
				v, err := s.partyView(tx, partyID, me)
				if v != nil {
					v.InviteText = PartyInviteText(partyID)
				}
				out = v
				return err
			}
			if m.UserID != me && m.Status == MemberJoined {
				return fail(409, "PARTY_FULL", "队伍已满")
			}
		}
		// one pending teammate at a time: replace older invitations
		if err := tx.Model(&ugb.MatchPartyMember{}).Where("party_id = ? AND status = ?", partyID, MemberInvited).
			Update("status", MemberLeft).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&ugb.MatchPartyMember{
			PartyID: partyID, UserID: peer, Status: MemberInvited,
		}).Error; err != nil {
			return err
		}
		v, err := s.partyView(tx, partyID, me)
		if v != nil {
			v.InviteText = PartyInviteText(partyID)
		}
		out = v
		return err
	})
	return out, err
}

// ReadyParty：就绪派对/语聊房。
func (s *Service) ReadyParty(ctx context.Context, me, partyID int64, ready bool) (*PartyView, error) {
	var out *PartyView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		party, members, err := s.lockParty(tx, partyID, me)
		if err != nil {
			return err
		}
		if party.Status != PartyOpen {
			return fail(409, "PARTY_STATE", "队伍已开始匹配或已解散")
		}
		var mine ugb.MatchPartyMember
		for _, m := range members {
			if m.UserID == me {
				mine = m
			}
		}
		if mine.Status == MemberInvited {
			if err := s.ensureNotInGame(tx, me); err != nil {
				return err
			}
			if len(joinedMembers(members)) >= partySize {
				return fail(409, "PARTY_FULL", "队伍已满")
			}
			if err := s.leaveOpenParties(tx, me, partyID); err != nil {
				return err
			}
		}
		if err := tx.Model(&ugb.MatchPartyMember{}).Where("party_id = ? AND user_id = ?", partyID, me).
			Updates(map[string]any{"status": MemberJoined, "ready": ready}).Error; err != nil {
			return err
		}
		v, err := s.partyView(tx, partyID, me)
		out = v
		return err
	})
	return out, err
}

// LeaveParty：离开派对/语聊房。
func (s *Service) LeaveParty(ctx context.Context, me, partyID int64) (*PartyView, error) {
	var out *PartyView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var party ugb.MatchParty
		if err := tx.Where("id = ?", partyID).Take(&party).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fail(404, "PARTY_NOT_FOUND", "队伍不存在")
			}
			return err
		}
		// queue lock first, then party lock (same order as Enqueue)
		if err := s.lockQueue(tx, party.GameType); err != nil {
			return err
		}
		locked, _, err := s.lockParty(tx, partyID, me)
		if err != nil {
			return err
		}
		if locked.Status == PartyQueued {
			var t ugb.MatchTicket
			if err := tx.Where("party_id = ? AND status = ?", partyID, TicketQueued).Take(&t).Error; err == nil {
				if err := s.cancelTickets(tx, t, TicketCancelled); err != nil {
					return err
				}
			}
		}
		if locked.Status == PartyOpen || locked.Status == PartyQueued {
			if err := s.leavePartyLocked(tx, partyID, me); err != nil {
				return err
			}
		}
		v, err := s.partyViewAny(tx, partyID, me)
		out = v
		return err
	})
	return out, err
}

// partyView：派对/语聊房View。
func (s *Service) partyView(tx *gorm.DB, partyID, me int64) (*PartyView, error) {
	return s.partyViewAny(tx, partyID, me)
}

// partyViewAny：派对/语聊房ViewAny。
func (s *Service) partyViewAny(tx *gorm.DB, partyID, me int64) (*PartyView, error) {
	var party ugb.MatchParty
	if err := tx.Where("id = ?", partyID).Take(&party).Error; err != nil {
		return nil, err
	}
	var members []ugb.MatchPartyMember
	if err := tx.Where("party_id = ? AND status IN ?", partyID, []string{MemberInvited, MemberJoined}).
		Order("created_at").Find(&members).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.UserID)
	}
	names := loadNames(tx, ids)
	v := &PartyView{
		ID:           formatID(party.ID),
		GameType:     party.GameType,
		LeaderUserID: formatID(party.LeaderID),
		Status:       party.Status,
		Members:      []MemberView{},
	}
	if party.GameID != nil {
		v.GameID = strPtr(*party.GameID)
	}
	for _, m := range members {
		v.Members = append(v.Members, MemberView{
			UserID: formatID(m.UserID), Nickname: names[m.UserID], Status: m.Status, Ready: m.Ready,
			IsLeader: m.UserID == party.LeaderID, IsMe: m.UserID == me,
		})
	}
	return v, nil
}
