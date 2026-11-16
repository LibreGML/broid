package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/party.go — 本文件职责：派对/语聊房（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/legacy/party.go
// 搜: Nest 旧表 只读 Conversation PartyAuditEvent PartyCategory PartyMember PartyRoom PartySeat TableName
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// PartyRoom 表实体（GORM model，类似 JPA Entity）。
type PartyRoom struct {
	ID             int64      `gorm:"column:id;primaryKey"`
	OwnerUserID    int64      `gorm:"column:ownerUserId"`
	ConversationID *int64     `gorm:"column:conversationId"`
	Title          string     `gorm:"column:title"`
	Category       string     `gorm:"column:category"`
	CoverURL       *string    `gorm:"column:coverUrl"`
	Announcement   *string    `gorm:"column:announcement"`
	Status         string     `gorm:"column:status"`
	Visibility     string     `gorm:"column:visibility"`
	PasswordHash   *string    `gorm:"column:passwordHash"`
	Capacity       int        `gorm:"column:capacity"`
	SeatCount      int        `gorm:"column:seatCount"`
	RTCRoomKey     string     `gorm:"column:rtcRoomKey"`
	CreatedAt      time.Time  `gorm:"column:createdAt"`
	UpdatedAt      time.Time  `gorm:"column:updatedAt"`
	ClosedAt       *time.Time `gorm:"column:closedAt"`
	Revision       int        `gorm:"column:revision"`
}

// TableName GORM 表名（≈ @Table）。
func (PartyRoom) TableName() string { return "PartyRoom" }

// PartyCategory 表实体（GORM model，类似 JPA Entity）。
type PartyCategory struct {
	ID        string    `gorm:"column:id;primaryKey"`
	Label     string    `gorm:"column:label"`
	Visual    string    `gorm:"column:visual"`
	Tone      string    `gorm:"column:tone"`
	SortOrder int       `gorm:"column:sortOrder"`
	Enabled   bool      `gorm:"column:enabled"`
	CreatedAt time.Time `gorm:"column:createdAt"`
	UpdatedAt time.Time `gorm:"column:updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PartyCategory) TableName() string { return "PartyCategory" }

// PartyMember 表实体（GORM model，类似 JPA Entity）。
type PartyMember struct {
	ID         int64      `gorm:"column:id;primaryKey"`
	RoomID     int64      `gorm:"column:roomId"`
	UserID     int64      `gorm:"column:userId"`
	Role       string     `gorm:"column:role"`
	Status     string     `gorm:"column:status"`
	HandRaised bool       `gorm:"column:handRaised"`
	RoomMuted  bool       `gorm:"column:roomMuted"`
	JoinedAt   time.Time  `gorm:"column:joinedAt"`
	LeftAt     *time.Time `gorm:"column:leftAt"`
	UpdatedAt  time.Time  `gorm:"column:updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PartyMember) TableName() string { return "PartyMember" }

// PartySeat 表实体（GORM model，类似 JPA Entity）。
type PartySeat struct {
	ID               int64      `gorm:"column:id;primaryKey"`
	RoomID           int64      `gorm:"column:roomId"`
	SeatNo           int        `gorm:"column:seatNo"`
	OccupantMemberID *int64     `gorm:"column:occupantMemberId"`
	Status           string     `gorm:"column:status"`
	Muted            bool       `gorm:"column:muted"`
	OccupiedAt       *time.Time `gorm:"column:occupiedAt"`
	UpdatedAt        time.Time  `gorm:"column:updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PartySeat) TableName() string { return "PartySeat" }

// PartyAuditEvent 表实体（GORM model，类似 JPA Entity）。
type PartyAuditEvent struct {
	ID               int64     `gorm:"column:id;primaryKey"`
	RoomID           int64     `gorm:"column:roomId"`
	OperatorMemberID *int64    `gorm:"column:operatorMemberId"`
	TargetMemberID   *int64    `gorm:"column:targetMemberId"`
	TargetSeatID     *int64    `gorm:"column:targetSeatId"`
	Action           string    `gorm:"column:action"`
	Reason           *string   `gorm:"column:reason"`
	MetadataJSON     string    `gorm:"column:metadataJson"`
	CreatedAt        time.Time `gorm:"column:createdAt"`
}

// TableName GORM 表名（≈ @Table）。
func (PartyAuditEvent) TableName() string { return "PartyAuditEvent" }
