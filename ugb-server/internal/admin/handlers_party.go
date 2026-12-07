package admin

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/admin/handlers_party.go — 管理台 HTTP：派对/语聊房 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_party.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// listPartyCategories：列出派对/语聊房Categories。
//
// 返回字段和后台表格对齐：历史表列是 label / sortOrder / enabled，而后台按
// name / sort / visible 渲染（#57）。两种名字都回，后台既不空白、也不会按错字段。
func (h handler) listPartyCategories(c *gin.Context) {
	var rows []legacy.PartyCategory
	if err := h.svc.db.WithContext(c.Request.Context()).Order("sortOrder ASC").Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		items = append(items, gin.H{
			"id":        row.ID,
			"label":     row.Label,
			"name":      row.Label,
			"visual":    row.Visual,
			"tone":      row.Tone,
			"sortOrder": row.SortOrder,
			"sort":      row.SortOrder,
			"enabled":   row.Enabled,
			"visible":   row.Enabled,
			"createdAt": row.CreatedAt,
			"updatedAt": row.UpdatedAt,
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// patchPartyCategory：部分更新派对/语聊房Category。
//
// 后台发的是 visible（#57 分类显隐），表列却叫 enabled：只认 enabled 时后台
// 点了「隐藏」不会生效还显示成功。两个名字都收，visible 优先；同时兼容
// 后台读的 name / sort 名字，避免再出现「改了一个字段、另一个没跟上」。
func (h handler) patchPartyCategory(c *gin.Context) {
	cid := c.Param("id")
	var body struct {
		Visible   *bool   `json:"visible"`
		Enabled   *bool   `json:"enabled"`
		Sort      *int    `json:"sort"`
		SortOrder *int    `json:"sortOrder"`
		Name      *string `json:"name"`
		Label     *string `json:"label"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	values := map[string]any{"updatedAt": time.Now().UTC()}
	switch {
	case body.Visible != nil:
		values["enabled"] = *body.Visible
	case body.Enabled != nil:
		values["enabled"] = *body.Enabled
	}
	switch {
	case body.Sort != nil:
		values["sortOrder"] = *body.Sort
	case body.SortOrder != nil:
		values["sortOrder"] = *body.SortOrder
	}
	switch {
	case body.Name != nil:
		values["label"] = *body.Name
	case body.Label != nil:
		values["label"] = *body.Label
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.PartyCategory{}).Where("id = ?", cid).Updates(values)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "分类不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listPartyRoomMembers：列出派对/语聊房房间成员。
func (h handler) listPartyRoomMembers(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var rows []legacy.PartyMember
	q := h.svc.db.WithContext(c.Request.Context()).Where("roomId = ?", rid).Order("id ASC")
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// kickPartyRoomMember：踢出派对/语聊房房间成员。
func (h handler) kickPartyRoomMember(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	uid, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	now := time.Now().UTC()
	res := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.PartyMember{}).
		Where("roomId = ? AND userId = ? AND status = ?", rid, uid, "ACTIVE").
		Updates(map[string]any{"status": "LEFT", "leftAt": now, "updatedAt": now})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "成员不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "PARTY_KICK", fmt.Sprintf("room:%d:user:%d", rid, uid), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listPartyRoomSeats：列出派对/语聊房房间Seats。
func (h handler) listPartyRoomSeats(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var rows []legacy.PartySeat
	if err := h.svc.db.WithContext(c.Request.Context()).Where("roomId = ?", rid).Order("seatNo ASC").Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// forceOffPartySeat：强制Off派对/语聊房座位。
func (h handler) forceOffPartySeat(c *gin.Context) {
	rid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	seatNo, _ := strconv.Atoi(c.Param("seatNo"))
	now := time.Now().UTC()
	err := h.svc.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var seat legacy.PartySeat
		if err := tx.Where("roomId = ? AND seatNo = ?", rid, seatNo).Take(&seat).Error; err != nil {
			return err
		}
		return tx.Model(&seat).Updates(map[string]any{
			"occupantMemberId": nil, "status": "EMPTY", "occupiedAt": nil, "updatedAt": now,
		}).Error
	})
	if err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "麦位不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listPartyAudits：列出派对/语聊房Audits。
func (h handler) listPartyAudits(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	q := h.svc.db.WithContext(c.Request.Context()).Model(&legacy.PartyAuditEvent{}).Order("id DESC").Limit(limit)
	if rid := c.Query("roomId"); rid != "" {
		if id, err := strconv.ParseInt(rid, 10, 64); err == nil {
			q = q.Where("roomId = ?", id)
		}
	}
	var rows []legacy.PartyAuditEvent
	if err := q.Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
