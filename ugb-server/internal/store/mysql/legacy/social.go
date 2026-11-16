package legacy

import "time"

// 文件 ugb-server/internal/store/mysql/legacy/social.go — 本文件职责：社交（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
