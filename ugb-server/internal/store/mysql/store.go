// Package mysql — GORM 连接入口。
//
// 【Java对照】DataSource 工厂。
// 【路由】—
// 【入口】store.go
// 【表】全部业务表
// 【排查】连不上：DSN/连接池；关闭看 Close。
package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/yougeban/ugb-server/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 文件 ugb-server/internal/store/mysql/store.go — 存储连接封装。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/store.go
// 搜: store.go Close GORM Health New SQLDB Store
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
var ErrUnconfigured = errors.New("mysql is not configured")

// Store 表实体（GORM model，类似 JPA Entity）。
type Store struct {
	db  *gorm.DB
	sql *sql.DB
}

// New 构造本包服务实例（类似构造方法）。
func New(cfg config.Config) (*Store, error) {
	if cfg.MySQLDSN == "" {
		return &Store{}, nil
	}
	db, err := gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get mysql pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MySQLMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MySQLMaxIdleConns)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	// 防止泄漏长事务：单次 ping/查询默认超时由上下文控制；池级稳健参数已设。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	return &Store{db: db, sql: sqlDB}, nil
}

// Health：健康检查。
func (s *Store) Health(ctx context.Context) error {
	if s.sql == nil {
		return ErrUnconfigured
	}
	return s.sql.PingContext(ctx)
}

// SQLDB：SQLDB（见实现）。
func (s *Store) SQLDB() *sql.DB { return s.sql }

// GORM：GORM（见实现）。
func (s *Store) GORM() *gorm.DB { return s.db }

// Close：关闭。
func (s *Store) Close() error {
	if s.sql == nil {
		return nil
	}
	return s.sql.Close()
}
