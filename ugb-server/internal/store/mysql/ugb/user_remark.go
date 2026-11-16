package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_remark.go — 本文件职责：用户remark（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/user_remark.go
// 搜: 实体 表 ugb_ Entity gorm TableName UserRemark ugb_user_remark
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_user_remark
// UserRemark 好友备注（owner→peer 单向）。
type UserRemark struct {
	OwnerUserID int64     `gorm:"column:owner_user_id;primaryKey"`
	PeerUserID  int64     `gorm:"column:peer_user_id;primaryKey"`
	Remark      string    `gorm:"column:remark"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserRemark) TableName() string { return "ugb_user_remark" }
