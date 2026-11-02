package ugb

import "time"

// UserPassword stores app-login password hash owned by Go (SMS users may set later).
type UserPassword struct {
	UserID       int64     `gorm:"column:user_id;primaryKey"`
	PasswordHash string    `gorm:"column:password_hash"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (UserPassword) TableName() string { return "ugb_user_password" }
