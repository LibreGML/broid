package legacy

import "time"

// Follow 关注关系（docs/08 A 类可写）：followerId 关注 followingId，
// Go 可为真实关注/取关功能写入。
type Follow struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	FollowerID  int64     `gorm:"column:followerId"`
	FollowingID int64     `gorm:"column:followingId"`
	CreatedAt   time.Time `gorm:"column:createdAt"`
}

func (Follow) TableName() string { return "Follow" }

// BlockRelation 拉黑关系（docs/08 A 类可写）。
type BlockRelation struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	BlockerID int64     `gorm:"column:blockerId"`
	BlockedID int64     `gorm:"column:blockedId"`
	CreatedAt time.Time `gorm:"column:createdAt"`
}

func (BlockRelation) TableName() string { return "BlockRelation" }
