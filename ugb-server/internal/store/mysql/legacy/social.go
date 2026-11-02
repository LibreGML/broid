package legacy

import "time"

// Follow is the follow relation (docs/08 A-class RW): followerId follows
// followingId. Go may write it for the real follow/unfollow feature.
type Follow struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	FollowerID  int64     `gorm:"column:followerId"`
	FollowingID int64     `gorm:"column:followingId"`
	CreatedAt   time.Time `gorm:"column:createdAt"`
}

func (Follow) TableName() string { return "Follow" }

// BlockRelation is the Nest-shared block table (docs/08 A-class RW).
type BlockRelation struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	BlockerID int64     `gorm:"column:blockerId"`
	BlockedID int64     `gorm:"column:blockedId"`
	CreatedAt time.Time `gorm:"column:createdAt"`
}

func (BlockRelation) TableName() string { return "BlockRelation" }
