package admin

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/mall"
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
	if h.opts.PresenceChanged != nil {
		h.opts.PresenceChanged(ctx, body.UserID)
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
	if h.opts.PresenceChanged != nil {
		h.opts.PresenceChanged(c.Request.Context(), body.UserID)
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
	// Version 供前端改价时原样带回：并发编辑时后提交方会被 409 挡住（#73）。
	Version   int64  `json:"version"`
	UpdatedAt string `json:"updatedAt"`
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
		Sort: r.Sort, Enabled: r.Enabled, Version: r.Version,
		UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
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

// maxVipPlanDays 是会员天数的上限（10 年）。
// 超过它的「长期会员」不是运营档位，而是到期计算与权益表的溢出风险。
const maxVipPlanDays = 3650

// validateGiftAgainstPrice 校验赠币与价格等价，挡住「1 元买千万赠币」。
//
// 为什么按「1 元 = 10 U币」而不是「价格的 100 倍」：U 币本身就是按
// 1 元 = 10 U 计价的（与商城结算同一常量 mall.DefaultFenPerU）。
// 按 100 倍封顶等于允许 1 元套餐配 1 万赠币（价值 1000 元），
// 上限宽了 1000 倍、形同虚设——这正是 #73 复核要求修掉的那一条。
// 这个比例是资金安全参数：改它必须走代码评审，不进可配置项。
func validateGiftAgainstPrice(p ugb.VipPlanConfig) error {
	if p.GiftU <= 0 {
		return nil
	}
	// 现金档位：赠币 ≤ price_fen / FenPerU。种子 1:1（98 元送 980 U币）
	// 正好落在边界上，不因修复而被拒。
	if p.PriceFen > 0 {
		limit := int64(p.PriceFen) / mall.DefaultFenPerU
		if p.GiftU > limit {
			return fmt.Errorf("赠币 %d 超过上限 %d（%d 分折 %d U币，1 元 = %d U币）",
				p.GiftU, limit, p.PriceFen, limit, mall.DefaultFenPerU)
		}
		return nil
	}
	// U币/钻石计价的档位没有金额：赠币不得超过所付 U币数，
	// 否则「只收 U币」的档位同样能凭空铸币。
	baseU := p.PriceU
	if baseU <= 0 {
		baseU = p.PriceDiamond
	}
	if baseU <= 0 {
		return fmt.Errorf("赠币套餐必须有价格（金额或钻石/U币）")
	}
	if p.GiftU > baseU {
		return fmt.Errorf("赠币 %d 超过所付 U币 %d", p.GiftU, baseU)
	}
	return nil
}

// planPriceJumped 判断本次改价是否超过 ±50%（任一计价字段）。
// 改 priceU / priceDiamond 而绕过确认的路径也要被同一阈值覆盖。
func planPriceJumped(before, after ugb.VipPlanConfig) bool {
	return moneyJumpTooLarge(int64(before.PriceFen), int64(after.PriceFen)) ||
		moneyJumpTooLarge(before.PriceDiamond, after.PriceDiamond) ||
		moneyJumpTooLarge(before.PriceU, after.PriceU)
}

// moneyJumpTooLarge 判断 after 相对 before 是否涨超 50% 或跌超 50%。
// 严格比较：涨 50% / 跌到一半仍在正常促销区间，不需要额外确认。
func moneyJumpTooLarge(before, after int64) bool {
	if before == after {
		return false
	}
	if before <= 0 {
		// 从「不计价」变成计价也是无界跳变。
		return after > 0
	}
	if after <= 0 {
		return true
	}
	return after*2 > before*3 || after*2 < before
}

// changesMoney 判断本次请求是否动了资金参数（价格或赠币）。
// 只改文案/排序/上下架不算动钱，不必二次校验。
func changesMoney(row ugb.VipPlanConfig, priceFen *int, giftU, priceDiamond, priceU *int64) bool {
	if priceFen != nil && *priceFen != row.PriceFen {
		return true
	}
	if giftU != nil && *giftU != row.GiftU {
		return true
	}
	if priceDiamond != nil && *priceDiamond != row.PriceDiamond {
		return true
	}
	if priceU != nil && *priceU != row.PriceU {
		return true
	}
	return false
}

// vipPlanAuditDetail 生成套餐修改的全字段前后对比。
// 改价是资金参数，审计若只记部分字段，改天数/名称/旧赠币就查不出来。
func vipPlanAuditDetail(before, after ugb.VipPlanConfig) string {
	parts := make([]string, 0, 10)
	if before.Name != after.Name {
		parts = append(parts, fmt.Sprintf("name:%s→%s", before.Name, after.Name))
	}
	if before.Subtitle != after.Subtitle {
		parts = append(parts, fmt.Sprintf("subtitle:%s→%s", before.Subtitle, after.Subtitle))
	}
	if before.Days != after.Days {
		parts = append(parts, fmt.Sprintf("days:%d→%d", before.Days, after.Days))
	}
	if before.PriceFen != after.PriceFen {
		parts = append(parts, fmt.Sprintf("priceFen:%d→%d", before.PriceFen, after.PriceFen))
	}
	if before.PriceDiamond != after.PriceDiamond {
		parts = append(parts, fmt.Sprintf("priceDiamond:%d→%d", before.PriceDiamond, after.PriceDiamond))
	}
	if before.PriceU != after.PriceU {
		parts = append(parts, fmt.Sprintf("priceU:%d→%d", before.PriceU, after.PriceU))
	}
	if before.GiftU != after.GiftU {
		parts = append(parts, fmt.Sprintf("giftU:%d→%d", before.GiftU, after.GiftU))
	}
	if before.Enabled != after.Enabled {
		parts = append(parts, fmt.Sprintf("enabled:%v→%v", before.Enabled, after.Enabled))
	}
	if before.Sort != after.Sort {
		parts = append(parts, fmt.Sprintf("sort:%d→%d", before.Sort, after.Sort))
	}
	if len(parts) == 0 {
		return "noop"
	}
	return strings.Join(parts, " ")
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
		Name     *string `json:"name"`
		Subtitle *string `json:"subtitle"`
		Days     *int    `json:"days"`
		PriceFen *int    `json:"priceFen"`
		// 元价不再单独接收：它由 priceFen/100 推导，避免管理端只改一个字段导致 APP 显示旧价。
		PriceYuan    *int    `json:"priceYuan"`
		PriceDiamond *int64  `json:"priceDiamond"`
		PriceU       *int64  `json:"priceU"`
		GiftU        *int64  `json:"giftU"`
		Tag          *string `json:"tag"`
		Recommend    *bool   `json:"recommend"`
		Sort         *int    `json:"sort"`
		Enabled      *bool   `json:"enabled"`
		// Version 是客户端读到的乐观锁版本：并发编辑时后提交的一方会给
		// 409 并重读，而不是把别人刚改的价格整行覆盖回去（#73）。
		Version *int64 `json:"version"`
		// ConfirmLargeChange 是「单次改价超过 ±50%」的显式确认：
		// 98 元一次改成 200 元（或 1 元）是改价事故的典型形态，
		// 前端二次确认过才允许落库，服务端据此拒绝误触与脚本化改价。
		ConfirmLargeChange bool `json:"confirmLargeChange"`
		// 改价是不可逆资金参数：价格/赠币变动必须在服务端再校验一次。
		Password string `json:"password"`
		MFACode  string `json:"mfaCode"`
	}
	// 用 ShouldBindBodyWith：后面的 moneyGate 还要从同一份 body 取密码/动态码。
	if err := bindMoneyBody(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "请求体不合法")
		return
	}
	ctx := c.Request.Context()
	var row ugb.VipPlanConfig
	if err := h.svc.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error; err != nil {
		response.Error(c, http.StatusNotFound, "PLAN_NOT_FOUND", "套餐不存在")
		return
	}
	// 展开阶段的库还没有 version 列：此时无从比对版本，
	// 由下面的 updated_at CAS 兜住并发，不能在这里误判 409。
	// 用按库探测的 hasColumn，而不是进程内全局缓存的 ugb.HasVipPlanVersion：
	// 测试每个用例一个隔离库，全局缓存会把 version 校验整体跳过。
	hasVersion := hasColumn(ctx, h.svc.db, "ugb_vip_plan", "version")
	// 有版本列时 PUT 必须带 version（#73）：允许不带等于允许「整行旧值覆盖」，
	// 运营 A 刚改的价会被运营 B 手上没带版本的页面静默改回原价。
	if hasVersion && body.Version == nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "缺少 version，请刷新后重试")
		return
	}
	// 先比版本：别人已经改过就必须让运营重读最新价再决定，
	// 否则页面上的旧值会静默盖掉一次真实改价。
	if hasVersion && *body.Version != row.Version {
		response.Error(c, http.StatusConflict, "PLAN_VERSION_CONFLICT", "套餐已被他人修改，请刷新后重试")
		return
	}
	// 改价/改赠币是资金参数（gift_u 会进用户付费池），必须二次校验；
	// 只改文案、排序、上下架不走二次校验，避免运营日常维护被卡。
	if changesMoney(row, body.PriceFen, body.GiftU, body.PriceDiamond, body.PriceU) {
		// 与另外 6 个资金写接口共用同一个闸门（moneygate.go）：
		// 改价/改赠币会进用户付费池，必须走「已绑 MFA + 服务端二次校验」。
		// opKey 带上版本：审计能定位「改的是哪一版」，事后可回溯。
		if _, ok := h.moneyGate(c, fmt.Sprintf("vip-plan:%s:%d", id, row.Version)); !ok {
			return
		}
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
	// 赠币与价格挂钩：gift_u 每一分都是真金白银（按每笔购买进用户付费池），
	// 只校验 >= 0 等于允许把 1 元套餐的赠币改成千万，改回原值再抹掉痕迹。
	if err := validateGiftAgainstPrice(next); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_GIFT_U", err.Error())
		return
	}
	// 天数边界 1–3650（紫钻固定 0）：负数与 10 万天都不是运营档位，
	// 而是到期计算/权益表的溢出风险，属于资金参数错误（#73）。
	if next.Days < 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "会员天数不能为负数")
		return
	}
	if strings.EqualFold(next.Tier, "PURPLE") && next.Days != 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "紫钻为终身档，天数必须为 0")
		return
	}
	if !strings.EqualFold(next.Tier, "PURPLE") {
		if next.Days == 0 {
			response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "非终身档的会员天数必须大于 0")
			return
		}
		if next.Days > maxVipPlanDays {
			response.Error(c, http.StatusBadRequest, "INVALID_REQUEST",
				fmt.Sprintf("会员天数不能超过 %d", maxVipPlanDays))
			return
		}
	}
	// 单次改价幅度超过 ±50% 必须显式确认：这是「一次点错就整档改价」的
	// 典型形态，服务端不认前端 confirm 之外的任何隐式假设（#73）。
	if planPriceJumped(row, next) && !body.ConfirmLargeChange {
		response.Error(c, http.StatusBadRequest, "PRICE_CHANGE_CONFIRM_REQUIRED",
			"单次改价幅度超过 50%，需 confirmLargeChange=true")
		return
	}
	actor := CurrentAdmin(c)
	updates := map[string]any{
		"name": next.Name, "subtitle": next.Subtitle, "days": next.Days,
		"price_fen": next.PriceFen, "price_yuan": next.PriceYuan,
		"price_diamond": next.PriceDiamond, "price_u": next.PriceU, "gift_u": next.GiftU,
		"tag": next.Tag, "recommend": next.Recommend, "sort": next.Sort,
		"enabled": next.Enabled, "updated_at": time.Now().UTC(),
	}
	// 带版本条件更新：上面比过版本，但两人几乎同时提交时，
	// 只有先落库的一方 RowsAffected=1，后一方得到 0 → 409，不会互相覆盖。
	if hasVersion {
		updates["version"] = row.Version + 1
		updates["updated_by"] = actor.Username
	} else {
		// 展开阶段没有 version 列：用 updated_at 做 CAS。
		// 粒度是毫秒级时间戳，仍能挡住「两人同时改价」的覆盖，
		// 只是冲突窗口比行版本略宽（同一毫秒内的并发改价）。
		updates["updated_at"] = time.Now().UTC()
	}
	// hasVersion 时按行版本 CAS（#73）：两人几乎同时提交时，只有先落库的
	// 一方 RowsAffected=1，后一方得到 0 → 409，值不会被互相覆盖。
	cas := h.svc.db.WithContext(ctx).Model(&ugb.VipPlanConfig{}).Where("id = ?", id)
	if hasVersion {
		cas = cas.Where("version = ?", row.Version)
	} else {
		cas = cas.Where("updated_at = ?", row.UpdatedAt)
	}
	res := cas.Updates(updates)
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(c, http.StatusConflict, "PLAN_VERSION_CONFLICT", "套餐已被他人修改，请刷新后重试")
		return
	}
	var saved ugb.VipPlanConfig
	if err := h.svc.db.WithContext(ctx).Where("id = ?", id).Take(&saved).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "读取保存结果失败")
		return
	}
	// 审计必须有全字段修改前后对比：只记价格与上下架，
	// 天数/名称/旧赠币被改了也查不出来，等于给资金参数留后门。
	// 审计必须记下本次走的是哪个资金闸门（moneygate.go 挂在 c 上）：
	// 只记前后值，事后无法确认这次改动有没有经过二次校验。
	detail := moneyAuditDetail(c, vipPlanAuditDetail(row, saved))
	_ = AppendAudit(ctx, h.svc.db, actor, "VIP_PLAN_UPDATE", "plan:"+id, detail, clientIP(c))
	response.Data(c, http.StatusOK, toVipPlanItem(saved))
}
