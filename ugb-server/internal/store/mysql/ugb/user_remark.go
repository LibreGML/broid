package ugb

import "time"

// UserRemark 好友备注（owner→peer 单向）。
type UserRemark struct {
	OwnerUserID int64     `gorm:"column:owner_user_id;primaryKey"`
	PeerUserID  int64     `gorm:"column:peer_user_id;primaryKey"`
	Remark      string    `gorm:"column:remark"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (UserRemark) TableName() string { return "ugb_user_remark" }
