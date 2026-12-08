package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	mysqlDriver "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
)

// 本文件：admin 包「资金/权限」维度集成测试的共用夹具。
//
// 为什么单独一份：调账要同时命中 ugb_wallet（双池列）、ugb_asset_ledger
// （含 delta_welfare/delta_paid 与 (user_id,currency,biz_type,biz_id) 唯一键）、
// ugb_security_operation（幂等回执）与 ugb_welfare_pool（发行上限）。
// 这些表既不能靠 AutoMigrate 造（列与线上漂移、缺唯一键），也不能只建一半
// （缺唯一键时「幂等只写一条流水」根本测不出来）。所以这里按迁移原样建表。

// moneyFixturePrefix 所有资金夹具库名统一前缀，配合 mysqltest 的隔离校验。
const moneyFixturePrefix = "ugb_auth_test_admin_"

// openMoneyFixture 建一个独立库并准备好资金相关的最小 schema。
// name 只允许字母数字下划线，避免拼接 DDL 时被注入。
func openMoneyFixture(t *testing.T, name string) *gorm.DB {
	t.Helper()
	if !regexp.MustCompile(`^[a-z0-9_]+` + `$`).MatchString(name) {
		t.Fatalf("非法夹具名 %q", name)
	}
	cfg := mysqltest.Config(t)
	adminDB, adminSQL := mysqltest.OpenGorm(t, cfg)
	fixture := moneyFixturePrefix + name
	// 固定名夹具上次失败会残留，先清再建，避免 1007 让重跑直接失败。
	if err := adminDB.Exec("DROP DATABASE IF EXISTS " + fixture).Error; err != nil {
		t.Fatalf("清理残留夹具失败: %v", err)
	}
	if err := adminDB.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatalf("创建夹具库失败: %v", err)
	}
	t.Cleanup(func() {
		if err := adminDB.Exec("DROP DATABASE " + fixture).Error; err != nil {
			t.Errorf("清理夹具库 %s 失败: %v", fixture, err)
		}
		_ = adminSQL.Close()
	})
	cfg.DBName = fixture
	// 只打错误级 SQL：并发用例失败时必须能看见 1213/1205 这类底层原因，
	// 否则 500 会被误读成业务校验失败。
	traced, err := gorm.Open(mysqlDriver.Open(cfg.FormatDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		t.Fatalf("连接夹具库失败: %v", err)
	}
	db := traced
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("获取底层连接失败: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	// admin 自有表用模型迁移即可（列与迁移一致，且没有跨表唯一键需求）。
	// RechargeOrder 与 legacy.User 也要建：财务订单查询和流水查询会 JOIN 用户表，
	// 缺表时接口返回 500，那不是被测逻辑的问题而是夹具问题。
	if err := db.AutoMigrate(
		&AdminUser{}, &AdminAudit{}, &ugb.Wallet{},
		&ugb.RechargeOrder{}, &legacy.User{},
	); err != nil {
		t.Fatalf("迁移 admin 表失败: %v", err)
	}
	// 资金表按迁移原样建：唯一键/JSON 列/微秒时间戳都必须与线上一致。
	securityFoundationFixture(t, db)
	mysqltest.CreateTable(t, db, "000085_vip_dual_tier_gift.up.sql", "ugb_welfare_pool")
	// 福利池落一行种子：调增福利池要 ReserveIssued，缺行时更新 0 行会被当成
	// 「预算耗尽」，那是夹具问题不是业务问题。
	if err := db.Exec(
		"INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 500000000, 100, 0) " +
			"ON DUPLICATE KEY UPDATE total=VALUES(total), issued=VALUES(issued), frozen=VALUES(frozen)",
	).Error; err != nil {
		t.Fatalf("写入福利池种子失败: %v", err)
	}
	return db
}

// securityFoundationFixture 执行 000073 建表并打开资产门禁。
// 门禁（ASSETS_V3_ACTIVE）不打开时 securityops.Execute 会跳过幂等回执，
// 「同一幂等键只扣一次」这条断言就永远为真、测了等于没测。
func securityFoundationFixture(t *testing.T, db *gorm.DB) {
	t.Helper()
	ddl := []string{
		"CREATE TABLE IF NOT EXISTS ugb_security_operation (" +
			" id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT," +
			" actor_user_id BIGINT NOT NULL," +
			" operation VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" request_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" request_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" status VARCHAR(16) NOT NULL DEFAULT 'STARTED'," +
			" result_json JSON NULL," +
			" created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)," +
			" updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)," +
			" PRIMARY KEY (id)," +
			" UNIQUE KEY uq_security_operation (actor_user_id, operation, request_id)" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci",
		"CREATE TABLE IF NOT EXISTS ugb_asset_ledger (" +
			" id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT," +
			" user_id BIGINT NOT NULL," +
			" currency VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" delta BIGINT NOT NULL," +
			" delta_welfare BIGINT NOT NULL DEFAULT 0," +
			" delta_paid BIGINT NOT NULL DEFAULT 0," +
			" balance_after BIGINT NOT NULL," +
			" balance_welfare_after BIGINT NULL," +
			" balance_paid_after BIGINT NULL," +
			" biz_type VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" biz_id VARCHAR(96) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" operation_id BIGINT UNSIGNED NULL," +
			" created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)," +
			" PRIMARY KEY (id)," +
			" UNIQUE KEY uq_asset_ledger_business (user_id, currency, biz_type, biz_id)," +
			" KEY idx_asset_ledger_user (user_id, id)," +
			" KEY idx_asset_ledger_operation (operation_id)" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci",
		"CREATE TABLE IF NOT EXISTS ugb_user_domain_lock (" +
			" user_id BIGINT NOT NULL," +
			" domain VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL," +
			" created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)," +
			" PRIMARY KEY (user_id, domain)" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci",
	}
	for _, statement := range ddl {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("建资金表失败: %v", err)
		}
	}
	if err := securityops.Prepare(context.Background(), db, true); err != nil {
		t.Fatalf("打开资产门禁失败: %v", err)
	}
}

// seedWallet 直接写入双池余额（跳过业务入口，避免夹具依赖被测逻辑）。
func seedWallet(t *testing.T, db *gorm.DB, userID, welfare, paid int64) {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Create(&ugb.Wallet{
		UserID: userID, BalanceDiamond: welfare + paid,
		BalanceWelfare: welfare, BalancePaid: paid,
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入钱包种子失败: %v", err)
	}
}

// seedAdmin 造一个可登录的管理员。密码用 bcrypt，因为二次校验走真实比对。
func seedAdmin(t *testing.T, db *gorm.DB, id int64, username, password string, roles []string, status string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("生成口令哈希失败: %v", err)
	}
	rolesJSON := []byte("[]")
	if len(roles) > 0 {
		rolesJSON = []byte(`["` + strings.Join(roles, `","`) + `"]`)
	}
	now := time.Now().UTC()
	if err := db.Create(&AdminUser{
		ID: id, Username: username, PasswordHash: string(hash), DisplayName: username,
		Roles: rolesJSON, Status: status, PermissionsVersion: 1,
		CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入管理员种子失败: %v", err)
	}
}

// adjustRequest 描述一次调账 HTTP 调用的全部入参。
type adjustRequest struct {
	userID   string
	body     string
	admin    Identity
	withCtx  context.Context
}

// callWalletAdjust 用给定入参同步调用调账 handler，返回状态码与响应体。
// 直接调 handler 而不是走路由：路由层只做参数绑定，这里要精确控制
// context（超时/取消）与身份，绕开中间件才不会把并发信号淹没在鉴权里。
func callWalletAdjust(h handler, req adjustRequest) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	ctx := req.withCtx
	if ctx == nil {
		ctx = context.Background()
	}
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/users/"+req.userID+"/wallet-adjust", strings.NewReader(req.body))
	c.Request = c.Request.WithContext(ctx)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: req.userID}}
	actor := req.admin
	if actor.ID == 0 {
		actor = Identity{ID: 1, Username: "ops", DisplayName: "ops", Roles: []string{roleSuperAdmin}}
	}
	c.Set(adminCtxKey, actor)
	h.walletAdjust(c)
	return w.Code, w.Body.String()
}

// walletBalances 读当前双池余额，用于断言「到底扣没扣」。
func walletBalances(t *testing.T, db *gorm.DB, userID int64) (welfare, paid int64) {
	t.Helper()
	var row ugb.Wallet
	if err := db.Where("user_id = ?", userID).Take(&row).Error; err != nil {
		t.Fatalf("读取钱包失败: %v", err)
	}
	return row.BalanceWelfare, row.BalancePaid
}

// ledgerCount 统计某业务键的流水条数：幂等断言的核心证据。
func ledgerCount(t *testing.T, db *gorm.DB, userID int64, bizType, bizID string) int64 {
	t.Helper()
	var n int64
	q := db.Model(&ugb.AssetLedger{}).Where("user_id = ? AND biz_type = ?", userID, bizType)
	if bizID != "" {
		q = q.Where("biz_id = ?", bizID)
	}
	if err := q.Count(&n).Error; err != nil {
		t.Fatalf("统计流水失败: %v", err)
	}
	return n
}

// operationCount 统计幂等回执行数（同一 actor+operation+requestID 只应有一行）。
func operationCount(t *testing.T, db *gorm.DB, actorID int64, requestID string) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&ugb.SecurityOperation{}).
		Where("actor_user_id = ? AND operation = ? AND request_id = ?", actorID, "WALLET_ADJUST", requestID).
		Count(&n).Error; err != nil {
		t.Fatalf("统计幂等回执失败: %v", err)
	}
	return n
}

// dropAuditTable 移除审计表，用来构造「审计写入失败」的中途故障。
func dropAuditTable(t *testing.T, db *gorm.DB) {
	t.Helper()
	if err := db.Exec("DROP TABLE ugb_admin_audit").Error; err != nil {
		t.Fatalf("移除审计表失败: %v", err)
	}
}
