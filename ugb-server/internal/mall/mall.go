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

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/server"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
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
	SoldOut      bool   `json:"soldOut"`
	ShopID       string `json:"shopId"`
	Description  string `json:"description,omitempty"`
}

// BuyRequest purchases a product with U币. 金额由服务端按 productId × qty 计价，客户端不传金额。
type BuyRequest struct {
	RequestID string `json:"requestId,omitempty"`
	ProductID string `json:"productId"`
	PayWith   string `json:"payWith"` // diamond | u（仅 U币）
	Qty       int    `json:"qty,omitempty"`
	AddressID string `json:"addressId,omitempty"`
}

// BuyResult is the post-purchase snapshot.
type BuyResult struct {
	OrderID        string `json:"orderId"`
	OrderNo        string `json:"orderNo"`
	ProductID      string `json:"productId"`
	Title          string `json:"title"`
	Qty            int    `json:"qty"`
	PayCurrency    string `json:"payCurrency"`
	Amount         int64  `json:"amount"`
	WelfareDebit   int64  `json:"welfareDebit"`
	PaidDebit      int64  `json:"paidDebit"`
	ShopID         string `json:"shopId"`
	ShopName       string `json:"shopName"`
	ShopKind       string `json:"shopKind"`
	Status         string `json:"status"`
	StatusLabel    string `json:"statusLabel"`
	BalanceU       int64  `json:"balanceU"`
	BalanceDiamond int64  `json:"balanceDiamond"`
	BalanceWelfare int64  `json:"balanceWelfare"`
	BalancePaid    int64  `json:"balancePaid"`
	Replayed       bool   `json:"replayed"`
}

// OrderItem is one row in「我的订单」.
type OrderItem struct {
	ID             string `json:"id"`
	OrderNo        string `json:"orderNo"`
	ProductID      string `json:"productId"`
	Title          string `json:"title"`
	IconURL        string `json:"iconUrl"`
	Qty            int    `json:"qty"`
	PayCurrency    string `json:"payCurrency"`
	Amount         int64  `json:"amount"`
	WelfareDebit   int64  `json:"welfareDebit"`
	PaidDebit      int64  `json:"paidDebit"`
	Status         string `json:"status"`
	StatusLabel    string `json:"statusLabel"`
	ShopID         string `json:"shopId"`
	ShopName       string `json:"shopName"`
	ShopKind       string `json:"shopKind"`
	IsOfficial     bool   `json:"isOfficial"`
	ReceiverName   string `json:"receiverName"`
	ReceiverPhone  string `json:"receiverPhone"`
	ReceiverRegion string `json:"receiverRegion"`
	ReceiverDetail string `json:"receiverDetail"`
	RefundReason   string `json:"refundReason,omitempty"`
	ShippedAt      string `json:"shippedAt,omitempty"`
	RefundedAt     string `json:"refundedAt,omitempty"`
	CreatedAt      string `json:"createdAt"`
}

// Address is a shipping address (legacy single-address API ignores ID/IsDefault).
type Address struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Region    string `json:"region"`
	Detail    string `json:"detail"`
	IsDefault bool   `json:"isDefault"`
}

type serviceError struct {
	status  int
	code    string
	message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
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
	ListHubShops(ctx context.Context) ([]ugb.MallShop, error)
	FindShopByID(ctx context.Context, id int64) (*ugb.MallShop, error)
	FindShopByCode(ctx context.Context, code string) (*ugb.MallShop, error)
	UpdateShopFields(ctx context.Context, id int64, fields map[string]any) error
	SoftDeleteDemoShops(ctx context.Context) (int64, error)
	InsertMerchantApply(ctx context.Context, row *ugb.MallMerchantApply) error
}

type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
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

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store      Store
	db         *gorm.DB
	notices    *notice.Publisher
	adminToken string
	fenPerU    int64
	defaultBps int
}

// SetNotices attaches personal inbox fan-out (optional).
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// SetAdminToken gates POST /admin/demos/clear via X-Ugb-Mall-Admin.
func (s *Service) SetAdminToken(token string) { s.adminToken = strings.TrimSpace(token) }

// SetSettlement configures U币→分 rate (UGB_MALL_FEN_PER_U) and default commission for new merchant shops
// (UGB_MALL_DEFAULT_COMMISSION_BPS). Non-positive fenPerU keeps the default.
func (s *Service) SetSettlement(fenPerU int64, defaultBps int) {
	if fenPerU > 0 {
		s.fenPerU = fenPerU
	}
	s.defaultBps = clampBps(defaultBps)
}

// FenPerU exposes the active rate (admin summary).
func (s *Service) FenPerU() int64 { return s.fenPerU }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service {
	svc := &Service{store: store, fenPerU: DefaultFenPerU}
	if gs, ok := store.(gormStore); ok {
		svc.db = gs.db
	}
	return svc
}

// Catalog returns active products for the official UGB 商城 (legacy H5 / old clients).
func (s *Service) Catalog(ctx context.Context) ([]ProductItem, error) {
	officialID, err := s.OfficialShopID(ctx)
	if err != nil {
		return nil, err
	}
	if officialID <= 0 {
		return []ProductItem{}, nil
	}
	rows, err := s.store.ListProducts(ctx, officialID)
	if err != nil {
		return nil, err
	}
	out := make([]ProductItem, 0, len(rows))
	for i := range rows {
		out = append(out, toProductItem(&rows[i], false))
	}
	return out, nil
}

func toProductItem(r *ugb.MallProduct, withDesc bool) ProductItem {
	item := ProductItem{
		ID:           strconv.FormatInt(r.ID, 10),
		SKU:          r.SKU,
		Title:        r.Title,
		Subtitle:     r.Subtitle,
		IconURL:      r.IconURL,
		PriceU:       r.PriceDiamond,
		PriceDiamond: r.PriceDiamond,
		Sold:         r.Sold,
		Stock:        r.Stock,
		SoldOut:      r.Stock <= 0,
		ShopID:       strconv.FormatInt(r.ShopID, 10),
	}
	if withDesc {
		item.Description = r.Description
	}
	return item
}

func newOrderNo() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("M%s%s", time.Now().UTC().Format("20060102150405"), hex.EncodeToString(b[:]))
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/mall、/api/ugb/mall/admin。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/mall")
	group.Use(authMiddleware)
	group.GET("/hub", h.hub)
	group.GET("/shops/:id", h.shopDetail)
	group.POST("/apply", h.apply)
	group.GET("/apply/mine", h.myApplies)
	group.GET("/shops/:id/products", h.shopProducts)
	group.GET("/products/:id", h.productDetail)
	group.GET("/catalog", h.catalog)
	group.POST("/buy", h.buy)
	group.GET("/orders", h.orders)
	group.GET("/orders/:id", h.orderDetail)
	group.GET("/address", h.getAddress)
	group.PUT("/address", h.saveAddress)
	group.GET("/addresses", h.listAddresses)
	group.POST("/addresses", h.createAddress)
	group.PUT("/addresses/:id", h.updateAddress)
	group.DELETE("/addresses/:id", h.deleteAddress)
	group.POST("/addresses/:id/default", h.defaultAddress)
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

// WriteError maps mall business errors to the standard envelope (used by the admin console handlers).
func WriteError(c *gin.Context, err error) { writeServiceError(c, err) }
