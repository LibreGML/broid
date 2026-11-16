// Package ugb contains models for Go-owned ugb_ tables.
package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/media.go — 本文件职责：媒体（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
