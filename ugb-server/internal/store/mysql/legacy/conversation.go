package legacy

import "time"

// Conversation maps the Nest-owned Conversation table (direct chats, groups).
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

func (Conversation) TableName() string { return "Conversation" }

// ConversationMember maps the Nest-owned per-user conversation membership.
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

func (ConversationMember) TableName() string { return "ConversationMember" }

// MessageRecord maps the Nest-owned chat message ledger.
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

func (MessageRecord) TableName() string { return "MessageRecord" }
