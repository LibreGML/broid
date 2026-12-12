// Package cs owns in-app customer-service tickets and auto-replies.
package cs

import (
	"context"
	"errors"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/cs/cs.go — 本文件职责：客服（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cs/cs.go
// 搜: 客服 AI 流式 AI_UNAVAILABLE UGB_CS_AI_API_KEY UGB_CS_AI_BASE_URL stream Error HasRecentUser Insert List ListByGuest ListByUser MessageItem MessageList New NewService PersistAgent Register /api/ugb/cs INTERNAL_ERROR UNAUTH...
// API: /api/ugb/cs
// ERR: INTERNAL_ERROR UNAUTHORIZED VALIDATION_FAILED
const (
	roleUser  = "user"
	roleAgent = "agent"
	maxLen    = 1800
	listLimit = 80
)

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	Insert(ctx context.Context, row *ugb.CsMessage) error
	ListByUser(ctx context.Context, userID int64, limit int) ([]ugb.CsMessage, error)
	ListByGuest(ctx context.Context, guestID string, limit int) ([]ugb.CsMessage, error)
	ListAfterUser(ctx context.Context, userID, afterID int64, limit int) ([]ugb.CsMessage, error)
	ListAfterGuest(ctx context.Context, guestID string, afterID int64, limit int) ([]ugb.CsMessage, error)
	HasRecentUser(ctx context.Context, userID int64, guestID string, within time.Duration) (bool, error)
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// Insert：Insert（见实现）。
func (s gormStore) Insert(ctx context.Context, row *ugb.CsMessage) error {
	return s.db.WithContext(ctx).Create(row).Error
}

// ListByUser：列出By用户。
func (s gormStore) ListByUser(ctx context.Context, userID int64, limit int) ([]ugb.CsMessage, error) {
	var rows []ugb.CsMessage
	// Newest window first, then chronological for the client timeline.
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	reverseCsRows(rows)
	return rows, nil
}

// ListByGuest：列出ByGuest。
func (s gormStore) ListByGuest(ctx context.Context, guestID string, limit int) ([]ugb.CsMessage, error) {
	var rows []ugb.CsMessage
	err := s.db.WithContext(ctx).
		Where("guest_id = ?", guestID).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	reverseCsRows(rows)
	return rows, nil
}

// ListAfterUser and ListAfterGuest fetch only messages newer than a timeline cursor.
func (s gormStore) ListAfterUser(ctx context.Context, userID, afterID int64, limit int) ([]ugb.CsMessage, error) {
	var rows []ugb.CsMessage
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND id > ?", userID, afterID).
		Order("id ASC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (s gormStore) ListAfterGuest(ctx context.Context, guestID string, afterID int64, limit int) ([]ugb.CsMessage, error) {
	var rows []ugb.CsMessage
	err := s.db.WithContext(ctx).
		Where("guest_id = ? AND id > ?", guestID, afterID).
		Order("id ASC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// HasRecentUser：HasRecent用户。
func (s gormStore) HasRecentUser(ctx context.Context, userID int64, guestID string, within time.Duration) (bool, error) {
	if within <= 0 {
		within = 15 * time.Minute
	}
	since := time.Now().Add(-within)
	q := s.db.WithContext(ctx).Model(&ugb.CsMessage{}).
		Where("role = ? AND created_at >= ?", roleUser, since)
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	} else {
		q = q.Where("guest_id = ?", guestID)
	}
	var n int64
	if err := q.Limit(1).Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

// reverseCsRows：reverse客服Rows。
func reverseCsRows(rows []ugb.CsMessage) {
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store Store
	db    *gorm.DB
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
// db 用于客服图片/语音的归属与审核校验；nil 只出现在单测里。
func NewService(store Store, db *gorm.DB) *Service { return &Service{store: store, db: db} }

// MessageItem 结构体：消息道具。
type MessageItem struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"createdAt"`
}

// MessageList 结构体：消息列出。
type MessageList struct {
	Items  []MessageItem `json:"items"`
	Online bool          `json:"online"`
	Notice string        `json:"notice"`
}

// SendResult 结构体：发送Result。
type SendResult struct {
	UserMessage  MessageItem `json:"userMessage"`
	AgentMessage MessageItem `json:"agentMessage"`
	Online       bool        `json:"online"`
}

// sendRequest 结构体：发送Request。
type sendRequest struct {
	Content   string `json:"content"`
	GuestID   string `json:"guestId"`
	SkipAgent bool   `json:"skipAgent"` // client AI stream: persist user only
}

// persistAgentRequest 结构体：persistAgentRequest（见实现）。
type persistAgentRequest struct {
	Content string `json:"content"`
	GuestID string `json:"guestId"`
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ service *Service }

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/cs。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, optionalAuth gin.HandlerFunc) {
	h := &handler{service: service}
	group := router.Group("/api/ugb/cs")
	group.Use(optionalAuth)
	group.GET("/messages", h.list)
	group.POST("/messages", h.send)
	group.POST("/messages/agent", h.persistAgent)
	group.POST("/ai/stream", h.aiStream)
}

// list：列出。
func (h handler) list(c *gin.Context) {
	userID, guestID, ok := resolveIdentity(c)
	if !ok {
		return
	}
	if userID == 0 && hasBearer(c) {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "登录已失效，请重新登录")
		return
	}
	limit := listLimit
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	items, err := func() ([]MessageItem, error) {
		if raw := strings.TrimSpace(c.Query("afterId")); raw != "" {
			afterID, parseErr := strconv.ParseInt(raw, 10, 64)
			if parseErr != nil || afterID <= 0 {
				return nil, &serviceError{Status: http.StatusBadRequest, Code: "INVALID_CURSOR", Message: "消息游标无效"}
			}
			return h.service.ListAfter(c.Request.Context(), userID, guestID, afterID, limit)
		}
		return h.service.List(c.Request.Context(), userID, guestID, limit)
	}()
	if err != nil {
		if serviceErr, ok := err.(*serviceError); ok {
			response.Error(c, serviceErr.Status, serviceErr.Code, serviceErr.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, MessageList{
		Items:  items,
		Online: isOnlineNow(time.Now()),
		Notice: "人工客服在线时间：8:30–次日 3:00，其余时段由小助手优先受理。",
	})
}

// send：发送。
func (h handler) send(c *gin.Context) {
	userID, guestID, ok := resolveIdentity(c)
	if !ok {
		return
	}
	var req sendRequest
	if err := securejson.Bind(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求参数不合法")
		return
	}
	// Guest id in body may fill identity when anonymous.
	if userID == 0 {
		// Bearer present but OptionalAuth did not attach identity → force refresh path.
		if hasBearer(c) {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "登录已失效，请重新登录")
			return
		}
		if guestID == "" {
			guestID = strings.TrimSpace(req.GuestID)
		}
		if !validGuestID(guestID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请提供有效的访客标识")
			return
		}
	}
	result, err := h.service.Send(c.Request.Context(), userID, guestID, req.Content, req.SkipAgent)
	if err != nil {
		if se, ok := err.(*serviceError); ok {
			response.Error(c, se.Status, se.Code, se.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, result)
}

// persistAgent：persistAgent（见实现）。
func (h handler) persistAgent(c *gin.Context) {
	userID, guestID, ok := resolveIdentity(c)
	if !ok {
		return
	}
	var req persistAgentRequest
	if err := securejson.Bind(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求参数不合法")
		return
	}
	if userID == 0 {
		if hasBearer(c) {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "登录已失效，请重新登录")
			return
		}
		if guestID == "" {
			guestID = strings.TrimSpace(req.GuestID)
		}
		if !validGuestID(guestID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请提供有效的访客标识")
			return
		}
	}
	item, err := h.service.PersistAgent(c.Request.Context(), userID, guestID, req.Content)
	if err != nil {
		if se, ok := err.(*serviceError); ok {
			response.Error(c, se.Status, se.Code, se.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, item)
}

// resolveIdentity：resolveIdentity（见实现）。
func resolveIdentity(c *gin.Context) (userID int64, guestID string, ok bool) {
	identity := auth.CurrentUser(c)
	if identity.ID > 0 {
		return identity.ID, "", true
	}
	guestID = strings.TrimSpace(c.Query("guestId"))
	if guestID == "" {
		guestID = strings.TrimSpace(c.GetHeader("X-Ugb-Guest-Id"))
	}
	if guestID != "" && !validGuestID(guestID) {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "访客标识不合法")
		return 0, "", false
	}
	// list may still succeed with guest from query; send will validate body guest
	return 0, guestID, true
}

// hasBearer：hasBearer（见实现）。
func hasBearer(c *gin.Context) bool {
	parts := strings.Fields(c.GetHeader("Authorization"))
	return len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") && strings.TrimSpace(parts[1]) != ""
}

// validGuestID：validGuestID（见实现）。
func validGuestID(id string) bool {
	// Android 生成 g_<32hex>；拒绝过短/可枚举 ID。
	if len(id) < 18 || len(id) > 64 {
		return false
	}
	if !strings.HasPrefix(id, "g_") {
		return false
	}
	for _, ch := range id[2:] {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}

// serviceError 结构体：service错误。
type serviceError struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *serviceError) Error() string { return e.Message }

// List：列出。
func (s *Service) List(ctx context.Context, userID int64, guestID string, limit int) ([]MessageItem, error) {
	if userID == 0 && guestID == "" {
		return []MessageItem{}, nil
	}
	var (
		rows []ugb.CsMessage
		err  error
	)
	if userID > 0 {
		rows, err = s.store.ListByUser(ctx, userID, limit)
	} else {
		rows, err = s.store.ListByGuest(ctx, guestID, limit)
	}
	if err != nil {
		return nil, err
	}
	out := make([]MessageItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, toItem(row))
	}
	return out, nil
}

func (s *Service) ListAfter(ctx context.Context, userID int64, guestID string, afterID int64, limit int) ([]MessageItem, error) {
	if userID == 0 && guestID == "" {
		return []MessageItem{}, nil
	}
	if afterID <= 0 {
		return nil, &serviceError{Status: http.StatusBadRequest, Code: "INVALID_CURSOR", Message: "消息游标无效"}
	}
	var (
		rows []ugb.CsMessage
		err  error
	)
	if userID > 0 {
		rows, err = s.store.ListAfterUser(ctx, userID, afterID, limit)
	} else {
		rows, err = s.store.ListAfterGuest(ctx, guestID, afterID, limit)
	}
	if err != nil {
		return nil, err
	}
	out := make([]MessageItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, toItem(row))
	}
	return out, nil
}

// Send：发送。
func (s *Service) Send(ctx context.Context, userID int64, guestID, content string, skipAgent bool) (*SendResult, error) {
	if userID == 0 && !validGuestID(guestID) {
		return nil, &serviceError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "请提供有效的访客标识"}
	}
	cleaned, verr := sanitizeInboundContent(content)
	if verr != nil {
		return nil, verr
	}
	// #35：客服图片/语音也必须等审核通过 —— 之前上传后直接 send，
	// 违禁图能直接发给客服，客服端还可能因为仍在审核而看不到。
	if userID > 0 {
		if merr := s.checkInboundMedia(ctx, userID, cleaned); merr != nil {
			return nil, merr
		}
	}
	content = cleaned
	category := classify(content)
	now := time.Now()
	userRow := &ugb.CsMessage{
		Role:      roleUser,
		Content:   content,
		Category:  category,
		CreatedAt: now,
	}
	if userID > 0 {
		uid := userID
		userRow.UserID = &uid
	} else {
		gid := guestID
		userRow.GuestID = &gid
	}
	if err := s.store.Insert(ctx, userRow); err != nil {
		return nil, err
	}
	if skipAgent {
		return &SendResult{
			UserMessage:  toItem(*userRow),
			AgentMessage: MessageItem{Role: roleAgent},
			Online:       isOnlineNow(now),
		}, nil
	}
	agentRow := &ugb.CsMessage{
		Role:      roleAgent,
		Content:   autoReply(content, category, now),
		Category:  category,
		CreatedAt: now.Add(time.Millisecond),
	}
	if userID > 0 {
		uid := userID
		agentRow.UserID = &uid
	} else {
		gid := guestID
		agentRow.GuestID = &gid
	}
	if err := s.store.Insert(ctx, agentRow); err != nil {
		return nil, err
	}
	return &SendResult{
		UserMessage:  toItem(*userRow),
		AgentMessage: toItem(*agentRow),
		Online:       isOnlineNow(now),
	}, nil
}

// checkInboundMedia：客服图片/语音必须是本站媒体且审核通过。
// 之前只校验 https 域名白名单，网址对但内容违规的图片可以直接发给客服。
func (s *Service) checkInboundMedia(ctx context.Context, userID int64, content string) *serviceError {
	var raw string
	kinds := []string{upload.KindChatImage}
	switch {
	case strings.HasPrefix(content, imagePrefix+"\n"):
		raw = strings.TrimSpace(strings.TrimPrefix(content, imagePrefix+"\n"))
	case strings.HasPrefix(content, "[cs:voice:"):
		_, u, ok := parseVoiceContent(content)
		if !ok {
			return nil
		}
		raw = u
		kinds = []string{upload.KindChatVoice}
	default:
		return nil
	}
	// db 为 nil 只出现在单测里；生产路径必须校验审核结论。
	if s.db == nil || raw == "" {
		return nil
	}
	if _, err := upload.Reference(ctx, s.db, userID, raw, kinds, false); err != nil {
		switch {
		case errors.Is(err, upload.ErrMediaAuditPending):
			return &serviceError{Status: http.StatusBadRequest, Code: "MEDIA_AUDIT_PENDING", Message: "图片仍在审核中，请稍后再发送"}
		case errors.Is(err, upload.ErrMediaAuditBlocked):
			return &serviceError{Status: http.StatusBadRequest, Code: "MEDIA_AUDIT_BLOCKED", Message: "图片未通过审核，发送失败"}
		default:
			return &serviceError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址不可用，请重新上传"}
		}
	}
	return nil
}

// PersistAgent：PersistAgent（见实现）。
func (s *Service) PersistAgent(ctx context.Context, userID int64, guestID, content string) (*MessageItem, error) {
	if userID == 0 && !validGuestID(guestID) {
		return nil, &serviceError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "请提供有效的访客标识"}
	}
	cleaned, verr := sanitizeInboundContent(content)
	if verr != nil {
		return nil, verr
	}
	// Agent replies are plain text only — never media encodings as "客服".
	if strings.HasPrefix(cleaned, imagePrefix) || strings.HasPrefix(cleaned, "[cs:voice:") {
		return nil, &serviceError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "回复内容不合法"}
	}
	content = cleaned
	ok, err := s.store.HasRecentUser(ctx, userID, guestID, 20*time.Minute)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, &serviceError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "请先发送消息后再同步回复"}
	}
	now := time.Now()
	agentRow := &ugb.CsMessage{
		Role:      roleAgent,
		Content:   content,
		Category:  "ai",
		CreatedAt: now,
	}
	if userID > 0 {
		uid := userID
		agentRow.UserID = &uid
	} else {
		gid := guestID
		agentRow.GuestID = &gid
	}
	if err := s.store.Insert(ctx, agentRow); err != nil {
		return nil, err
	}
	item := toItem(*agentRow)
	return &item, nil
}

// toItem：to道具。
func toItem(row ugb.CsMessage) MessageItem {
	return MessageItem{
		ID:        strconv.FormatInt(row.ID, 10),
		Role:      row.Role,
		Content:   row.Content,
		Category:  row.Category,
		CreatedAt: row.CreatedAt,
	}
}

// classify：classify（见实现）。
func classify(text string) string {
	switch {
	case strings.HasPrefix(text, "[cs:image]"):
		return "image"
	case strings.HasPrefix(text, "[cs:voice:"):
		return "voice"
	case containsAny(text, "充值", "到账", "订单", "钻石", "支付"):
		return "recharge"
	case containsAny(text, "账号", "登录", "换绑", "手机", "密码", "找回"):
		return "account"
	case containsAny(text, "举报", "投诉", "违规", "骚扰"):
		return "report"
	default:
		return "general"
	}
}

// autoReply：autoReply（见实现）。
func autoReply(text, category string, now time.Time) string {
	online := isOnlineNow(now)
	tail := "人工客服将在在线时段优先跟进。"
	if online {
		tail = "人工客服当前在线，将尽快为您处理。"
	}
	switch category {
	case "image":
		return "已收到您发送的图片，我们会尽快查看。" + tail
	case "voice":
		return "已收到您的语音留言，我们会尽快收听并回复。" + tail
	case "recharge":
		return "已收到您的充值反馈，请补充支付渠道、大致时间与订单号（如有）。" + tail
	case "account":
		return "账号问题已登记。请说明当前登录方式、问题现象，以及是否需要换绑手机号。我们核实身份后会协助处理。"
	case "report":
		return "举报信息已提交。请补充被举报用户 ID / 昵称、发生时间与简要经过，我们会对违规行为核实并处理。"
	default:
		if strings.TrimSpace(text) == "" {
			return "已收到您的消息，" + tail
		}
		return "已收到您的消息，工单已建档。" + tail
	}
}

// containsAny：containsAny（见实现）。
func containsAny(text string, keys ...string) bool {
	for _, k := range keys {
		if strings.Contains(text, k) {
			return true
		}
	}
	return false
}

// isOnlineNow：is在线Now。
func isOnlineNow(t time.Time) bool {
	minutes := t.Hour()*60 + t.Minute()
	return minutes >= 8*60+30 || minutes < 3*60
}
