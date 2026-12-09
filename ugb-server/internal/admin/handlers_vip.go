package admin

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/vip"
)

// 文件 ugb-server/internal/admin/handlers_vip.go — 管理台 HTTP：会员 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_vip.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST
// grantVipMember：发放会员成员。
func (h handler) grantVipMember(c *gin.Context) {
	var body struct {
		UserID int64  `json:"userId"`
		Tier   string `json:"tier"`
		Days   *int   `json:"days"`
		Source string `json:"source"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 必填")
		return
	}
	tier := strings.ToUpper(strings.TrimSpace(body.Tier))
	if tier == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "tier 必填")
		return
	}
	source := strings.ToUpper(strings.TrimSpace(body.Source))
	if source == "" {
		source = "OPS"
	}
	days := 30
	if body.Days != nil && *body.Days > 0 {
		days = *body.Days
	}
	ctx := c.Request.Context()
	now := time.Now().UTC()
	var mem ugb.VipMembership
	_ = h.svc.db.WithContext(ctx).Where("user_id = ?", body.UserID).Take(&mem).Error
	var exp *time.Time
	if tier != "PURPLE" {
		base := now
		if mem.ExpireAt != nil && mem.ExpireAt.After(now) {
			base = *mem.ExpireAt
		}
		t := base.Add(time.Duration(days) * 24 * time.Hour)
		exp = &t
	}
	row := ugb.VipMembership{
		UserID: body.UserID, Tier: tier, ExpireAt: exp, Source: source,
		UpdatedAt: now,
	}
	if mem.UserID == 0 {
		row.CreatedAt = now
	} else {
		row.CreatedAt = mem.CreatedAt
	}
	if err := h.svc.db.WithContext(ctx).Save(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "开通失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(ctx, h.svc.db, actor, "VIP_GRANT", fmt.Sprintf("user:%d", body.UserID), tier, clientIP(c))
	response.Data(c, http.StatusOK, row)
}

// revokeVipMember：吊销会员成员。
func (h handler) revokeVipMember(c *gin.Context) {
	var body struct {
		UserID int64 `json:"userId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "userId 必填")
		return
	}
	now := time.Now().UTC()
	row := ugb.VipMembership{
		UserID: body.UserID, Tier: "NONE", ExpireAt: nil, Source: "OPS", UpdatedAt: now,
	}
	if err := h.svc.db.WithContext(c.Request.Context()).Save(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "撤销失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "VIP_REVOKE", fmt.Sprintf("user:%d", body.UserID), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listVipOrders：列出会员订单。
func (h handler) listVipOrders(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.VipOrder
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listVipGiftClaims：列出会员礼物领取。
func (h handler) listVipGiftClaims(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.VipTierGiftClaim
	if err := h.svc.db.WithContext(c.Request.Context()).Order("claimed_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// vipPlanItem 管理端套餐行：含 enabled 与 updatedAt，运营据此确认「改价已生效」。
type vipPlanItem struct {
	ID           string `json:"id"`
	Tier         string `json:"tier"`
	Name         string `json:"name"`
	Subtitle     string `json:"subtitle"`
	Days         int    `json:"days"`
	PriceFen     int    `json:"priceFen"`
	PriceYuan    int    `json:"priceYuan"`
	PriceDiamond int64  `json:"priceDiamond"`
	PriceU       int64  `json:"priceU"`
	GiftU        int64  `json:"giftU"`
	Tag          string `json:"tag"`
	Recommend    bool   `json:"recommend"`
	Sort         int    `json:"sort"`
	Enabled      bool   `json:"enabled"`
	UpdatedAt    string `json:"updatedAt"`
}

// toVipPlanItem：to会员Plan道具。
func toVipPlanItem(r ugb.VipPlanConfig) vipPlanItem {
	// 与 APP 同一口径：元价 = 分/100，管理端表格不会显示与用户端不同的数字。
	yuan := r.PriceYuan
	if r.PriceFen > 0 {
		yuan = r.PriceFen / 100
	}
	return vipPlanItem{
		ID: r.ID, Tier: r.Tier, Name: r.Name, Subtitle: r.Subtitle, Days: r.Days,
		PriceFen: r.PriceFen, PriceYuan: yuan, PriceDiamond: r.PriceDiamond,
		PriceU: r.PriceU, GiftU: r.GiftU, Tag: r.Tag, Recommend: r.Recommend,
		Sort: r.Sort, Enabled: r.Enabled, UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// listVipPlans 管理端：列出四档套餐（含已下架），运营在这里改价/上下架。
func (h handler) listVipPlans(c *gin.Context) {
	rows, err := vip.AllPlanRows(c.Request.Context(), h.svc.db)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]vipPlanItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toVipPlanItem(r))
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// updateVipPlan 管理端：调整单档套餐的价格/赠币/文案/排序/上下架。
// tier 不可改：它决定权益等级与只升不降的校验，改它等于重写购买规则。
// 保存后 APP 下一次请求 /api/ugb/vip/plans 即读到新价（该接口不缓存）。
func (h handler) updateVipPlan(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "套餐 id 必填")
		return
	}
	var body struct {
		Name         *string `json:"name"`
		Subtitle     *string `json:"subtitle"`
		Days         *int    `json:"days"`
		PriceFen     *int    `json:"priceFen"`
		// 元价不再单独接收：它由 priceFen/100 推导，避免管理端只改一个字段导致 APP 显示旧价。
		PriceYuan    *int    `json:"priceYuan"`
		PriceDiamond *int64  `json:"priceDiamond"`
		PriceU       *int64  `json:"priceU"`
		GiftU        *int64  `json:"giftU"`
		Tag          *string `json:"tag"`
		Recommend    *bool   `json:"recommend"`
		Sort         *int    `json:"sort"`
		Enabled      *bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "请求体不合法")
		return
	}
	ctx := c.Request.Context()
	var row ugb.VipPlanConfig
	if err := h.svc.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error; err != nil {
		response.Error(c, http.StatusNotFound, "PLAN_NOT_FOUND", "套餐不存在")
		return
	}
	// 计算后值再整体校验，避免「先写一半」把价格写成 0 元。
	next := row
	if body.Name != nil {
		next.Name = strings.TrimSpace(*body.Name)
	}
	if body.Subtitle != nil {
		next.Subtitle = strings.TrimSpace(*body.Subtitle)
	}
	if body.Days != nil {
		next.Days = *body.Days
	}
	if body.PriceFen != nil {
		next.PriceFen = *body.PriceFen
	}
	// 元价是展示口径，必须跟着「分」走：管理端只改分，APP 面板与按钮才不会停在旧价。
	next.PriceYuan = next.PriceFen / 100
	if body.PriceDiamond != nil {
		next.PriceDiamond = *body.PriceDiamond
	}
	if body.PriceU != nil {
		next.PriceU = *body.PriceU
	}
	if body.GiftU != nil {
		next.GiftU = *body.GiftU
	}
	if body.Tag != nil {
		next.Tag = strings.TrimSpace(*body.Tag)
	}
	if body.Recommend != nil {
		next.Recommend = *body.Recommend
	}
	if body.Sort != nil {
		next.Sort = *body.Sort
	}
	if body.Enabled != nil {
		next.Enabled = *body.Enabled
	}
	if next.Name == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "套餐名称不能为空")
		return
	}
	if next.PriceFen <= 0 || next.PriceFen > 10_000_000 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "微信支付金额（分）需在 1 ~ 10000000 之间")
		return
	}
	if next.PriceFen%100 != 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "微信支付金额必须是整元（分为 100 的倍数）")
		return
	}
	if next.PriceDiamond < 0 || next.PriceU < 0 || next.GiftU < 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "赠币不能为负数")
		return
	}
	if next.Days < 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "会员天数不能为负数")
		return
	}
	if strings.EqualFold(next.Tier, "PURPLE") && next.Days != 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "紫钻为终身档，天数必须为 0")
		return
	}
	if !strings.EqualFold(next.Tier, "PURPLE") && next.Days == 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "非终身档的会员天数必须大于 0")
		return
	}
	updates := map[string]any{
		"name": next.Name, "subtitle": next.Subtitle, "days": next.Days,
		"price_fen": next.PriceFen, "price_yuan": next.PriceYuan,
		"price_diamond": next.PriceDiamond, "price_u": next.PriceU, "gift_u": next.GiftU,
		"tag": next.Tag, "recommend": next.Recommend, "sort": next.Sort,
		"enabled": next.Enabled, "updated_at": time.Now().UTC(),
	}
	if err := h.svc.db.WithContext(ctx).Model(&ugb.VipPlanConfig{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	var saved ugb.VipPlanConfig
	if err := h.svc.db.WithContext(ctx).Where("id = ?", id).Take(&saved).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取保存结果失败")
		return
	}
	actor := CurrentAdmin(c)
	detail := fmt.Sprintf("priceFen:%d→%d giftU:%d enabled:%v", row.PriceFen, saved.PriceFen, saved.GiftU, saved.Enabled)
	_ = AppendAudit(ctx, h.svc.db, actor, "VIP_PLAN_UPDATE", "plan:"+id, detail, clientIP(c))
	response.Data(c, http.StatusOK, toVipPlanItem(saved))
}
