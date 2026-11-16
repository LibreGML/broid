package admin

import "time"
// AdminUser 管理台账号（角色存 JSON 数组）。
type AdminUser struct {
	ID           int64          `gorm:"column:id;primaryKey"`
	Username     string         `gorm:"column:username"`
	PasswordHash string         `gorm:"column:password_hash"`
	DisplayName  string         `gorm:"column:display_name"`
	Roles        []byte `gorm:"column:roles"`
	Status       string         `gorm:"column:status"`
	MFASecret    *string        `gorm:"column:mfa_secret"`
	LastLoginAt  *time.Time     `gorm:"column:last_login_at"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
}

func (AdminUser) TableName() string { return "ugb_admin_user" }
// AdminAudit 管理操作审计日志。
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

func (AdminAudit) TableName() string { return "ugb_admin_audit" }
// MediaAudit 内容审核记录（机审回调 + 人工复核）。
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

func (MediaAudit) TableName() string { return "ugb_media_audit" }
// Report 用户举报工单。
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

func (Report) TableName() string { return "ugb_report" }
// SensitiveWord 敏感词库（level 分级，status 启停）。
type SensitiveWord struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	Word      string    `gorm:"column:word"`
	Level     int8      `gorm:"column:level"`
	Status    int8      `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (SensitiveWord) TableName() string { return "ugb_sensitive_word" }
// CSConfig 客服时段配置（hours_json）。
type CSConfig struct {
	ID        int8           `gorm:"column:id;primaryKey"`
	HoursJSON []byte `gorm:"column:hours_json"`
	AIEnabled int8           `gorm:"column:ai_enabled"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
}

func (CSConfig) TableName() string { return "ugb_cs_config" }
// PartyRoomBan 房间封禁名单。
type PartyRoomBan struct {
	RoomID    int64     `gorm:"column:room_id;primaryKey"`
	Reason    string    `gorm:"column:reason"`
	BannedBy  int64     `gorm:"column:banned_by"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (PartyRoomBan) TableName() string { return "ugb_party_room_ban" }
// WelfarePoolRow 福利池总额/已发/冻结与注册名额。
type WelfarePoolRow struct {
	ID                int8      `gorm:"column:id;primaryKey" json:"id"`
	Total             int64     `gorm:"column:total" json:"total"`
	Issued            int64     `gorm:"column:issued" json:"issued"`
	Frozen            int64     `gorm:"column:frozen" json:"frozen"`
	RegisterSlotsUsed int       `gorm:"column:register_slots_used" json:"registerSlotsUsed"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (WelfarePoolRow) TableName() string { return "ugb_welfare_pool" }
// SysDict 系统字典（key-value 运营开关）。
type SysDict struct {
	DictKey   string    `gorm:"column:dict_key;primaryKey"`
	DictValue string    `gorm:"column:dict_value"`
	Remark    string    `gorm:"column:remark"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (SysDict) TableName() string { return "ugb_sys_dict" }
// authSession 客户端登录会话（管理台可踢下线/吊销）。
type authSession struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	UserID    int64      `gorm:"column:user_id"`
	Device    *string    `gorm:"column:device"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
}

func (authSession) TableName() string { return "ugb_auth_session" }
// welfareDailyRow 福利金每日消耗汇总。
type welfareDailyRow struct {
	UserID    int64     `gorm:"column:user_id"`
	DayKey    string    `gorm:"column:day_key"`
	Spent     int64     `gorm:"column:spent"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (welfareDailyRow) TableName() string { return "ugb_wallet_welfare_daily" }
