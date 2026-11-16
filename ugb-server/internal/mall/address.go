// Package mall — 商城店铺/商品/订单/结算。
//
// 【Java对照】Mall 领域服务。
// 【路由】/api/ugb/mall ；管理 /api/ugb/mall/admin
// 【入口】mall.go 与同包拆分文件
// 【表】ugb_mall_*
// 【排查】订单/结算：MallOrder / Payable；管理台 handlers_mall。
package mall

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

const maxAddressesPerUser = 20

var errAddressNotFound = &serviceError{http.StatusNotFound, "MALL_ADDRESS_NOT_FOUND", "收货地址不存在"}

func toAddress(r *ugb.MallUserAddress) Address {
	return Address{
		ID:        strconv.FormatInt(r.ID, 10),
		Name:      r.Name,
		Phone:     r.Phone,
		Region:    r.Region,
		Detail:    r.Detail,
		IsDefault: r.IsDefault,
	}
}

func normalizeAddress(in Address) (Address, error) {
	out := Address{
		Name:      strings.TrimSpace(in.Name),
		Phone:     strings.TrimSpace(in.Phone),
		Region:    strings.TrimSpace(in.Region),
		Detail:    strings.TrimSpace(in.Detail),
		IsDefault: in.IsDefault,
	}
	if out.Name == "" || out.Phone == "" || out.Detail == "" {
		return Address{}, errAddressInvalid
	}
	if utf8.RuneCountInString(out.Name) > 32 || len(out.Phone) > 20 ||
		utf8.RuneCountInString(out.Region) > 64 || utf8.RuneCountInString(out.Detail) > 120 {
		return Address{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "收货信息过长"}
	}
	return out, nil
}

// ListAddresses returns the caller's addresses, default first.
func (s *Service) ListAddresses(ctx context.Context, userID int64) ([]Address, error) {
	db, err := s.requireDB()
	if err != nil {
		return nil, err
	}
	var rows []ugb.MallUserAddress
	if err := db.WithContext(ctx).Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("is_default DESC, updated_at DESC").Limit(maxAddressesPerUser).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Address, 0, len(rows))
	for i := range rows {
		out = append(out, toAddress(&rows[i]))
	}
	return out, nil
}

// CreateAddress adds an address; the first one (or isDefault=true) becomes default.
func (s *Service) CreateAddress(ctx context.Context, userID int64, in Address) (Address, error) {
	db, err := s.requireDB()
	if err != nil {
		return Address{}, err
	}
	addr, err := normalizeAddress(in)
	if err != nil {
		return Address{}, err
	}
	var out Address
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		// 锁住本人地址行，避免并发新增越过上限 / 出现两个默认。
		if err := tx.WithContext(ctx).Raw(
			`SELECT COUNT(*) FROM ugb_mall_user_address WHERE user_id = ? AND deleted_at IS NULL FOR UPDATE`, userID,
		).Scan(&n).Error; err != nil {
			return err
		}
		if n >= maxAddressesPerUser {
			return &serviceError{http.StatusConflict, "MALL_ADDRESS_LIMIT", "最多保存 20 个收货地址"}
		}
		isDefault := addr.IsDefault || n == 0
		if isDefault {
			if err := clearDefault(ctx, tx, userID); err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		row := &ugb.MallUserAddress{
			UserID: userID, Name: addr.Name, Phone: addr.Phone, Region: addr.Region, Detail: addr.Detail,
			IsDefault: isDefault, CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.WithContext(ctx).Create(row).Error; err != nil {
			return err
		}
		out = toAddress(row)
		return nil
	})
	return out, err
}

// UpdateAddress edits one of the caller's addresses.
func (s *Service) UpdateAddress(ctx context.Context, userID, id int64, in Address) (Address, error) {
	db, err := s.requireDB()
	if err != nil {
		return Address{}, err
	}
	addr, err := normalizeAddress(in)
	if err != nil {
		return Address{}, err
	}
	var out Address
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockOwnAddress(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		if addr.IsDefault && !row.IsDefault {
			if err := clearDefault(ctx, tx, userID); err != nil {
				return err
			}
			row.IsDefault = true
		}
		row.Name, row.Phone, row.Region, row.Detail = addr.Name, addr.Phone, addr.Region, addr.Detail
		row.UpdatedAt = time.Now().UTC()
		if err := tx.WithContext(ctx).Save(row).Error; err != nil {
			return err
		}
		out = toAddress(row)
		return nil
	})
	return out, err
}

// DeleteAddress soft-deletes; deleting the default promotes the most recent remaining one.
func (s *Service) DeleteAddress(ctx context.Context, userID, id int64) error {
	db, err := s.requireDB()
	if err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockOwnAddress(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := tx.WithContext(ctx).Model(row).Updates(map[string]any{"deleted_at": now, "is_default": false, "updated_at": now}).Error; err != nil {
			return err
		}
		if !row.IsDefault {
			return nil
		}
		var next ugb.MallUserAddress
		err = tx.WithContext(ctx).Where("user_id = ? AND deleted_at IS NULL", userID).Order("updated_at DESC").Take(&next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		return tx.WithContext(ctx).Model(&next).Updates(map[string]any{"is_default": true, "updated_at": now}).Error
	})
}

// SetDefaultAddress makes one address the default.
func (s *Service) SetDefaultAddress(ctx context.Context, userID, id int64) (Address, error) {
	db, err := s.requireDB()
	if err != nil {
		return Address{}, err
	}
	var out Address
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockOwnAddress(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		if err := clearDefault(ctx, tx, userID); err != nil {
			return err
		}
		row.IsDefault = true
		row.UpdatedAt = time.Now().UTC()
		if err := tx.WithContext(ctx).Save(row).Error; err != nil {
			return err
		}
		out = toAddress(row)
		return nil
	})
	return out, err
}

// GetAddress (legacy single-address API) returns the default address (may be empty).
func (s *Service) GetAddress(ctx context.Context, userID int64) (Address, error) {
	list, err := s.ListAddresses(ctx, userID)
	if err != nil || len(list) == 0 {
		return Address{}, err
	}
	return list[0], nil
}

// SaveAddress (legacy single-address API) upserts the default address.
func (s *Service) SaveAddress(ctx context.Context, userID int64, addr Address) (Address, error) {
	current, err := s.GetAddress(ctx, userID)
	if err != nil {
		return Address{}, err
	}
	addr.IsDefault = true
	if current.ID == "" {
		return s.CreateAddress(ctx, userID, addr)
	}
	id, _ := strconv.ParseInt(current.ID, 10, 64)
	return s.UpdateAddress(ctx, userID, id, addr)
}

func lockOwnAddress(ctx context.Context, tx *gorm.DB, userID, id int64) (*ugb.MallUserAddress, error) {
	var row ugb.MallUserAddress
	err := tx.WithContext(ctx).Raw(
		`SELECT * FROM ugb_mall_user_address WHERE id = ? AND user_id = ? AND deleted_at IS NULL FOR UPDATE`, id, userID,
	).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, errAddressNotFound
	}
	return &row, nil
}

func clearDefault(ctx context.Context, tx *gorm.DB, userID int64) error {
	return tx.WithContext(ctx).Exec(
		`UPDATE ugb_mall_user_address SET is_default = 0, updated_at = NOW(3) WHERE user_id = ? AND is_default = 1`, userID,
	).Error
}
