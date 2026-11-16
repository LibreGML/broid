package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/social.go — 本文件职责：社交（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/legacy/social.go
// 搜: Nest 旧表 只读 Conversation BlockRelation Follow TableName
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Follow 关注关系（docs/08 A 类，Go 可写）。
type Follow struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	FollowerID  int64     `gorm:"column:followerId"`
	FollowingID int64     `gorm:"column:followingId"`
	CreatedAt   time.Time `gorm:"column:createdAt"`
}

// TableName GORM 表名（≈ @Table）。
func (Follow) TableName() string { return "Follow" }

// BlockRelation 拉黑关系（docs/08 A 类，Go 可写）。
type BlockRelation struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	BlockerID int64     `gorm:"column:blockerId"`
	BlockedID int64     `gorm:"column:blockedId"`
	CreatedAt time.Time `gorm:"column:createdAt"`
}

// TableName GORM 表名（≈ @Table）。
func (BlockRelation) TableName() string { return "BlockRelation" }
