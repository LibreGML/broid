package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/security.go — 本文件职责：安全（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
	Currency            string    `gorm:"column:currency" json:"currency"`
	Delta               int64     `gorm:"column:delta" json:"delta"`
	DeltaWelfare        int64     `gorm:"column:delta_welfare" json:"deltaWelfare"`
	DeltaPaid           int64     `gorm:"column:delta_paid" json:"deltaPaid"`
	BalanceAfter        int64     `gorm:"column:balance_after" json:"balanceAfter"`
	BalanceWelfareAfter int64     `gorm:"column:balance_welfare_after" json:"balanceWelfareAfter"`
	BalancePaidAfter    int64     `gorm:"column:balance_paid_after" json:"balancePaidAfter"`
	BizType             string    `gorm:"column:biz_type" json:"bizType"`
	BizID               string    `gorm:"column:biz_id" json:"bizId"`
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
