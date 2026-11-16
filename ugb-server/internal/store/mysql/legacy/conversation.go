package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/conversation.go — 本文件职责：conversation（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/legacy/conversation.go
// 搜: Nest 旧表 只读 Conversation ConversationMember MessageRecord TableName
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Conversation Nest 会话表（只读，别改表结构）。
type Conversation struct {
	ID            int64      `gorm:"column:id;primaryKey"`
	Type          string     `gorm:"column:type"`
	DirectKey     *string    `gorm:"column:directKey"`
	ImGroupID     *string    `gorm:"column:imGroupId"`
	ImSyncStatus  string     `gorm:"column:imSyncStatus"`
	ImSyncedAt    *time.Time `gorm:"column:imSyncedAt"`
	Title         *string    `gorm:"column:title"`
	AvatarURL     *string    `gorm:"column:avatarUrl"`
	Status        string     `gorm:"column:status"`
	LastMessageAt *time.Time `gorm:"column:lastMessageAt"`
	CreatedAt     time.Time  `gorm:"column:createdAt"`
	UpdatedAt     time.Time  `gorm:"column:updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (Conversation) TableName() string { return "Conversation" }

// ConversationMember Nest 会话成员（置顶/免打扰/未读）。
type ConversationMember struct {
	ID             int64      `gorm:"column:id;primaryKey"`
	ConversationID int64      `gorm:"column:conversationId"`
	UserID         int64      `gorm:"column:userId"`
	Role           string     `gorm:"column:role"`
	Pinned         bool       `gorm:"column:pinned"`
	Muted          bool       `gorm:"column:muted"`
	UnreadCount    int        `gorm:"column:unreadCount"`
	LastReadAt     *time.Time `gorm:"column:lastReadAt"`
	HiddenAt       *time.Time `gorm:"column:hiddenAt"`
	JoinedAt       time.Time  `gorm:"column:joinedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (ConversationMember) TableName() string { return "ConversationMember" }

// MessageRecord Nest 消息台账（审核 + 外发状态）。
type MessageRecord struct {
	ID                int64      `gorm:"column:id;primaryKey"`
	ConversationID    int64      `gorm:"column:conversationId"`
	SenderID          int64      `gorm:"column:senderId"`
	ClientMessageID   string     `gorm:"column:clientMessageId"`
	Type              string     `gorm:"column:type"`
	ContentJSON       string     `gorm:"column:contentJson"`
	Status            string     `gorm:"column:status"`
	DeliveryStatus    string     `gorm:"column:deliveryStatus"`
	ReadAt            *time.Time `gorm:"column:readAt"`
	AuditStatus       string     `gorm:"column:auditStatus"`
	AuditReason       *string    `gorm:"column:auditReason"`
	ExternalMessageID *string    `gorm:"column:externalMessageId"`
	ExternalSentAt    *time.Time `gorm:"column:externalSentAt"`
	CreatedAt         time.Time  `gorm:"column:createdAt"`
}

// TableName GORM 表名（≈ @Table）。
func (MessageRecord) TableName() string { return "MessageRecord" }
