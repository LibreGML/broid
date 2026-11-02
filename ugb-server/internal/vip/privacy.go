package vip

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// PrivacyPrefs is the wire shape for member privacy toggles.
type PrivacyPrefs struct {
	HideOnline bool `json:"hideOnline"`
	// QuietRead is always true while membership is active (悄悄看消息 · 不发已读).
	QuietRead bool `json:"quietRead"`
	Active    bool `json:"active"`
}

// LoadPrivacy returns prefs. Non-members always see hideOnline=false / quietRead=false.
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
	return out, nil
}

// SetHideOnline persists 在线隐身. Non-members are rejected.
func SetHideOnline(ctx context.Context, db *gorm.DB, userID int64, hide bool) (PrivacyPrefs, error) {
	if db == nil || userID <= 0 {
		return PrivacyPrefs{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "参数不正确"}
	}
	active, err := MemberActive(ctx, db, userID)
	if err != nil {
		return PrivacyPrefs{}, err
	}
	if !active {
		return PrivacyPrefs{}, &Error{Status: 402, Code: "VIP_REQUIRED", Message: "开通会员后可开启在线隐身"}
	}
	row := ugb.VipPrivacy{
		UserID:     userID,
		HideOnline: hide,
		UpdatedAt:  time.Now().UTC(),
	}
	err = db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"hide_online", "updated_at"}),
	}).Create(&row).Error
	if err != nil {
		return PrivacyPrefs{}, err
	}
	return PrivacyPrefs{HideOnline: hide, QuietRead: true, Active: true}, nil
}

// AppearsOnline is false when the user is an active member with hide_online on.
// Fail-open when db is unavailable or privacy lookup fails.
func AppearsOnline(ctx context.Context, db *gorm.DB, userID int64, rawOnline bool) bool {
	if !rawOnline {
		return false
	}
	if db == nil || userID <= 0 {
		return rawOnline
	}
	prefs, err := LoadPrivacy(ctx, db, userID)
	if err != nil {
		return rawOnline
	}
	if prefs.Active && prefs.HideOnline {
		return false
	}
	return rawOnline
}

// QuietReadActive is true when membership is active (不触发已读).
func QuietReadActive(ctx context.Context, db *gorm.DB, userID int64) (bool, error) {
	return MemberActive(ctx, db, userID)
}
