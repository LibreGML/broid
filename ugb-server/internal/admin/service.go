package admin

import "gorm.io/gorm"
// Service 管理台共享服务（直持 DB 做轻量查询）。
type Service struct{ db *gorm.DB }
// NewService 构造管理台服务。
func NewService(db *gorm.DB) *Service { return &Service{db: db} }
// DB 暴露底层连接（供各 handler 复用查询）。
func (s *Service) DB() *gorm.DB { return s.db }
