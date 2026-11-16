package admin

import "gorm.io/gorm"

// 文件 ugb-server/internal/admin/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ db *gorm.DB }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// DB：DB（见实现）。
func (s *Service) DB() *gorm.DB { return s.db }
