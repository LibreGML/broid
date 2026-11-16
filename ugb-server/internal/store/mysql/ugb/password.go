package ugb

import "time"

// UserPassword App 密码哈希（bcrypt，禁止明文）。
type UserPassword struct {
	UserID       int64     `gorm:"column:user_id;primaryKey"`
	PasswordHash string    `gorm:"column:password_hash"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (UserPassword) TableName() string { return "ugb_user_password" }
