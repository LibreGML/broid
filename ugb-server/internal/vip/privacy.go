package vip

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/vip/privacy.go — 本文件职责：隐私（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/vip/privacy.go
// 搜: 会员 紫钻 到期 MemberActive ActiveTier 权益 IDEMPOTENCY_CONFLICT 会员购买 重复开通 grantVip AllowViewFansActive AppearsOnline BlockShareActive HidePopularityActive LoadPrivacy PopularityLevel PrivacyPrefs QuietReadActive SetHideOnlin...
// API: （本文件无直接路由字符串）
// ERR: VALIDATION_FAILED VIP_REQUIRED
// PrivacyPrefs 结构体：隐私Prefs。
type PrivacyPrefs struct {
	HideOnline     bool `json:"hideOnline"`
	HidePopularity bool `json:"hidePopularity"`
	AllowViewFans  bool `json:"allowViewFans"`
	BlockShare     bool `json:"blockShare"`
	// QuietRead is always true while membership is active (悄悄看消息 · 不发已读).
	QuietRead bool `json:"quietRead"`
	Active    bool `json:"active"`
}

// LoadPrivacy：加载隐私。
func LoadPrivacy(ctx context.Context, db *gorm.DB, userID int64) (PrivacyPrefs, error) {
	active, err := MemberActive(ctx, db, userID)
	if err != nil {
		return PrivacyPrefs{}, err
	}
	out := PrivacyPrefs{Active: active, QuietRead: active}
	if !active || db == nil || userID <= 0 {
		return out, nil
	}
	var row ugb.VipPrivacy
	err = db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return out, nil
	}
	if err != nil {
		return PrivacyPrefs{}, err
	}
	out.HideOnline = row.HideOnline
	out.HidePopularity = row.HidePopularity
	out.AllowViewFans = row.AllowViewFans
	out.BlockShare = row.BlockShare
	return out, nil
}

// SetPrivacy：设置隐私。
func SetPrivacy(ctx context.Context, db *gorm.DB, userID int64, hideOnline, hidePopularity, allowViewFans, blockShare *bool) (PrivacyPrefs, error) {
	if db == nil || userID <= 0 {
		return PrivacyPrefs{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "参数不正确"}
	}
	if hideOnline == nil && hidePopularity == nil && allowViewFans == nil && blockShare == nil {
		return PrivacyPrefs{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "参数不正确"}
	}
	active, err := MemberActive(ctx, db, userID)
	if err != nil {
		return PrivacyPrefs{}, err
	}
	enabling := (hideOnline != nil && *hideOnline) ||
		(hidePopularity != nil && *hidePopularity) ||
		(allowViewFans != nil && *allowViewFans) ||
		(blockShare != nil && *blockShare)
	if enabling && !active {
		return PrivacyPrefs{}, &Error{Status: 402, Code: "VIP_REQUIRED", Message: "开通会员后可使用该隐私能力"}
	}

	now := time.Now().UTC()
	row := ugb.VipPrivacy{UserID: userID, UpdatedAt: now}
	assignments := map[string]any{"updated_at": now}
	if hideOnline != nil {
		row.HideOnline = *hideOnline
		assignments["hide_online"] = *hideOnline
	}
	if hidePopularity != nil {
		row.HidePopularity = *hidePopularity
		assignments["hide_popularity"] = *hidePopularity
	}
	if allowViewFans != nil {
		row.AllowViewFans = *allowViewFans
		assignments["allow_view_fans"] = *allowViewFans
	}
	if blockShare != nil {
		row.BlockShare = *blockShare
		assignments["block_share"] = *blockShare
	}
	err = db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(assignments),
	}).Create(&row).Error
	if err != nil {
		return PrivacyPrefs{}, err
	}
	return LoadPrivacy(ctx, db, userID)
}

// SetHideOnline persists 在线隐身. Non-members are rejected when enabling.
// SetHideOnline：设置Hide在线。
func SetHideOnline(ctx context.Context, db *gorm.DB, userID int64, hide bool) (PrivacyPrefs, error) {
	return SetPrivacy(ctx, db, userID, &hide, nil, nil, nil)
}

// AppearsOnline：Appears在线。
func AppearsOnline(ctx context.Context, db *gorm.DB, userID int64, rawOnline bool) bool {
	if !rawOnline {
		return false
	}
	if db == nil || userID <= 0 {
		return false
	}
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("appears online privacy lookup failed; hide online", "userId", userID, "err", err)
		return false
	}
	if prefs.Active && prefs.HideOnline {
		return false
	}
	return rawOnline
}

// OnlineHiddenUntil returns effective hide-online preferences. A zero deadline means permanent membership.
func OnlineHiddenUntil(ctx context.Context, db *gorm.DB, ids []int64) (map[int64]time.Time, error) {
	hidden := make(map[int64]time.Time)
	if len(ids) == 0 {
		return hidden, nil
	}
	if db == nil {
		return nil, errors.New("presence privacy database unavailable")
	}
	var rows []ugb.VipMembership
	err := db.WithContext(ctx).Model(&ugb.VipMembership{}).
		Select("ugb_vip_membership.user_id, ugb_vip_membership.tier, ugb_vip_membership.expire_at").
		Joins("JOIN ugb_vip_privacy p ON p.user_id = ugb_vip_membership.user_id AND p.hide_online = ?", true).
		Where("ugb_vip_membership.user_id IN ?", ids).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	for _, row := range rows {
		if active, _, _ := activeMembership(row, now); active {
			until := time.Time{}
			if row.ExpireAt != nil {
				until = *row.ExpireAt
			}
			hidden[row.UserID] = until
		}
	}
	return hidden, nil
}

// QuietReadActive is true when membership is active (不触发已读).
// Callers treat lookup errors as not quiet.
func QuietReadActive(ctx context.Context, db *gorm.DB, userID int64) (bool, error) {
	return MemberActive(ctx, db, userID)
}

// HidePopularityActive：HidePopularityActive（见实现）。
func HidePopularityActive(ctx context.Context, db *gorm.DB, userID int64) bool {
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("vip hide popularity lookup failed", "userId", userID, "err", err)
		return false
	}
	return prefs.Active && prefs.HidePopularity
}

// AllowViewFansActive：AllowViewFansActive：允许/View/Fans/Active。
func AllowViewFansActive(ctx context.Context, db *gorm.DB, userID int64) bool {
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("vip allow view fans lookup failed", "userId", userID, "err", err)
		return false
	}
	return prefs.Active && prefs.AllowViewFans
}

// BlockShareActive：拉黑ShareActive。
func BlockShareActive(ctx context.Context, db *gorm.DB, userID int64) bool {
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("vip block share lookup failed", "userId", userID, "err", err)
		return true
	}
	return prefs.Active && prefs.BlockShare
}

// PopularityLevel maps follower count to a display tier (人气 Lv.N).
// PopularityLevel：PopularityLevel（见实现）。
func PopularityLevel(followers int64) int {
	switch {
	case followers >= 10000:
		return 6
	case followers >= 1000:
		return 5
	case followers >= 500:
		return 4
	case followers >= 100:
		return 3
	case followers >= 50:
		return 2
	case followers >= 10:
		return 1
	default:
		return 0
	}
}
