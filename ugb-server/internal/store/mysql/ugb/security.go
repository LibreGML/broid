package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/security.go — 本文件职责：安全（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/security.go
// 搜: 实体 表 ugb_ Entity gorm AssetLedger AuthRefreshRetry SecurityOperation TableName UserDomainLock ugb_asset_ledger ugb_auth_refresh_retry ugb_security_operation ugb_user_domain_lock
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_asset_ledger ugb_auth_refresh_retry ugb_security_operation ugb_user_domain_lock
// SecurityOperation 敏感操作审计行。
type SecurityOperation struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	ActorUserID int64     `gorm:"column:actor_user_id"`
	Operation   string    `gorm:"column:operation"`
	RequestID   string    `gorm:"column:request_id"`
	RequestHash string    `gorm:"column:request_hash"`
	Status      string    `gorm:"column:status"`
	ResultJSON  *string   `gorm:"column:result_json"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (SecurityOperation) TableName() string { return "ugb_security_operation" }

// AssetLedger 资产流水。
type AssetLedger struct {
	ID                  int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID              int64     `gorm:"column:user_id" json:"userId"`
	// size 标签不可省：GORM 对无 size 的 string 会推断 longtext，
	// 而 uq_asset_ledger_business 要在这个列上建唯一键 —— MySQL 8 严格模式下
	// TEXT 参与索引会直接报 1170，导致 AutoMigrate 出来的表无法补索引。
	Currency            string    `gorm:"column:currency;size:16" json:"currency"`
	Delta               int64     `gorm:"column:delta" json:"delta"`
	DeltaWelfare        int64     `gorm:"column:delta_welfare" json:"deltaWelfare"`
	DeltaPaid           int64     `gorm:"column:delta_paid" json:"deltaPaid"`
	BalanceAfter        int64     `gorm:"column:balance_after" json:"balanceAfter"`
	BalanceWelfareAfter int64     `gorm:"column:balance_welfare_after" json:"balanceWelfareAfter"`
	BalancePaidAfter    int64     `gorm:"column:balance_paid_after" json:"balancePaidAfter"`
	BizType             string    `gorm:"column:biz_type;size:48" json:"bizType"`
	BizID               string    `gorm:"column:biz_id;size:96" json:"bizId"`
	OperationID         *int64    `gorm:"column:operation_id" json:"operationId"`
	CreatedAt           time.Time `gorm:"column:created_at" json:"createdAt"`
}

// TableName GORM 表名（≈ @Table）。
func (AssetLedger) TableName() string { return "ugb_asset_ledger" }

// AuthRefreshRetry 表实体（GORM model，类似 JPA Entity）。
type AuthRefreshRetry struct {
	SessionID    int64     `gorm:"column:session_id;primaryKey"`
	RequestID    string    `gorm:"column:request_id;primaryKey"`
	UserID       int64     `gorm:"column:user_id"`
	OldTokenHash string    `gorm:"column:old_token_hash"`
	ResultCipher []byte    `gorm:"column:result_cipher"`
	Kind         string    `gorm:"column:kind"`
	ExpiresAt    time.Time `gorm:"column:expires_at"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (AuthRefreshRetry) TableName() string { return "ugb_auth_refresh_retry" }

// UserDomainLock 表实体（GORM model，类似 JPA Entity）。
type UserDomainLock struct {
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	Domain    string    `gorm:"column:domain;primaryKey"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserDomainLock) TableName() string { return "ugb_user_domain_lock" }
