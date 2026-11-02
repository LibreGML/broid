// Package mall owns 周边商家: catalog, diamond/silver buy, orders, address.
package mall

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/server"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

const (
	payDiamond = "DIAMOND" // 库内枚举；对外语义为 U币
	statusPaid = "PAID"
)

// ProductItem is one catalog card for the client.
type ProductItem struct {
	ID           string `json:"id"`
	SKU          string `json:"sku"`
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle"`
	IconURL      string `json:"iconUrl"`
	PriceU       int64  `json:"priceU"`
	PriceDiamond int64  `json:"priceDiamond"` // 同 priceU
	Sold         int    `json:"sold"`
	Stock        int    `json:"stock"`
}

// BuyRequest purchases one product with U币.
type BuyRequest struct {
	RequestID string `json:"requestId,omitempty"`
	ProductID string `json:"productId"`
	PayWith   string `json:"payWith"` // diamond | u（仅 U币）
}

// BuyResult is the post-purchase snapshot.
type BuyResult struct {
	OrderID        string `json:"orderId"`
	OrderNo        string `json:"orderNo"`
	ProductID      string `json:"productId"`
	Title          string `json:"title"`
	PayCurrency    string `json:"payCurrency"`
	Amount         int64  `json:"amount"`
	BalanceU       int64  `json:"balanceU"`
	BalanceDiamond int64  `json:"balanceDiamond"`
}

// OrderItem is one row in「我的订单」.
type OrderItem struct {
	ID             string `json:"id"`
	OrderNo        string `json:"orderNo"`
	ProductID      string `json:"productId"`
	Title          string `json:"title"`
	IconURL        string `json:"iconUrl"`
	PayCurrency    string `json:"payCurrency"`
	Amount         int64  `json:"amount"`
	Status         string `json:"status"`
	ReceiverName   string `json:"receiverName"`
	ReceiverPhone  string `json:"receiverPhone"`
	ReceiverRegion string `json:"receiverRegion"`
	ReceiverDetail string `json:"receiverDetail"`
	CreatedAt      string `json:"createdAt"`
}

// Address is the default shipping address.
type Address struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Region string `json:"region"`
	Detail string `json:"detail"`
}

type serviceError struct {
	status  int
	code    string
	message string
}

func (e *serviceError) Error() string { return e.message }

var (
	errProductNotFound = &serviceError{http.StatusNotFound, "MALL_PRODUCT_NOT_FOUND", "商品不存在或已下架"}
	errProductSoldOut  = &serviceError{http.StatusConflict, "MALL_SOLD_OUT", "库存不足"}
	errPayMethod       = &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请使用 U币 支付"}
	errBalanceShort    = &serviceError{http.StatusPaymentRequired, "BALANCE_SHORT", "U币余额不足"}
	errAddressInvalid  = &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请完善收货地址"}
)

// Store is the mall persistence seam.
type Store interface {
	Transact(ctx context.Context, fn func(Store) error) error
	ListProducts(ctx context.Context, shopID int64) ([]ugb.MallProduct, error)
	FindProductForUpdate(ctx context.Context, id int64) (*ugb.MallProduct, error)
	BumpSold(ctx context.Context, id int64) error
	EnsureWallet(ctx context.Context, userID int64) error
	DeductDiamond(ctx context.Context, userID, amount int64) (bool, error)
	WalletBalance(ctx context.Context, userID int64) (diamond int64, err error)
	WriteDiamondLedger(ctx context.Context, userID, delta, balance int64, title string) error
	InsertOrder(ctx context.Context, order *ugb.MallOrder) error
	ListOrders(ctx context.Context, userID int64, limit int) ([]ugb.MallOrder, error)
	ProductIcon(ctx context.Context, productID int64) (string, error)
	GetAddress(ctx context.Context, userID int64) (*ugb.MallAddress, error)
	UpsertAddress(ctx context.Context, addr *ugb.MallAddress) error
	ListHubShops(ctx context.Context) ([]ugb.MallShop, error)
	FindShopByID(ctx context.Context, id int64) (*ugb.MallShop, error)
	FindShopByCode(ctx context.Context, code string) (*ugb.MallShop, error)
	UpdateShopFields(ctx context.Context, id int64, fields map[string]any) error
	SoftDeleteDemoShops(ctx context.Context) (int64, error)
	InsertMerchantApply(ctx context.Context, row *ugb.MallMerchantApply) error
}

type gormStore struct{ db *gorm.DB }

// New builds the mall store.
func New(db *gorm.DB) Store { return gormStore{db: db} }

func (s gormStore) Transact(ctx context.Context, fn func(Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

func (s gormStore) ListProducts(ctx context.Context, shopID int64) ([]ugb.MallProduct, error) {
	var rows []ugb.MallProduct
	q := s.db.WithContext(ctx).Where("status = ?", "ACTIVE")
	if shopID > 0 {
		q = q.Where("shop_id = ?", shopID)
	}
	err := q.Order("sort_order ASC, id ASC").Find(&rows).Error
	return rows, err
}

func (s gormStore) ListHubShops(ctx context.Context) ([]ugb.MallShop, error) {
	var rows []ugb.MallShop
	err := s.db.WithContext(ctx).
		Where("status = ? AND deleted_at IS NULL", shopStatusON).
		Order("sort_order ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (s gormStore) FindShopByID(ctx context.Context, id int64) (*ugb.MallShop, error) {
	var row ugb.MallShop
	err := s.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s gormStore) FindShopByCode(ctx context.Context, code string) (*ugb.MallShop, error) {
	var row ugb.MallShop
	err := s.db.WithContext(ctx).Where("shop_code = ?", code).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s gormStore) UpdateShopFields(ctx context.Context, id int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	fields["updated_at"] = time.Now()
	return s.db.WithContext(ctx).Model(&ugb.MallShop{}).Where("id = ?", id).Updates(fields).Error
}

func (s gormStore) SoftDeleteDemoShops(ctx context.Context) (int64, error) {
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_mall_shop SET deleted_at = NOW(3), status = 'OFF', updated_at = NOW(3)
		 WHERE kind = ? AND deleted_at IS NULL`, kindDemo,
	)
	return res.RowsAffected, res.Error
}

func (s gormStore) InsertMerchantApply(ctx context.Context, row *ugb.MallMerchantApply) error {
	return s.db.WithContext(ctx).Create(row).Error
}

func (s gormStore) FindProductForUpdate(ctx context.Context, id int64) (*ugb.MallProduct, error) {
	var row ugb.MallProduct
	err := s.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = ?", id, "ACTIVE").
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s gormStore) BumpSold(ctx context.Context, id int64) error {
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_mall_product SET sold = sold + 1, stock = GREATEST(stock - 1, 0), updated_at = NOW(3)
		 WHERE id = ? AND stock > 0`, id,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return errProductSoldOut
	}
	return nil
}

func (s gormStore) EnsureWallet(ctx context.Context, userID int64) error {
	return ugb.EnsureWallet(ctx, s.db, userID)
}

func (s gormStore) DeductDiamond(ctx context.Context, userID, amount int64) (bool, error) {
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET balance_diamond = balance_diamond - ?, updated_at = NOW(3)
		 WHERE user_id = ? AND balance_diamond >= ?`,
		amount, userID, amount,
	)
	return res.RowsAffected == 1, res.Error
}

func (s gormStore) WalletBalance(ctx context.Context, userID int64) (int64, error) {
	var diamond int64
	err := s.db.WithContext(ctx).
		Table("ugb_wallet").
		Select("balance_diamond").
		Where("user_id = ?", userID).
		Scan(&diamond).Error
	return diamond, err
}

func (s gormStore) WriteDiamondLedger(ctx context.Context, userID, delta, balance int64, title string) error {
	if active, err := securityops.AssetsEnabled(s.db.WithContext(ctx)); err != nil {
		return err
	} else if active {
		return nil
	}
	return s.db.WithContext(ctx).Exec(
		`INSERT INTO ugb_diamond_ledger (user_id, title, delta, balance_after, biz_type) VALUES (?, ?, ?, ?, ?)`,
		userID, title, delta, balance, "MALL_BUY",
	).Error
}

func (s gormStore) InsertOrder(ctx context.Context, order *ugb.MallOrder) error {
	return s.db.WithContext(ctx).Create(order).Error
}

func (s gormStore) ListOrders(ctx context.Context, userID int64, limit int) ([]ugb.MallOrder, error) {
	if limit <= 0 || limit > 50 {
		limit = 30
	}
	var rows []ugb.MallOrder
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (s gormStore) ProductIcon(ctx context.Context, productID int64) (string, error) {
	var icon string
	err := s.db.WithContext(ctx).Raw(`SELECT icon_url FROM ugb_mall_product WHERE id = ?`, productID).Scan(&icon).Error
	return icon, err
}

func (s gormStore) GetAddress(ctx context.Context, userID int64) (*ugb.MallAddress, error) {
	var row ugb.MallAddress
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s gormStore) UpsertAddress(ctx context.Context, addr *ugb.MallAddress) error {
	addr.UpdatedAt = time.Now().UTC()
	return s.db.WithContext(ctx).Save(addr).Error
}

// Service carries mall business logic.
type Service struct {
	store      Store
	notices    *notice.Publisher
	adminToken string
}

// SetNotices attaches personal inbox fan-out (optional).
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// SetAdminToken gates POST /admin/demos/clear via X-Ugb-Mall-Admin.
func (s *Service) SetAdminToken(token string) { s.adminToken = strings.TrimSpace(token) }

// NewService wires the mall service.
func NewService(store Store) *Service { return &Service{store: store} }

// Catalog returns active products for the official WALLET shop only.
func (s *Service) Catalog(ctx context.Context) ([]ProductItem, error) {
	officialID, err := s.OfficialShopID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListProducts(ctx, officialID)
	if err != nil {
		return nil, err
	}
	out := make([]ProductItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, ProductItem{
			ID:           strconv.FormatInt(r.ID, 10),
			SKU:          r.SKU,
			Title:        r.Title,
			Subtitle:     r.Subtitle,
			IconURL:      r.IconURL,
			PriceU:       r.PriceDiamond,
			PriceDiamond: r.PriceDiamond,
			Sold:         r.Sold,
			Stock:        r.Stock,
		})
	}
	return out, nil
}

// Buy deducts U币 and creates a PAID order (official WALLET shop only).
func (s *Service) Buy(ctx context.Context, userID int64, req BuyRequest) (BuyResult, error) {
	rawID := req.RequestID
	requestID, idErr := securityops.RequireRequestID(rawID)
	if idErr != nil {
		return BuyResult{}, &serviceError{status: 400, code: "VALIDATION_FAILED", message: "请求标识不能为空"}
	}

	productID, err := strconv.ParseInt(strings.TrimSpace(req.ProductID), 10, 64)
	if err != nil || productID <= 0 {
		return BuyResult{}, errProductNotFound
	}
	payWith := strings.ToUpper(strings.TrimSpace(req.PayWith))
	if payWith == "" || payWith == "U" || payWith == "UCOIN" {
		payWith = payDiamond
	}
	if payWith != payDiamond {
		return BuyResult{}, errPayMethod
	}
	officialID, err := s.OfficialShopID(ctx)
	if err != nil {
		return BuyResult{}, err
	}
	if officialID <= 0 {
		return BuyResult{}, errProductNotFound
	}
	var result BuyResult
	err = s.store.Transact(ctx, func(store Store) error {
		settle := func(operationID int64) (BuyResult, error) {
			err := func() error {
				if err := store.EnsureWallet(ctx, userID); err != nil {
					return err
				}
				product, err := store.FindProductForUpdate(ctx, productID)
				if err != nil {
					return err
				}
				if product == nil {
					return errProductNotFound
				}
				if product.ShopID != officialID {
					return errProductNotFound
				}
				if product.Stock <= 0 {
					return errProductSoldOut
				}
				amount := product.PriceDiamond
				if amount <= 0 {
					return errProductNotFound
				}
				gs, isGorm := store.(gormStore)
				var diamond int64
				if isGorm {
					spend, derr := walletpkg.Spend(ctx, gs.db, userID, amount, walletpkg.DayKey(time.Now()), "MALL_BUY", requestID, &operationID)
					if errors.Is(derr, walletpkg.ErrInsufficient) {
						return errBalanceShort
					}
					if derr != nil {
						return derr
					}
					diamond = spend.TotalAfter()
				} else {
					ok, derr := store.DeductDiamond(ctx, userID, amount)
					if derr != nil {
						return derr
					}
					if !ok {
						return errBalanceShort
					}
					var err error
					diamond, err = store.WalletBalance(ctx, userID)
					if err != nil {
						return err
					}
					if err := store.WriteDiamondLedger(ctx, userID, -amount, diamond, "周边商家·"+product.Title); err != nil {
						return err
					}
				}
				if err := store.BumpSold(ctx, product.ID); err != nil {
					return err
				}
				addr, _ := store.GetAddress(ctx, userID)
				now := time.Now().UTC()
				order := &ugb.MallOrder{
					OrderNo:      newOrderNo(),
					UserID:       userID,
					ShopID:       officialID,
					ProductID:    product.ID,
					ProductTitle: product.Title,
					PayCurrency:  payWith,
					PayChannel:   collectWallet,
					Amount:       amount,
					Status:       statusPaid,
					CreatedAt:    now,
					UpdatedAt:    now,
				}
				if addr != nil {
					order.ReceiverName = addr.Name
					order.ReceiverPhone = addr.Phone
					order.ReceiverRegion = addr.Region
					order.ReceiverDetail = addr.Detail
				}
				if err := store.InsertOrder(ctx, order); err != nil {
					return err
				}
				result = BuyResult{
					OrderID:        strconv.FormatInt(order.ID, 10),
					OrderNo:        order.OrderNo,
					ProductID:      strconv.FormatInt(product.ID, 10),
					Title:          product.Title,
					PayCurrency:    payWith,
					Amount:         amount,
					BalanceU:       diamond,
					BalanceDiamond: diamond,
				}
				return nil
			}()
			return result, err
		}
		var operationErr error
		if gs, ok := store.(gormStore); ok {
			result, operationErr = securityops.Execute(gs.db.WithContext(ctx), userID, "BUY", requestID, req, settle)
		} else {
			result, operationErr = settle(0)
		}
		if errors.Is(operationErr, securityops.ErrConflict) {
			return &serviceError{status: 409, code: "IDEMPOTENCY_CONFLICT", message: "请求标识已用于其它操作"}
		}
		return operationErr
	})
	if err != nil {
		return BuyResult{}, err
	}
	if s.notices != nil {
		s.notices.Notify(ctx, notice.Event{
			UserID: userID, Category: ugb.CategoryAsset, EventType: ugb.EventMallOrder,
			Title: "商城订单", Content: fmt.Sprintf("已购买「%s」", result.Title),
			RefType: "mall", RefID: result.OrderID,
		})
	}
	return result, nil
}

// Orders lists the caller's recent mall orders.
func (s *Service) Orders(ctx context.Context, userID int64) ([]OrderItem, error) {
	rows, err := s.store.ListOrders(ctx, userID, 30)
	if err != nil {
		return nil, err
	}
	out := make([]OrderItem, 0, len(rows))
	for _, r := range rows {
		icon, _ := s.store.ProductIcon(ctx, r.ProductID)
		out = append(out, OrderItem{
			ID:             strconv.FormatInt(r.ID, 10),
			OrderNo:        r.OrderNo,
			ProductID:      strconv.FormatInt(r.ProductID, 10),
			Title:          r.ProductTitle,
			IconURL:        icon,
			PayCurrency:    r.PayCurrency,
			Amount:         r.Amount,
			Status:         r.Status,
			ReceiverName:   r.ReceiverName,
			ReceiverPhone:  r.ReceiverPhone,
			ReceiverRegion: r.ReceiverRegion,
			ReceiverDetail: r.ReceiverDetail,
			CreatedAt:      r.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return out, nil
}

// GetAddress returns the saved shipping address (may be empty).
func (s *Service) GetAddress(ctx context.Context, userID int64) (Address, error) {
	row, err := s.store.GetAddress(ctx, userID)
	if err != nil {
		return Address{}, err
	}
	if row == nil {
		return Address{}, nil
	}
	return Address{Name: row.Name, Phone: row.Phone, Region: row.Region, Detail: row.Detail}, nil
}

// SaveAddress upserts the default shipping address.
func (s *Service) SaveAddress(ctx context.Context, userID int64, addr Address) (Address, error) {
	name := strings.TrimSpace(addr.Name)
	phone := strings.TrimSpace(addr.Phone)
	region := strings.TrimSpace(addr.Region)
	detail := strings.TrimSpace(addr.Detail)
	if name == "" || phone == "" || detail == "" {
		return Address{}, errAddressInvalid
	}
	if err := s.store.UpsertAddress(ctx, &ugb.MallAddress{
		UserID: userID,
		Name:   name,
		Phone:  phone,
		Region: region,
		Detail: detail,
	}); err != nil {
		return Address{}, err
	}
	return Address{Name: name, Phone: phone, Region: region, Detail: detail}, nil
}

func newOrderNo() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("M%s%s", time.Now().UTC().Format("20060102150405"), hex.EncodeToString(b[:]))
}

type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register mounts /api/ugb/mall routes.
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/mall")
	group.Use(authMiddleware)
	group.GET("/hub", h.hub)
	group.GET("/shops/:id", h.shopDetail)
	group.POST("/apply", h.apply)
	group.GET("/catalog", h.catalog)
	group.POST("/buy", h.buy)
	group.GET("/orders", h.orders)
	group.GET("/address", h.getAddress)
	group.PUT("/address", h.saveAddress)
	group.POST("/platform/orders", h.platformPayCreate)

	// 运营接口：仅 X-Ugb-Mall-Admin，不要求用户 JWT（便于服务端/脚本直接改封面等）
	admin := router.Group("/api/ugb/mall/admin")
	admin.Use(server.NewIPRateLimit(60, time.Minute).Middleware("/api/ugb/mall/admin"))
	admin.POST("/demos/clear", h.clearDemos)
	admin.PATCH("/shops/:id", h.adminPatchShop)
}

func (h handler) catalog(c *gin.Context) {
	if _, ok := h.currentUser(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Catalog(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

func (h handler) buy(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body BuyRequest
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	result, err := h.service.Buy(c.Request.Context(), userID, body)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

func (h handler) orders(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	items, err := h.service.Orders(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

func (h handler) getAddress(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	addr, err := h.service.GetAddress(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, addr)
}

func (h handler) saveAddress(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body Address
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	addr, err := h.service.SaveAddress(c.Request.Context(), userID, body)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, addr)
}

func writeServiceError(c *gin.Context, err error) {
	var se *serviceError
	if errors.As(err, &se) {
		response.Error(c, se.status, se.code, se.message)
		return
	}
	response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
}
