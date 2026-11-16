package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/intimate_relation.go — 本文件职责：亲密relation（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/intimate_relation.go
// 搜: 实体 表 ugb_ Entity gorm IntimateRelation TableName ugb_intimate_relation
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_intimate_relation
// IntimateRelation 亲密关系。
type IntimateRelation struct {
	ID              int64      `gorm:"column:id;primaryKey"`
	UserLowID       int64      `gorm:"column:user_low_id"`
	UserHighID      int64      `gorm:"column:user_high_id"`
	RelationType    string     `gorm:"column:relation_type"`
	Status          string     `gorm:"column:status"`
	RequesterID     int64      `gorm:"column:requester_id"`
	ResponderID     int64      `gorm:"column:responder_id"`
	ConversationID  *int64     `gorm:"column:conversation_id"`
	InviteMessageID *int64     `gorm:"column:invite_message_id"`
	AcceptedAt      *time.Time `gorm:"column:accepted_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (IntimateRelation) TableName() string { return "ugb_intimate_relation" }
