package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/password.go — 本文件职责：密码（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// UserPassword App 密码哈希（bcrypt，禁止明文）。
type UserPassword struct {
	UserID       int64     `gorm:"column:user_id;primaryKey"`
	PasswordHash string    `gorm:"column:password_hash"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserPassword) TableName() string { return "ugb_user_password" }
