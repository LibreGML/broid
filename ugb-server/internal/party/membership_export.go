package party

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// Exported adapters and predicates for sibling packages (gift) that need the
// party membership facts without touching the internal seam.

// ActiveMemberID returns the caller's party member id in an OPEN room.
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

// RoomMemberActive reports whether the member row exists and is ACTIVE.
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

// AppendGiftAudit writes the GIFT_SENT public-screen audit line. Callers may
// treat it as best-effort: the gift ledger stays the source of truth.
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

// MemberNotActiveError exposes the membership sentinel so sibling packages
// can build/recognize the identical condition.
func MemberNotActiveError() error { return errMemberNotActive }

// RoomNotOpenError exposes the room-closed sentinel for sibling packages.
func RoomNotOpenError() error { return errRoomNotOpen }

// IsMemberNotActive reports the PARTY_MEMBER_NOT_ACTIVE condition.
func IsMemberNotActive(err error) bool { return hasPartyErrorCode(err, "PARTY_MEMBER_NOT_ACTIVE") }

// IsRoomNotOpen reports the PARTY_ROOM_NOT_OPEN condition.
func IsRoomNotOpen(err error) bool { return hasPartyErrorCode(err, "PARTY_ROOM_NOT_OPEN") }

// IsRoomNotFound reports the PARTY_ROOM_NOT_FOUND condition.
func IsRoomNotFound(err error) bool { return hasPartyErrorCode(err, "PARTY_ROOM_NOT_FOUND") }

func hasPartyErrorCode(err error, code string) bool {
	var domain *serviceError
	return errors.As(err, &domain) && domain.errorCode == code
}
