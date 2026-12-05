// Package mine — 「我的」页聚合。
//
// 【Java对照】MineFacade。
// 【路由】/api/ugb/mine 、/api/ugb/users
// 【入口】mine.go
// 【表】聚合多表
// 【排查】字段缺失：是否打到对应子服务。
package mine

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/mine/mine.go — 本文件职责：mine（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mine/mine.go
// 搜: 我的页 Backpack BackpackItem BackpackRow BuyDress BuyDressRequest BuyDressResult CreditDiamond DeductDiamond DiamondLedger DiamondLedgerItem DiamondLedgerRow DressCatalog /api/ugb/mine /api/ugb/users AUTH_UNAUTHORIZED FO...
// API: /api/ugb/mine /api/ugb/users
// ERR: AUTH_UNAUTHORIZED FORBIDDEN INTERNAL_ERROR VALIDATION_ERROR VALIDATION_FAILED
// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	GiftWall(ctx context.Context, userID int64, limit int) ([]GiftWallRow, error)
	GiftCatalog(ctx context.Context) ([]ugb.Gift, error)
	GiftWallAgg(ctx context.Context, userID int64, side string) ([]GiftWallAggRow, error)
	Packages(ctx context.Context) ([]legacy.PointPackage, error)
	Orders(ctx context.Context, userID int64, limit int) ([]legacy.PaymentOrder, error)
	Backpack(ctx context.Context, userID int64) ([]BackpackRow, error)
	ToggleWear(ctx context.Context, userID, itemID int64) (bool, error)
	FindItem(ctx context.Context, itemID int64) (*ugb.Item, error)
	FindItemByName(ctx context.Context, name string) (*ugb.Item, error)
	ListDressCatalog(ctx context.Context, itemType string) ([]ugb.Item, error)
	EnsureWallet(ctx context.Context, userID int64) error
	WalletDiamond(ctx context.Context, userID int64) (int64, error)
	DeductDiamond(ctx context.Context, userID, amount int64) (bool, error)
	CreditDiamond(ctx context.Context, userID, amount int64, title, bizType string) (int64, error)
	GrantItem(ctx context.Context, userID, itemID int64) error
	DiamondLedger(ctx context.Context, userID int64, limit int) ([]DiamondLedgerRow, error)
	PasswordHash(ctx context.Context, userID int64) (string, error)
	UpsertPassword(ctx context.Context, userID int64, hash string) error
	Transact(ctx context.Context, fn func(store Store) error) error
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(store Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// PasswordHash：密码哈希。
func (s gormStore) PasswordHash(ctx context.Context, userID int64) (string, error) {
	var row ugb.UserPassword
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.PasswordHash, nil
}

// UpsertPassword：Upsert密码。
func (s gormStore) UpsertPassword(ctx context.Context, userID int64, hash string) error {
	return s.db.WithContext(ctx).Exec(`
INSERT INTO ugb_user_password (user_id, password_hash, updated_at)
VALUES (?, ?, NOW(3))
ON DUPLICATE KEY UPDATE password_hash = VALUES(password_hash), updated_at = NOW(3)
`, userID, hash).Error
}

// GiftWallRow 结构体：礼物WallRow。
type GiftWallRow struct {
	GiftName string    `gorm:"column:giftName"`
	Total    int       `gorm:"column:total"`
	LastAt   time.Time `gorm:"column:lastAt"`
}

// GiftWallAggRow 结构体：GiftWallAggRow：礼物/Wall/Agg/Row。
type GiftWallAggRow struct {
	GiftID       int64     `gorm:"column:gift_id"`
	TotalCount   int       `gorm:"column:totalCount"`
	TotalDiamond int64     `gorm:"column:totalDiamond"`
	TotalSilver  int64     `gorm:"column:totalSilver"`
	LastAt       time.Time `gorm:"column:lastAt"`
}

// GiftWall：礼物Wall。
func (s gormStore) GiftWall(ctx context.Context, userID int64, limit int) ([]GiftWallRow, error) {
	var rows []GiftWallRow
	err := s.db.WithContext(ctx).
		Table("ugb_gift_record").
		Select("gift_name AS giftName, SUM(gift_count) AS total, MAX(created_at) AS lastAt").
		Where("sender_user_id = ?", userID).
		Group("gift_name").
		Order("total DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// GiftCatalog：礼物目录。
func (s gormStore) GiftCatalog(ctx context.Context) ([]ugb.Gift, error) {
	var gifts []ugb.Gift
	err := s.db.WithContext(ctx).
		Where("status = ?", 1).
		Order("sort_order ASC").Order("id ASC").
		Find(&gifts).Error
	return gifts, err
}

// GiftWallAgg：礼物WallAgg。
func (s gormStore) GiftWallAgg(ctx context.Context, userID int64, side string) ([]GiftWallAggRow, error) {
	q := s.db.WithContext(ctx).Table("ugb_gift_record").
		Select("gift_id, SUM(gift_count) AS totalCount, SUM(total_diamond) AS totalDiamond, SUM(credited_silver) AS totalSilver, MAX(created_at) AS lastAt")
	if side == "received" {
		q = q.Where("receiver_user_id = ?", userID)
	} else {
		q = q.Where("sender_user_id = ?", userID)
	}
	var rows []GiftWallAggRow
	err := q.Group("gift_id").Find(&rows).Error
	return rows, err
}

// BackpackRow 结构体：BackpackRow（见实现）。
type BackpackRow struct {
	ugb.UserItem
	ItemName  string  `gorm:"column:itemName"`
	ItemType  string  `gorm:"column:itemType"`
	IconURL   *string `gorm:"column:iconUrl"`
	RarityStr string  `gorm:"column:rarity"`
}

// Backpack：Backpack（见实现）。
func (s gormStore) Backpack(ctx context.Context, userID int64) ([]BackpackRow, error) {
	var rows []BackpackRow
	err := s.db.WithContext(ctx).
		Table("ugb_user_item ui").
		Select("ui.*, i.name AS itemName, i.type AS itemType, i.icon_url AS iconUrl, i.rarity AS rarity").
		Joins("JOIN ugb_item i ON i.id = ui.item_id AND i.status = 'ACTIVE'").
		Where("ui.user_id = ? AND ui.status = 'NORMAL'", userID).
		Order("ui.worn DESC").Order("ui.id ASC").
		Limit(100).
		Find(&rows).Error
	return rows, err
}

// FindItem：Find道具。
func (s gormStore) FindItem(ctx context.Context, itemID int64) (*ugb.Item, error) {
	var item ugb.Item
	err := s.db.WithContext(ctx).Where("id = ? AND status = 'ACTIVE'", itemID).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// FindItemByName：Find道具By名称。
func (s gormStore) FindItemByName(ctx context.Context, name string) (*ugb.Item, error) {
	var item ugb.Item
	err := s.db.WithContext(ctx).Where("name = ? AND status = 'ACTIVE'", name).Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// ListDressCatalog：列出装扮目录。
func (s gormStore) ListDressCatalog(ctx context.Context, itemType string) ([]ugb.Item, error) {
	var items []ugb.Item
	q := s.db.WithContext(ctx).Where("status = 'ACTIVE' AND price_diamond > 0")
	if itemType != "" {
		q = q.Where("type = ?", itemType)
	}
	err := q.Order("price_diamond ASC").Order("id ASC").Limit(100).Find(&items).Error
	return items, err
}

// EnsureWallet：确保钱包。
func (s gormStore) EnsureWallet(ctx context.Context, userID int64) error {
	return ugb.EnsureWallet(ctx, s.db, userID)
}

// WalletDiamond：钱包Diamond。
func (s gormStore) WalletDiamond(ctx context.Context, userID int64) (int64, error) {
	var bal int64
	err := s.db.WithContext(ctx).Raw("SELECT balance_diamond FROM ugb_wallet WHERE user_id = ?", userID).Scan(&bal).Error
	return bal, err
}

// DeductDiamond：DeductDiamond（见实现）。
func (s gormStore) DeductDiamond(ctx context.Context, userID, amount int64) (bool, error) {
	result := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET balance_diamond = balance_diamond - ?, updated_at = NOW(3)
		 WHERE user_id = ? AND balance_diamond >= ?`,
		amount, userID, amount,
	)
	return result.RowsAffected == 1, result.Error
}

// CreditDiamond：入账Diamond。
func (s gormStore) CreditDiamond(ctx context.Context, userID, amount int64, title, bizType string) (int64, error) {
	if amount <= 0 {
		return s.WalletDiamond(ctx, userID)
	}
	active, err := securityops.AssetsEnabled(s.db.WithContext(ctx))
	if err != nil {
		return 0, err
	}
	if err := s.EnsureWallet(ctx, userID); err != nil {
		return 0, err
	}
	if err := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET balance_diamond = balance_diamond + ?, updated_at = NOW(3) WHERE user_id = ?`,
		amount, userID,
	).Error; err != nil {
		return 0, err
	}
	bal, err := s.WalletDiamond(ctx, userID)
	if err != nil {
		return 0, err
	}
	if bizType == "" {
		bizType = "CREDIT"
	}
	if title == "" {
		title = "余额变动"
	}
	if !active {
		if err := s.db.WithContext(ctx).Exec(
			`INSERT INTO ugb_diamond_ledger (user_id, title, delta, balance_after, biz_type) VALUES (?, ?, ?, ?, ?)`,
			userID, title, amount, bal, bizType,
		).Error; err != nil {
			return 0, err
		}
	}
	if err := securityops.Ledger(s.db.WithContext(ctx), userID, "DIAMOND", amount, bal, bizType, calendarDayShanghai().Format("2006-01-02"), nil); err != nil {
		return 0, err
	}
	return bal, nil
}

// GrantItem：发放道具。
func (s gormStore) GrantItem(ctx context.Context, userID, itemID int64) error {
	return s.db.WithContext(ctx).Exec(
		`INSERT INTO ugb_user_item (user_id, item_id, quantity, worn, status, created_at, updated_at)
		 VALUES (?, ?, 1, 0, 'NORMAL', NOW(3), NOW(3))
		 ON DUPLICATE KEY UPDATE quantity = quantity + 1, updated_at = NOW(3)`,
		userID, itemID,
	).Error
}

// ToggleWear：ToggleWear（见实现）。
func (s gormStore) ToggleWear(ctx context.Context, userID, itemID int64) (bool, error) {
	var worn bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row ugb.UserItem
		err := tx.Where("user_id = ? AND item_id = ? AND status = 'NORMAL'", userID, itemID).
			Take(&row).Error
		if err != nil {
			return err
		}
		worn = !row.Worn
		if worn {
			if err := tx.Exec(
				"UPDATE ugb_user_item ui JOIN ugb_item i ON i.id = ui.item_id SET ui.worn = 0 WHERE ui.user_id = ? AND i.type = (SELECT type FROM ugb_item WHERE id = ?)",
				userID, itemID,
			).Error; err != nil {
				return err
			}
		}
		return tx.Model(&ugb.UserItem{}).Where("user_id = ? AND item_id = ?", userID, itemID).
			Update("worn", worn).Error
	})
	return worn, err
}

// Packages：套餐包。
func (s gormStore) Packages(ctx context.Context) ([]legacy.PointPackage, error) {
	var rows []legacy.PointPackage
	// Prefer CUCU-aligned DIAMOND_* catalog; fall back to all ACTIVE (yougeban UCOIN) if empty.
	err := s.db.WithContext(ctx).
		Where("status = ? AND code LIKE ?", "ACTIVE", "DIAMOND_%").
		Order("priceFen ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		return rows, nil
	}
	err = s.db.WithContext(ctx).
		Where("status = ?", "ACTIVE").
		Order("priceFen ASC").
		Find(&rows).Error
	return rows, err
}

// Orders：订单。
func (s gormStore) Orders(ctx context.Context, userID int64, limit int) ([]legacy.PaymentOrder, error) {
	var rows []legacy.PaymentOrder
	err := s.db.WithContext(ctx).
		Where("userId = ?", userID).
		Order("createdAt DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// GiftWallItem 结构体：礼物Wall道具。
type GiftWallItem struct {
	GiftName string `json:"giftName"`
	Total    int    `json:"total"`
}

// GiftWallAtlas 结构体：礼物WallAtlas。
type GiftWallAtlas struct {
	Side  string              `json:"side"`
	Stats GiftWallStats       `json:"stats"`
	Items []GiftWallAtlasItem `json:"items"`
}

// GiftWallStats 结构体：礼物WallStats。
type GiftWallStats struct {
	TotalCount   int   `json:"totalCount"`
	UniqueGifts  int   `json:"uniqueGifts"`
	TotalDiamond int64 `json:"totalDiamond"` // 送出侧：花费 U币
	TotalU       int64 `json:"totalU"`       // 收到侧：入账 U币（列 credited_silver 语义）
}

// GiftWallAtlasItem 结构体：礼物WallAtlas道具。
type GiftWallAtlasItem struct {
	GiftID       string  `json:"giftId"`
	GiftCode     string  `json:"giftCode"`
	Name         string  `json:"name"`
	PriceDiamond int64   `json:"priceDiamond"`
	IconURL      string  `json:"iconUrl"`
	Count        int     `json:"count"`
	Lit          bool    `json:"lit"`
	LastAt       *string `json:"lastAt"`
}

// PackageItem 结构体：套餐包道具。
type PackageItem struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	PriceFen    int    `json:"priceFen"`
	PaidPoints  int    `json:"paidPoints"`
	GiftPoints  int    `json:"giftPoints"`
	Description string `json:"description"`
}

// OrderItem 结构体：订单道具。
type OrderItem struct {
	OrderNo     string `json:"orderNo"`
	ProductName string `json:"productName"`
	AmountFen   int    `json:"amountFen"`
	PaidCoins   int    `json:"paidCoins"`
	BonusCoins  int    `json:"bonusCoins"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
}

// BackpackItem 结构体：Backpack道具。
type BackpackItem struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Rarity    string     `json:"rarity"`
	IconURL   string     `json:"iconUrl"`
	Quantity  int        `json:"quantity"`
	Worn      bool       `json:"worn"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

// derefStr：derefStr（见实现）。
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store   Store
	notices *notice.Publisher
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// GiftWall：礼物Wall。
func (s *Service) GiftWall(ctx context.Context, userID int64, limit int) ([]GiftWallItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.store.GiftWall(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	items := make([]GiftWallItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, GiftWallItem{GiftName: row.GiftName, Total: row.Total})
	}
	return items, nil
}

// GiftWallAtlas：礼物WallAtlas。
func (s *Service) GiftWallAtlas(ctx context.Context, userID int64, side string) (GiftWallAtlas, error) {
	if side != "sent" {
		side = "received"
	}
	catalog, err := s.store.GiftCatalog(ctx)
	if err != nil {
		return GiftWallAtlas{}, err
	}
	aggs, err := s.store.GiftWallAgg(ctx, userID, side)
	if err != nil {
		return GiftWallAtlas{}, err
	}
	byID := make(map[int64]GiftWallAggRow, len(aggs))
	var stats GiftWallStats
	for _, a := range aggs {
		byID[a.GiftID] = a
		stats.TotalCount += a.TotalCount
		stats.TotalDiamond += a.TotalDiamond
		stats.TotalU += a.TotalSilver // credited_silver 列 = 入账 U币
		if a.TotalCount > 0 {
			stats.UniqueGifts++
		}
	}
	items := make([]GiftWallAtlasItem, 0, len(catalog))
	for _, g := range catalog {
		cell := GiftWallAtlasItem{
			GiftID: strconv.FormatInt(g.ID, 10), GiftCode: g.GiftCode, Name: g.Name,
			PriceDiamond: g.PriceDiamond, IconURL: g.IconURL,
		}
		if a, ok := byID[g.ID]; ok && a.TotalCount > 0 {
			cell.Count = a.TotalCount
			cell.Lit = true
			ts := a.LastAt.UTC().Format(time.RFC3339Nano)
			cell.LastAt = &ts
		}
		items = append(items, cell)
	}
	return GiftWallAtlas{Side: side, Stats: stats, Items: items}, nil
}

// Packages：套餐包。
func (s *Service) Packages(ctx context.Context) ([]PackageItem, error) {
	rows, err := s.store.Packages(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]PackageItem, 0, len(rows))
	for _, row := range rows {
		desc := ""
		if row.Description != nil {
			desc = *row.Description
		}
		items = append(items, PackageItem{
			ID:          strconv.FormatInt(row.ID, 10),
			Code:        row.Code,
			Name:        row.Name,
			PriceFen:    row.PriceFen,
			PaidPoints:  row.PaidPoints,
			GiftPoints:  row.GiftPoints,
			Description: desc,
		})
	}
	return items, nil
}

// Orders：订单。
func (s *Service) Orders(ctx context.Context, userID int64, limit int) ([]OrderItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.store.Orders(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	items := make([]OrderItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, OrderItem{
			OrderNo:     row.OrderNo,
			ProductName: row.ProductName,
			AmountFen:   row.AmountFen,
			PaidCoins:   row.PaidCoins,
			BonusCoins:  row.BonusCoins,
			Status:      row.Status,
			CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return items, nil
}

// ToggleWear：ToggleWear（见实现）。
func (s *Service) ToggleWear(ctx context.Context, userID, itemID int64) (bool, error) {
	if itemID <= 0 {
		return false, errors.New("invalid item")
	}
	return s.store.ToggleWear(ctx, userID, itemID)
}

// DressCatalogItem 结构体：装扮目录道具。
type DressCatalogItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Rarity       string `json:"rarity"`
	IconURL      string `json:"iconUrl"`
	PriceDiamond int64  `json:"priceDiamond"`
}

// DressCatalog：装扮目录。
func (s *Service) DressCatalog(ctx context.Context, itemType string) ([]DressCatalogItem, error) {
	rows, err := s.store.ListDressCatalog(ctx, itemType)
	if err != nil {
		return nil, err
	}
	items := make([]DressCatalogItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, DressCatalogItem{
			ID:           strconv.FormatInt(row.ID, 10),
			Name:         row.Name,
			Type:         row.Type,
			Rarity:       row.Rarity,
			IconURL:      derefStr(row.IconURL),
			PriceDiamond: row.PriceDiamond,
		})
	}
	return items, nil
}

// BuyDressRequest 结构体：Buy装扮Request。
type BuyDressRequest struct {
	RequestID string `json:"requestId,omitempty"`
	ItemID    string `json:"itemId"`
	Name      string `json:"name"`
}

// BuyDressResult 结构体：Buy装扮Result。
type BuyDressResult struct {
	ItemID         string `json:"itemId"`
	Name           string `json:"name"`
	PriceDiamond   int64  `json:"priceDiamond"`
	BalanceDiamond int64  `json:"balanceDiamond"`
}

var (
	errDressNotFound = &dressError{status: http.StatusNotFound, code: "DRESS_NOT_FOUND", message: "装扮不存在"}
	errDressPrice    = &dressError{status: http.StatusBadRequest, code: "DRESS_NOT_FOR_SALE", message: "该装扮暂不可购买"}
	errDressShort    = &dressError{status: http.StatusBadRequest, code: "DIAMOND_INSUFFICIENT", message: "U币不足"}
	// 福利日限额是可预期的业务状态，不是 500。
	errDressWelfareLimited = &dressError{status: http.StatusTooManyRequests, code: "WELFARE_DAILY_LIMITED", message: "福利 U币 今日额度已用完，请明天再试"}
)

// dressError 结构体：装扮错误。
type dressError struct {
	status  int
	code    string
	message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *dressError) Error() string { return e.message }

// BuyDress：Buy装扮。
func (s *Service) BuyDress(ctx context.Context, userID int64, req BuyDressRequest) (BuyDressResult, error) {
	rawID := req.RequestID
	requestID, idErr := securityops.RequireRequestID(rawID)
	if idErr != nil {
		return BuyDressResult{}, &dressError{status: 400, code: "VALIDATION_FAILED", message: "请求标识不能为空"}
	}

	var result BuyDressResult
	err := s.store.Transact(ctx, func(store Store) error {
		settle := func(operationID int64) (BuyDressResult, error) {
			err := func() error {
				if err := store.EnsureWallet(ctx, userID); err != nil {
					return err
				}
				var item *ugb.Item
				var err error
				if req.ItemID != "" {
					id, perr := strconv.ParseInt(req.ItemID, 10, 64)
					if perr != nil || id <= 0 {
						return errDressNotFound
					}
					item, err = store.FindItem(ctx, id)
				} else if req.Name != "" {
					item, err = store.FindItemByName(ctx, req.Name)
				} else {
					return errDressNotFound
				}
				if err != nil {
					return err
				}
				if item == nil {
					return errDressNotFound
				}
				if item.PriceDiamond <= 0 {
					return errDressPrice
				}
				var bal int64
				if gs, ok := store.(gormStore); ok {
					spend, err := walletpkg.Spend(ctx, gs.db, userID, item.PriceDiamond, walletpkg.DayKey(time.Now()), "DRESS_BUY", requestID, &operationID)
					if errors.Is(err, walletpkg.ErrInsufficient) {
						return errDressShort
					}
					// 福利日限额不是服务器故障：按可读的 429 返回，否则前端只能看到 500。
					if errors.Is(err, walletpkg.ErrWelfareDailyLimited) {
						return errDressWelfareLimited
					}
					if err != nil {
						return err
					}
					bal = spend.TotalAfter()
				} else {
					ok, err := store.DeductDiamond(ctx, userID, item.PriceDiamond)
					if err != nil {
						return err
					}
					if !ok {
						return errDressShort
					}
					bal, err = store.WalletDiamond(ctx, userID)
					if err != nil {
						return err
					}
				}
				if err := store.GrantItem(ctx, userID, item.ID); err != nil {
					return err
				}
				result = BuyDressResult{
					ItemID:         strconv.FormatInt(item.ID, 10),
					Name:           item.Name,
					PriceDiamond:   item.PriceDiamond,
					BalanceDiamond: bal,
				}
				return nil
			}()
			return result, err
		}
		var operationErr error
		if gs, ok := store.(gormStore); ok {
			result, operationErr = securityops.Execute(gs.db.WithContext(ctx), userID, "BUYDRESS", requestID, req, settle)
		} else {
			result, operationErr = settle(0)
		}
		if errors.Is(operationErr, securityops.ErrConflict) {
			return &dressError{status: 409, code: "IDEMPOTENCY_CONFLICT", message: "请求标识已用于其它操作"}
		}
		return operationErr
	})
	if err != nil {
		return BuyDressResult{}, err
	}
	return result, nil
}

// calendarDayShanghai：calendarDayShanghai（见实现）。
func calendarDayShanghai() time.Time {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

// Backpack：Backpack（见实现）。
func (s *Service) Backpack(ctx context.Context, userID int64) ([]BackpackItem, error) {
	rows, err := s.store.Backpack(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]BackpackItem, 0, len(rows))
	for _, row := range rows {
		item := BackpackItem{
			ID:        strconv.FormatInt(row.ItemID, 10),
			Name:      row.ItemName,
			Type:      row.ItemType,
			Rarity:    row.RarityStr,
			IconURL:   derefStr(row.IconURL),
			Quantity:  row.Quantity,
			Worn:      row.Worn,
			ExpiresAt: row.ExpiresAt,
		}
		items = append(items, item)
	}
	return items, nil
}

// DiamondLedgerRow 结构体：Diamond流水Row。
type DiamondLedgerRow struct {
	Source       string    `gorm:"column:source"`
	ID           int64     `gorm:"column:id"`
	Title        string    `gorm:"column:title"`
	Delta        int64     `gorm:"column:delta"`
	BalanceAfter int64     `gorm:"column:balance_after"`
	BizType      string    `gorm:"column:biz_type"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

// DiamondLedger：Diamond流水。
func (s gormStore) DiamondLedger(ctx context.Context, userID int64, limit int) ([]DiamondLedgerRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []DiamondLedgerRow
	err := s.db.WithContext(ctx).Raw(`SELECT * FROM (
 SELECT id,title,delta,balance_after,biz_type,created_at,'legacy' AS source FROM ugb_diamond_ledger WHERE user_id=?
 UNION ALL
 SELECT id,CASE biz_type WHEN 'RECHARGE' THEN 'U币充值' WHEN 'REGISTER_BONUS' THEN '新人礼包' WHEN 'GIFT_SEND' THEN '赠送礼物' WHEN 'GIFT_RECEIVE' THEN '收到礼物' WHEN 'VIP_PURCHASE' THEN '开通会员' WHEN 'MALL_BUY' THEN '商城购买' WHEN 'DRESS_BUY' THEN '装扮购买' WHEN 'SIGNIN' THEN '每日签到' ELSE 'U币变动' END AS title,delta,balance_after,biz_type,created_at,'asset' AS source FROM ugb_asset_ledger WHERE user_id=? AND currency='DIAMOND'
 ) history ORDER BY created_at DESC,source DESC,id DESC LIMIT ?`, userID, userID, limit).Scan(&rows).Error
	return rows, err
}

// DiamondLedgerItem 结构体：Diamond流水道具。
type DiamondLedgerItem struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Delta        int64     `json:"delta"`
	BalanceAfter int64     `json:"balanceAfter"`
	BizType      string    `json:"bizType"`
	CreatedAt    time.Time `json:"createdAt"`
}

// DiamondLedger：Diamond流水。
func (s *Service) DiamondLedger(ctx context.Context, userID int64) ([]DiamondLedgerItem, error) {
	return ledgerItems(s.store.DiamondLedger(ctx, userID, 50))
}

// ledgerID：流水ID。
func ledgerID(row DiamondLedgerRow) string {
	if row.Source == "asset" {
		return "asset-" + strconv.FormatInt(row.ID, 10)
	}
	return strconv.FormatInt(row.ID, 10)
}

// ledgerItems：流水道具。
func ledgerItems(rows []DiamondLedgerRow, err error) ([]DiamondLedgerItem, error) {
	if err != nil {
		return nil, err
	}
	out := make([]DiamondLedgerItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, DiamondLedgerItem{
			ID:           ledgerID(row),
			Title:        row.Title,
			Delta:        row.Delta,
			BalanceAfter: row.BalanceAfter,
			BizType:      row.BizType,
			CreatedAt:    row.CreatedAt,
		})
	}
	return out, nil
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/mine、/api/ugb/users。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/mine")
	group.Use(authMiddleware)
	group.GET("/gift-wall", h.giftWall)
	// 他人主页礼物图鉴：与 mine/gift-wall 同聚合规则，按目标 userId 查询。
	users := router.Group("/api/ugb/users")
	users.Use(authMiddleware)
	users.GET("/:id/gift-wall", h.giftWallOfUser)
	group.GET("/recharge/packages", h.packages)
	group.GET("/recharge/orders", h.orders)
	group.GET("/items", h.backpack)
	group.GET("/dress/catalog", h.dressCatalog)
	group.POST("/dress/buy", h.buyDress)
	group.POST("/items/:id/wear", h.toggleWear)
	group.GET("/diamond-ledger", h.diamondLedger)
	group.GET("/u-ledger", h.diamondLedger) // 别名：U币流水
	// Password changes are registered by auth.Register and share its verification/session transaction.
}

// identity：identity（见实现）。
func (h handler) identity(c *gin.Context) (int64, bool) {
	id, ok := h.currentUser(c)
	return id, ok && id > 0
}

// giftWall：礼物Wall。
func (h handler) giftWall(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	side := strings.TrimSpace(c.Query("side"))
	if side == "" {
		side = "received"
	}
	if side != "received" && side != "sent" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "side 参数不合法")
		return
	}
	atlas, err := h.service.GiftWallAtlas(c.Request.Context(), userID, side)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, atlas)
}

// giftWallOfUser：礼物WallOf用户。
func (h handler) giftWallOfUser(c *gin.Context) {
	viewerID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	raw := strings.TrimSpace(c.Param("id"))
	userID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || userID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "用户不存在")
		return
	}
	side := strings.TrimSpace(c.Query("side"))
	if side == "" {
		side = "received"
	}
	if side == "sent" && viewerID != userID {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "仅本人可查看送出图鉴")
		return
	}
	if side != "received" && side != "sent" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "side 参数不合法")
		return
	}
	atlas, err := h.service.GiftWallAtlas(c.Request.Context(), userID, side)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, atlas)
}

// packages：套餐包。
func (h handler) packages(c *gin.Context) {
	if _, ok := h.identity(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Packages(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// backpack：backpack（见实现）。
func (h handler) backpack(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Backpack(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// dressCatalog：装扮目录。
func (h handler) dressCatalog(c *gin.Context) {
	if _, ok := h.identity(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.DressCatalog(c.Request.Context(), c.Query("type"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// buyDress：buy装扮。
func (h handler) buyDress(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body BuyDressRequest
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求参数不合法")
		return
	}
	result, err := h.service.BuyDress(c.Request.Context(), userID, body)
	if err != nil {
		var de *dressError
		if errors.As(err, &de) {
			response.Error(c, de.status, de.code, de.message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, result)
}

// toggleWear：toggleWear（见实现）。
func (h handler) toggleWear(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	itemID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || itemID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "装扮 ID 不合法")
		return
	}
	worn, err := h.service.ToggleWear(c.Request.Context(), userID, itemID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"worn": worn})
}

// orders：订单。
func (h handler) orders(c *gin.Context) {
	userID, ok := h.identity(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Orders(c.Request.Context(), userID, 20)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// diamondLedger：diamond流水。
func (h handler) diamondLedger(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.DiamondLedger(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}
