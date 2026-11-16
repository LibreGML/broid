package party

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// 文件 ugb-server/internal/party/events.go — 本文件职责：events（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/events.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 EventList RoomEvent
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// RoomEvent 结构体：房间Event。
type RoomEvent struct {
	ID           string    `json:"id"`
	Action       string    `json:"action"`
	Text         string    `json:"text"`
	CreatedAt    time.Time `json:"createdAt"`
	GiftID       string    `json:"giftId,omitempty"`
	GiftCode     string    `json:"giftCode,omitempty"`
	AnimationURL string    `json:"animationUrl,omitempty"`
	GiftCount    int       `json:"giftCount,omitempty"`
	GiftName     string    `json:"giftName,omitempty"`
	RecordNo     string    `json:"recordNo,omitempty"`
}

// EventList 结构体：Event列出。
type EventList struct {
	Items    []RoomEvent `json:"items"`
	Revision int         `json:"revision"`
}

const (
	defaultEventLimit = 30
	maxEventLimit     = 50
)

// EventList：Event列出。
func (s *Service) EventList(ctx context.Context, roomID, afterID int64, limit int, viewers ...int64) (EventList, error) {
	if limit <= 0 {
		limit = defaultEventLimit
	}
	if limit > maxEventLimit {
		limit = maxEventLimit
	}
	var list EventList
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
		rows, err := tx.EventsAfter(ctx, roomID, afterID, limit)
		if err != nil {
			return err
		}
		items := make([]RoomEvent, 0, len(rows))
		for _, row := range rows {
			text := eventText(row)
			if text == "" {
				continue
			}
			item := RoomEvent{
				ID: idString(row.ID), Action: row.Action, Text: text, CreatedAt: row.CreatedAt,
			}
			if row.Action == "GIFT_SENT" {
				fillGiftEventFields(&item, row.MetadataJSON)
			}
			items = append(items, item)
		}
		list = EventList{Items: items, Revision: room.Revision}
		return nil
	})
	return list, err
}

// eventText：eventText（见实现）。
func eventText(row EventRow) string {
	actor := row.ActorNickname
	if actor == "" {
		actor = "有人"
	}
	target := row.TargetNickname
	seatNo := ""
	if row.SeatNo != nil {
		seatNo = strconv.Itoa(*row.SeatNo) + " 号"
	}
	switch row.Action {
	case "ROOM_CREATED":
		return fmt.Sprintf("%s 创建了房间", actor)
	case "ROOM_CLOSED":
		return "房间已关闭"
	case "MEMBER_JOINED":
		return fmt.Sprintf("%s 进入房间", actor)
	case "MEMBER_LEFT":
		return fmt.Sprintf("%s 离开了房间", actor)
	case "MEMBER_REMOVED":
		if target == "" {
			return "有成员被移出了房间"
		}
		return fmt.Sprintf("%s 被移出了房间", target)
	case "SEAT_ASSIGNED":
		name := target
		if name == "" {
			name = actor
		}
		return fmt.Sprintf("%s 上到了 %s麦位", name, seatNo)
	case "SEAT_RELEASED":
		name := target
		if name == "" {
			name = actor
		}
		return fmt.Sprintf("%s 下了 %s麦位", name, seatNo)
	case "SEAT_KICKED":
		if target == "" {
			return "有成员被抱下麦位"
		}
		return fmt.Sprintf("房主将 %s 抱下麦位", target)
	case "SEAT_LOCKED":
		return fmt.Sprintf("%s麦位已锁定", seatNo)
	case "SEAT_UNLOCKED":
		return fmt.Sprintf("%s麦位已解锁", seatNo)
	case "HOST_SEAT_MUTED":
		if target == "" {
			return "房主静音了一个麦位"
		}
		return fmt.Sprintf("房主静音了 %s", target)
	case "HOST_SEAT_UNMUTED":
		if target == "" {
			return "房主解除了一个麦位的静音"
		}
		return fmt.Sprintf("房主解除了 %s 的静音", target)
	case "HAND_RAISED":
		return fmt.Sprintf("%s 举手申请上麦", actor)
	case "HAND_CANCELLED":
		return fmt.Sprintf("%s 取消了举手", actor)
	case "HAND_DENIED":
		if target == "" {
			return "有一个上麦申请被拒绝"
		}
		return fmt.Sprintf("%s 的上麦申请被拒绝", target)
	case "BARRAGE":
		text := barrageText(row.MetadataJSON)
		if text == "" {
			return ""
		}
		return fmt.Sprintf("%s：%s", actor, text)
	case "GIFT_SENT":
		var metadata struct {
			Gift  string `json:"gift"`
			Count int    `json:"count"`
		}
		_ = json.Unmarshal([]byte(row.MetadataJSON), &metadata)
		name := target
		if name == "" {
			name = actor
		}
		if metadata.Gift != "" && metadata.Count > 0 {
			return fmt.Sprintf("%s 送给 %s ×%d %s", actor, name, metadata.Count, metadata.Gift)
		}
		return fmt.Sprintf("%s 送出了一份礼物", actor)
	default:
		return ""
	}
}

// fillGiftEventFields：fillGiftEventFields：fill/礼物/Event/Fields。
func fillGiftEventFields(item *RoomEvent, metadataJSON string) {
	var metadata struct {
		Gift         string `json:"gift"`
		Count        int    `json:"count"`
		GiftID       int64  `json:"giftId"`
		GiftCode     string `json:"giftCode"`
		AnimationURL string `json:"animationUrl"`
		RecordNo     string `json:"recordNo"`
	}
	if err := json.Unmarshal([]byte(metadataJSON), &metadata); err != nil {
		return
	}
	item.GiftName = metadata.Gift
	item.GiftCount = metadata.Count
	item.GiftCode = metadata.GiftCode
	item.AnimationURL = metadata.AnimationURL
	item.RecordNo = metadata.RecordNo
	if metadata.GiftID > 0 {
		item.GiftID = strconv.FormatInt(metadata.GiftID, 10)
	}
}
