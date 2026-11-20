package auth

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	redisclient "github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/migrations"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 隔离 InnoDB+Redis 夹具：#16 重放缓存失效 / #18 rev 代次 fail-closed 回归。
// 数据库名守卫先于连接（与 security_mysql_test.go 同规则）。
func replayFixture(t *testing.T) (*gorm.DB, *redisclient.Client) {
	t.Helper()
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL DSN not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil {
		t.Fatal("invalid isolated test DSN")
	}
	if !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated test database")
	}
	cfg.MultiStatements = true
	cfg.ParseTime = true
	admin, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	const fixture = "ugb_auth_test_replay_cache_20261120"
	_ = admin.Exec("DROP DATABASE " + fixture).Error
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a, e := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if e == nil {
			_ = a.Exec("DROP DATABASE " + fixture).Error
			s, _ := a.DB()
			_ = s.Close()
		}
	})
	cfg.DBName = fixture
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	t.Cleanup(func() { _ = sql.Close() })
	if err := db.AutoMigrate(&legacy.User{}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"000002_create_ugb_auth_session.up.sql", "000003_create_ugb_legal_consent.up.sql", "000042_create_ugb_user_password.up.sql", "000073_security_foundation.up.sql"} {
		data, err := migrations.Embedded.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(data)).Error; err != nil {
			t.Fatal(err)
		}
	}
	addr := os.Getenv("UGB_AUTH_TEST_REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6380"
	}
	client := redisclient.NewClient(&redisclient.Options{Addr: addr})
	t.Cleanup(func() { _ = client.Close() })
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("isolated Redis unavailable: %v", err)
	}
	if err := client.FlushDB(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
	return db, client
}

func replayService(t *testing.T, db *gorm.DB, client *redisclient.Client) *Service {
	t.Helper()
	s, err := New(db, client, Config{Environment: "test", AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("b", 32), HMACSecret: strings.Repeat("c", 32), AccessTTL: 15 * time.Minute, RefreshTTL: 24 * time.Hour, UserAgreementVersion: "2026-08-31-draft.1", PrivacyPolicyVersion: "2026-08-31-draft.1", SecuritySessionV2: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestMySQLReplayRevocationInvalidatesAuthCache：#16 回归——
// refresh 重放被检出并撤销会话后，被盗 access token 必须立即失效（不能等 90s 缓存 TTL）。
func TestMySQLReplayRevocationInvalidatesAuthCache(t *testing.T) {
	db, client := replayFixture(t)
	ctx := context.Background()
	s := replayService(t, db, client)

	var serial atomic.Int64
	serial.Store(time.Now().UnixNano() % 100000000)
	u, err := legacy.NewUserRepository(db).Create(ctx, legacy.CreateUserParams{
		Phone: fmtSprintf139(serial.Add(1)), PublicID: "REPLAY16", Nickname: "重放回归", InterestsJSON: "[]", PurposesJSON: "[]",
	})
	if err != nil {
		t.Fatal(err)
	}
	issued, err := s.issue(ctx, u, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	r := issued.(map[string]any)
	access := r["accessToken"].(string)

	// 1) 合法请求把身份写入缓存。
	if _, err := s.Authenticate(ctx, access); err != nil {
		t.Fatalf("first authenticate: %v", err)
	}
	// 2) 先正常刷新一次（产生 RETRY receipt + 轮转新 token），再用旧 token 重放：应检出盗用并撤销会话。
	if _, err := s.RefreshWithRequest(ctx, r["refreshToken"].(string), "test", "replay16-first"); err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	if _, err := s.RefreshWithRequest(ctx, r["refreshToken"].(string), "test", "replay16"); err == nil {
		t.Fatal("replay accepted")
	}
	// 3) 关键断言：被盗 access token 立即失效（修复前会因缓存命中放行 90s）。
	if _, err := s.Authenticate(ctx, access); err == nil {
		t.Fatal("stolen access token still valid after replay detection — auth cache not invalidated (#16)")
	}
	// 4) DB 侧会话确实撤销。
	var n int64
	db.Raw("SELECT COUNT(1) FROM ugb_auth_session WHERE revoked_at IS NULL").Scan(&n)
	if n != 0 {
		t.Fatalf("revoked sessions remain: %d", n)
	}
	_ = client
}

// TestMySQLUserRevGenerationFailsClosed：#18 回归——
// Redis 读错误时代次不得返回 0；Authenticate 必须回退 DB 校验而非缓存放行。
func TestMySQLUserRevGenerationFailsClosed(t *testing.T) {
	db, client := replayFixture(t)
	ctx := context.Background()
	s := replayService(t, db, client)

	// 1) 键不存在 → 代次 0 且无错误（可信）。
	gen, err := s.userRevGeneration(ctx, 424242)
	if err != nil || gen != 0 {
		t.Fatalf("missing key: gen=%d err=%v", gen, err)
	}
	// 2) 写入代次后能读到。
	if err := client.Set(ctx, s.authUserRevKey(424242), 7, time.Hour).Err(); err != nil {
		t.Fatal(err)
	}
	gen, err = s.userRevGeneration(ctx, 424242)
	if err != nil || gen != 7 {
		t.Fatalf("existing key: gen=%d err=%v", gen, err)
	}
	// 3) 停掉 miniredis 后端（直接对不可达地址）→ 必须返回错误而非 0。
	dead := redisclient.NewClient(&redisclient.Options{Addr: "127.0.0.1:1", DialTimeout: time.Second, ReadTimeout: time.Second})
	defer dead.Close()
	sDead := replayService(t, db, dead)
	if _, err := sDead.userRevGeneration(ctx, 424242); err == nil {
		t.Fatal("redis read error must surface (fail-closed), got nil (#18)")
	}
	// 4) Authenticate 在 Redis 不可达时仍可用（回退 DB 路径），不因缓存层故障而放行缓存身份。
	//    此处只验证不 panic 且错误语义不变（无会话 → 拒绝）。
	if _, err := sDead.Authenticate(ctx, "garbage"); err == nil {
		t.Fatal("garbage token must be rejected")
	}
}

func fmtSprintf139(n int64) string {
	return "139" + zeroPad(n)
}

func zeroPad(n int64) string {
	s := ""
	for i := 0; i < 8; i++ {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
