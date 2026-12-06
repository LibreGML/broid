package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
	ugb "github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/handlers_system.go — 管理台 HTTP：系统 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_system.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// patchSystemAdmin：部分更新系统管理员。
func (h handler) patchSystemAdmin(c *gin.Context) {
	aid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Status      *string  `json:"status"`
		Roles       []string `json:"roles"`
		DisplayName *string  `json:"displayName"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	// 任何角色/状态变更都让权限版本 +1：旧 token 里的旧角色不能继续生效。
	values := map[string]any{
		"updated_at":          time.Now().UTC(),
		"permissions_version": gorm.Expr("permissions_version + 1"),
	}
	if body.Status != nil {
		values["status"] = strings.ToUpper(*body.Status)
	}
	if body.DisplayName != nil {
		values["display_name"] = *body.DisplayName
	}
	if body.Roles != nil {
		b, _ := json.Marshal(body.Roles)
		values["roles"] = b
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&AdminUser{}).Where("id = ?", aid).Updates(values)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "管理员不存在")
		return
	}
	actor := CurrentAdmin(c)
	_ = AppendAudit(c.Request.Context(), h.svc.db, actor, "ADMIN_PATCH", fmt.Sprintf("admin:%d", aid), "", clientIP(c))
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// resetSystemAdminPassword：重置系统管理员密码。
func (h handler) resetSystemAdminPassword(c *gin.Context) {
	aid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	if !validAdminPassword(body.Password) {
		response.Error(c, http.StatusBadRequest, "ADMIN_PASSWORD_WEAK", "密码至少 10 位，且需包含大小写/数字/符号中的三类")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	// 重置密码同时让权限版本 +1：管理员被迫重新登录，旧 token 立即失效。
	res := h.svc.db.WithContext(c.Request.Context()).Model(&AdminUser{}).Where("id = ?", aid).
		Updates(map[string]any{
			"password_hash":       string(hash),
			"permissions_version": gorm.Expr("permissions_version + 1"),
			"updated_at":          time.Now().UTC(),
		})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "管理员不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listSystemRoles：列出系统角色。
func (h handler) listSystemRoles(c *gin.Context) {
	tree := gin.H{
		"roles": []gin.H{
			{"id": roleSuperAdmin, "label": "超级管理员", "permissions": []string{"*"}},
			{"id": roleOpsAdmin, "label": "运营管理员", "permissions": []string{"read", "write", "cs"}},
			{"id": roleFinanceAdmin, "label": "财务管理员", "permissions": []string{"read", "finance", "write"}},
			{"id": roleCSAgent, "label": "客服", "permissions": []string{"read", "cs"}},
			{"id": roleAuditor, "label": "审计只读", "permissions": []string{"read"}},
		},
	}
	response.Data(c, http.StatusOK, tree)
}

// listSystemDict：列出系统字典。
func (h handler) listSystemDict(c *gin.Context) {
	var rows []SysDict
	_ = h.svc.db.WithContext(c.Request.Context()).Order("dict_key ASC").Find(&rows).Error
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// getSystemDict：获取系统字典。
func (h handler) getSystemDict(c *gin.Context) {
	key := c.Param("key")
	var row SysDict
	if err := h.svc.db.WithContext(c.Request.Context()).Where("dict_key = ?", key).Take(&row).Error; err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "键不存在")
		return
	}
	response.Data(c, http.StatusOK, row)
}

// putSystemDict：写入系统字典。
func (h handler) putSystemDict(c *gin.Context) {
	key := c.Param("key")
	var body struct {
		DictValue string `json:"dictValue"`
		Remark    string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	now := time.Now().UTC()
	row := SysDict{DictKey: key, DictValue: body.DictValue, Remark: body.Remark, UpdatedAt: now}
	if err := h.svc.db.WithContext(c.Request.Context()).Save(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "保存失败")
		return
	}
	response.Data(c, http.StatusOK, row)
}

// listSystemRisk：列出系统风控。
func (h handler) listSystemRisk(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// riskRow 结构体：风控Row。
	type riskRow struct {
		ID        int64     `json:"id"`
		Kind      string    `json:"kind"`
		UserID    int64     `json:"userId"`
		Detail    string    `json:"detail"`
		CreatedAt time.Time `json:"createdAt"`
	}
	var items []riskRow
	ctx := c.Request.Context()
	db := h.svc.db.WithContext(ctx)

	var locks []ugb.UserDomainLock
	_ = db.Order("created_at DESC").Limit(limit).Find(&locks).Error
	for _, l := range locks {
		items = append(items, riskRow{
			ID: l.UserID, Kind: "DOMAIN_LOCK", UserID: l.UserID,
			Detail: "domain=" + l.Domain, CreatedAt: l.CreatedAt,
		})
	}
	var ops []ugb.SecurityOperation
	_ = db.Order("id DESC").Limit(limit).Find(&ops).Error
	for _, o := range ops {
		detail := o.Operation + " / " + o.Status
		if o.ResultJSON != nil && *o.ResultJSON != "" {
			detail += " · " + *o.ResultJSON
		}
		items = append(items, riskRow{
			ID: o.ID, Kind: "SECURITY_OP", UserID: o.ActorUserID,
			Detail: detail, CreatedAt: o.CreatedAt,
		})
	}
	if len(items) > limit {
		items = items[:limit]
	}
	response.Data(c, http.StatusOK, gin.H{"items": items, "limit": limit})
}
