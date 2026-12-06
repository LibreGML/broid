// Package mysqltest 统一「需要真实 MySQL 的集成测试」的开闸方式。
//
// 背景（#39）：15 个集成测试原先在缺少 UGB_AUTH_TEST_MYSQL_DSN 时直接 t.Skip，
// CI 里又没有真实 MySQL，于是这些覆盖支付回调、退款、资产、鉴权的关键用例
// 在合并门禁中永远显示通过。跳过只应该服务本地开发者；CI 必须真实执行，
// 缺环境就失败。把这条规则收口到这里，避免每个文件各写一份、也避免以后
// 新增测试继续「没环境就跳过」。
package mysqltest

import (
	"context"
	"database/sql"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	// requiredEnv 由 CI 设置：为 1 时缺 DSN 或连不上都算失败，不允许安静变绿。
	requiredEnv = "UGB_REQUIRE_MYSQL_TESTS"
	// dsnEnv 沿用全部既有集成测试的开关名，本地不起库时允许跳过。
	dsnEnv = "UGB_AUTH_TEST_MYSQL_DSN"
	// redisEnv 与 MySQL 同规则：本地可跳过，CI 必须提供。
	redisEnv = "UGB_AUTH_TEST_REDIS_ADDR"
	// prefix 所有测试库必须以此开头，避免脚本误连生产库。
	prefix = "ugb_auth_test_"
)

// Required 报告当前环境是否强制要求真实 MySQL 集成测试。
// 接受 1/true/yes/on 这些常见写法，便于本地临时打开。
func Required() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(requiredEnv))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// Config 返回已校验的隔离库连接配置。
//
// 未配置 DSN 时：CI（Required）直接 Fatal，门禁不能因为没环境自动变绿；
// 本地允许 Skip，开发者不必为了改无关代码先装 MySQL。
// 配了 DSN 就必须解析成功且库名带隔离前缀，否则同样 Fatal——
// 错误配置比没配置更危险，不能静默跳过。
func Config(t *testing.T) *driver.Config {
	t.Helper()
	raw := strings.TrimSpace(os.Getenv(dsnEnv))
	if raw == "" {
		if Required() {
			t.Fatalf("%s 已开启，但缺少 %s：CI 必须提供一次性 MySQL 实例", requiredEnv, dsnEnv)
		}
		t.Skipf("未配置 %s；本地允许跳过（CI 以 %s=1 强制真实执行）", dsnEnv, requiredEnv)
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", dsnEnv, err)
	}
	if !strings.HasPrefix(cfg.DBName, prefix) {
		t.Fatalf("拒绝非隔离库 %q：库名必须以 %s 开头", cfg.DBName, prefix)
	}
	// 解析时间字段是这些夹具的默认前提；各测试再覆盖超时等参数即可。
	cfg.ParseTime = true
	return cfg
}

// RedisAddr 返回隔离 Redis 地址，规则与 MySQL 一致：
// 本地未配置时跳过，CI（Required）必须提供；配置了但连不上同样 Fatal，
// 因为「以为跑过其实没跑」比明确失败更危险。
func RedisAddr(t *testing.T) string {
	t.Helper()
	addr := strings.TrimSpace(os.Getenv(redisEnv))
	if addr == "" {
		if Required() {
			t.Fatalf("%s 已开启，但缺少 %s：CI 必须提供隔离 Redis", requiredEnv, redisEnv)
		}
		t.Skipf("未配置 %s；本地允许跳过（CI 以 %s=1 强制真实执行）", redisEnv, requiredEnv)
	}
	// 部分用例会 FlushDB / 批量删键：只接受本机回环或 scripts/ci/mysql-test-db.sh 起的
	// 一次性容器（ugb-ci-redis-*），绝不对任意地址动手，误配到生产 Redis 也只会直接失败。
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("解析 %s=%q 失败: %v", redisEnv, addr, err)
	}
	if !isolatedRedisHost(host) {
		t.Fatalf("拒绝非隔离 Redis %q：只允许 127.0.0.1/localhost/::1 或 ugb-ci-redis-* 容器", addr)
	}
	return addr
}

func isolatedRedisHost(host string) bool {
	switch host {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return strings.HasPrefix(host, "ugb-ci-redis-")
}

// CreateTable 从嵌入式迁移文件里取出某张表的 CREATE TABLE 语句并执行。
//
// 夹具只需要迁移中的一张表时（整份迁移会与 AutoMigrate 的当前列冲突），
// 直接复用 migrations/ 的定义，避免手写 DDL 与生产 schema 漂移（#39）。
func CreateTable(t *testing.T, db *gorm.DB, migrationFile, table string) {
	t.Helper()
	data, err := migrations.Embedded.ReadFile(migrationFile)
	if err != nil {
		t.Fatalf("读取迁移 %s 失败: %v", migrationFile, err)
	}
	text := string(data)
	marker := "CREATE TABLE IF NOT EXISTS `" + table + "`"
	start := strings.Index(text, marker)
	if start < 0 {
		t.Fatalf("%s 中找不到表 %s 的 CREATE TABLE", migrationFile, table)
	}
	end := strings.Index(text[start:], ";")
	if end < 0 {
		t.Fatalf("%s 中表 %s 的建表语句不完整", migrationFile, table)
	}
	if execErr := db.Exec(text[start : start+end+1]).Error; execErr != nil {
		t.Fatalf("按迁移建表 %s 失败: %v", table, execErr)
	}
}

// OpenGorm 打开管理连接并探活，失败即 Fatal。
// 单独的 test 进程里「DSN 有效但 MySQL 没起来」是最常见的 CI 故障，
// 这里直接给出可读错误，而不是让后续建库语句抛出一串晦涩报文。
func OpenGorm(t *testing.T, cfg *driver.Config) (*gorm.DB, *sql.DB) {
	t.Helper()
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("连接隔离 MySQL 失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("获取底层连接失败: %v", err)
	}
	ping(t, sqlDB)
	return db, sqlDB
}

// OpenSQL 打开 database/sql 连接并探活。
// 裸 sql.Open 不会真正建连，探活后才能把「实例没起来」和断言失败区分开。
func OpenSQL(t *testing.T, cfg *driver.Config) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatalf("打开隔离 MySQL 连接失败: %v", err)
	}
	ping(t, db)
	return db
}

// ping 用短超时探活，避免 CI 在网络不可达时挂满测试超时。
func ping(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("隔离 MySQL 不可用: %v", err)
	}
}
