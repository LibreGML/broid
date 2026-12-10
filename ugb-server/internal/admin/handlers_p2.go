package admin

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/vip"
)

// 文件 ugb-server/internal/admin/handlers_p2.go — 管理台 HTTP：p2（见实现） 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_p2.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_ID INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_ID INVALID_REQUEST NOT_FOUND
// listUserConsents：列出用户授权同意。
func (h handler) listUserConsents(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		UserID    int64  `json:"userId" gorm:"column:user_id"`
		DocType   string `json:"docType" gorm:"column:doc_type"`
		Version   string `json:"version" gorm:"column:version"`
		CreatedAt string `json:"createdAt" gorm:"column:created_at"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_legal_consent").
		Select("user_id, doc_type, version, created_at").Order("created_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listVipPrivacy：列出会员隐私。
func (h handler) listVipPrivacy(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	db := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.VipPrivacy{}).Order("user_id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []ugb.VipPrivacy
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// patchVipPrivacy：部分更新会员隐私。
func (h handler) patchVipPrivacy(c *gin.Context) {
	var body struct {
		UserID         int64 `json:"userId"`
		HideOnline     *bool `json:"hideOnline"`
		HidePopularity *bool `json:"hidePopularity"`
		AllowViewFans  *bool `json:"allowViewFans"`
		BlockShare     *bool `json:"blockShare"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserID <= 0 ||
		(body.HideOnline == nil && body.HidePopularity == nil && body.AllowViewFans == nil && body.BlockShare == nil) {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "需要 userId 与至少一个隐私字段")
		return
	}
	prefs, err := vip.SetPrivacy(c.Request.Context(), h.svc.db, body.UserID, body.HideOnline, body.HidePopularity, body.AllowViewFans, body.BlockShare)
	if err != nil {
		var ve *vip.Error
		if errors.As(err, &ve) {
			response.Error(c, ve.Status, ve.Code, ve.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	if body.HideOnline != nil && h.opts.PresenceChanged != nil {
		h.opts.PresenceChanged(c.Request.Context(), body.UserID)
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "VIP_PRIVACY_PATCH",
		"user:"+strconv.FormatInt(body.UserID, 10),
		fmt.Sprintf("hideOnline=%v hidePopularity=%v allowViewFans=%v", prefs.HideOnline, prefs.HidePopularity, prefs.AllowViewFans),
		clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "prefs": prefs})
}

// listProfileVisits：列出Profile访问。
func (h handler) listProfileVisits(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID        int64  `json:"id" gorm:"column:id"`
		VisitorID int64  `json:"visitorId" gorm:"column:visitor_id"`
		HostID    int64  `json:"hostId" gorm:"column:host_id"`
		CreatedAt string `json:"createdAt" gorm:"column:created_at"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_profile_visit").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("visitor_id = ? OR host_id = ?", uid, uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listUserRemarks：列出用户Remarks。
func (h handler) listUserRemarks(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		UserID    int64  `json:"userId" gorm:"column:user_id"`
		TargetID  int64  `json:"targetId" gorm:"column:target_user_id"`
		Remark    string `json:"remark" gorm:"column:remark"`
		UpdatedAt string `json:"updatedAt" gorm:"column:updated_at"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_user_remark").Order("updated_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ? OR target_user_id = ?", uid, uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listStickers：列出表情。
func (h handler) listStickers(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID        int64  `json:"id" gorm:"column:id"`
		UserID    int64  `json:"userId" gorm:"column:user_id"`
		URL       string `json:"url" gorm:"column:url"`
		CreatedAt string `json:"createdAt" gorm:"column:created_at"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_chat_sticker").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// deleteSticker：删除表情。
func (h handler) deleteSticker(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效 ID")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Where("id = ?", id).Delete(&ugb.ChatSticker{})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "贴纸不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "STICKER_DELETE", "sticker:"+strconv.FormatInt(id, 10), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listReactions：列出表情回应。
func (h handler) listReactions(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID        int64  `json:"id" gorm:"column:id"`
		MessageID int64  `json:"messageId" gorm:"column:message_id"`
		UserID    int64  `json:"userId" gorm:"column:user_id"`
		Emoji     string `json:"emoji" gorm:"column:emoji"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_message_reaction").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listMallAddresses：列出商城地址。
func (h handler) listMallAddresses(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		UserID int64  `json:"userId" gorm:"column:user_id"`
		Name   string `json:"name" gorm:"column:name"`
		Phone  string `json:"phone" gorm:"column:phone"`
		Region string `json:"region" gorm:"column:region"`
		Detail string `json:"detail" gorm:"column:detail"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_address").Order("updated_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listDomainLocks：列出域锁。
func (h handler) listDomainLocks(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	db := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.UserDomainLock{}).Order("created_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []ugb.UserDomainLock
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// unlockDomainLock：解锁域锁。
func (h handler) unlockDomainLock(c *gin.Context) {
	uid, _ := strconv.ParseInt(c.Query("userId"), 10, 64)
	domain := c.Query("domain")
	if uid <= 0 || domain == "" {
		var body struct {
			UserID int64  `json:"userId"`
			Domain string `json:"domain"`
		}
		_ = c.ShouldBindJSON(&body)
		if uid <= 0 {
			uid = body.UserID
		}
		if domain == "" {
			domain = body.Domain
		}
	}
	if uid <= 0 || domain == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "需要 userId 与 domain")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Where("user_id = ? AND domain = ?", uid, domain).
		Delete(&ugb.UserDomainLock{})
	if res.Error != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "解锁失败")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "DOMAIN_UNLOCK", "user:"+strconv.FormatInt(uid, 10), domain, clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true, "deleted": res.RowsAffected})
}

// listUserExt：列出用户扩展。
func (h handler) listUserExt(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		UserID int64  `json:"userId" gorm:"column:user_id"`
		Extra  string `json:"extra" gorm:"column:extra_json"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_user_ext").
		Select("user_id, COALESCE(extra_json,'') as extra_json").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listTrendLikes：列出动态点赞。
func (h handler) listTrendLikes(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		TrendID   int64  `json:"trendId" gorm:"column:trend_id"`
		UserID    int64  `json:"userId" gorm:"column:user_id"`
		CreatedAt string `json:"createdAt" gorm:"column:created_at"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_trend_like").Order("created_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listPartyVisits：列出派对/语聊房访问。
func (h handler) listPartyVisits(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID     int64 `json:"id" gorm:"column:id"`
		RoomID int64 `json:"roomId" gorm:"column:roomId"`
		UserID int64 `json:"userId" gorm:"column:userId"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("PartyVisit").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("userId = ?", uid)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listRefreshRetries：列出刷新令牌Retries。
func (h handler) listRefreshRetries(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	db := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.AuthRefreshRetry{}).Order("created_at DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("user_id = ?", uid)
	}
	var rows []ugb.AuthRefreshRetry
	_ = db.Find(&rows).Error
	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		items = append(items, gin.H{
			"sessionId": r.SessionID, "requestId": r.RequestID, "userId": r.UserID,
			"kind": r.Kind, "expiresAt": r.ExpiresAt, "createdAt": r.CreatedAt,
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// listPlatformAvatars：列出平台头像。
func (h handler) listPlatformAvatars(c *gin.Context) {
	limit := parseLimit(c, 100, 500)
	// row 结构体：row（见实现）。
	type row struct {
		ID       int64  `json:"id" gorm:"column:id"`
		Filename string `json:"filename" gorm:"column:filename"`
		URL      string `json:"url" gorm:"column:url"`
		Status   int    `json:"status" gorm:"column:status"`
	}
	var rows []row
	err := h.svc.db.WithContext(c.Request.Context()).Table("PlatformAvatar").
		Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		// Nest 表列名可能不同；降级只取 id
		// bare 结构体：bare（见实现）。
		type bare struct {
			ID int64 `json:"id" gorm:"column:id"`
		}
		var bareRows []bare
		_ = h.svc.db.WithContext(c.Request.Context()).Table("PlatformAvatar").
			Select("id").Order("id DESC").Limit(limit).Find(&bareRows).Error
		items := make([]gin.H, 0, len(bareRows))
		for _, r := range bareRows {
			items = append(items, gin.H{"id": r.ID})
		}
		response.Data(c, http.StatusOK, gin.H{"items": items})
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// timOpsHealth：TIM运营健康检查。
func (h handler) timOpsHealth(c *gin.Context) {
	response.Data(c, http.StatusOK, gin.H{
		"items": []gin.H{{
			"service": "TIM",
			"status":  "configured_via_env",
			"hint":    "运维请对照 TENCENT_IM_*；管理端不直接代发 TIM 管理员指令以外的破坏性操作",
		}},
	})
}

// listMallMerchants：列出商城Merchants。
func (h handler) listMallMerchants(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID           int64  `json:"id" gorm:"column:id"`
		Name         string `json:"name" gorm:"column:name"`
		Status       string `json:"status" gorm:"column:status"`
		ContactName  string `json:"contactName" gorm:"column:contact_name"`
		ContactPhone string `json:"contactPhone" gorm:"column:contact_phone"`
		LicenseNo    string `json:"licenseNo" gorm:"column:license_no"`
	}
	var rows []row
	_ = h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_merchant").
		Order("id DESC").Limit(limit).Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// patchMallMerchant：部分更新商城商户。
func (h handler) patchMallMerchant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效 ID")
		return
	}
	var body struct {
		Status       *string `json:"status"`
		Name         *string `json:"name"`
		ContactName  *string `json:"contactName"`
		ContactPhone *string `json:"contactPhone"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	vals := map[string]any{"updated_at": time.Now().UTC()}
	if body.Status != nil {
		vals["status"] = strings.ToUpper(strings.TrimSpace(*body.Status))
	}
	if body.Name != nil {
		vals["name"] = strings.TrimSpace(*body.Name)
	}
	if body.ContactName != nil {
		vals["contact_name"] = strings.TrimSpace(*body.ContactName)
	}
	if body.ContactPhone != nil {
		vals["contact_phone"] = strings.TrimSpace(*body.ContactPhone)
	}
	if len(vals) == 1 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "无更新字段")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Table("ugb_mall_merchant").Where("id = ?", id).Updates(vals)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "商家不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "MALL_MERCHANT_PATCH", "merchant:"+strconv.FormatInt(id, 10), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listDressCatalog：列出装扮目录。
func (h handler) listDressCatalog(c *gin.Context) {
	limit := parseLimit(c, 100, 500)
	// row 结构体：row（见实现）。
	type row struct {
		ID           int64  `json:"id" gorm:"column:id"`
		Name         string `json:"name" gorm:"column:name"`
		Type         string `json:"type" gorm:"column:type"`
		PriceDiamond int64  `json:"priceDiamond" gorm:"column:price_diamond"`
		Status       string `json:"status" gorm:"column:status"`
		Rarity       string `json:"rarity" gorm:"column:rarity"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("ugb_item").
		Where("price_diamond > 0 OR type IN ?", []string{
			"CAR", "ENTRY_BANNER", "FRAME", "MOUNT", "BUBBLE", "DRESS", "AVATAR_FRAME", "GIFT",
		}).
		Order("id DESC").Limit(limit)
	if t := strings.TrimSpace(c.Query("type")); t != "" {
		db = db.Where("type = ?", t)
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// patchItem：部分更新道具。
func (h handler) patchItem(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "无效 ID")
		return
	}
	var body struct {
		Status       *string `json:"status"`
		PriceDiamond *int64  `json:"priceDiamond"`
		Name         *string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	vals := map[string]any{"updated_at": time.Now().UTC()}
	if body.Status != nil {
		vals["status"] = strings.ToUpper(strings.TrimSpace(*body.Status))
	}
	if body.PriceDiamond != nil {
		vals["price_diamond"] = *body.PriceDiamond
	}
	if body.Name != nil {
		vals["name"] = strings.TrimSpace(*body.Name)
	}
	if len(vals) == 1 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "无更新字段")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.Item{}).Where("id = ?", id).Updates(vals)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "道具不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "ITEM_PATCH", "item:"+strconv.FormatInt(id, 10), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listNestPointPackages：列出Nest点套餐包。
func (h handler) listNestPointPackages(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID     int64  `json:"id" gorm:"column:id"`
		Name   string `json:"name" gorm:"column:name"`
		Points int64  `json:"points" gorm:"column:points"`
		Price  int64  `json:"priceCents" gorm:"column:price"`
		Status int    `json:"status" gorm:"column:status"`
	}
	var rows []row
	_ = h.svc.db.WithContext(c.Request.Context()).Table("PointPackage").
		Order("id DESC").Limit(limit).Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// splashConfig：开屏配置。
func (h handler) splashConfig(c *gin.Context) {
	response.Data(c, http.StatusOK, gin.H{
		"items": []gin.H{{
			"key":    "splash",
			"note":   "启屏/强更由客户端与发布渠道配置；此处仅占位登记，无独立 ugb 表",
			"status": "documented",
		}},
	})
}

// listPartyMembersAll：列出派对/语聊房成员All。
func (h handler) listPartyMembersAll(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID     int64 `json:"id" gorm:"column:id"`
		RoomID int64 `json:"roomId" gorm:"column:roomId"`
		UserID int64 `json:"userId" gorm:"column:userId"`
		Role   int   `json:"role" gorm:"column:role"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("PartyMember").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("userId = ?", uid)
	}
	if rid := strings.TrimSpace(c.Query("roomId")); rid != "" {
		if n, err := strconv.ParseInt(rid, 10, 64); err == nil {
			db = db.Where("roomId = ?", n)
		}
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listPartySeatsAll：列出派对/语聊房SeatsAll。
func (h handler) listPartySeatsAll(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID     int64 `json:"id" gorm:"column:id"`
		RoomID int64 `json:"roomId" gorm:"column:roomId"`
		SeatNo int   `json:"seatNo" gorm:"column:seatNo"`
		UserID int64 `json:"userId" gorm:"column:userId"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("PartySeat").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("userId = ?", uid)
	}
	if rid := strings.TrimSpace(c.Query("roomId")); rid != "" {
		if n, err := strconv.ParseInt(rid, 10, 64); err == nil {
			db = db.Where("roomId = ?", n)
		}
	}
	var rows []row
	_ = db.Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// listIMMessagesRecent：列出IM消息Recent。
func (h handler) listIMMessagesRecent(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID             int64  `json:"id" gorm:"column:id"`
		ConversationID int64  `json:"conversationId" gorm:"column:conversationId"`
		SenderID       int64  `json:"senderId" gorm:"column:senderId"`
		Type           string `json:"type" gorm:"column:type"`
		CreatedAt      string `json:"createdAt" gorm:"column:createdAt"`
	}
	db := h.svc.db.WithContext(c.Request.Context()).Table("MessageRecord").Order("id DESC").Limit(limit)
	if uid, ok := queryUserID(c); ok {
		db = db.Where("senderId = ?", uid)
	}
	var rows []row
	err := db.Find(&rows).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		response.Data(c, http.StatusOK, gin.H{"items": []any{}})
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
