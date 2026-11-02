package party

import (
	"context"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// SeatRow carries a PartySeat row joined with its occupant's public summary.
type SeatRow struct {
	legacy.PartySeat
	OccupantUserID           int64   `gorm:"column:occupantUserId"`
	OccupantNickname         string  `gorm:"column:occupantNickname"`
	OccupantAvatarID         *int64  `gorm:"column:occupantAvatarId"`
	OccupantAvatarPath       *string `gorm:"column:occupantAvatarPath"`
	OccupantAvatarUploadPath *string `gorm:"column:occupantAvatarUploadPath"`
}

// HandRow is one raised hand: the member plus its public user summary.
type HandRow struct {
	MemberID         int64   `gorm:"column:memberId"`
	UserID           int64   `gorm:"column:userId"`
	Nickname         string  `gorm:"column:nickname"`
	AvatarPath       *string `gorm:"column:avatarPath"`
	AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
}

// Seat-flow error vocabulary. Codes are stable and never copy HTTP numbers.
var (
	errSeatInvalid       = &serviceError{status: 400, errorCode: "PARTY_SEAT_INVALID", message: "麦位编号必须是 1 至 8 的整数"}
	errSeatNotFound      = &serviceError{status: 404, errorCode: "PARTY_SEAT_NOT_FOUND", message: "麦位不存在"}
	errSeatOccupied      = &serviceError{status: 409, errorCode: "PARTY_SEAT_OCCUPIED", message: "麦位已被占用"}
	errSeatLocked        = &serviceError{status: 409, errorCode: "PARTY_SEAT_LOCKED", message: "麦位已锁定"}
	errSeatStateInvalid  = &serviceError{status: 409, errorCode: "PARTY_SEAT_STATE_INVALID", message: "麦位状态不允许该操作"}
	errMemberNotActive   = &serviceError{status: 404, errorCode: "PARTY_MEMBER_NOT_ACTIVE", message: "你不是该房间的活跃成员"}
	errSeatOwnerRequired = &serviceError{status: 403, errorCode: "PARTY_ROOM_OWNER_REQUIRED", message: "只有房主可以操作麦位"}
	errAlreadyOnSeat     = &serviceError{status: 409, errorCode: "PARTY_SEAT_STATE_INVALID", message: "你已经在麦位上"}
	errNotOnThatSeat     = &serviceError{status: 404, errorCode: "PARTY_SEAT_STATE_INVALID", message: "你没有占用该麦位"}
	errHandStateInvalid  = &serviceError{status: 409, errorCode: "PARTY_MEMBER_STATE_INVALID", message: "该成员没有申请上麦"}
	errSeatFlagInvalid   = &serviceError{status: 400, errorCode: "VALIDATION_FAILED", message: "请求参数不合法"}
)

func requireSeatNo(seatNo int) error {
	if seatNo < 1 || seatNo > 8 {
		return errSeatInvalid
	}
	return nil
}

// lockOpenRoomAndActiveMember is the shared preflight of every seat action:
// lock the room row, require an OPEN room and an ACTIVE membership.
func lockOpenRoomAndActiveMember(ctx context.Context, tx membershipTx, roomID, userID int64) (*legacy.PartyRoom, *legacy.PartyMember, error) {
	room, err := tx.LockRoom(ctx, roomID)
	if err != nil {
		return nil, nil, err
	}
	if room.Status != "OPEN" {
		return nil, nil, errRoomNotOpen
	}
	member, err := tx.ActiveMember(ctx, roomID, userID)
	if err != nil {
		return nil, nil, err
	}
	if member == nil {
		return nil, nil, errMemberNotActive
	}
	return room, member, nil
}

func seatSnapshot(seat *legacy.PartySeat, revision int) SeatSnapshot {
	occupiedAt := seat.OccupiedAt
	return SeatSnapshot{
		ID: idString(seat.ID), RoomID: idString(seat.RoomID), SeatNo: seat.SeatNo,
		OccupantMemberID: optionalID(seat.OccupantMemberID), Status: seat.Status, Muted: seat.Muted,
		OccupiedAt: occupiedAt, UpdatedAt: seat.UpdatedAt, Revision: revision,
	}
}

func memberFlagsSnapshot(room *legacy.PartyRoom, member *legacy.PartyMember, revision int) MemberFlagsSnapshot {
	return MemberFlagsSnapshot{
		RoomID: idString(room.ID), RoomStatus: room.Status, MemberID: idString(member.ID),
		HandRaised: member.HandRaised, RoomMuted: member.RoomMuted,
		MemberStatus: member.Status, Revision: revision,
	}
}

// SeatList returns every seat of the room (any status) with occupant
// summaries. Read-only: the room must exist but may be closed.
func (s *Service) SeatList(ctx context.Context, roomID int64, viewers ...int64) (SeatList, error) {
	var list SeatList
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.RoomByID(ctx, roomID)
		if err != nil {
			return err
		}
		if room == nil {
			return errRoomNotFound
		}
		if err := requireRoomRead(ctx, tx, room, viewers); err != nil {
			return err
		}
		rows, err := tx.SeatsByRoom(ctx, roomID)
		if err != nil {
			return err
		}
		items := make([]SeatListItem, 0, len(rows))
		for _, row := range rows {
			item := SeatListItem{
				ID: idString(row.ID), RoomID: idString(row.RoomID), SeatNo: row.SeatNo,
				OccupantMemberID: optionalID(row.OccupantMemberID), Status: row.Status, Muted: row.Muted,
				OccupiedAt: row.OccupiedAt, UpdatedAt: row.UpdatedAt,
			}
			if row.OccupantUserID != 0 {
				occupant := previewUser(
					row.OccupantUserID, row.OccupantNickname, row.OccupantAvatarID,
					row.OccupantAvatarPath, row.OccupantAvatarUploadPath,
				)
				item.Occupant = &occupant
			}
			items = append(items, item)
		}
		list = SeatList{Items: items, Revision: room.Revision}
		return nil
	})
	return list, err
}

// HandList returns the room's ACTIVE members with a raised hand, oldest first.
func (s *Service) HandList(ctx context.Context, roomID int64, viewers ...int64) (HandList, error) {
	var list HandList
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.RoomByID(ctx, roomID)
		if err != nil {
			return err
		}
		if room == nil {
			return errRoomNotFound
		}
		if err := requireRoomRead(ctx, tx, room, viewers); err != nil {
			return err
		}
		rows, err := tx.RaisedHands(ctx, roomID)
		if err != nil {
			return err
		}
		items := make([]HandItem, 0, len(rows))
		for _, row := range rows {
			items = append(items, HandItem{
				MemberID: idString(row.MemberID), UserID: idString(row.UserID),
				Nickname: row.Nickname, AvatarURL: resolvePartyAvatarURL(row.AvatarPath, row.AvatarUploadPath),
			})
		}
		list = HandList{Items: items, Revision: room.Revision}
		return nil
	})
	return list, err
}

// ApplyForSeat mirrors the Nest contract: claim an OPEN, unoccupied seat and
// clear the caller's hand flag in the same locked transaction.
func (s *Service) ApplyForSeat(ctx context.Context, roomID, userID int64, seatNo int) (SeatSnapshot, error) {
	var snapshot SeatSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		_, member, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		occupied, err := tx.SeatByOccupant(ctx, roomID, member.ID)
		if err != nil {
			return err
		}
		if occupied != nil {
			return errAlreadyOnSeat
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		if seat.Status == "LOCKED" {
			return errSeatLocked
		}
		if seat.OccupantMemberID != nil {
			return errSeatOccupied
		}
		now := time.Now().UTC()
		claimed, err := tx.ClaimSeat(ctx, seat.ID, member.ID, now)
		if err != nil {
			return err
		}
		if !claimed {
			return errSeatOccupied
		}
		if err := tx.SetMemberHandRaised(ctx, member.ID, false, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			TargetSeatID: &seat.ID, Action: "SEAT_ASSIGNED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		seat.OccupantMemberID = &member.ID
		seat.OccupiedAt = &now
		seat.Muted = false
		snapshot = seatSnapshot(seat, revision)
		return nil
	})
	return snapshot, err
}

// LeaveSeat mirrors the Nest contract: the occupant releases the exact seat.
func (s *Service) LeaveSeat(ctx context.Context, roomID, userID int64, seatNo int) (SeatSnapshot, error) {
	var snapshot SeatSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		_, member, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		if seat.OccupantMemberID == nil || *seat.OccupantMemberID != member.ID {
			return errNotOnThatSeat
		}
		now := time.Now().UTC()
		if err := tx.ReleaseSeat(ctx, seat.ID); err != nil {
			return err
		}
		if err := tx.SetMemberHandRaised(ctx, member.ID, false, now); err != nil {
			return err
		}
		if err := tx.SetMemberRoomMuted(ctx, member.ID, false, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			TargetSeatID: &seat.ID, Action: "SEAT_RELEASED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		seat.OccupantMemberID = nil
		seat.OccupiedAt = nil
		seat.Muted = false
		snapshot = seatSnapshot(seat, revision)
		return nil
	})
	return snapshot, err
}

// SetMySeatMuted mirrors the Nest contract: the occupant toggles local mute
// on the seat they occupy.
func (s *Service) SetMySeatMuted(ctx context.Context, roomID, userID int64, seatNo int, muted bool) (SeatSnapshot, error) {
	var snapshot SeatSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		_, member, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		if seat.OccupantMemberID == nil || *seat.OccupantMemberID != member.ID {
			return errNotOnThatSeat
		}
		now := time.Now().UTC()
		if err := tx.UpdateSeatMuted(ctx, seat.ID, muted, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		seat.Muted = muted
		snapshot = seatSnapshot(seat, revision)
		return nil
	})
	return snapshot, err
}

// RaiseHand queues the caller for a seat (UGB extension; Nest has no queue).
// Idempotent: raising while already raised returns the current flags.
func (s *Service) RaiseHand(ctx context.Context, roomID, userID int64) (MemberFlagsSnapshot, error) {
	var snapshot MemberFlagsSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, member, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if member.HandRaised {
			snapshot = memberFlagsSnapshot(room, member, room.Revision)
			return nil
		}
		occupied, err := tx.SeatByOccupant(ctx, roomID, member.ID)
		if err != nil {
			return err
		}
		if occupied != nil {
			return errAlreadyOnSeat
		}
		now := time.Now().UTC()
		if err := tx.SetMemberHandRaised(ctx, member.ID, true, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			Action: "HAND_RAISED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		member.HandRaised = true
		snapshot = memberFlagsSnapshot(room, member, revision)
		return nil
	})
	return snapshot, err
}

// CancelHand withdraws a pending hand raise. Idempotent when not raised.
func (s *Service) CancelHand(ctx context.Context, roomID, userID int64) (MemberFlagsSnapshot, error) {
	var snapshot MemberFlagsSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, member, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if !member.HandRaised {
			snapshot = memberFlagsSnapshot(room, member, room.Revision)
			return nil
		}
		now := time.Now().UTC()
		if err := tx.SetMemberHandRaised(ctx, member.ID, false, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			Action: "HAND_CANCELLED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		member.HandRaised = false
		snapshot = memberFlagsSnapshot(room, member, revision)
		return nil
	})
	return snapshot, err
}

// ApproveHand lets the owner seat a member with a raised hand.
func (s *Service) ApproveHand(ctx context.Context, roomID, operatorUserID, memberID int64, seatNo int) (SeatSnapshot, error) {
	var snapshot SeatSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		room, operator, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, operatorUserID)
		if err != nil {
			return err
		}
		if room.OwnerUserID != operatorUserID {
			return errSeatOwnerRequired
		}
		target, err := tx.MemberByID(ctx, roomID, memberID)
		if err != nil {
			return err
		}
		if target == nil || target.Status != "ACTIVE" {
			return errMemberNotActive
		}
		if !target.HandRaised {
			return errHandStateInvalid
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		if seat.Status == "LOCKED" {
			return errSeatLocked
		}
		if seat.OccupantMemberID != nil {
			return errSeatOccupied
		}
		now := time.Now().UTC()
		if err := tx.OccupySeat(ctx, seat.ID, target.ID, now); err != nil {
			return err
		}
		if err := tx.SetMemberHandRaised(ctx, target.ID, false, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &operator.ID, TargetMemberID: &target.ID,
			TargetSeatID: &seat.ID, Action: "SEAT_ASSIGNED", MetadataJSON: `{"approved":true}`, CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		seat.OccupantMemberID = &target.ID
		seat.OccupiedAt = &now
		seat.Muted = false
		snapshot = seatSnapshot(seat, revision)
		return nil
	})
	return snapshot, err
}

// DenyHand lets the owner reject a pending hand raise.
func (s *Service) DenyHand(ctx context.Context, roomID, operatorUserID, memberID int64) (MemberFlagsSnapshot, error) {
	var snapshot MemberFlagsSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, operator, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, operatorUserID)
		if err != nil {
			return err
		}
		if room.OwnerUserID != operatorUserID {
			return errSeatOwnerRequired
		}
		target, err := tx.MemberByID(ctx, roomID, memberID)
		if err != nil {
			return err
		}
		if target == nil || target.Status != "ACTIVE" {
			return errMemberNotActive
		}
		if !target.HandRaised {
			return errHandStateInvalid
		}
		now := time.Now().UTC()
		if err := tx.SetMemberHandRaised(ctx, target.ID, false, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &operator.ID, TargetMemberID: &target.ID,
			Action: "HAND_DENIED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		target.HandRaised = false
		snapshot = memberFlagsSnapshot(room, target, revision)
		return nil
	})
	return snapshot, err
}

// SetSeatLocked toggles the owner's seat lock; a locked seat rejects applies.
func (s *Service) SetSeatLocked(ctx context.Context, roomID, userID int64, seatNo int, locked bool) (SeatSnapshot, error) {
	var snapshot SeatSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		room, _, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if room.OwnerUserID != userID {
			return errSeatOwnerRequired
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		now := time.Now().UTC()
		status := "OPEN"
		action := "SEAT_UNLOCKED"
		if locked {
			status = "LOCKED"
			action = "SEAT_LOCKED"
		}
		if err := tx.UpdateSeatStatus(ctx, seat.ID, status, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, TargetSeatID: &seat.ID,
			Action: action, MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		seat.Status = status
		snapshot = seatSnapshot(seat, revision)
		return nil
	})
	return snapshot, err
}

// HostMuteSeat toggles the owner's room-level mute over a seat's occupant;
// the shared table expresses it as PartyMember.roomMuted.
func (s *Service) HostMuteSeat(ctx context.Context, roomID, userID int64, seatNo int, muted bool) (MemberFlagsSnapshot, error) {
	var snapshot MemberFlagsSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		room, operator, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if room.OwnerUserID != userID {
			return errSeatOwnerRequired
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		if seat.OccupantMemberID == nil {
			return errSeatStateInvalid
		}
		target, err := tx.MemberByID(ctx, roomID, *seat.OccupantMemberID)
		if err != nil {
			return err
		}
		if target == nil {
			return errMemberNotActive
		}
		now := time.Now().UTC()
		if err := tx.SetMemberRoomMuted(ctx, target.ID, muted, now); err != nil {
			return err
		}
		if err := tx.UpdateSeatMuted(ctx, seat.ID, muted, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		action := "HOST_SEAT_UNMUTED"
		if muted {
			action = "HOST_SEAT_MUTED"
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &operator.ID, TargetMemberID: &target.ID,
			TargetSeatID: &seat.ID, Action: action, MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		target.RoomMuted = muted
		snapshot = memberFlagsSnapshot(room, target, revision)
		return nil
	})
	return snapshot, err
}

// KickFromSeat lets the owner pull a member off a seat (抱下麦).
func (s *Service) KickFromSeat(ctx context.Context, roomID, userID int64, seatNo int) (SeatSnapshot, error) {
	var snapshot SeatSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := requireSeatNo(seatNo); err != nil {
			return err
		}
		room, operator, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if room.OwnerUserID != userID {
			return errSeatOwnerRequired
		}
		seat, err := tx.SeatByNumber(ctx, roomID, seatNo)
		if err != nil {
			return err
		}
		if seat == nil {
			return errSeatNotFound
		}
		if seat.OccupantMemberID == nil {
			return errSeatStateInvalid
		}
		target, err := tx.MemberByID(ctx, roomID, *seat.OccupantMemberID)
		if err != nil {
			return err
		}
		if target == nil {
			return errMemberNotActive
		}
		now := time.Now().UTC()
		if err := tx.ReleaseSeat(ctx, seat.ID); err != nil {
			return err
		}
		if err := tx.SetMemberHandRaised(ctx, target.ID, false, now); err != nil {
			return err
		}
		if err := tx.SetMemberRoomMuted(ctx, target.ID, false, now); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &operator.ID, TargetMemberID: &target.ID,
			TargetSeatID: &seat.ID, Action: "SEAT_KICKED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		seat.OccupantMemberID = nil
		seat.OccupiedAt = nil
		seat.Muted = false
		snapshot = seatSnapshot(seat, revision)
		return nil
	})
	return snapshot, err
}
