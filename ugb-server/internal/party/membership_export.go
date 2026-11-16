package party

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)


// 文件 ugb-server/internal/party/membership_export.go — 本文件职责：membership导出（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/membership_export.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 ActiveMemberID AppendGiftAudit IsMemberNotActive IsRoomNotFound IsRoomNotOpen MemberNotActiveError RoomMemberActive RoomNotOpenError
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// ActiveMemberID：Active成员ID。
func (s *Service) ActiveMemberID(ctx context.Context, roomID, userID int64) (int64, error) {
	var memberID int64
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		_, member, err := lockOpenRoomAndActiveMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if member != nil {
			memberID = member.ID
		}
		return nil
	})
	return memberID, err
}

// RoomMemberActive：房间成员Active。
func (s *Service) RoomMemberActive(ctx context.Context, roomID, memberID int64) (bool, error) {
	var active bool
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		member, err := tx.MemberByID(ctx, roomID, memberID)
		if err != nil {
			return err
		}
		active = member != nil && member.Status == "ACTIVE"
		return nil
	})
	return active, err
}

// AppendGiftAudit：Append礼物审核。
func (s *Service) AppendGiftAudit(ctx context.Context, roomID, senderMemberID int64, receiverMemberID *int64, giftName string, count int, giftID int64, giftCode, animationURL, recordNo string) error {
	return s.membership.Transact(ctx, func(tx membershipTx) error {
		payload := map[string]any{
			"gift": giftName, "count": count, "giftId": giftID, "giftCode": giftCode,
			"animationUrl": animationURL, "recordNo": recordNo,
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &senderMemberID, TargetMemberID: receiverMemberID,
			Action: "GIFT_SENT", MetadataJSON: string(raw), CreatedAt: time.Now().UTC(),
		}
		return tx.AppendAudit(ctx, event)
	})
}

// MemberNotActiveError：成员NotActive错误。
func MemberNotActiveError() error { return errMemberNotActive }

// RoomNotOpenError：房间Not打开错误。
func RoomNotOpenError() error { return errRoomNotOpen }

// IsMemberNotActive：IsMemberNotActive：Is/成员/Not/Active。
func IsMemberNotActive(err error) bool { return hasPartyErrorCode(err, "PARTY_MEMBER_NOT_ACTIVE") }

// IsRoomNotOpen：Is房间Not打开。
func IsRoomNotOpen(err error) bool { return hasPartyErrorCode(err, "PARTY_ROOM_NOT_OPEN") }

// IsRoomNotFound：IsRoomNotFound：Is/房间/Not/Found。
func IsRoomNotFound(err error) bool { return hasPartyErrorCode(err, "PARTY_ROOM_NOT_FOUND") }

// hasPartyErrorCode：has派对/语聊房错误Code。
func hasPartyErrorCode(err error, code string) bool {
	var domain *serviceError
	return errors.As(err, &domain) && domain.errorCode == code
}
