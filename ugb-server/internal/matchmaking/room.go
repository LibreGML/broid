package matchmaking

import (
	"context"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/guandan"
	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)
// RoomSeatView 房间座位视图。
type RoomSeatView struct {
	Seat     int     `json:"seat"`
	Team     int     `json:"team"`
	UserID   *string `json:"userId"`
	Nickname string  `json:"nickname"`
	Ready    bool    `json:"ready"`
	IsMe     bool    `json:"isMe"`
	IsHost   bool    `json:"isHost"`
}
// RoomView 私房视图。
type RoomView struct {
	ID         string         `json:"id"`
	Code       string         `json:"code"`
	GameType   string         `json:"gameType"`
	HostUserID string         `json:"hostUserId"`
	Status     string         `json:"status"`
	GameID     *string        `json:"gameId"`
	Seats      []RoomSeatView `json:"seats"`
	InviteText string         `json:"inviteText"`
}
// RoomInviteText: IM marker for 私人房分享 (`ugb_guandan:<6位房号>`).
// RoomInviteText 房间邀请文案（含 6 位房间码）。
func RoomInviteText(code string) string {
	n, _ := strconv.ParseInt(code, 10, 64)
	return minigame.InviteText(minigame.Guandan, n)
}
// openRoomOf 查我所在未关闭房间。
func (s *Service) openRoomOf(tx *gorm.DB, me int64) (int64, error) {
	var id int64
	err := tx.Table("ugb_match_room_seat AS s").Select("s.room_id").
		Joins("JOIN ugb_match_room r ON r.id = s.room_id").
		Where("s.user_id = ? AND r.status = ?", me, RoomOpen).
		Order("s.room_id DESC").Limit(1).Scan(&id).Error
	return id, err
}
// lockRoom 行锁读房间与座位。
func (s *Service) lockRoom(tx *gorm.DB, roomID int64) (*ugb.MatchRoom, []ugb.MatchRoomSeat, error) {
	var room ugb.MatchRoom
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", roomID).Take(&room).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, fail(404, "ROOM_NOT_FOUND", "房间不存在")
		}
		return nil, nil, err
	}
	var seats []ugb.MatchRoomSeat
	if err := tx.Where("room_id = ?", roomID).Order("seat").Find(&seats).Error; err != nil {
		return nil, nil, err
	}
	return &room, seats, nil
}
// seatOf 查我在房内座位号（-1 不在）。
func seatOf(seats []ugb.MatchRoomSeat, me int64) int {
	for _, st := range seats {
		if st.UserID == me {
			return st.Seat
		}
	}
	return -1
}
// leaveOpenRooms vacates every OPEN room seat of me (except one room).
// leaveOpenRooms 退出除指定房间外的所有在房。
func (s *Service) leaveOpenRooms(tx *gorm.DB, me, except int64) error {
	var ids []int64
	if err := tx.Table("ugb_match_room_seat AS s").Select("s.room_id").
		Joins("JOIN ugb_match_room r ON r.id = s.room_id").
		Where("s.user_id = ? AND r.status = ? AND s.room_id <> ?", me, RoomOpen, except).Scan(&ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		room, _, err := s.lockRoom(tx, id)
		if err != nil {
			return err
		}
		if err := s.vacate(tx, room, me); err != nil {
			return err
		}
	}
	return nil
}
// vacate: host leaving closes the room; others free their seat.
// vacate 释放我的座位（房主离开按规则移交/关闭）。
func (s *Service) vacate(tx *gorm.DB, room *ugb.MatchRoom, me int64) error {
	if room.Status != RoomOpen {
		return nil
	}
	if room.HostID == me {
		if err := tx.Where("room_id = ?", room.ID).Delete(&ugb.MatchRoomSeat{}).Error; err != nil {
			return err
		}
		room.Status = RoomClosed
		return tx.Model(&ugb.MatchRoom{}).Where("id = ?", room.ID).Update("status", RoomClosed).Error
	}
	return tx.Where("room_id = ? AND user_id = ?", room.ID, me).Delete(&ugb.MatchRoomSeat{}).Error
}
// prepareSeat 入房前置：退出其它房间并清空队列票。
func (s *Service) prepareSeat(tx *gorm.DB, me int64, exceptRoom int64) error {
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
	return s.leaveOpenRooms(tx, me, exceptRoom)
}
// CreateRoom 创建私房（生成 6 位房间码）。
func (s *Service) CreateRoom(ctx context.Context, me int64, gameType string) (*RoomView, error) {
	if err := validateGameType(gameType); err != nil {
		return nil, err
	}
	var out *RoomView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.prepareSeat(tx, me, 0); err != nil {
			return err
		}
		code := ""
		for i := 0; i < 10 && code == ""; i++ {
			candidate := randomCode()
			var n int64
			if err := tx.Model(&ugb.MatchRoom{}).Where("code = ? AND status = ?", candidate, RoomOpen).Count(&n).Error; err != nil {
				return err
			}
			if n == 0 {
				code = candidate
			}
		}
		if code == "" {
			return fail(503, "ROOM_CODE_BUSY", "房间号繁忙，请稍后再试")
		}
		room := &ugb.MatchRoom{Code: code, GameType: gameType, HostID: me, Status: RoomOpen}
		if err := tx.Create(room).Error; err != nil {
			return err
		}
		if err := tx.Create(&ugb.MatchRoomSeat{RoomID: room.ID, Seat: 0, UserID: me}).Error; err != nil {
			return err
		}
		v, err := s.roomView(tx, room.ID, me)
		out = v
		return err
	})
	return out, err
}
// GetRoom 房间详情。
func (s *Service) GetRoom(ctx context.Context, me, roomID int64) (*RoomView, error) {
	var out *RoomView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		room, seats, err := s.lockRoom(tx, roomID)
		if err != nil {
			return err
		}
		if seatOf(seats, me) < 0 && !s.playedIn(tx, room, me) {
			return fail(404, "ROOM_NOT_FOUND", "房间不存在")
		}
		v, err := s.roomView(tx, roomID, me)
		out = v
		return err
	})
	return out, err
}
// playedIn lets seated players of a started room still read it.
// playedIn 判断我是否已在局中（已开局房间内）。
func (s *Service) playedIn(tx *gorm.DB, room *ugb.MatchRoom, me int64) bool {
	if room.GameID == nil {
		return false
	}
	var n int64
	tx.Model(&ugb.GuandanPlayer{}).Where("game_id = ? AND user_id = ?", *room.GameID, me).Count(&n)
	return n > 0
}
// JoinRoom 房间码加入（校验游戏类型一致/座位空位）。
func (s *Service) JoinRoom(ctx context.Context, me int64, code string) (*RoomView, error) {
	if len(code) != 6 {
		return nil, fail(400, "VALIDATION_FAILED", "房号为 6 位数字")
	}
	if _, err := strconv.Atoi(code); err != nil {
		return nil, fail(400, "VALIDATION_FAILED", "房号为 6 位数字")
	}
	var out *RoomView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var found ugb.MatchRoom
		if err := tx.Where("code = ? AND status = ?", code, RoomOpen).Order("id DESC").Take(&found).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fail(404, "ROOM_NOT_FOUND", "房间不存在或已开局")
			}
			return err
		}
		room, seats, err := s.lockRoom(tx, found.ID)
		if err != nil {
			return err
		}
		if room.Status != RoomOpen {
			return fail(404, "ROOM_NOT_FOUND", "房间不存在或已开局")
		}
		if seatOf(seats, me) < 0 {
			if err := s.prepareSeat(tx, me, room.ID); err != nil {
				return err
			}
			taken := map[int]bool{}
			for _, st := range seats {
				taken[st.Seat] = true
			}
			free := -1
			for i := 0; i < tableSize; i++ {
				if !taken[i] {
					free = i
					break
				}
			}
			if free < 0 {
				return fail(409, "ROOM_FULL", "房间已满")
			}
			if err := tx.Create(&ugb.MatchRoomSeat{RoomID: room.ID, Seat: free, UserID: me}).Error; err != nil {
				return err
			}
		}
		v, err := s.roomView(tx, room.ID, me)
		out = v
		return err
	})
	return out, err
}
// ReadyRoom toggles ready; when four seats are ready the game starts.
// ReadyRoom 房内就绪切换。
func (s *Service) ReadyRoom(ctx context.Context, me, roomID int64, ready bool) (*RoomView, error) {
	return s.roomAction(ctx, me, roomID, func(tx *gorm.DB, room *ugb.MatchRoom, seats []ugb.MatchRoomSeat) error {
		if err := tx.Model(&ugb.MatchRoomSeat{}).Where("room_id = ? AND user_id = ?", room.ID, me).
			Update("ready", ready).Error; err != nil {
			return err
		}
		for i := range seats {
			if seats[i].UserID == me {
				seats[i].Ready = ready
			}
		}
		_, err := s.startIfReady(tx, room, seats)
		return err
	})
}
// StartRoom: host may (re)trigger the start; still requires 4 ready seats.
// StartRoom 房主开局（全员就绪生效）。
func (s *Service) StartRoom(ctx context.Context, me, roomID int64) (*RoomView, error) {
	return s.roomAction(ctx, me, roomID, func(tx *gorm.DB, room *ugb.MatchRoom, seats []ugb.MatchRoomSeat) error {
		if room.HostID != me {
			return fail(403, "ROOM_FORBIDDEN", "只有房主可以开局")
		}
		started, err := s.startIfReady(tx, room, seats)
		if err != nil {
			return err
		}
		if !started {
			return fail(409, "ROOM_NOT_READY", "需要四人入座并全部准备")
		}
		return nil
	})
}
// LeaveRoom 退出私房。
func (s *Service) LeaveRoom(ctx context.Context, me, roomID int64) (*RoomView, error) {
	var out *RoomView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		room, seats, err := s.lockRoom(tx, roomID)
		if err != nil {
			return err
		}
		if seatOf(seats, me) < 0 {
			return fail(404, "ROOM_NOT_FOUND", "房间不存在")
		}
		if err := s.vacate(tx, room, me); err != nil {
			return err
		}
		v, err := s.roomView(tx, roomID, me)
		out = v
		return err
	})
	return out, err
}
// roomAction 房间操作的统一事务模板（行锁→业务→视图）。
func (s *Service) roomAction(ctx context.Context, me, roomID int64, fn func(*gorm.DB, *ugb.MatchRoom, []ugb.MatchRoomSeat) error) (*RoomView, error) {
	var out *RoomView
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		room, seats, err := s.lockRoom(tx, roomID)
		if err != nil {
			return err
		}
		if seatOf(seats, me) < 0 {
			return fail(404, "ROOM_NOT_FOUND", "房间不存在")
		}
		if room.Status == RoomOpen {
			if err := fn(tx, room, seats); err != nil {
				return err
			}
		}
		v, err := s.roomView(tx, roomID, me)
		out = v
		return err
	})
	return out, err
}
// startIfReady 全员就绪时建局落座。
func (s *Service) startIfReady(tx *gorm.DB, room *ugb.MatchRoom, seats []ugb.MatchRoomSeat) (bool, error) {
	if room.Status != RoomOpen || len(seats) != tableSize {
		return room.Status == RoomStarted, nil
	}
	var order [4]int64
	for _, st := range seats {
		if !st.Ready {
			return false, nil
		}
		order[st.Seat] = st.UserID
	}
	for _, uid := range order {
		if err := s.ensureNotInGame(tx, uid); err != nil {
			return false, fail(409, "ALREADY_IN_GAME", "有玩家仍在其他对局中")
		}
	}
	gameID, err := guandan.CreateGame(tx, order, "room:"+formatID(room.ID), true, time.Now())
	if err != nil {
		return false, err
	}
	room.Status = RoomStarted
	room.GameID = &gameID
	return true, tx.Model(&ugb.MatchRoom{}).Where("id = ?", room.ID).
		Updates(map[string]any{"status": RoomStarted, "game_id": gameID}).Error
}
// roomView 组装房间视图。
func (s *Service) roomView(tx *gorm.DB, roomID, me int64) (*RoomView, error) {
	var room ugb.MatchRoom
	if err := tx.Where("id = ?", roomID).Take(&room).Error; err != nil {
		return nil, err
	}
	var seats []ugb.MatchRoomSeat
	if err := tx.Where("room_id = ?", roomID).Order("seat").Find(&seats).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(seats))
	for _, st := range seats {
		ids = append(ids, st.UserID)
	}
	names := loadNames(tx, ids)
	v := &RoomView{
		ID: formatID(room.ID), Code: room.Code, GameType: room.GameType,
		HostUserID: formatID(room.HostID), Status: room.Status, InviteText: RoomInviteText(room.Code),
	}
	if room.GameID != nil {
		v.GameID = strPtr(*room.GameID)
	}
	bySeat := map[int]ugb.MatchRoomSeat{}
	for _, st := range seats {
		bySeat[st.Seat] = st
	}
	for i := 0; i < tableSize; i++ {
		sv := RoomSeatView{Seat: i, Team: i % 2}
		if st, ok := bySeat[i]; ok {
			sv.UserID = strPtr(st.UserID)
			sv.Nickname = names[st.UserID]
			sv.Ready = st.Ready
			sv.IsMe = st.UserID == me
			sv.IsHost = st.UserID == room.HostID
		}
		v.Seats = append(v.Seats, sv)
	}
	return v, nil
}
// formatID ID 转字符串。
func formatID(id int64) string { return strconv.FormatInt(id, 10) }
// loadNames 批量查昵称。
func loadNames(tx *gorm.DB, ids []int64) map[int64]string {
	names := map[int64]string{}
	if len(ids) == 0 {
		return names
	}
	var rows []struct {
		ID       int64  `gorm:"column:id"`
		Nickname string `gorm:"column:nickname"`
	}
	if err := tx.Table("User").Select("id, nickname").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return names
	}
	for _, r := range rows {
		names[r.ID] = r.Nickname
	}
	return names
}
