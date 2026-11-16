package admin

import "gorm.io/gorm"

// 文件 ugb-server/internal/admin/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/service.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 DB NewService Service
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ db *gorm.DB }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// DB：DB（见实现）。
func (s *Service) DB() *gorm.DB { return s.db }
