package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_remark.go — 本文件职责：用户remark（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// UserRemark 好友备注（owner→peer 单向）。
type UserRemark struct {
	OwnerUserID int64     `gorm:"column:owner_user_id;primaryKey"`
	PeerUserID  int64     `gorm:"column:peer_user_id;primaryKey"`
	Remark      string    `gorm:"column:remark"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserRemark) TableName() string { return "ugb_user_remark" }
