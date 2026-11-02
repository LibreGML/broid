package ugb

import "time"

// UserRemark is a nickname alias set by owner for peer.
type UserRemark struct {
	OwnerUserID int64     `gorm:"column:owner_user_id;primaryKey"`
	PeerUserID  int64     `gorm:"column:peer_user_id;primaryKey"`
	Remark      string    `gorm:"column:remark"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (UserRemark) TableName() string { return "ugb_user_remark" }
