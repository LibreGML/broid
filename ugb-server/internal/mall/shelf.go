package mall

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/mall/shelf.go — 本文件职责：shelf（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/shelf.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable MyApplies MyApply Product ProductDetail Shelf ShelfResponse AUTH_UNAUTHORIZED VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: AUTH_UNAUTHORIZED VALIDATION_FAILED
// ShelfResponse is GET /shops/:id/products — UGB 商城与商家店内货架共用。
// ShelfResponse 结构体：ShelfResponse（见实现）。
type ShelfResponse struct {
	Shop ShopDescriptor `json:"shop"`
	// PaidOnly=true：仅充值 U币可付（周边商家实物）；false：福利优先 + 充值。
	PaidOnly bool          `json:"paidOnly"`
	PayHint  string        `json:"payHint"`
	Items    []ProductItem `json:"items"`
}

// ProductDetail 结构体：商品Detail。
type ProductDetail struct {
	ProductItem
	ShopName string `json:"shopName"`
	ShopKind string `json:"shopKind"`
	PaidOnly bool   `json:"paidOnly"`
	PayHint  string `json:"payHint"`
}

// payHint：payHint（见实现）。
func payHint(paidOnly bool) string {
	if paidOnly {
		return "仅可使用充值 U币，福利 U币不可用于周边商家实物"
	}
	return "优先使用福利 U币（每日限额），不足部分扣充值 U币"
}

// findShop：find店铺。
func (s *Service) findShop(ctx context.Context, idOrCode string) (*ugb.MallShop, error) {
	idOrCode = strings.TrimSpace(idOrCode)
	if id, err := strconv.ParseInt(idOrCode, 10, 64); err == nil && id > 0 {
		return s.store.FindShopByID(ctx, id)
	}
	return s.store.FindShopByCode(ctx, idOrCode)
}

// Shelf：Shelf（见实现）。
func (s *Service) Shelf(ctx context.Context, idOrCode string) (ShelfResponse, error) {
	shop, err := s.findShop(ctx, idOrCode)
	if err != nil {
		return ShelfResponse{}, err
	}
	if !shopBuyable(shop) {
		return ShelfResponse{}, &serviceError{http.StatusNotFound, "SHOP_NOT_FOUND", "店铺不存在或暂未营业"}
	}
	rows, err := s.store.ListProducts(ctx, shop.ID)
	if err != nil {
		return ShelfResponse{}, err
	}
	items := make([]ProductItem, 0, len(rows))
	for i := range rows {
		items = append(items, toProductItem(&rows[i], false))
	}
	paidOnly := shopPaidOnly(shop)
	return ShelfResponse{Shop: toDescriptor(shop), PaidOnly: paidOnly, PayHint: payHint(paidOnly), Items: items}, nil
}

// Product：商品。
func (s *Service) Product(ctx context.Context, productID int64) (ProductDetail, error) {
	db, err := s.requireDB()
	if err != nil {
		return ProductDetail{}, err
	}
	var row ugb.MallProduct
	err = db.WithContext(ctx).Where("id = ? AND status = ?", productID, "ACTIVE").Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ProductDetail{}, errProductNotFound
	}
	if err != nil {
		return ProductDetail{}, err
	}
	shop, err := s.store.FindShopByID(ctx, row.ShopID)
	if err != nil {
		return ProductDetail{}, err
	}
	if !shopBuyable(shop) {
		return ProductDetail{}, errProductNotFound
	}
	paidOnly := shopPaidOnly(shop)
	return ProductDetail{
		ProductItem: toProductItem(&row, true),
		ShopName:    shop.Name,
		ShopKind:    shop.Kind,
		PaidOnly:    paidOnly,
		PayHint:     payHint(paidOnly),
	}, nil
}

// MyApply is one row of「我的入驻申请」.
// MyApply 结构体：My应用。
type MyApply struct {
	ID           string `json:"id"`
	BrandName    string `json:"brandName"`
	Category     string `json:"category"`
	Status       string `json:"status"`
	StatusLabel  string `json:"statusLabel"`
	RejectReason string `json:"rejectReason"`
	ShopID       string `json:"shopId,omitempty"`
	CreatedAt    string `json:"createdAt"`
	ReviewedAt   string `json:"reviewedAt,omitempty"`
}

// MyApplies：MyApplies（见实现）。
func (s *Service) MyApplies(ctx context.Context, userID int64) ([]MyApply, error) {
	db, err := s.requireDB()
	if err != nil {
		return nil, err
	}
	var rows []ugb.MallMerchantApply
	if err := db.WithContext(ctx).Where("user_id = ?", userID).Order("id DESC").Limit(20).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]MyApply, 0, len(rows))
	for _, r := range rows {
		item := MyApply{
			ID: strconv.FormatInt(r.ID, 10), BrandName: r.BrandName, Category: r.Category,
			Status: r.Status, StatusLabel: applyStatusLabel(r.Status), RejectReason: r.RejectReason,
			CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339Nano),
		}
		if r.ShopID != nil {
			item.ShopID = strconv.FormatInt(*r.ShopID, 10)
		}
		if r.ReviewedAt != nil {
			item.ReviewedAt = r.ReviewedAt.UTC().Format(time.RFC3339Nano)
		}
		out = append(out, item)
	}
	return out, nil
}


// ---------- handlers ----------
// uid：uid（见实现）。
func (h handler) uid(c *gin.Context) (int64, bool) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
	}
	return userID, ok
}

// pathID：pathID（见实现）。
func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "ID 不合法")
		return 0, false
	}
	return id, true
}

// shopProducts：店铺商品。
func (h handler) shopProducts(c *gin.Context) {
	if _, ok := h.uid(c); !ok {
		return
	}
	data, err := h.service.Shelf(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}

// productDetail：商品Detail。
func (h handler) productDetail(c *gin.Context) {
	if _, ok := h.uid(c); !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	data, err := h.service.Product(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}

// orderDetail：订单Detail。
func (h handler) orderDetail(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	data, err := h.service.OrderDetail(c.Request.Context(), userID, id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}

// myApplies：myApplies（见实现）。
func (h handler) myApplies(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	items, err := h.service.MyApplies(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// listAddresses：列出地址。
func (h handler) listAddresses(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	items, err := h.service.ListAddresses(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// createAddress：创建地址。
func (h handler) createAddress(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	var body Address
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	data, err := h.service.CreateAddress(c.Request.Context(), userID, body)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}

// updateAddress：更新地址。
func (h handler) updateAddress(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var body Address
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	data, err := h.service.UpdateAddress(c.Request.Context(), userID, id, body)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}

// deleteAddress：删除地址。
func (h handler) deleteAddress(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.service.DeleteAddress(c.Request.Context(), userID, id); err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"ok": true})
}

// defaultAddress：default地址。
func (h handler) defaultAddress(c *gin.Context) {
	userID, ok := h.uid(c)
	if !ok {
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	data, err := h.service.SetDefaultAddress(c.Request.Context(), userID, id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}
