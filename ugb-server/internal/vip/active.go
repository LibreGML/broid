package vip

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// MemberActive 用户是否有效会员（未到期的档位，或永久 PURPLE）。
func MemberActive(ctx context.Context, db *gorm.DB, userID int64) (bool, error) {
	active, _, err := ActiveTier(ctx, db, userID)
	return active, err
}

// ActiveTier 返回会员是否有效及归一档位（无效为 NONE）。
func ActiveTier(ctx context.Context, db *gorm.DB, userID int64) (bool, string, error) {
	if db == nil || userID <= 0 {
		return false, tierNone, nil
	}
	var row ugb.VipMembership
	err := db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, tierNone, nil
	}
	if err != nil {
		return false, tierNone, err
	}
	tier := strings.ToUpper(strings.TrimSpace(row.Tier))
	if tier == "" || tier == tierNone {
		return false, tierNone, nil
	}
	if tier == tierPurple && row.ExpireAt == nil {
		return true, tierPurple, nil
	}
	if row.ExpireAt == nil {
		return false, tierNone, nil
	}
	if !row.ExpireAt.After(time.Now().UTC()) {
		return false, tierNone, nil
	}
	return true, tier, nil
}

// EitherMemberActive is true if at least one of the two users is an active member
// EitherMemberActive 双方任一为有效会员即放行（视频通话规则：一方解锁即可）。
func EitherMemberActive(ctx context.Context, db *gorm.DB, a, b int64) (bool, error) {
	okA, err := MemberActive(ctx, db, a)
	if err != nil {
		return false, err
	}
	if okA {
		return true, nil
	}
	return MemberActive(ctx, db, b)
}
