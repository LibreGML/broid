// Package redis — Redis 客户端。
//
// 【Java对照】Lettuce/Jedis 模板。
// 【路由】—
// 【入口】store.go
// 【表】—
// 【排查】超时/宕机：各业务 fail-open 或降级说明见调用方。
package redis

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/config"
)

// 文件 ugb-server/internal/store/redis/store.go — 存储连接封装。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/redis/store.go
// 搜: Redis 缓存 PoolTimeout DialTimeout fail-open 缓存抖动 Client Close Health KeyPrefix New Store
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
var ErrUnconfigured = errors.New("redis is not configured")

// Store 结构体：Store（见实现）。
type Store struct {
	client *redis.Client
	prefix string
}

// New 构造本包服务实例（类似构造方法）。
func New(cfg config.Config) (*Store, error) {
	store := &Store{prefix: "ugb:" + normalizedEnv(cfg.Env) + ":v1"}
	if cfg.RedisAddr == "" {
		return store, nil
	}
	poolSize := cfg.RedisPoolSize
	if poolSize < 1 {
		poolSize = 32
	}
	minIdle := poolSize / 4
	if minIdle < 2 {
		minIdle = 2
	}
	store.client = redis.NewClient(&redis.Options{
		Addr:                  cfg.RedisAddr,
		Password:              cfg.RedisPassword,
		DB:                    cfg.RedisDB,
		PoolSize:              poolSize,
		MinIdleConns:          minIdle,
		PoolTimeout:           3 * time.Second,
		ContextTimeoutEnabled: true,
		DialTimeout:           2 * time.Second,
		ReadTimeout:           2 * time.Second,
		WriteTimeout:          2 * time.Second,
	})
	return store, nil
}

// Health：健康检查。
func (s *Store) Health(ctx context.Context) error {
	if s.client == nil {
		return ErrUnconfigured
	}
	if err := s.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("ping redis: %w", err)
	}
	return nil
}

// KeyPrefix：KeyPrefix（见实现）。
func (s *Store) KeyPrefix() string { return s.prefix }

// Client：Client（见实现）。
func (s *Store) Client() *redis.Client { return s.client }

// Close：关闭。
func (s *Store) Close() error {
	if s.client == nil {
		return nil
	}
	return s.client.Close()
}

// normalizedEnv：normalizedEnv（见实现）。
func normalizedEnv(env string) string {
	env = strings.ToLower(strings.TrimSpace(env))
	if env == "" {
		return "local"
	}
	return env
}
