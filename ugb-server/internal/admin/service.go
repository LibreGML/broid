package admin

import "gorm.io/gorm"

// 文件 ugb-server/internal/admin/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/service.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 DB NewService Service
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	db *gorm.DB
	// guard 负责 TOTP 防重放与失败计数（#74）。
	// 零值可用：nil 时按进程内计数处理，测试里不必显式接线。
	guard *adminAuthGuard
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// DB：DB（见实现）。
func (s *Service) DB() *gorm.DB { return s.db }

// guardOrNew 返回本 service 的防护器；未接线时惰性建一个进程内实例。
//
// 惰性而不是 nil 是有原因的：TOTP 防重放要求「校验」与「登记」落在同一个
// 实例上，各自新建一份等于两张互不可见的表，防重放直接失效。
// Register 会显式注入共享实例，这里只服务于测试与未接线调用。
func (s *Service) guardOrNew() *adminAuthGuard {
	if s.guard == nil {
		s.guard = newAdminAuthGuard(nil, "")
	}
	return s.guard
}
