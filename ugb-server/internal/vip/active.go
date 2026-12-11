// Package vip — 会员档位与是否在期。
//
// 【Java对照】VipService。
// 【路由】/api/ugb/vip
// 【入口】vip.go / active.go
// 【表】ugb_vip_membership / ugb_vip_order
// 【排查】权益不通：MemberActive / ActiveTier；永久紫钻分支。
package vip

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/vip/active.go — 本文件职责：active（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/vip/active.go
// 搜: 会员 紫钻 到期 MemberActive ActiveTier 权益 IDEMPOTENCY_CONFLICT 会员购买 重复开通 grantVip EitherMemberActive
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// MemberActive 是否在期会员（含永久紫钻）。
func MemberActive(ctx context.Context, db *gorm.DB, userID int64) (bool, error) {
	active, _, err := ActiveTier(ctx, db, userID)
	return active, err
}

// ActiveTier 有效会员档位；无效为 NONE。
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
	return activeMembership(row, time.Now().UTC())
}

func activeMembership(row ugb.VipMembership, now time.Time) (bool, string, error) {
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
	if !row.ExpireAt.After(now) {
		return false, tierNone, nil
	}
	return true, tier, nil
}

// EitherMemberActive 双方任一是会员即可（视频通话规则）。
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
