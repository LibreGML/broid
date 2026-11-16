package ugb

import "time"
// UserPassword App 密码登录的哈希存储（Go 侧自管，对应表 ugb_user_password）。
// 短信注册用户可后置设置密码；password_hash 为 bcrypt 哈希，禁止存明文。
type UserPassword struct {
	UserID       int64     `gorm:"column:user_id;primaryKey"`
	PasswordHash string    `gorm:"column:password_hash"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (UserPassword) TableName() string { return "ugb_user_password" }
