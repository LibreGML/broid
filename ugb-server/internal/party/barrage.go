// Room public-screen text barrage (快捷语/输入框发言). Business state stays
// in the shared audit trail; the polling feed renders it like every other
// audit row, so there is no IM-group dependency.
package party

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

const (
	maxBarrageRunes = 60
	barrageAction   = "BARRAGE"
)

// ErrBarrageText is returned when the text is empty or over the limit.
var ErrBarrageText = &serviceError{status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED", message: "发言内容不能为空且不超过 60 字"}

// Barrage appends one viewer text message to the room public screen. Only
// ACTIVE members may speak; the text rides in the audit metadata and never
// touches other tables.
func (s *Service) Barrage(ctx context.Context, roomID, userID int64, text string) (RoomEvent, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxBarrageRunes {
		return RoomEvent{}, ErrBarrageText
	}
	var created RoomEvent
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		if room == nil {
			return errRoomNotFound
		}
		if room.Status != "OPEN" {
			return errRoomNotOpen
		}
		member, err := tx.ActiveMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if member == nil {
			return &serviceError{status: http.StatusForbidden, errorCode: "PARTY_MEMBER_REQUIRED", message: "进入房间后才能发言"}
		}
		memberID := member.ID
		payload, err := json.Marshal(map[string]string{"text": text})
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID:           roomID,
			OperatorMemberID: &memberID,
			Action:           barrageAction,
			MetadataJSON:     string(payload),
			CreatedAt:        time.Now(),
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		created = RoomEvent{Action: barrageAction, CreatedAt: event.CreatedAt}
		return nil
	})
	if err != nil {
		return RoomEvent{}, err
	}
	return created, nil
}

// barrageText extracts the display text from a BARRAGE audit metadata blob.
func barrageText(metadataJSON string) string {
	var metadata struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal([]byte(metadataJSON), &metadata)
	return metadata.Text
}
