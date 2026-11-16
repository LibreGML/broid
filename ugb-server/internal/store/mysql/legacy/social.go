package legacy

import "time"

// Follow 关注关系（docs/08 A 类，Go 可写）。
type Follow struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	FollowerID  int64     `gorm:"column:followerId"`
	FollowingID int64     `gorm:"column:followingId"`
	CreatedAt   time.Time `gorm:"column:createdAt"`
}

func (Follow) TableName() string { return "Follow" }

// BlockRelation 拉黑关系（docs/08 A 类，Go 可写）。
type BlockRelation struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	BlockerID int64     `gorm:"column:blockerId"`
	BlockedID int64     `gorm:"column:blockedId"`
	CreatedAt time.Time `gorm:"column:createdAt"`
}

func (BlockRelation) TableName() string { return "BlockRelation" }
