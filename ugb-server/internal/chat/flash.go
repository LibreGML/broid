package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/chat/flash.go — 本文件职责：flash（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/flash.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 BurnFlash FlashBurnResult /api/ugb/media/file/ FORBIDDEN NOT_FOUND VALIDATION_FAILED
// API: /api/ugb/media/file/
// ERR: FORBIDDEN NOT_FOUND VALIDATION_FAILED
const (
	flashStatusPending   = "PENDING"
	flashStatusDestroyed = "DESTROYED"
)

// FlashBurnResult 结构体：FlashBurnResult（见实现）。
type FlashBurnResult struct {
	Message MessageItem `json:"message"`
}

// BurnFlash：BurnFlash（见实现）。
func (s *Service) BurnFlash(ctx context.Context, conversationID, userID, messageID int64) (FlashBurnResult, error) {
	var out FlashBurnResult
	err := s.store.Transact(ctx, func(store Store) error {
		if gs, ok := store.(gormStore); ok {
			var id int64
			if err := gs.db.WithContext(ctx).Raw("SELECT id FROM MessageRecord WHERE id=? FOR UPDATE", messageID).Scan(&id).Error; err != nil {
				return err
			}
		}
		var err error
		out, err = NewService(store).burnFlashLocked(ctx, conversationID, userID, messageID)
		return err
	})
	return out, err
}

// burnFlashLocked：burnFlashLocked（见实现）。
func (s *Service) burnFlashLocked(ctx context.Context, conversationID, userID, messageID int64) (FlashBurnResult, error) {
	ok, _, _, err := s.store.ConversationMembership(ctx, conversationID, userID)
	if err != nil {
		return FlashBurnResult{}, err
	}
	if !ok {
		return FlashBurnResult{}, chatMissing()
	}
	msg, err := s.store.FindMessage(ctx, messageID)
	if err != nil {
		return FlashBurnResult{}, err
	}
	if msg == nil || msg.ConversationID != conversationID || msg.Status == "DELETED" {
		return FlashBurnResult{}, &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "消息不存在"}
	}
	if !isFlashType(msg.Type) {
		return FlashBurnResult{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "不是闪照消息"}
	}
	if msg.SenderID == userID {
		return FlashBurnResult{}, &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "发送方不能销毁闪照"}
	}

	payload, mediaPath := parseFlashContent(msg.ContentJSON)
	if statusOf(payload) == flashStatusDestroyed {
		item := flashMessageItem(msg, payload)
		return FlashBurnResult{Message: item}, nil
	}

	oldURL, _ := payload["url"].(string)
	delete(payload, "url")
	delete(payload, "thumbUrl")
	payload["flash"] = true
	payload["flashStatus"] = flashStatusDestroyed
	payload["viewedBy"] = formatInt(userID)
	payload["viewedAt"] = time.Now().UTC().Format(time.RFC3339Nano)
	raw, _ := json.Marshal(payload)
	if err := s.store.UpdateMessageContentJSON(ctx, messageID, string(raw)); err != nil {
		return FlashBurnResult{}, err
	}
	msg.ContentJSON = string(raw)
	if err := revokeFlashMedia(s, ctx, mediaPath, oldURL, msg.SenderID); err != nil {
		return FlashBurnResult{}, err
	}

	item := flashMessageItem(msg, payload)
	return FlashBurnResult{Message: item}, nil
}

// isFlashType：isFlashType（见实现）。
func isFlashType(t string) bool {
	u := strings.ToUpper(strings.TrimSpace(t))
	return u == "FLASH_IMAGE" || u == "FLASH"
}

// parseFlashContent：解析Flash内容。
func parseFlashContent(contentJSON string) (map[string]any, string) {
	payload := map[string]any{}
	_ = json.Unmarshal([]byte(contentJSON), &payload)
	mediaPath := ""
	if u, ok := payload["url"].(string); ok {
		mediaPath = mediaRelPath(u)
	}
	return payload, mediaPath
}

// statusOf：状态Of。
func statusOf(payload map[string]any) string {
	if s, ok := payload["flashStatus"].(string); ok && strings.TrimSpace(s) != "" {
		return strings.ToUpper(strings.TrimSpace(s))
	}
	if _, ok := payload["url"].(string); ok {
		return flashStatusPending
	}
	return flashStatusDestroyed
}

// flashMessageItem：flash消息道具。
func flashMessageItem(msg *legacy.MessageRecord, payload map[string]any) MessageItem {
	status := statusOf(payload)
	display := "[闪照]"
	if status == flashStatusDestroyed {
		display = "[闪照已销毁]"
	}
	safe := map[string]any{
		"flash":       true,
		"flashStatus": status,
	}
	if v, ok := payload["viewedAt"]; ok {
		safe["viewedAt"] = v
	}
	if v, ok := payload["viewedBy"]; ok {
		safe["viewedBy"] = v
	}
	// Only expose URL while still pending (viewer needs it once).
	if status == flashStatusPending {
		if u, ok := payload["url"].(string); ok && strings.TrimSpace(u) != "" {
			safe["url"] = u
		}
		if t, ok := payload["thumbUrl"].(string); ok && strings.TrimSpace(t) != "" {
			safe["thumbUrl"] = t
		}
	}
	raw, _ := json.Marshal(safe)
	ext := ""
	if msg.ExternalMessageID != nil {
		ext = *msg.ExternalMessageID
	}
	return MessageItem{
		ID:             formatInt(msg.ID),
		SenderID:       formatInt(msg.SenderID),
		Type:           "FLASH_IMAGE",
		Content:        display,
		ContentJSON:    string(raw),
		CreatedAt:      msg.CreatedAt,
		ReadAt:         msg.ReadAt,
		DeliveryStatus: msg.DeliveryStatus,
		ClientMsgID:    msg.ClientMessageID,
		ExternalMsgID:  ext,
	}
}

// mediaRelPath：媒体RelPath。
func mediaRelPath(url string) string {
	u := strings.TrimSpace(url)
	const marker = "/api/ugb/media/file/"
	if i := strings.Index(u, marker); i >= 0 {
		return strings.TrimPrefix(path.Clean("/"+u[i+len(marker):]), "/")
	}
	if strings.HasPrefix(u, "chat_image/") {
		return u
	}
	return ""
}

// revokeFlashMedia：吊销Flash媒体。
func revokeFlashMedia(s *Service, ctx context.Context, rel, rawURL string, ownerID int64) error {
	p := rel
	if p == "" {
		p = mediaRelPath(rawURL)
	}
	if p == "" || !strings.HasPrefix(p, "chat_image/") {
		return nil
	}
	gs, ok := s.store.(gormStore)
	if !ok {
		return nil
	}
	return gs.db.WithContext(ctx).Model(&ugb.Media{}).
		Where("path = ? AND status = ? AND owner_user_id=?", p, "NORMAL", ownerID).
		Updates(map[string]any{"status": "DELETED", "updated_at": time.Now().UTC()}).Error
}
