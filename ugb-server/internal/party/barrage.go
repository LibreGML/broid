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

// 文件 ugb-server/internal/party/barrage.go — 本文件职责：barrage（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/barrage.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 Barrage PARTY_MEMBER_REQUIRED VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: PARTY_MEMBER_REQUIRED VALIDATION_FAILED
const (
	maxBarrageRunes = 60
	barrageAction   = "BARRAGE"
)

// ErrBarrageText is returned when the text is empty or over the limit.
var ErrBarrageText = &serviceError{status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED", message: "发言内容不能为空且不超过 60 字"}

// Barrage：Barrage（见实现）。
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

// barrageText：barrageText（见实现）。
func barrageText(metadataJSON string) string {
	var metadata struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal([]byte(metadataJSON), &metadata)
	return metadata.Text
}
