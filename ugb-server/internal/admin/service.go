package admin

import "gorm.io/gorm"

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ db *gorm.DB }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) DB() *gorm.DB { return s.db }
