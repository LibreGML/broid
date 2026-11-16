// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/media.go — 本文件职责：媒体（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/media.go
// 搜: 实体 表 ugb_ Entity gorm Media TableName ugb_media
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_media
// Media 上传媒体元数据（审核状态、对象键等）。
type Media struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	OwnerUserID int64     `gorm:"column:owner_user_id"`
	Kind        string    `gorm:"column:kind"`
	Path        string    `gorm:"column:path"`
	ObjectKey   string    `gorm:"column:object_key"`
	PublicURL   string    `gorm:"column:public_url"`
	Mime        string    `gorm:"column:mime"`
	Size        int       `gorm:"column:size"`
	Status      string    `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Media) TableName() string { return "ugb_media" }
