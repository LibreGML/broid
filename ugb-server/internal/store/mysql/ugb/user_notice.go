package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/user_notice.go — 本文件职责：用户通知（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/store/mysql/ugb/user_notice.go
// 搜: 实体 表 ugb_ Entity gorm TableName UserNotice ugb_user_notice
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_user_notice
// UserNotice is one per-user inbox row (系统通知个人事件).
// UserNotice 用户收件箱通知。
type UserNotice struct {
	ID          int64      `gorm:"column:id;primaryKey"`
	UserID      int64      `gorm:"column:user_id"`
	Category    string     `gorm:"column:category"`
	EventType   string     `gorm:"column:event_type"`
	Title       string     `gorm:"column:title"`
	Content     string     `gorm:"column:content"`
	ActorUserID *int64     `gorm:"column:actor_user_id"`
	RefType     *string    `gorm:"column:ref_type"`
	RefID       *string    `gorm:"column:ref_id"`
	ExtraJSON   *string    `gorm:"column:extra_json"`
	ReadAt      *time.Time `gorm:"column:read_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (UserNotice) TableName() string { return "ugb_user_notice" }

// Event type constants for ugb_user_notice.event_type.
const (
	EventTrendReply   = "TREND_REPLY"
	EventTrendComment = "TREND_COMMENT"
	EventTrendLike    = "TREND_LIKE"
	EventNewFollower  = "NEW_FOLLOWER"
	EventGiftReceived = "GIFT_RECEIVED"
	EventWalletCredit = "WALLET_CREDIT"
	EventFamilyDecide = "FAMILY_DECIDE"
	EventFamilyApply  = "FAMILY_APPLY"
	EventFamilyInvite = "FAMILY_INVITE"
	EventFamilyKick   = "FAMILY_KICK"
	EventRelationApply  = "RELATION_APPLY"
	EventRelationAccept = "RELATION_ACCEPT"
	EventRelationReject = "RELATION_REJECT"
	EventFateMatch    = "FATE_MATCH"
	EventProfileVisit = "PROFILE_VISIT"
	EventSigninReward = "SIGNIN_REWARD"
	EventVipPurchase  = "VIP_PURCHASE"
	EventMallOrder    = "MALL_ORDER"
	EventMediaAuditBlock = "MEDIA_AUDIT_BLOCK"
)

// Category constants.
const (
	CategorySocial = "SOCIAL"
	CategoryAsset  = "ASSET"
	CategoryGroup  = "GROUP"
	CategorySystem = "SYSTEM"
)
