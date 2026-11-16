package mall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)


// 文件 ugb-server/internal/mall/merchant_admin.go — 本文件职责：商户管理员（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/merchant_admin.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable ApproveApply ApproveInput ApproveResult CreateProduct PatchProduct PatchShop PayableSummaries PayableSummary ProductInput RejectApply SettlePayables SettleResult
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 运营后台（/api/ugb/admin/mall/*，走管理端 JWT + RBAC）调用的业务方法。
// 只做业务校验与事务；鉴权、审计在 admin 包。
var errApplyNotFound = &serviceError{http.StatusNotFound, "MALL_APPLY_NOT_FOUND", "申请不存在"}

// ApproveInput 结构体：通过Input。
type ApproveInput struct {
	ShopName      string   `json:"shopName"`
	CategoryTags  []string `json:"categoryTags"`
	CommissionBps *int     `json:"commissionBps"`
}

// ApproveResult 结构体：通过Result。
type ApproveResult struct {
	ApplyID    int64 `json:"applyId"`
	MerchantID int64 `json:"merchantId"`
	ShopID     int64 `json:"shopId"`
	Replayed   bool  `json:"replayed"`
}

// ApproveApply: PENDING/CONTACTED → APPROVED；创建 ugb_mall_merchant + ON 的 MERCHANT 店（原生货架）。重复审批返回原结果。
// ApproveApply：通过应用。
func (s *Service) ApproveApply(ctx context.Context, applyID int64, reviewer string, in ApproveInput) (ApproveResult, error) {
	db, err := s.requireDB()
	if err != nil {
		return ApproveResult{}, err
	}
	var out ApproveResult
	var userID int64
	var brand string
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var apply ugb.MallMerchantApply
		err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", applyID).Take(&apply).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errApplyNotFound
		}
		if err != nil {
			return err
		}
		userID, brand = apply.UserID, apply.BrandName
		if apply.Status == "APPROVED" && apply.ShopID != nil {
			out = ApproveResult{ApplyID: apply.ID, ShopID: *apply.ShopID, Replayed: true}
			if apply.MerchantID != nil {
				out.MerchantID = *apply.MerchantID
			}
			return nil
		}
		if apply.Status != "PENDING" && apply.Status != "CONTACTED" {
			return &serviceError{http.StatusConflict, "MALL_APPLY_STATE", "该申请已处理"}
		}
		name := strings.TrimSpace(in.ShopName)
		if name == "" {
			name = apply.BrandName
		}
		if name == "" || utf8.RuneCountInString(name) > 64 {
			return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "店名不合法"}
		}
		bps := s.defaultBps
		if in.CommissionBps != nil {
			if *in.CommissionBps < 0 || *in.CommissionBps > maxCommissionBps {
				return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "佣金须在 0-10000 基点"}
			}
			bps = *in.CommissionBps
		}
		tags := normalizeTags(in.CategoryTags)
		if len(tags) == 0 {
			tags = normalizeTags([]string{apply.Category})
		}
		if len(tags) == 0 {
			tags = []string{"品牌馆"}
		}
		tagJSON, _ := json.Marshal(tags)
		now := time.Now().UTC()
		aid := apply.ID
		merchant := &ugb.MallMerchant{
			UserID: apply.UserID, ApplyID: &aid, Name: apply.BrandName,
			ContactName: apply.ContactName, ContactPhone: apply.ContactPhone,
			Status: "ACTIVE", CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.WithContext(ctx).Create(merchant).Error; err != nil {
			return err
		}
		mid := merchant.ID
		shop := &ugb.MallShop{
			ShopCode:        fmt.Sprintf("merchant_%d", merchant.ID),
			MerchantID:      &mid,
			Kind:            kindMerchant,
			Name:            name,
			Slogan:          apply.Category,
			CategoryTags:    string(tagJSON),
			ThemeColor:      "#C77BFF",
			Status:          shopStatusON,
			SortOrder:       50,
			CollectMode:     collectWallet,
			CommissionBps:   clampBps(bps),
			AllowWelfare:    false,
			ConnectorType:   connNativeShelf,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		// JSON 列用字符串 + CAST 写入，避免 []byte 以 binary 字符集提交被 MySQL 拒绝。
		if err := tx.WithContext(ctx).Omit("connector_params").Create(shop).Error; err != nil {
			return err
		}
		sid := shop.ID
		params := fmt.Sprintf(`{"openIn":"NATIVE_SHELF","jsBridge":"none","shelfShopId":"%d"}`, sid)
		if err := tx.WithContext(ctx).Exec(
			`UPDATE ugb_mall_shop SET connector_params = CAST(? AS JSON) WHERE id = ?`, params, sid,
		).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Model(&ugb.MallMerchantApply{}).Where("id = ?", apply.ID).Updates(map[string]any{
			"status": "APPROVED", "reject_reason": "", "reviewed_by": reviewer, "reviewed_at": now,
			"merchant_id": mid, "shop_id": sid, "updated_at": now,
		}).Error; err != nil {
			return err
		}
		out = ApproveResult{ApplyID: apply.ID, MerchantID: mid, ShopID: sid}
		return nil
	})
	if err != nil {
		return ApproveResult{}, err
	}
	if s.notices != nil && !out.Replayed && userID > 0 {
		s.notices.Notify(ctx, notice.Event{
			UserID: userID, Category: ugb.CategoryAsset, EventType: ugb.EventMallOrder,
			Title: "入驻申请已通过", Content: fmt.Sprintf("「%s」已开通周边商家店铺", brand),
			RefType: "mall_apply", RefID: strconv.FormatInt(out.ApplyID, 10),
		})
	}
	return out, nil
}

// RejectApply：驳回应用。
func (s *Service) RejectApply(ctx context.Context, applyID int64, reviewer, reason string) error {
	db, err := s.requireDB()
	if err != nil {
		return err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 200 {
		return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请填写驳回原因（200 字内）"}
	}
	now := time.Now().UTC()
	res := db.WithContext(ctx).Model(&ugb.MallMerchantApply{}).
		Where("id = ? AND status IN ?", applyID, []string{"PENDING", "CONTACTED"}).
		Updates(map[string]any{"status": "REJECTED", "reject_reason": reason, "reviewed_by": reviewer, "reviewed_at": now, "updated_at": now})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		var n int64
		_ = db.WithContext(ctx).Model(&ugb.MallMerchantApply{}).Where("id = ?", applyID).Count(&n).Error
		if n == 0 {
			return errApplyNotFound
		}
		return &serviceError{http.StatusConflict, "MALL_APPLY_STATE", "该申请已处理"}
	}
	var apply ugb.MallMerchantApply
	if s.notices != nil && db.WithContext(ctx).Where("id = ?", applyID).Take(&apply).Error == nil && apply.UserID > 0 {
		s.notices.Notify(ctx, notice.Event{
			UserID: apply.UserID, Category: ugb.CategoryAsset, EventType: ugb.EventMallOrder,
			Title: "入驻申请未通过", Content: "原因：" + reason,
			RefType: "mall_apply", RefID: strconv.FormatInt(applyID, 10),
		})
	}
	return nil
}

// PatchShop：部分更新店铺。
func (s *Service) PatchShop(ctx context.Context, idOrCode string, patch AdminShopPatch) (*ShopDescriptor, error) {
	shop, err := s.findShop(ctx, idOrCode)
	if err != nil {
		return nil, err
	}
	if shop == nil || shop.DeletedAt != nil {
		return nil, &serviceError{http.StatusNotFound, "SHOP_NOT_FOUND", "店铺不存在"}
	}
	fields, err := shopPatchFields(patch)
	if err != nil {
		return nil, err
	}
	if err := s.store.UpdateShopFields(ctx, shop.ID, fields); err != nil {
		return nil, err
	}
	updated, err := s.store.FindShopByID(ctx, shop.ID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, &serviceError{http.StatusNotFound, "SHOP_NOT_FOUND", "店铺不存在"}
	}
	d := toDescriptor(updated)
	return &d, nil
}

// ProductInput 结构体：商品Input。
type ProductInput struct {
	ShopID      *int64  `json:"shopId"`
	SKU         *string `json:"sku"`
	Title       *string `json:"title"`
	Subtitle    *string `json:"subtitle"`
	Description *string `json:"description"`
	IconURL     *string `json:"iconUrl"`
	PriceU      *int64  `json:"priceU"`
	Stock       *int    `json:"stock"`
	Status      *string `json:"status"`
	SortOrder   *int    `json:"sortOrder"`
}

// productFields：商品Fields。
func productFields(in ProductInput) (map[string]any, error) {
	bad := func(msg string) error { return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", msg} }
	f := map[string]any{}
	if in.SKU != nil {
		v := strings.TrimSpace(*in.SKU)
		if v == "" || len(v) > 64 {
			return nil, bad("SKU 不合法")
		}
		f["sku"] = v
	}
	if in.Title != nil {
		v := strings.TrimSpace(*in.Title)
		if v == "" || utf8.RuneCountInString(v) > 64 {
			return nil, bad("商品名须 1-64 字")
		}
		f["title"] = v
	}
	if in.Subtitle != nil {
		v := strings.TrimSpace(*in.Subtitle)
		if utf8.RuneCountInString(v) > 120 {
			return nil, bad("副标题过长")
		}
		f["subtitle"] = v
	}
	if in.Description != nil {
		v := strings.TrimSpace(*in.Description)
		if utf8.RuneCountInString(v) > 1000 {
			return nil, bad("详情最多 1000 字")
		}
		f["description"] = v
	}
	if in.IconURL != nil {
		v := strings.TrimSpace(*in.IconURL)
		if len(v) > 512 || strings.Contains(v, "..") || strings.HasPrefix(strings.ToLower(v), "javascript:") {
			return nil, bad("图片地址不合法")
		}
		f["icon_url"] = v
	}
	if in.PriceU != nil {
		if *in.PriceU <= 0 || *in.PriceU > 10_000_000 {
			return nil, bad("U币价格须为正整数")
		}
		f["price_diamond"] = *in.PriceU
	}
	if in.Stock != nil {
		if *in.Stock < 0 || *in.Stock > 1_000_000 {
			return nil, bad("库存不合法")
		}
		f["stock"] = *in.Stock
	}
	if in.Status != nil {
		v := strings.ToUpper(strings.TrimSpace(*in.Status))
		if v != "ACTIVE" && v != "OFF" {
			return nil, bad("status 仅 ACTIVE|OFF")
		}
		f["status"] = v
	}
	if in.SortOrder != nil {
		f["sort_order"] = *in.SortOrder
	}
	return f, nil
}

// requireProductShop：要求商品店铺。
func (s *Service) requireProductShop(ctx context.Context, shopID int64) error {
	shop, err := s.store.FindShopByID(ctx, shopID)
	if err != nil {
		return err
	}
	if shop == nil || shop.DeletedAt != nil || (shop.Kind != kindOfficial && shop.Kind != kindMerchant) {
		return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "所属店铺须为 UGB 商城或入驻商家"}
	}
	return nil
}

// CreateProduct：创建商品。
func (s *Service) CreateProduct(ctx context.Context, in ProductInput) (int64, error) {
	db, err := s.requireDB()
	if err != nil {
		return 0, err
	}
	if in.ShopID == nil || in.Title == nil || in.PriceU == nil {
		return 0, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "shopId、title、priceU 必填"}
	}
	if err := s.requireProductShop(ctx, *in.ShopID); err != nil {
		return 0, err
	}
	f, err := productFields(in)
	if err != nil {
		return 0, err
	}
	sku, _ := f["sku"].(string)
	if sku == "" {
		sku = fmt.Sprintf("s%d_%d", *in.ShopID, time.Now().UnixNano()/1e6)
	}
	row := &ugb.MallProduct{
		ShopID: *in.ShopID, SKU: sku, Status: "ACTIVE", Stock: 0,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	row.Title, _ = f["title"].(string)
	row.Subtitle, _ = f["subtitle"].(string)
	row.Description, _ = f["description"].(string)
	row.IconURL, _ = f["icon_url"].(string)
	row.PriceDiamond, _ = f["price_diamond"].(int64)
	if v, ok := f["stock"].(int); ok {
		row.Stock = v
	}
	if v, ok := f["status"].(string); ok {
		row.Status = v
	}
	if v, ok := f["sort_order"].(int); ok {
		row.SortOrder = v
	}
	if err := db.WithContext(ctx).Create(row).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			return 0, &serviceError{http.StatusConflict, "VALIDATION_FAILED", "SKU 已存在"}
		}
		return 0, err
	}
	return row.ID, nil
}

// PatchProduct：部分更新商品。
func (s *Service) PatchProduct(ctx context.Context, id int64, in ProductInput) error {
	db, err := s.requireDB()
	if err != nil {
		return err
	}
	f, err := productFields(in)
	if err != nil {
		return err
	}
	if in.ShopID != nil {
		if err := s.requireProductShop(ctx, *in.ShopID); err != nil {
			return err
		}
		f["shop_id"] = *in.ShopID
	}
	if len(f) == 0 {
		return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "没有可更新字段"}
	}
	f["updated_at"] = time.Now().UTC()
	res := db.WithContext(ctx).Model(&ugb.MallProduct{}).Where("id = ?", id).Updates(f)
	if res.Error != nil {
		if strings.Contains(res.Error.Error(), "Duplicate") {
			return &serviceError{http.StatusConflict, "VALIDATION_FAILED", "SKU 已存在"}
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errProductNotFound
	}
	return nil
}

// PayableSummary 结构体：应付汇总。
type PayableSummary struct {
	ShopID        int64  `json:"shopId" gorm:"column:shop_id"`
	ShopName      string `json:"shopName" gorm:"column:shop_name"`
	MerchantID    int64  `json:"merchantId" gorm:"column:merchant_id"`
	CommissionBps int    `json:"commissionBps" gorm:"column:commission_bps"`
	PendingFen    int64  `json:"pendingFen" gorm:"column:pending_fen"`
	PendingCount  int64  `json:"pendingCount" gorm:"column:pending_count"`
	SettledFen    int64  `json:"settledFen" gorm:"column:settled_fen"`
	ReversedFen   int64  `json:"reversedFen" gorm:"column:reversed_fen"`
	CommissionFen int64  `json:"commissionFen" gorm:"column:commission_fen"`
}

// PayableSummaries：应付Summaries。
func (s *Service) PayableSummaries(ctx context.Context) ([]PayableSummary, error) {
	db, err := s.requireDB()
	if err != nil {
		return nil, err
	}
	var rows []PayableSummary
	err = db.WithContext(ctx).Raw(`
		SELECT p.shop_id, COALESCE(s.name, '') AS shop_name, MAX(p.merchant_id) AS merchant_id,
		       COALESCE(MAX(s.commission_bps), 0) AS commission_bps,
		       COALESCE(SUM(CASE WHEN p.status = 'PENDING' THEN p.amount_fen ELSE 0 END), 0) AS pending_fen,
		       COALESCE(SUM(CASE WHEN p.status = 'PENDING' THEN 1 ELSE 0 END), 0) AS pending_count,
		       COALESCE(SUM(CASE WHEN p.status = 'SETTLED' THEN p.amount_fen ELSE 0 END), 0) AS settled_fen,
		       COALESCE(SUM(CASE WHEN p.status = 'REVERSED' THEN p.amount_fen ELSE 0 END), 0) AS reversed_fen,
		       COALESCE(SUM(CASE WHEN p.status <> 'REVERSED' THEN p.commission_fen ELSE 0 END), 0) AS commission_fen
		FROM ugb_mall_merchant_payable p
		LEFT JOIN ugb_mall_shop s ON s.id = p.shop_id
		GROUP BY p.shop_id, s.name
		ORDER BY pending_fen DESC, p.shop_id ASC`).Scan(&rows).Error
	return rows, err
}

// SettleResult 结构体：结算Result。
type SettleResult struct {
	ShopID   int64 `json:"shopId"`
	Count    int64 `json:"count"`
	TotalFen int64 `json:"totalFen"`
}

// SettlePayables marks PENDING rows of one shop SETTLED with a payout reference.
// ids 为空 = 该店全部待结算（含负数冲正行，自然抵扣）；净额 < 0 拒绝（待后续订单抵扣）。
// SettlePayables：结算应付。
func (s *Service) SettlePayables(ctx context.Context, shopID int64, ids []int64, ref string) (SettleResult, error) {
	db, err := s.requireDB()
	if err != nil {
		return SettleResult{}, err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" || utf8.RuneCountInString(ref) > 120 {
		return SettleResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请填写打款凭证号（120 字内）"}
	}
	if shopID <= 0 {
		return SettleResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "shopId 必填"}
	}
	var out SettleResult
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("shop_id = ? AND status = ?", shopID, payablePending)
		if len(ids) > 0 {
			q = q.Where("id IN ?", ids)
		}
		var rows []ugb.MallMerchantPayable
		if err := q.Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return &serviceError{http.StatusConflict, "MALL_PAYABLE_EMPTY", "没有待结算的应付"}
		}
		var total int64
		pick := make([]int64, 0, len(rows))
		for _, r := range rows {
			total += r.AmountFen
			pick = append(pick, r.ID)
		}
		if total < 0 {
			return &serviceError{http.StatusConflict, "MALL_PAYABLE_NEGATIVE", "净额为负（退款冲正大于应付），待后续订单抵扣"}
		}
		now := time.Now().UTC()
		if err := tx.WithContext(ctx).Model(&ugb.MallMerchantPayable{}).Where("id IN ? AND status = ?", pick, payablePending).
			Updates(map[string]any{"status": payableSettled, "settled_at": now, "settle_ref": ref, "updated_at": now}).Error; err != nil {
			return err
		}
		out = SettleResult{ShopID: shopID, Count: int64(len(pick)), TotalFen: total}
		return nil
	})
	return out, err
}

// shopPatchFields：店铺部分更新Fields。
func shopPatchFields(patch AdminShopPatch) (map[string]any, error) {
	bad := func(msg string) error { return &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", msg} }
	fields := map[string]any{}
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" || len([]rune(name)) > 64 {
			return nil, bad("店名不合法")
		}
		fields["name"] = name
	}
	if patch.Slogan != nil {
		slogan := strings.TrimSpace(*patch.Slogan)
		if len([]rune(slogan)) > 120 {
			return nil, bad("slogan 过长")
		}
		fields["slogan"] = slogan
	}
	if patch.LogoURL != nil {
		u, ok := validateShopMediaURL(*patch.LogoURL)
		if !ok {
			return nil, bad("logoUrl 须为 http(s) 或 /api/ugb/media/file/ 路径")
		}
		fields["logo_url"] = u
	}
	if patch.CoverURL != nil {
		u, ok := validateShopMediaURL(*patch.CoverURL)
		if !ok {
			return nil, bad("coverUrl 须为 http(s) 或 /api/ugb/media/file/ 路径")
		}
		fields["cover_url"] = u
	}
	if patch.CategoryTags != nil {
		b, _ := json.Marshal(normalizeTags(*patch.CategoryTags))
		fields["category_tags"] = string(b)
	}
	if patch.ThemeColor != nil {
		color := strings.TrimSpace(*patch.ThemeColor)
		if color != "" && !isHexColor(color) {
			return nil, bad("themeColor 须为 #RRGGBB")
		}
		if color == "" {
			color = "#C77BFF"
		}
		fields["theme_color"] = color
	}
	if patch.Status != nil {
		st := strings.ToUpper(strings.TrimSpace(*patch.Status))
		if st != shopStatusON && st != "OFF" {
			return nil, bad("status 仅 ON|OFF")
		}
		fields["status"] = st
	}
	if patch.CollectMode != nil {
		mode := strings.ToUpper(strings.TrimSpace(*patch.CollectMode))
		switch mode {
		case collectWallet, collectSelf, collectPlatform, collectNone:
			fields["collect_mode"] = mode
		default:
			return nil, bad("collectMode 不合法")
		}
	}
	if patch.SortOrder != nil {
		fields["sort_order"] = *patch.SortOrder
	}
	if patch.CommissionBps != nil {
		if *patch.CommissionBps < 0 || *patch.CommissionBps > maxCommissionBps {
			return nil, bad("佣金须在 0-10000 基点")
		}
		fields["commission_bps"] = *patch.CommissionBps
	}
	if patch.AllowWelfare != nil {
		fields["allow_welfare"] = *patch.AllowWelfare
	}
	if len(fields) == 0 {
		return nil, bad("没有可更新字段")
	}
	return fields, nil
}
