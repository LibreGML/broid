package admin

import "time"

// 文件 ugb-server/internal/admin/models.go — 本域持久化模型（类似 JPA Entity）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/models.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 AdminAudit AdminUser CSConfig MediaAudit PartyRoomBan Report SensitiveWord SysDict TableName WelfarePoolRow ugb_admin_audi...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_admin_audit ugb_admin_user ugb_auth_session ugb_cs_config ugb_media_audit ugb_party_room_ban ugb_report ugb_sensitive_word ugb_sys_dict ugb_wallet_welfare_daily ugb_welfare_pool
// AdminUser 结构体：管理员用户。
type AdminUser struct {
	ID           int64      `gorm:"column:id;primaryKey"`
	Username     string     `gorm:"column:username"`
	PasswordHash string     `gorm:"column:password_hash"`
	DisplayName  string     `gorm:"column:display_name"`
	Roles        []byte     `gorm:"column:roles"`
	Status       string     `gorm:"column:status"`
	MFASecret    *string    `gorm:"column:mfa_secret"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at"`
	// PermissionsVersion 每请求与 token 比对：角色/状态/密码变更后 +1，旧 token 立即失效。
	PermissionsVersion int64 `gorm:"column:permissions_version"`
	// MustChangePassword 新建管理员首次登录必须改密（1 = 待改密）。
	MustChangePassword int8      `gorm:"column:must_change_password"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (AdminUser) TableName() string { return "ugb_admin_user" }

// AdminAudit 结构体：管理员审核。
type AdminAudit struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	ActorID   int64     `gorm:"column:actor_id"`
	ActorName string    `gorm:"column:actor_name"`
	Action    string    `gorm:"column:action"`
	Target    string    `gorm:"column:target"`
	Detail    *string   `gorm:"column:detail"`
	IP        string    `gorm:"column:ip"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (AdminAudit) TableName() string { return "ugb_admin_audit" }

// MediaAudit 结构体：媒体审核。
type MediaAudit struct {
	ID          int64      `gorm:"column:id;primaryKey" json:"id"`
	MediaID     *int64     `gorm:"column:media_id" json:"mediaId"`
	UserID      int64      `gorm:"column:user_id" json:"userId"`
	Biz         string     `gorm:"column:biz" json:"biz"`
	URL         string     `gorm:"column:url" json:"url"`
	ObjectKey   string     `gorm:"column:object_key" json:"objectKey"`
	JobID       string     `gorm:"column:job_id" json:"jobId"`
	Label       string     `gorm:"column:label" json:"label"`
	Score       *int       `gorm:"column:score" json:"score"`
	CallbackRaw *string    `gorm:"column:callback_raw" json:"-"`
	Status      string     `gorm:"column:status" json:"status"`
	Suggestion  string     `gorm:"column:suggestion" json:"suggestion"`
	DecidedBy   *int64     `gorm:"column:decided_by" json:"decidedBy"`
	DecidedAt   *time.Time `gorm:"column:decided_at" json:"decidedAt"`
	CreatedAt   time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (MediaAudit) TableName() string { return "ugb_media_audit" }

// Report 结构体：举报。
type Report struct {
	ID           int64      `gorm:"column:id;primaryKey"`
	ReporterID   int64      `gorm:"column:reporter_id"`
	TargetUserID int64      `gorm:"column:target_user_id"`
	Reason       string     `gorm:"column:reason"`
	Detail       *string    `gorm:"column:detail"`
	Status       string     `gorm:"column:status"`
	HandledBy    *int64     `gorm:"column:handled_by"`
	HandledAt    *time.Time `gorm:"column:handled_at"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Report) TableName() string { return "ugb_report" }

// SensitiveWord 敏感词（level 分级，status 启停）。
type SensitiveWord struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	Word      string    `gorm:"column:word"`
	Level     int8      `gorm:"column:level"`
	Status    int8      `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (SensitiveWord) TableName() string { return "ugb_sensitive_word" }

// CSConfig 结构体：客服配置。
type CSConfig struct {
	ID        int8      `gorm:"column:id;primaryKey"`
	HoursJSON []byte    `gorm:"column:hours_json"`
	AIEnabled int8      `gorm:"column:ai_enabled"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (CSConfig) TableName() string { return "ugb_cs_config" }

// PartyRoomBan 结构体：派对/语聊房房间封禁。
type PartyRoomBan struct {
	RoomID    int64     `gorm:"column:room_id;primaryKey"`
	Reason    string    `gorm:"column:reason"`
	BannedBy  int64     `gorm:"column:banned_by"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (PartyRoomBan) TableName() string { return "ugb_party_room_ban" }

// WelfarePoolRow 结构体：福利池池/台球Row。
type WelfarePoolRow struct {
	ID                int8      `gorm:"column:id;primaryKey" json:"id"`
	Total             int64     `gorm:"column:total" json:"total"`
	Issued            int64     `gorm:"column:issued" json:"issued"`
	Frozen            int64     `gorm:"column:frozen" json:"frozen"`
	RegisterSlotsUsed int       `gorm:"column:register_slots_used" json:"registerSlotsUsed"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName GORM 表名（≈ @Table）。
func (WelfarePoolRow) TableName() string { return "ugb_welfare_pool" }

// SysDict 结构体：Sys字典。
type SysDict struct {
	DictKey   string    `gorm:"column:dict_key;primaryKey"`
	DictValue string    `gorm:"column:dict_value"`
	Remark    string    `gorm:"column:remark"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (SysDict) TableName() string { return "ugb_sys_dict" }

// authSession 结构体：auth会话/对局。
type authSession struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	UserID    int64      `gorm:"column:user_id"`
	Device    *string    `gorm:"column:device"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (authSession) TableName() string { return "ugb_auth_session" }

// welfareDailyRow 结构体：福利池DailyRow。
type welfareDailyRow struct {
	UserID    int64     `gorm:"column:user_id"`
	DayKey    string    `gorm:"column:day_key"`
	Spent     int64     `gorm:"column:spent"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (welfareDailyRow) TableName() string { return "ugb_wallet_welfare_daily" }
