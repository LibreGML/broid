package legacy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/store/mysql/legacy/user.go — 本文件职责：用户（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/legacy/user.go
// 搜: Nest 旧表 只读 Conversation ByPhone Create CreateUserParams NewUserRepository TableName UpdateProfile User UserProfileUpdate UserRepository
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// User 表实体（GORM model，类似 JPA Entity）。
type User struct {
	ID                      int64      `gorm:"column:id;primaryKey"`
	PublicID                *string    `gorm:"column:publicId"`
	Phone                   string     `gorm:"column:phone"`
	Nickname                string     `gorm:"column:nickname"`
	AvatarID                *int64     `gorm:"column:avatarId"`
	Role                    string     `gorm:"column:role"`
	Status                  string     `gorm:"column:status"`
	Bio                     *string    `gorm:"column:bio"`
	City                    *string    `gorm:"column:city"`
	Region                  *string    `gorm:"column:region"`
	Province                *string    `gorm:"column:province"`
	District                *string    `gorm:"column:district"`
	Adcode                  *string    `gorm:"column:adcode"`
	Latitude                *string    `gorm:"column:latitude"`
	Longitude               *string    `gorm:"column:longitude"`
	LocationUpdatedAt       *time.Time `gorm:"column:locationUpdatedAt"`
	Gender                  *string    `gorm:"column:gender"`
	BirthYear               *int       `gorm:"column:birthYear"`
	InterestsJSON           string     `gorm:"column:interestsJson"`
	PurposesJSON            string     `gorm:"column:purposesJson"`
	OnboardingCompleted     bool       `gorm:"column:onboardingCompleted"`
	NearbyVisible           bool       `gorm:"column:nearbyVisible"`
	StrangerGreetingEnabled bool       `gorm:"column:strangerGreetingEnabled"`
	MutedUntil              *time.Time `gorm:"column:mutedUntil"`
	BanReason               *string    `gorm:"column:banReason"`
	LastActiveAt            *time.Time `gorm:"column:lastActiveAt"`
	RealNameEncrypted       *string    `gorm:"column:realNameEncrypted"`
	IDCardEncrypted         *string    `gorm:"column:idCardEncrypted"`
	CreatedAt               time.Time  `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt               time.Time  `gorm:"column:updatedAt;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (User) TableName() string { return "User" }

// UserRepository 表实体（GORM，≈ JPA Entity）。搜 TableName / 字段 gorm 标签。
type UserRepository struct{ db *gorm.DB }

// NewUserRepository 构造器（类似构造方法 / Bean 工厂）。
func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{db: db} }

// ByPhone：ByPhone（见实现）。
func (r *UserRepository) ByPhone(ctx context.Context, phone string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("phone = ?", phone).Take(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUserParams 表实体（GORM model，类似 JPA Entity）。
type CreateUserParams struct {
	Phone         string
	PublicID      string
	Nickname      string
	InterestsJSON string
	PurposesJSON  string
}

// Create：创建。
func (r *UserRepository) Create(ctx context.Context, params CreateUserParams) (*User, error) {
	if !isJSONArray(params.InterestsJSON) || !isJSONArray(params.PurposesJSON) {
		return nil, errors.New("interestsJson and purposesJson must be JSON arrays")
	}
	now := time.Now().UTC()
	user := &User{
		Phone: params.Phone, PublicID: stringPointer(params.PublicID), Nickname: params.Nickname,
		InterestsJSON: params.InterestsJSON, PurposesJSON: params.PurposesJSON,
		Role: "USER", Status: "ACTIVE", NearbyVisible: true, StrangerGreetingEnabled: true,
		OnboardingCompleted: false,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// UserProfileUpdate 表实体（GORM model，类似 JPA Entity）。
type UserProfileUpdate struct {
	Nickname                *string
	Bio                     *string
	Gender                  *string
	BirthYear               *int
	City                    *string
	Province                *string
	District                *string
	Adcode                  *string
	Latitude                *string
	Longitude               *string
	LocationUpdatedAt       *time.Time
	OnboardingCompleted     *bool
	NearbyVisible           *bool
	StrangerGreetingEnabled *bool
	InterestsJSON           *string
	PurposesJSON            *string
	AvatarID                *int64
	LastActiveAt            *time.Time
}

// UpdateProfile：更新Profile。
func (r *UserRepository) UpdateProfile(ctx context.Context, userID int64, update UserProfileUpdate) error {
	values, err := profileValues(update, time.Now().UTC())
	if err != nil {
		return err
	}
	if len(values) == 1 {
		return errors.New("no user profile fields to update")
	}
	result := r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Updates(values)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// profileValues：profileValues（见实现）。
func profileValues(update UserProfileUpdate, now time.Time) (map[string]any, error) {
	values := map[string]any{"updatedAt": now}
	if update.Nickname != nil {
		values["nickname"] = *update.Nickname
	}
	if update.Bio != nil {
		values["bio"] = *update.Bio
	}
	if update.Gender != nil {
		values["gender"] = *update.Gender
	}
	if update.BirthYear != nil {
		values["birthYear"] = *update.BirthYear
	}
	if update.City != nil {
		values["city"] = *update.City
	}
	if update.Province != nil {
		values["province"] = *update.Province
	}
	if update.District != nil {
		values["district"] = *update.District
	}
	if update.Adcode != nil {
		values["adcode"] = *update.Adcode
	}
	if update.Latitude != nil {
		values["latitude"] = *update.Latitude
	}
	if update.Longitude != nil {
		values["longitude"] = *update.Longitude
	}
	if update.LocationUpdatedAt != nil {
		values["locationUpdatedAt"] = *update.LocationUpdatedAt
	}
	if update.OnboardingCompleted != nil {
		values["onboardingCompleted"] = *update.OnboardingCompleted
	}
	if update.NearbyVisible != nil {
		values["nearbyVisible"] = *update.NearbyVisible
	}
	if update.StrangerGreetingEnabled != nil {
		values["strangerGreetingEnabled"] = *update.StrangerGreetingEnabled
	}
	if update.InterestsJSON != nil {
		if !isJSONArray(*update.InterestsJSON) {
			return nil, fmt.Errorf("interestsJson must be a JSON array")
		}
		values["interestsJson"] = *update.InterestsJSON
	}
	if update.PurposesJSON != nil {
		if !isJSONArray(*update.PurposesJSON) {
			return nil, fmt.Errorf("purposesJson must be a JSON array")
		}
		values["purposesJson"] = *update.PurposesJSON
	}
	if update.AvatarID != nil {
		values["avatarId"] = *update.AvatarID
	}
	if update.LastActiveAt != nil {
		values["lastActiveAt"] = *update.LastActiveAt
	}
	return values, nil
}

// isJSONArray：isJSONArray（见实现）。
func isJSONArray(value string) bool {
	var items []json.RawMessage
	return json.Unmarshal([]byte(value), &items) == nil && items != nil
}

// stringPointer：stringPointer（见实现）。
func stringPointer(value string) *string { return &value }
