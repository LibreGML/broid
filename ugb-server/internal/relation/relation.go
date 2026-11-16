// Package relation — 关注等关系写接口。
//
// 【Java对照】RelationService。
// 【路由】/api/ugb/relations
// 【入口】relation.go
// 【表】Follow 等（docs/08 A 类可写）
// 【排查】关注失败：是否拉黑、是否写对 follower/following。
package relation

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/yougeban/ugb-server/internal/securejson"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/im"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/relation/relation.go — 本文件职责：relation（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/relation/relation.go
// 搜: 关注 取关 Accept Apply ApplyRequest ApplyResult BumpUnread CountActiveCouple Dissolve Error FindActiveOrPending FindByID Insert InsertInviteMessage /api/ugb/relations /api/users/media/platform-avatars/ ALREADY_ACTIVE COUP...
// API: /api/ugb/relations /api/users/media/platform-avatars/
// ERR: ALREADY_ACTIVE COUPLE_LIMIT FORBIDDEN INTERNAL_ERROR INVALID_STATUS NOT_FOUND PENDING_EXISTS UNAUTHORIZED VALIDATION_FAILED
var (
	presetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	managedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

// Canonical relation types (wire codes → Chinese labels).
var relationLabels = map[string]string{
	"couple": "情侣",
	"bestie": "闺蜜",
	"bro":    "基友",
	"buddy":  "死党",
}

// normalizeType：normalizeType（见实现）。
func normalizeType(raw string) (string, string, bool) {
	key := strings.ToLower(strings.TrimSpace(raw))
	switch key {
	case "couple", "情侣", "cp", "恋人":
		return "couple", "情侣", true
	case "bestie", "闺蜜":
		return "bestie", "闺蜜", true
	case "bro", "基友":
		return "bro", "基友", true
	case "buddy", "死党":
		return "buddy", "死党", true
	default:
		return "", "", false
	}
}

// Item 虚拟道具目录。
type Item struct {
	ID             string  `json:"id"`
	RelationType   string  `json:"relationType"`
	RelationLabel  string  `json:"relationLabel"`
	Status         string  `json:"status"`
	PeerUserID     string  `json:"peerUserId"`
	PeerNickname   string  `json:"peerNickname"`
	PeerAvatarURL  *string `json:"peerAvatarUrl"`
	ConversationID string  `json:"conversationId,omitempty"`
	IsRequester    bool    `json:"isRequester"`
	CreatedAt      string  `json:"createdAt"`
	AcceptedAt     *string `json:"acceptedAt,omitempty"`
}

// ListResult 结构体：列出Result。
type ListResult struct {
	Items []Item `json:"items"`
}

// ApplyRequest 结构体：应用Request。
type ApplyRequest struct {
	PeerUserID     string `json:"peerUserId"`
	RelationType   string `json:"relationType"`
	ConversationID string `json:"conversationId"`
}

// ApplyResult 结构体：应用Result。
type ApplyResult struct {
	Item Item `json:"item"`
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	FindActiveOrPending(ctx context.Context, low, high int64, typ string) (*ugb.IntimateRelation, error)
	CountActiveCouple(ctx context.Context, userID int64) (int64, error)
	Insert(ctx context.Context, row *ugb.IntimateRelation) error
	Update(ctx context.Context, row *ugb.IntimateRelation) error
	FindByID(ctx context.Context, id int64) (*ugb.IntimateRelation, error)
	ListByUser(ctx context.Context, userID int64, statuses []string) ([]ugb.IntimateRelation, error)
	UserBrief(ctx context.Context, userID int64) (nickname string, avatar *string, err error)
	InsertInviteMessage(ctx context.Context, msg *legacy.MessageRecord) error
	UpdateMessageContent(ctx context.Context, messageID int64, contentJSON string) error
	TouchConversation(ctx context.Context, conversationID int64, at time.Time) error
	BumpUnread(ctx context.Context, conversationID, senderID int64) error
	IsConversationMember(ctx context.Context, conversationID, userID int64) (bool, error)
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// FindActiveOrPending：FindActiveOrPending（见实现）。
func (s gormStore) FindActiveOrPending(ctx context.Context, low, high int64, typ string) (*ugb.IntimateRelation, error) {
	var row ugb.IntimateRelation
	err := s.db.WithContext(ctx).
		Where("user_low_id = ? AND user_high_id = ? AND relation_type = ? AND status IN ?", low, high, typ, []string{"PENDING", "ACTIVE"}).
		Order("id DESC").
		Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CountActiveCouple：计数ActiveCouple。
func (s gormStore) CountActiveCouple(ctx context.Context, userID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&ugb.IntimateRelation{}).
		Where("relation_type = ? AND status = ? AND (user_low_id = ? OR user_high_id = ?)", "couple", "ACTIVE", userID, userID).
		Count(&n).Error
	return n, err
}

// Insert：Insert（见实现）。
func (s gormStore) Insert(ctx context.Context, row *ugb.IntimateRelation) error {
	return s.db.WithContext(ctx).Create(row).Error
}

// Update：更新。
func (s gormStore) Update(ctx context.Context, row *ugb.IntimateRelation) error {
	return s.db.WithContext(ctx).Save(row).Error
}

// FindByID：FindByID（见实现）。
func (s gormStore) FindByID(ctx context.Context, id int64) (*ugb.IntimateRelation, error) {
	var row ugb.IntimateRelation
	err := s.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ListByUser：列出By用户。
func (s gormStore) ListByUser(ctx context.Context, userID int64, statuses []string) ([]ugb.IntimateRelation, error) {
	var rows []ugb.IntimateRelation
	q := s.db.WithContext(ctx).Where("(user_low_id = ? OR user_high_id = ?)", userID, userID)
	if len(statuses) > 0 {
		q = q.Where("status IN ?", statuses)
	}
	err := q.Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

// UserBrief：用户Brief。
func (s gormStore) UserBrief(ctx context.Context, userID int64) (string, *string, error) {
	// brief 结构体：brief（见实现）。
	type brief struct {
		Nickname  string  `gorm:"column:nickname"`
		AvatarURL *string `gorm:"column:avatarUrl"`
	}
	var row brief
	err := s.db.WithContext(ctx).Raw(`
		SELECT u.nickname,
			COALESCE(NULLIF(TRIM(media.path), ''), avatar.path) AS avatarUrl
		FROM User u
		LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
		WHERE u.id = ?
		LIMIT 1`, userID).Scan(&row).Error
	if err != nil {
		return "", nil, err
	}
	if row.AvatarURL != nil {
		resolved := resolveAvatarURL(*row.AvatarURL)
		if resolved != "" {
			row.AvatarURL = &resolved
		}
	}
	return row.Nickname, row.AvatarURL, nil
}

// InsertInviteMessage：Insert邀请消息。
func (s gormStore) InsertInviteMessage(ctx context.Context, msg *legacy.MessageRecord) error {
	return s.db.WithContext(ctx).Create(msg).Error
}

// UpdateMessageContent：更新消息内容。
func (s gormStore) UpdateMessageContent(ctx context.Context, messageID int64, contentJSON string) error {
	return s.db.WithContext(ctx).Model(&legacy.MessageRecord{}).
		Where("id = ?", messageID).
		Update("contentJson", contentJSON).Error
}

// TouchConversation：TouchConversation（见实现）。
func (s gormStore) TouchConversation(ctx context.Context, conversationID int64, at time.Time) error {
	return s.db.WithContext(ctx).Model(&legacy.Conversation{}).
		Where("id = ?", conversationID).
		Updates(map[string]any{"lastMessageAt": at, "updatedAt": at}).Error
}

// BumpUnread：BumpUnread（见实现）。
func (s gormStore) BumpUnread(ctx context.Context, conversationID, senderID int64) error {
	return s.db.WithContext(ctx).Exec(`
		UPDATE ConversationMember
		SET unreadCount = unreadCount + 1
		WHERE conversationId = ? AND userId <> ?`, conversationID, senderID).Error
}

// IsConversationMember：IsConversation成员。
func (s gormStore) IsConversationMember(ctx context.Context, conversationID, userID int64) (bool, error) {
	var n int64
	err := s.db.WithContext(ctx).Table("ConversationMember AS member").
		Joins("JOIN Conversation c ON c.id = member.conversationId AND c.status = ?", "ACTIVE").
		Where("member.conversationId = ? AND member.userId = ?", conversationID, userID).
		Count(&n).Error
	return n > 0, err
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store   Store
	im      *im.Service
	notices *notice.Publisher
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store, imService *im.Service) *Service {
	return &Service{store: store, im: imService}
}

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// Apply 认证后限额：超限拒绝；Redis 故障时对该接口失败放行。
func (s *Service) Apply(ctx context.Context, me int64, req ApplyRequest) (ApplyResult, error) {
	peerID, err := strconv.ParseInt(strings.TrimSpace(req.PeerUserID), 10, 64)
	if err != nil || peerID <= 0 {
		return ApplyResult{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "对方用户无效"}
	}
	if peerID == me {
		return ApplyResult{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "不能向自己申请亲密关系"}
	}
	typ, label, ok := normalizeType(req.RelationType)
	if !ok {
		return ApplyResult{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "请选择情侣、闺蜜、基友或死党"}
	}
	low, high := orderPair(me, peerID)
	existing, err := s.store.FindActiveOrPending(ctx, low, high, typ)
	if err != nil {
		return ApplyResult{}, err
	}
	if existing != nil {
		if existing.Status == "ACTIVE" {
			return ApplyResult{}, &Error{Status: http.StatusConflict, Code: "ALREADY_ACTIVE", Message: "你们已经是「" + label + "」了"}
		}
		return ApplyResult{}, &Error{Status: http.StatusConflict, Code: "PENDING_EXISTS", Message: "已有待确认的「" + label + "」申请"}
	}
	if typ == "couple" {
		nMe, err := s.store.CountActiveCouple(ctx, me)
		if err != nil {
			return ApplyResult{}, err
		}
		if nMe > 0 {
			return ApplyResult{}, &Error{Status: http.StatusConflict, Code: "COUPLE_LIMIT", Message: "你已有情侣关系，请先解除后再申请"}
		}
		nPeer, err := s.store.CountActiveCouple(ctx, peerID)
		if err != nil {
			return ApplyResult{}, err
		}
		if nPeer > 0 {
			return ApplyResult{}, &Error{Status: http.StatusConflict, Code: "COUPLE_LIMIT", Message: "对方已有情侣关系"}
		}
	}

	var convID *int64
	if strings.TrimSpace(req.ConversationID) != "" {
		cid, cerr := strconv.ParseInt(strings.TrimSpace(req.ConversationID), 10, 64)
		if cerr != nil || cid <= 0 {
			return ApplyResult{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "会话参数不合法"}
		}
		member, merr := s.store.IsConversationMember(ctx, cid, me)
		if merr != nil {
			return ApplyResult{}, merr
		}
		peerMember, perr := s.store.IsConversationMember(ctx, cid, peerID)
		if perr != nil {
			return ApplyResult{}, perr
		}
		if !member || !peerMember {
			return ApplyResult{}, &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "会话不存在"}
		}
		convID = &cid
	}

	now := time.Now().UTC()
	row := &ugb.IntimateRelation{
		UserLowID: low, UserHighID: high, RelationType: typ, Status: "PENDING",
		RequesterID: me, ResponderID: peerID, ConversationID: convID,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.Insert(ctx, row); err != nil {
		return ApplyResult{}, err
	}

	if convID != nil {
		preview := "申请与你建立「" + label + "」亲密关系"
		payload, _ := json.Marshal(map[string]any{
			"relationId":    formatInt(row.ID),
			"relationType":  typ,
			"relationLabel": label,
			"status":        "PENDING",
			"requesterId":   formatInt(me),
			"responderId":   formatInt(peerID),
			"text":          preview,
		})
		msg := &legacy.MessageRecord{
			ConversationID:  *convID,
			SenderID:        me,
			ClientMessageID: fmt.Sprintf("rel-%d-%d", row.ID, now.UnixNano()),
			Type:            "RELATION",
			ContentJSON:     string(payload),
			Status:          "NORMAL",
			DeliveryStatus:  "PENDING",
			AuditStatus:     "APPROVED",
			CreatedAt:       now,
		}
		if err := s.store.InsertInviteMessage(ctx, msg); err != nil {
			return ApplyResult{}, err
		}
		row.InviteMessageID = &msg.ID
		_ = s.store.Update(ctx, row)
		_ = s.store.TouchConversation(ctx, *convID, now)
		_ = s.store.BumpUnread(ctx, *convID, me)
		s.deliverRelationTIM(me, peerID, preview, *convID, msg)
	}

	if s.notices != nil {
		nick := s.notices.Nickname(ctx, me)
		s.notices.Notify(ctx, notice.Event{
			UserID: peerID, Category: ugb.CategorySocial, EventType: ugb.EventRelationApply,
			Title: "亲密关系申请", Content: fmt.Sprintf("%s 申请与你成为「%s」", nick, label),
			ActorUserID: me, RefType: "user", RefID: formatInt(me),
		})
	}

	item, err := s.toItem(ctx, me, row)
	if err != nil {
		return ApplyResult{}, err
	}
	return ApplyResult{Item: item}, nil
}

// deliverRelationTIM：deliverRelationTIM（见实现）。
func (s *Service) deliverRelationTIM(from, to int64, preview string, convID int64, msg *legacy.MessageRecord) {
	if s.im == nil || msg == nil || msg.ID <= 0 {
		return
	}
	env, err := s.im.SignEnvelope(
		formatInt(convID),
		formatInt(msg.ID),
		msg.ClientMessageID,
		formatInt(from),
		formatInt(to),
		msg.ContentJSON,
	)
	if err != nil {
		slog.Warn("relation envelope sign failed; fallback ping", "error", err, "msg", msg.ID)
		if pingErr := s.im.SendC2CTextAdmin(from, to, preview, ""); pingErr != nil {
			slog.Warn("relation tim ping failed", "error", pingErr, "from", from, "to", to)
		}
		return
	}
	if err := s.im.SendC2CTextAdmin(from, to, preview, im.EnvelopeJSON(env)); err != nil {
		slog.Warn("relation tim deliver failed; fallback ping", "error", err, "msg", msg.ID)
		if pingErr := s.im.SendC2CTextAdmin(from, to, preview, ""); pingErr != nil {
			slog.Warn("relation tim ping failed", "error", pingErr, "from", from, "to", to)
		}
	}
}

// notifyPeerTIM：回调/通知对手TIM。
func (s *Service) notifyPeerTIM(from, to int64, text string) {
	if s.im == nil || from <= 0 || to <= 0 {
		return
	}
	if err := s.im.SendC2CTextAdmin(from, to, text, ""); err != nil {
		slog.Warn("relation status tim notify failed", "error", err, "from", from, "to", to)
	}
}

// Accept：接受。
func (s *Service) Accept(ctx context.Context, me, relationID int64) (Item, error) {
	row, err := s.store.FindByID(ctx, relationID)
	if err != nil {
		return Item{}, err
	}
	if row == nil || (row.RequesterID != me && row.ResponderID != me) {
		return Item{}, &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "申请不存在"}
	}
	if row.ResponderID != me {
		return Item{}, &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "只有被申请方可以同意"}
	}
	if row.Status != "PENDING" {
		return Item{}, &Error{Status: http.StatusConflict, Code: "INVALID_STATUS", Message: "该申请已处理"}
	}
	if row.RelationType == "couple" {
		nMe, err := s.store.CountActiveCouple(ctx, me)
		if err != nil {
			return Item{}, err
		}
		if nMe > 0 {
			return Item{}, &Error{Status: http.StatusConflict, Code: "COUPLE_LIMIT", Message: "你已有情侣关系"}
		}
		nPeer, err := s.store.CountActiveCouple(ctx, row.RequesterID)
		if err != nil {
			return Item{}, err
		}
		if nPeer > 0 {
			return Item{}, &Error{Status: http.StatusConflict, Code: "COUPLE_LIMIT", Message: "对方已有情侣关系"}
		}
	}
	now := time.Now().UTC()
	row.Status = "ACTIVE"
	row.AcceptedAt = &now
	row.UpdatedAt = now
	if err := s.store.Update(ctx, row); err != nil {
		return Item{}, err
	}
	_ = s.patchInviteMessage(ctx, row, "ACTIVE")
	label := relationLabels[row.RelationType]
	if label == "" {
		label = "亲密关系"
	}
	s.notifyPeerTIM(me, row.RequesterID, "对方已同意你们成为「"+label+"」")
	if s.notices != nil {
		nick := s.notices.Nickname(ctx, me)
		s.notices.Notify(ctx, notice.Event{
			UserID: row.RequesterID, Category: ugb.CategorySocial, EventType: ugb.EventRelationAccept,
			Title: "亲密关系已建立", Content: fmt.Sprintf("%s 同意与你成为「%s」", nick, label),
			ActorUserID: me, RefType: "user", RefID: formatInt(me),
		})
	}
	return s.toItem(ctx, me, row)
}

// Reject：驳回。
func (s *Service) Reject(ctx context.Context, me, relationID int64) (Item, error) {
	row, err := s.store.FindByID(ctx, relationID)
	if err != nil {
		return Item{}, err
	}
	if row == nil || (row.RequesterID != me && row.ResponderID != me) {
		return Item{}, &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "申请不存在"}
	}
	if row.ResponderID != me {
		return Item{}, &Error{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "只有被申请方可以拒绝"}
	}
	if row.Status != "PENDING" {
		return Item{}, &Error{Status: http.StatusConflict, Code: "INVALID_STATUS", Message: "该申请已处理"}
	}
	now := time.Now().UTC()
	row.Status = "REJECTED"
	row.UpdatedAt = now
	if err := s.store.Update(ctx, row); err != nil {
		return Item{}, err
	}
	_ = s.patchInviteMessage(ctx, row, "REJECTED")
	label := relationLabels[row.RelationType]
	if label == "" {
		label = "亲密关系"
	}
	s.notifyPeerTIM(me, row.RequesterID, "对方已拒绝「"+label+"」申请")
	if s.notices != nil {
		nick := s.notices.Nickname(ctx, me)
		s.notices.Notify(ctx, notice.Event{
			UserID: row.RequesterID, Category: ugb.CategorySocial, EventType: ugb.EventRelationReject,
			Title: "亲密关系申请结果", Content: fmt.Sprintf("%s 拒绝了「%s」申请", nick, label),
			ActorUserID: me, RefType: "user", RefID: formatInt(me),
		})
	}
	return s.toItem(ctx, me, row)
}

// Dissolve：Dissolve（见实现）。
func (s *Service) Dissolve(ctx context.Context, me, relationID int64) (Item, error) {
	row, err := s.store.FindByID(ctx, relationID)
	if err != nil {
		return Item{}, err
	}
	if row == nil || (row.RequesterID != me && row.ResponderID != me) {
		return Item{}, &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "关系不存在"}
	}
	if row.Status != "ACTIVE" {
		return Item{}, &Error{Status: http.StatusConflict, Code: "INVALID_STATUS", Message: "当前不是已建立的关系"}
	}
	now := time.Now().UTC()
	row.Status = "DISSOLVED"
	row.UpdatedAt = now
	if err := s.store.Update(ctx, row); err != nil {
		return Item{}, err
	}
	return s.toItem(ctx, me, row)
}

// ListActive：列出Active。
func (s *Service) ListActive(ctx context.Context, me int64) (ListResult, error) {
	return s.list(ctx, me, []string{"ACTIVE"})
}

// ListPending：列出Pending。
func (s *Service) ListPending(ctx context.Context, me int64) (ListResult, error) {
	rows, err := s.store.ListByUser(ctx, me, []string{"PENDING"})
	if err != nil {
		return ListResult{}, err
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		// Incoming first: only show requests where I'm the responder,
		// plus my outgoing for "记录".
		item, err := s.toItem(ctx, me, &rows[i])
		if err != nil {
			return ListResult{}, err
		}
		items = append(items, item)
	}
	return ListResult{Items: items}, nil
}

// list：列出。
func (s *Service) list(ctx context.Context, me int64, statuses []string) (ListResult, error) {
	rows, err := s.store.ListByUser(ctx, me, statuses)
	if err != nil {
		return ListResult{}, err
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		item, err := s.toItem(ctx, me, &rows[i])
		if err != nil {
			return ListResult{}, err
		}
		items = append(items, item)
	}
	return ListResult{Items: items}, nil
}

// patchInviteMessage：部分更新邀请消息。
func (s *Service) patchInviteMessage(ctx context.Context, row *ugb.IntimateRelation, status string) error {
	if row.InviteMessageID == nil || *row.InviteMessageID <= 0 {
		return nil
	}
	label := relationLabels[row.RelationType]
	if label == "" {
		label = row.RelationType
	}
	payload, _ := json.Marshal(map[string]any{
		"relationId":    formatInt(row.ID),
		"relationType":  row.RelationType,
		"relationLabel": label,
		"status":        status,
		"requesterId":   formatInt(row.RequesterID),
		"responderId":   formatInt(row.ResponderID),
		"text":          "申请与你建立「" + label + "」亲密关系",
	})
	return s.store.UpdateMessageContent(ctx, *row.InviteMessageID, string(payload))
}

// toItem：to道具。
func (s *Service) toItem(ctx context.Context, me int64, row *ugb.IntimateRelation) (Item, error) {
	peerID := row.UserHighID
	if row.UserLowID != me {
		peerID = row.UserLowID
	}
	nick, avatar, err := s.store.UserBrief(ctx, peerID)
	if err != nil {
		return Item{}, err
	}
	label := relationLabels[row.RelationType]
	if label == "" {
		label = row.RelationType
	}
	item := Item{
		ID:            formatInt(row.ID),
		RelationType:  row.RelationType,
		RelationLabel: label,
		Status:        row.Status,
		PeerUserID:    formatInt(peerID),
		PeerNickname:  nick,
		PeerAvatarURL: avatar,
		IsRequester:   row.RequesterID == me,
		CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	if row.ConversationID != nil {
		item.ConversationID = formatInt(*row.ConversationID)
	}
	if row.AcceptedAt != nil {
		v := row.AcceptedAt.UTC().Format(time.RFC3339Nano)
		item.AcceptedAt = &v
	}
	return item, nil
}

// orderPair：订单Pair。
func orderPair(a, b int64) (int64, int64) {
	if a < b {
		return a, b
	}
	return b, a
}

// formatInt：formatInt（见实现）。
func formatInt(v int64) string { return strconv.FormatInt(v, 10) }

// resolveAvatarURL：resolve头像URL。
func resolveAvatarURL(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "/api/") {
		return path
	}
	if presetFilename.MatchString(path) {
		value := "/api/users/media/platform-avatars/" + path
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			value = base + value
		}
		return value
	}
	if managedFilename.MatchString(path) || strings.Contains(path, "/") {
		return upload.PublicURL(path)
	}
	return path
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/relations、/api/users/media/platform-avatars/。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/relations")
	group.Use(authMiddleware)
	group.GET("", h.listActive)
	group.GET("/pending", h.listPending)
	group.POST("/apply", h.apply)
	group.POST("/:id/accept", h.accept)
	group.POST("/:id/reject", h.reject)
	group.POST("/:id/dissolve", h.dissolve)
}

// uid：uid（见实现）。
func (h handler) uid(c *gin.Context) (int64, bool) {
	id, ok := h.currentUser(c)
	if !ok || id <= 0 {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "请先登录")
		return 0, false
	}
	return id, true
}

// write：写入。
func (h handler) write(c *gin.Context, data any, err error) {
	if err != nil {
		if e, ok := err.(*Error); ok {
			response.Error(c, e.Status, e.Code, e.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	response.Data(c, http.StatusOK, data)
}

// listActive：列出Active。
func (h handler) listActive(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	result, err := h.service.ListActive(c.Request.Context(), me)
	h.write(c, result, err)
}

// listPending：列出Pending。
func (h handler) listPending(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	result, err := h.service.ListPending(c.Request.Context(), me)
	h.write(c, result, err)
}

// apply：应用。
func (h handler) apply(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	var req ApplyRequest
	if err := securejson.Bind(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "参数无效")
		return
	}
	result, err := h.service.Apply(c.Request.Context(), me, req)
	h.write(c, result, err)
}

// accept：接受。
func (h handler) accept(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	result, err := h.service.Accept(c.Request.Context(), me, id)
	h.write(c, result, err)
}

// reject：驳回。
func (h handler) reject(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	result, err := h.service.Reject(c.Request.Context(), me, id)
	h.write(c, result, err)
}

// dissolve：dissolve（见实现）。
func (h handler) dissolve(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	result, err := h.service.Dissolve(c.Request.Context(), me, id)
	h.write(c, result, err)
}
