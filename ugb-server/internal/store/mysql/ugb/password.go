package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/password.go — 本文件职责：密码（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/password.go
// 搜: 实体 表 ugb_ Entity gorm TableName UserPassword ugb_user_password
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_user_password
// UserPassword App 密码哈希（bcrypt，禁止明文）。
type UserPassword struct {
	UserID       int64     `gorm:"column:user_id;primaryKey"`
	PasswordHash string    `gorm:"column:password_hash"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserPassword) TableName() string { return "ugb_user_password" }
