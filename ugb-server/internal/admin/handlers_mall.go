package admin

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/mall"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_mall.go — 管理台 HTTP：商城 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_mall.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_ID INVALID_REQUEST
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_ID INVALID_REQUEST
// 周边商家 / UGB 商城运营后台（ADR 0009）。业务与资金逻辑在 mall 包，这里只做鉴权后的参数绑定、查询与审计。
// registerMall：注册商城。
func registerMall(authed *gin.RouterGroup, h *handler) {
	g := authed.Group("/mall")
	g.GET("/applies", requirePerm("read"), h.listMallApplies)
	g.POST("/applies/:id/approve", requirePerm("write"), h.approveMallApply)
	g.POST("/applies/:id/reject", requirePerm("write"), h.rejectMallApply)

	g.GET("/shops", requirePerm("read"), h.listMallShops)
	g.PATCH("/shops/:id", requirePerm("write"), h.patchMallShop)
	g.GET("/merchants", requirePerm("read"), h.listMallMerchants)

	g.GET("/products", requirePerm("read"), h.listMallProducts)
	g.POST("/products", requirePerm("write"), h.createMallProduct)
	g.PATCH("/products/:id", requirePerm("write"), h.patchMallProduct)

	g.GET("/orders", requirePerm("read"), h.listMallOrders)
	g.POST("/orders/:id/ship", requirePerm("write"), h.shipMallOrder)
	// 资金写 #4：商城退款。h.moneyGate("mall-refund:<订单 id>")。
	g.POST("/orders/:id/refund", requirePerm("finance"), h.refundMallOrder)

	g.GET("/payables", requirePerm("read"), h.listMallPayables)
	g.GET("/payables/summary", requirePerm("read"), h.mallPayableSummary)
	// 资金写 #5：商户结算。h.moneyGate("mall-payables-settle:<shopId>")。
	g.POST("/payables/settle", requirePerm("finance"), h.settleMallPayables)
}

// mallSvc：商城Svc。
func (h handler) mallSvc() *mall.Service {
	if h.opts.Mall != nil {
		return h.opts.Mall
	}
	return mall.NewService(mall.New(h.svc.db))
}

// idParam：idParam（见实现）。
func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效 ID")
		return 0, false
	}
	return id, true
}

// queryInt64：queryInt64（见实现）。
func queryInt64(c *gin.Context, key string) int64 {
	v, _ := strconv.ParseInt(strings.TrimSpace(c.Query(key)), 10, 64)
	return v
}

// mallAudit：商城审核。
func (h handler) mallAudit(c *gin.Context, action, target, detail string) {
	_ = AppendAudit(c.Request.Context(), h.svc.db, CurrentAdmin(c), action, target, detail, clientIP(c))
}

// ---------- 入驻申请 ----------

// listMallApplies：列出商城Applies。
func (h handler) listMallApplies(c *gin.Context) {
	limit := parseLimit(c, 100, 500)
	q := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit)
	if st := strings.ToUpper(strings.TrimSpace(c.Query("status"))); st != "" {
		q = q.Where("status = ?", st)
	}
	if uid := queryInt64(c, "userId"); uid > 0 {
		q = q.Where("user_id = ?", uid)
	}
	var rows []ugb.MallMerchantApply
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		items = append(items, gin.H{
			"id": r.ID, "userId": r.UserID,
			"brandName": r.BrandName, "contactName": r.ContactName, "contactPhone": r.ContactPhone,
			"category": r.Category, "city": r.City, "collectPref": r.CollectPref,
			"remark": r.Remark, "status": r.Status, "rejectReason": r.RejectReason,
			"reviewedBy": r.ReviewedBy, "reviewedAt": r.ReviewedAt,
			"merchantId": r.MerchantID, "shopId": r.ShopID,
			"createdAt": r.CreatedAt, "updatedAt": r.UpdatedAt,
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// approveMallApply：通过商城应用。
func (h handler) approveMallApply(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var body mall.ApproveInput
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
			return
		}
	}
	res, err := h.mallSvc().ApproveApply(c.Request.Context(), id, CurrentAdmin(c).Username, body)
	if err != nil {
		mall.WriteError(c, err)
		return
	}
	if !res.Replayed {
		h.mallAudit(c, "MALL_APPLY_APPROVE", fmt.Sprintf("apply:%d", id), fmt.Sprintf("merchant=%d shop=%d", res.MerchantID, res.ShopID))
	}
	response.Data(c, http.StatusOK, res)
}

// rejectMallApply：驳回商城应用。
func (h handler) rejectMallApply(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	if err := h.mallSvc().RejectApply(c.Request.Context(), id, CurrentAdmin(c).Username, body.Reason); err != nil {
		mall.WriteError(c, err)
		return
	}
	h.mallAudit(c, "MALL_APPLY_REJECT", fmt.Sprintf("apply:%d", id), body.Reason)
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// ---------- 店铺 ----------

// listMallShops：列出商城店铺。
func (h handler) listMallShops(c *gin.Context) {
	limit := parseLimit(c, 200, 500)
	// row 结构体：row（见实现）。
	type row struct {
		ID            int64     `json:"id" gorm:"column:id"`
		ShopCode      string    `json:"shopCode" gorm:"column:shop_code"`
		MerchantID    *int64    `json:"merchantId" gorm:"column:merchant_id"`
		Kind          string    `json:"kind" gorm:"column:kind"`
		Name          string    `json:"name" gorm:"column:name"`
		Slogan        string    `json:"slogan" gorm:"column:slogan"`
		LogoURL       string    `json:"logoUrl" gorm:"column:logo_url"`
		CategoryTags  string    `json:"categoryTags" gorm:"column:category_tags"`
		Status        string    `json:"status" gorm:"column:status"`
		SortOrder     int       `json:"sortOrder" gorm:"column:sort_order"`
		CollectMode   string    `json:"collectMode" gorm:"column:collect_mode"`
		CommissionBps int       `json:"commissionBps" gorm:"column:commission_bps"`
		AllowWelfare  bool      `json:"allowWelfare" gorm:"column:allow_welfare"`
		ConnectorType string    `json:"connectorType" gorm:"column:connector_type"`
		ProductCount  int64     `json:"productCount" gorm:"column:product_count"`
		CreatedAt     time.Time `json:"createdAt" gorm:"column:created_at"`
	}
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_shop s").
		Select(`s.id, s.shop_code, s.merchant_id, s.kind, s.name, s.slogan, s.logo_url, s.category_tags, s.status,
			s.sort_order, s.collect_mode, s.commission_bps, s.allow_welfare, s.connector_type, s.created_at,
			(SELECT COUNT(*) FROM ugb_mall_product p WHERE p.shop_id = s.id) AS product_count`).
		Where("s.deleted_at IS NULL").Order("s.sort_order ASC, s.id ASC").Limit(limit)
	if st := strings.ToUpper(strings.TrimSpace(c.Query("status"))); st != "" {
		q = q.Where("s.status = ?", st)
	}
	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		q = q.Where("s.name LIKE ? OR s.shop_code LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// patchMallShop：部分更新商城店铺。
func (h handler) patchMallShop(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var body mall.AdminShopPatch
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	d, err := h.mallSvc().PatchShop(c.Request.Context(), strconv.FormatInt(id, 10), body)
	if err != nil {
		mall.WriteError(c, err)
		return
	}
	var parts []string
	if body.CommissionBps != nil {
		parts = append(parts, fmt.Sprintf("commissionBps=%d", *body.CommissionBps))
	}
	if body.Status != nil {
		parts = append(parts, "status="+*body.Status)
	}
	if body.SortOrder != nil {
		parts = append(parts, fmt.Sprintf("sortOrder=%d", *body.SortOrder))
	}
	h.mallAudit(c, "MALL_SHOP_PATCH", fmt.Sprintf("shop:%d", id), strings.Join(parts, " "))
	response.Data(c, http.StatusOK, d)
}

// ---------- 商品 ----------

// listMallProducts：列出商城商品。
func (h handler) listMallProducts(c *gin.Context) {
	limit := parseLimit(c, 200, 500)
	// row 结构体：row（见实现）。
	type row struct {
		ID          int64     `json:"id" gorm:"column:id"`
		ShopID      int64     `json:"shopId" gorm:"column:shop_id"`
		ShopName    string    `json:"shopName" gorm:"column:shop_name"`
		ShopKind    string    `json:"shopKind" gorm:"column:shop_kind"`
		SKU         string    `json:"sku" gorm:"column:sku"`
		Title       string    `json:"title" gorm:"column:title"`
		Subtitle    string    `json:"subtitle" gorm:"column:subtitle"`
		Description string    `json:"description" gorm:"column:description"`
		IconURL     string    `json:"iconUrl" gorm:"column:icon_url"`
		PriceU      int64     `json:"priceU" gorm:"column:price_diamond"`
		Sold        int       `json:"sold" gorm:"column:sold"`
		Stock       int       `json:"stock" gorm:"column:stock"`
		Status      string    `json:"status" gorm:"column:status"`
		SortOrder   int       `json:"sortOrder" gorm:"column:sort_order"`
		UpdatedAt   time.Time `json:"updatedAt" gorm:"column:updated_at"`
	}
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_product p").
		Select(`p.id, p.shop_id, COALESCE(s.name, '') AS shop_name, COALESCE(s.kind, '') AS shop_kind, p.sku, p.title,
			p.subtitle, p.description, p.icon_url, p.price_diamond, p.sold, p.stock, p.status, p.sort_order, p.updated_at`).
		Joins("LEFT JOIN ugb_mall_shop s ON s.id = p.shop_id").
		Order("p.shop_id ASC, p.sort_order ASC, p.id DESC").Limit(limit)
	if sid := queryInt64(c, "shopId"); sid > 0 {
		q = q.Where("p.shop_id = ?", sid)
	}
	if st := strings.ToUpper(strings.TrimSpace(c.Query("status"))); st != "" {
		q = q.Where("p.status = ?", st)
	}
	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		q = q.Where("p.title LIKE ? OR p.sku LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// createMallProduct：创建商城商品。
func (h handler) createMallProduct(c *gin.Context) {
	var body mall.ProductInput
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	id, err := h.mallSvc().CreateProduct(c.Request.Context(), body)
	if err != nil {
		mall.WriteError(c, err)
		return
	}
	h.mallAudit(c, "MALL_PRODUCT_CREATE", fmt.Sprintf("product:%d", id), "")
	response.Data(c, http.StatusOK, gin.H{"id": id})
}

// patchMallProduct：部分更新商城商品。
func (h handler) patchMallProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var body mall.ProductInput
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	if err := h.mallSvc().PatchProduct(c.Request.Context(), id, body); err != nil {
		mall.WriteError(c, err)
		return
	}
	var parts []string
	if body.PriceU != nil {
		parts = append(parts, fmt.Sprintf("priceU=%d", *body.PriceU))
	}
	if body.Stock != nil {
		parts = append(parts, fmt.Sprintf("stock=%d", *body.Stock))
	}
	if body.Status != nil {
		parts = append(parts, "status="+*body.Status)
	}
	if body.ShopID != nil {
		parts = append(parts, fmt.Sprintf("shopId=%d", *body.ShopID))
	}
	h.mallAudit(c, "MALL_PRODUCT_PATCH", fmt.Sprintf("product:%d", id), strings.Join(parts, " "))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// ---------- 订单 ----------

// listMallOrders：列出商城订单。
func (h handler) listMallOrders(c *gin.Context) {
	limit := parseLimit(c, 200, 500)
	// row 结构体：row（见实现）。
	type row struct {
		ID             int64      `json:"id" gorm:"column:id"`
		OrderNo        string     `json:"orderNo" gorm:"column:order_no"`
		UserID         int64      `json:"userId" gorm:"column:user_id"`
		ShopID         int64      `json:"shopId" gorm:"column:shop_id"`
		ShopName       string     `json:"shopName" gorm:"column:shop_name"`
		ShopKind       string     `json:"shopKind" gorm:"column:shop_kind"`
		ProductID      int64      `json:"productId" gorm:"column:product_id"`
		ProductTitle   string     `json:"productTitle" gorm:"column:product_title"`
		Qty            int        `json:"qty" gorm:"column:qty"`
		AmountU        int64      `json:"amountU" gorm:"column:amount_u"`
		WelfareDebit   int64      `json:"welfareDebit" gorm:"column:welfare_debit"`
		PaidDebit      int64      `json:"paidDebit" gorm:"column:paid_debit"`
		CommissionBps  int        `json:"commissionBps" gorm:"column:commission_bps"`
		PayableFen     int64      `json:"payableFen" gorm:"column:payable_fen"`
		Status         string     `json:"status" gorm:"column:status"`
		ReceiverName   string     `json:"receiverName" gorm:"column:receiver_name"`
		ReceiverPhone  string     `json:"receiverPhone" gorm:"column:receiver_phone"`
		ReceiverRegion string     `json:"receiverRegion" gorm:"column:receiver_region"`
		ReceiverDetail string     `json:"receiverDetail" gorm:"column:receiver_detail"`
		RefundReason   string     `json:"refundReason" gorm:"column:refund_reason"`
		RefundedAt     *time.Time `json:"refundedAt" gorm:"column:refunded_at"`
		ShippedAt      *time.Time `json:"shippedAt" gorm:"column:shipped_at"`
		CreatedAt      time.Time  `json:"createdAt" gorm:"column:created_at"`
	}
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_order o").
		Select(`o.id, o.order_no, o.user_id, o.shop_id, COALESCE(s.name, '') AS shop_name, COALESCE(s.kind, '') AS shop_kind,
			o.product_id, o.product_title, o.qty, IF(o.amount_u > 0, o.amount_u, o.amount) AS amount_u,
			o.welfare_debit, o.paid_debit, o.commission_bps, o.payable_fen, o.status,
			o.receiver_name, o.receiver_phone, o.receiver_region, o.receiver_detail,
			o.refund_reason, o.refunded_at, o.shipped_at, o.created_at`).
		Joins("LEFT JOIN ugb_mall_shop s ON s.id = o.shop_id").
		Order("o.id DESC").Limit(limit)
	if sid := queryInt64(c, "shopId"); sid > 0 {
		q = q.Where("o.shop_id = ?", sid)
	}
	if uid := queryInt64(c, "userId"); uid > 0 {
		q = q.Where("o.user_id = ?", uid)
	}
	if st := strings.ToUpper(strings.TrimSpace(c.Query("status"))); st != "" {
		q = q.Where("o.status = ?", st)
	}
	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		q = q.Where("o.order_no = ? OR o.product_title LIKE ?", kw, "%"+kw+"%")
	}
	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// shipMallOrder：发货商城订单。
func (h handler) shipMallOrder(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := h.mallSvc().AdminShipOrder(c.Request.Context(), id); err != nil {
		mall.WriteError(c, err)
		return
	}
	h.mallAudit(c, "MALL_ORDER_SHIP", fmt.Sprintf("mall_order:%d", id), "")
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// refundMallOrder：退款商城订单。
func (h handler) refundMallOrder(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var body struct {
		Reason  string `json:"reason"`
		Confirm bool   `json:"confirm"`
	}
	// 退款会退回双池余额并冲减商户应付，是资金写接口（#73）：
	// 与另外 6 处共用同一个闸门，未过二次校验时不退款、不落审计。
	if _, ok := h.moneyGate(c, "mall-refund:"+strconv.FormatInt(id, 10)); !ok {
		return
	}
	// 用 ShouldBindBodyWith：上面的闸门已读过一次 body，缓存里仍是同一份。
	if err := bindMoneyBody(c, &body); err != nil || !body.Confirm {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "退款须 confirm=true")
		return
	}
	res, err := h.mallSvc().AdminRefundOrder(c.Request.Context(), id, body.Reason)
	if err != nil {
		mall.WriteError(c, err)
		return
	}
	if !res.Replayed {
		h.mallAudit(c, "MALL_ORDER_REFUND", fmt.Sprintf("mall_order:%d", id),
			moneyAuditDetail(c, fmt.Sprintf("welfare=%d paid=%d payable=%s reason=%s", res.CreditWelfare, res.CreditPaid, res.PayableAction, body.Reason)))
	}
	response.Data(c, http.StatusOK, res)
}

// ---------- 商家结算 ----------

// listMallPayables：列出商城应付。
func (h handler) listMallPayables(c *gin.Context) {
	limit := parseLimit(c, 200, 500)
	// row 结构体：row（见实现）。
	type row struct {
		ID            int64      `json:"id" gorm:"column:id"`
		OrderID       int64      `json:"orderId" gorm:"column:order_id"`
		OrderNo       string     `json:"orderNo" gorm:"column:order_no"`
		ShopID        int64      `json:"shopId" gorm:"column:shop_id"`
		ShopName      string     `json:"shopName" gorm:"column:shop_name"`
		MerchantID    int64      `json:"merchantId" gorm:"column:merchant_id"`
		Kind          string     `json:"kind" gorm:"column:kind"`
		AmountFen     int64      `json:"amountFen" gorm:"column:amount_fen"`
		CommissionFen int64      `json:"commissionFen" gorm:"column:commission_fen"`
		Status        string     `json:"status" gorm:"column:status"`
		SettleRef     string     `json:"settleRef" gorm:"column:settle_ref"`
		SettledAt     *time.Time `json:"settledAt" gorm:"column:settled_at"`
		ReversalOf    *int64     `json:"reversalOf" gorm:"column:reversal_of"`
		Remark        string     `json:"remark" gorm:"column:remark"`
		CreatedAt     time.Time  `json:"createdAt" gorm:"column:created_at"`
	}
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_merchant_payable p").
		Select(`p.id, p.order_id, COALESCE(o.order_no, '') AS order_no, p.shop_id, COALESCE(s.name, '') AS shop_name,
			p.merchant_id, p.kind, p.amount_fen, p.commission_fen, p.status, p.settle_ref, p.settled_at,
			p.reversal_of, p.remark, p.created_at`).
		Joins("LEFT JOIN ugb_mall_order o ON o.id = p.order_id").
		Joins("LEFT JOIN ugb_mall_shop s ON s.id = p.shop_id").
		Order("p.id DESC").Limit(limit)
	if sid := queryInt64(c, "shopId"); sid > 0 {
		q = q.Where("p.shop_id = ?", sid)
	}
	if st := strings.ToUpper(strings.TrimSpace(c.Query("status"))); st != "" {
		q = q.Where("p.status = ?", st)
	}
	var rows []row
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// mallPayableSummary：商城应付汇总。
func (h handler) mallPayableSummary(c *gin.Context) {
	svc := h.mallSvc()
	rows, err := svc.PayableSummaries(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows, "fenPerU": svc.FenPerU()})
}

// settleMallPayables：结算商城应付。
func (h handler) settleMallPayables(c *gin.Context) {
	var body struct {
		ShopID    int64   `json:"shopId"`
		IDs       []int64 `json:"ids"`
		SettleRef string  `json:"settleRef"`
	}
	// 用 ShouldBindBodyWith：后面的 moneyGate 还要从同一份 body 取密码/动态码。
	if err := bindMoneyBody(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	// 结算会把商户应付打成已结算，是资金写接口（#73）：
	// 与另外 6 处共用同一个闸门，未过二次校验时不结算、不落审计。
	if _, ok := h.moneyGate(c, "mall-payables-settle:"+strconv.FormatInt(body.ShopID, 10)); !ok {
		return
	}
	res, err := h.mallSvc().SettlePayables(c.Request.Context(), body.ShopID, body.IDs, body.SettleRef)
	if err != nil {
		mall.WriteError(c, err)
		return
	}
	h.mallAudit(c, "MALL_PAYABLE_SETTLE", fmt.Sprintf("shop:%d", body.ShopID),
		moneyAuditDetail(c, fmt.Sprintf("count=%d totalFen=%d ref=%s", res.Count, res.TotalFen, body.SettleRef)))
	response.Data(c, http.StatusOK, res)
}
