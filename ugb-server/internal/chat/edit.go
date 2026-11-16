package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/sensitive"
)

// 文件 ugb-server/internal/chat/edit.go — 本文件职责：edit（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/chat/edit.go
// 搜: 聊天 会话 消息 conversation 历史 已读 direct failed quiet read membership flash 阅后即焚 EditText EditTextRequest
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// EditTextRequest 结构体：EditTextRequest（见实现）。
type EditTextRequest struct {
	Text     string `json:"text"`
	Revision *int64 `json:"revision"`
}

// EditText：EditText（见实现）。
func (s *Service) EditText(ctx context.Context, conv, actor, id int64, req EditTextRequest) (result MessageItem, err error) {
	text := sensitive.MaskDefault(strings.TrimSpace(req.Text))
	if conv <= 0 || actor <= 0 || id <= 0 || req.Revision == nil || *req.Revision < 0 || *req.Revision > 1000000000 || text == "" || !utf8.ValidString(text) || len(text) > 12000 || utf8.RuneCountInString(text) > 4000 {
		return result, chatInvalid()
	}
	err = s.store.Transact(ctx, func(tx Store) error {
		member, _, _, e := tx.ConversationMembership(ctx, conv, actor)
		if e != nil {
			return e
		}
		if !member {
			return chatMissing()
		}
		row, e := tx.FindMessageForUpdate(ctx, id)
		if e != nil {
			return e
		}
		if row == nil || row.ConversationID != conv || row.SenderID != actor || row.Status != "NORMAL" || row.AuditStatus != "APPROVED" {
			return chatMissing()
		}
		if row.Type != "TEXT" || row.DeliveryStatus != "SENT" {
			return chatConflict()
		}
		var content map[string]json.RawMessage
		var old string
		var revision int64
		if json.Unmarshal([]byte(row.ContentJSON), &content) != nil || content == nil || json.Unmarshal(content["text"], &old) != nil {
			return chatConflict()
		}
		if _, game := minigame.Parse(old); game {
			return chatConflict()
		}
		if _, game := minigame.Parse(text); game {
			return chatInvalid()
		}
		if raw, ok := content["editedRevision"]; ok {
			if json.Unmarshal(raw, &revision) != nil || revision < 0 || revision >= 1000000000 {
				return chatConflict()
			}
		}
		// Identical retries after a lost response are harmless; divergent stale edits conflict.
		if old != text {
			if revision != *req.Revision {
				return &Error{http.StatusConflict, "MESSAGE_EDIT_CONFLICT", "消息已被更新，请重新打开编辑"}
			}
			content["text"], _ = json.Marshal(text)
			content["editedRevision"], _ = json.Marshal(revision + 1)
			content["editedAt"], _ = json.Marshal(time.Now().UTC().Format(time.RFC3339Nano))
			body, e := json.Marshal(content)
			if e != nil {
				return e
			}
			if e = tx.UpdateMessageContentJSON(ctx, id, string(body)); e != nil {
				return e
			}
			row.ContentJSON = string(body)
		}
		external := ""
		if row.ExternalMessageID != nil {
			external = *row.ExternalMessageID
		}
		result = MessageItem{ID: formatInt(row.ID), SenderID: formatInt(row.SenderID), Type: row.Type, Content: text, ContentJSON: row.ContentJSON, CreatedAt: row.CreatedAt, ReadAt: row.ReadAt, DeliveryStatus: row.DeliveryStatus, ClientMsgID: row.ClientMessageID, ExternalMsgID: external}
		return nil
	})
	return result, err
}
