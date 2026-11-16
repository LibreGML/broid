// Package schema_guard rejects a process that would operate against an unknown shared schema.
package schema_guard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/yougeban/ugb-server/migrations"
)
// healthChecker 健康检查探针接口。
type healthChecker interface {
	Health(context.Context) error
}
// Options 启动门槛配置（期望表/列/基线）。
type Options struct {
	CheckIndexes bool
}

var requiredUserColumns = map[string]string{
	"id":        "bigint",
	"phone":     "varchar",
	"publicId":  "varchar",
	"status":    "varchar",
	"createdAt": "datetime",
	"updatedAt": "datetime",
}

var nestTables = lowerStringSet(
	"User", "PlatformAvatar", "GeoCodeCache", "AdminAccount", "AdminRole", "AdminPermission", "AdminRoleBinding", "AdminRolePermission", "AdminSession", "AdminAccessToken", "AdminRefreshToken", "AdminLoginChallenge", "AdminOperationApproval", "LegalConsent", "ExternalAuthIdentity", "RefreshSession", "CreatorProfile", "MerchantProfile", "MembershipEntitlement", "PointAccount", "PointLot", "PointLedgerEntry", "MembershipPlan", "MembershipPromotion", "MembershipPromotionUsage", "PointPackage", "VirtualProduct", "PointSpendOrder", "PointSpendAllocation", "ManualPointAdjustment", "PaymentOrder", "PaymentCallbackEvent", "RefundOrder", "MembershipPurchaseOrder", "YsepayPaymentEvent", "YsepayMembershipRefund", "YsepayReconciliationRun", "YsepayReconciliationIssue", "MembershipSpendAllocation", "ConversationAccess", "CreatorMessageQuota", "Post", "FriendRequest", "Friendship", "Conversation", "ConversationMember", "MessageRecord", "BlockRelation", "Report", "Follow", "PostLike", "PostComment", "PostFavorite", "Circle", "CircleMember", "Notification", "CallRecord", "SensitiveWord", "ModerationRecord", "UserProfileRevision", "RiskEvent", "AuditLog", "ApplicationReview", "ProviderCapabilityState", "ThirdPartyBinding", "ProviderCallbackEvent", "MatchAction", "MatchPair", "RecommendationExposure", "UserPreference", "PartyRoom", "PartyCategory", "PartyMember", "PartySeat", "PartyAuditEvent",
)

var infrastructureTables = lowerStringSet("_prisma_migrations")
// Run performs only PING and information_schema/SHOW reads. A failure prevents startup.
// Run 启动前守卫：核对表结构/归属/迁移版本/索引基线，不符即拒绝启动。
func Run(ctx context.Context, db *sql.DB, redis healthChecker, options Options) error {
	if db == nil {
		return errors.New("schema guard: mysql is not configured")
	}
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("schema guard mysql ping: %w", err)
	}
	if redis == nil {
		return errors.New("schema guard: redis is not configured")
	}
	if err := redis.Health(ctx); err != nil {
		return fmt.Errorf("schema guard redis ping: %w", err)
	}
	if err := requireTables(ctx, db, nestTables); err != nil {
		return err
	}
	if err := requireColumns(ctx, db, "User", requiredUserColumns); err != nil {
		return err
	}
	if err := assertOwnership(ctx, db); err != nil {
		return err
	}
	if err := assertMigrationState(ctx, db); err != nil {
		return err
	}
	if options.CheckIndexes {
		if err := assertUserIndexBaseline(ctx, db); err != nil {
			return err
		}
	}
	return nil
}
// requireTables 核对期望表存在。
func requireTables(ctx context.Context, db *sql.DB, expected map[string]struct{}) error {
	rows, err := db.QueryContext(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()")
	if err != nil {
		return fmt.Errorf("schema guard list tables: %w", err)
	}
	defer rows.Close()
	found := make(map[string]struct{})
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			return fmt.Errorf("schema guard scan table: %w", err)
		}
		found[strings.ToLower(table)] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("schema guard iterate tables: %w", err)
	}
	missing := make([]string, 0)
	for table := range expected {
		if _, ok := found[table]; !ok {
			missing = append(missing, table)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("schema guard missing Nest tables: %s", strings.Join(missing, ", "))
	}
	return nil
}
// requireColumns 核对表列名与类型。
func requireColumns(ctx context.Context, db *sql.DB, table string, required map[string]string) error {
	rows, err := db.QueryContext(ctx, "SELECT COLUMN_NAME, DATA_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?", table)
	if err != nil {
		return fmt.Errorf("schema guard list %s columns: %w", table, err)
	}
	defer rows.Close()
	found := make(map[string]string)
	for rows.Next() {
		var name, dataType string
		if err := rows.Scan(&name, &dataType); err != nil {
			return fmt.Errorf("schema guard scan %s column: %w", table, err)
		}
		found[name] = strings.ToLower(dataType)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("schema guard iterate %s columns: %w", table, err)
	}
	for name, dataType := range required {
		if actual, ok := found[name]; !ok || actual != dataType {
			return fmt.Errorf("schema guard %s.%s type = %q, want %q", table, name, actual, dataType)
		}
	}
	return nil
}
// assertOwnership 断言 ugb_* 表归属（防误改 Nest 表）。
func assertOwnership(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()")
	if err != nil {
		return fmt.Errorf("schema guard ownership list: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			return fmt.Errorf("schema guard ownership scan: %w", err)
		}
		normalized := strings.ToLower(table)
		if _, ok := nestTables[normalized]; ok {
			continue
		}
		if _, ok := infrastructureTables[normalized]; ok {
			continue
		}
		if !strings.HasPrefix(table, "ugb_") {
			return fmt.Errorf("schema guard unexpected non-UGB table %q", table)
		}
	}
	return rows.Err()
}
// assertMigrationState 断言迁移版本一致。
func assertMigrationState(ctx context.Context, db *sql.DB) error {
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?", migrations.TableName).Scan(&count)
	if err != nil {
		return fmt.Errorf("schema guard inspect migration state: %w", err)
	}
	if count == 0 {
		return errors.New("schema guard: UGB migration table is missing; run the migration command first")
	}
	var version uint
	var dirty bool
	var rowCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ugb_schema_migrations").Scan(&rowCount)
	if err != nil {
		return fmt.Errorf("schema guard count migration state: %w", err)
	}
	if rowCount != 1 {
		return fmt.Errorf("schema guard requires exactly one migration state row, got %d", rowCount)
	}
	err = db.QueryRowContext(ctx, "SELECT version, dirty FROM ugb_schema_migrations").Scan(&version, &dirty)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("schema guard: UGB migration version is missing")
	}
	if err != nil {
		return fmt.Errorf("schema guard read migration state: %w", err)
	}
	if dirty {
		return errors.New("schema guard found dirty Go migration")
	}
	if version < migrations.MinRuntimeVersion || version > migrations.MaxRuntimeVersion {
		return fmt.Errorf("schema guard UGB migration version = %d, supported %d..%d", version, migrations.MinRuntimeVersion, migrations.MaxRuntimeVersion)
	}
	return nil
}
// assertUserIndexBaseline 断言用户表索引基线。
func assertUserIndexBaseline(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "SELECT DISTINCT INDEX_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'User'")
	if err != nil {
		return fmt.Errorf("schema guard list User indexes: %w", err)
	}
	defer rows.Close()
	found := make(map[string]struct{})
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("schema guard scan User index: %w", err)
		}
		found[name] = struct{}{}
	}
	for _, expected := range []string{"PRIMARY", "User_phone_key", "User_publicId_key", "User_role_status_idx", "User_discovery_createdAt_idx", "User_discovery_lastActiveAt_idx", "User_latitude_longitude_idx", "User_createdAt_idx"} {
		if _, ok := found[expected]; !ok {
			return fmt.Errorf("schema guard missing User index %q", expected)
		}
	}
	return rows.Err()
}
// lowerStringSet 小写化集合。
func lowerStringSet(values ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[strings.ToLower(value)] = struct{}{}
	}
	return result
}
