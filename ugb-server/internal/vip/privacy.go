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

// PrivacyPrefs is the wire shape for member privacy toggles.
type PrivacyPrefs struct {
	HideOnline     bool `json:"hideOnline"`
	HidePopularity bool `json:"hidePopularity"`
	AllowViewFans  bool `json:"allowViewFans"`
	BlockShare     bool `json:"blockShare"`
	// QuietRead is always true while membership is active (悄悄看消息 · 不发已读).
	QuietRead bool `json:"quietRead"`
	Active    bool `json:"active"`
}

// LoadPrivacy returns prefs. Non-members always see toggles off / quietRead=false.
// Stored flags remain in DB after expiry but are not exposed or enforced until renew.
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

// SetPrivacy persists member privacy toggles. Enabling any flag requires active membership.
// Turning flags off is allowed even when expired (cleanup before/after expiry).
// Only provided fields are written (partial upsert) to avoid concurrent toggles wiping siblings.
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
func SetHideOnline(ctx context.Context, db *gorm.DB, userID int64, hide bool) (PrivacyPrefs, error) {
	return SetPrivacy(ctx, db, userID, &hide, nil, nil, nil)
}

// AppearsOnline is false when the user is an active member with hide_online on.
// Privacy lookup failure ⇒ appear offline (do not leak online while stealth state unknown).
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

// QuietReadActive is true when membership is active (不触发已读).
// On lookup error returns (false, err) — callers must fail-closed (treat as not quiet).
func QuietReadActive(ctx context.Context, db *gorm.DB, userID int64) (bool, error) {
	return MemberActive(ctx, db, userID)
}

// HidePopularityActive is true when an active member hid their popularity level.
// Lookup errors → false (do not grant hide).
func HidePopularityActive(ctx context.Context, db *gorm.DB, userID int64) bool {
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("vip hide popularity lookup failed", "userId", userID, "err", err)
		return false
	}
	return prefs.Active && prefs.HidePopularity
}

// AllowViewFansActive is true when an active member allows others to view following/fans.
// Lookup errors → false (do not grant visibility).
func AllowViewFansActive(ctx context.Context, db *gorm.DB, userID int64) bool {
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("vip allow view fans lookup failed", "userId", userID, "err", err)
		return false
	}
	return prefs.Active && prefs.AllowViewFans
}

// BlockShareActive is true when an active member enabled content protection.
// Lookup errors fail closed (true) so peers cannot share while status is unknown.
func BlockShareActive(ctx context.Context, db *gorm.DB, userID int64) bool {
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		slog.Warn("vip block share lookup failed", "userId", userID, "err", err)
		return true
	}
	return prefs.Active && prefs.BlockShare
}

// PopularityLevel maps follower count to a display tier (人气 Lv.N).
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
