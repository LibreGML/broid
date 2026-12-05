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
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/admin/handlers_content.go — 管理台 HTTP：内容 相关接口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/handlers_content.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: INTERNAL_ERROR INVALID_REQUEST NOT_FOUND
// errMediaAbsent：媒体行不存在（关联头像/照片指向已删除的媒体）。
var errMediaAbsent = errors.New("media row missing")

// listContentAvatars：列出内容头像。
func (h handler) listContentAvatars(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		UserID    int64     `json:"userId" gorm:"column:user_id"`
		MediaID   int64     `json:"mediaId" gorm:"column:media_id"`
		Path      string    `json:"path" gorm:"column:path"`
		Mime      string    `json:"mime" gorm:"column:mime"`
		URL       string    `json:"url" gorm:"-"`
		UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at"`
	}
	var rows []row
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_user_avatar AS a").
		Select("a.user_id, a.media_id, a.updated_at, COALESCE(m.path, '') AS path, COALESCE(m.mime, '') AS mime").
		Joins("LEFT JOIN ugb_media AS m ON m.id = a.media_id")
	if uid, ok := queryUserID(c); ok {
		q = q.Where("a.user_id = ?", uid)
	}
	// 查询失败必须回 5xx：吞错后返回空列表，运营会以为「没有待处理头像」。
	if err := q.Order("a.updated_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	for i := range rows {
		if rows[i].Path != "" {
			rows[i].URL = upload.PublicURL(rows[i].Path)
		}
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// rejectContentAvatar：驳回内容头像。
// 删除头像关联与封禁媒体必须同一事务：只删关联不封媒体会留下仍可公开访问的图，
// 只封媒体不删关联会让客户端继续显示被驳回的头像。
func (h handler) rejectContentAvatar(c *gin.Context) {
	uid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ctx := c.Request.Context()
	actor := CurrentAdmin(c)
	err := h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var av ugb.UserAvatar
		if err := tx.Where("user_id = ?", uid).Take(&av).Error; err != nil {
			return err
		}
		if err := tx.Delete(&ugb.UserAvatar{}, uid).Error; err != nil {
			return err
		}
		res := tx.Model(&ugb.Media{}).Where("id = ?", av.MediaID).Update("status", "BLOCKED")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errMediaAbsent
		}
		return AppendAudit(ctx, tx, actor, "AVATAR_REJECT", fmt.Sprintf("user:%d", uid), "", clientIP(c))
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "无自定义头像")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listContentPhotos：列出内容照片。
func (h handler) listContentPhotos(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		ID        int64     `json:"id" gorm:"column:id"`
		UserID    int64     `json:"userId" gorm:"column:user_id"`
		MediaID   int64     `json:"mediaId" gorm:"column:media_id"`
		SortOrder int       `json:"sortOrder" gorm:"column:sort_order"`
		Path      string    `json:"path" gorm:"column:path"`
		Mime      string    `json:"mime" gorm:"column:mime"`
		URL       string    `json:"url" gorm:"-"`
		CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
	}
	var rows []row
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_user_photo AS p").
		Select("p.id, p.user_id, p.media_id, p.sort_order, p.created_at, COALESCE(m.path, '') AS path, COALESCE(m.mime, '') AS mime").
		Joins("LEFT JOIN ugb_media AS m ON m.id = p.media_id")
	if uid, ok := queryUserID(c); ok {
		q = q.Where("p.user_id = ?", uid)
	}
	if err := q.Order("p.id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	for i := range rows {
		if rows[i].Path != "" {
			rows[i].URL = upload.PublicURL(rows[i].Path)
		}
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// rejectContentPhoto：驳回内容照片。
// 与头像同理：删照片关联和封禁媒体在同一事务，失败回 5xx 让人工可重试。
func (h handler) rejectContentPhoto(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ctx := c.Request.Context()
	err := h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ph ugb.UserPhoto
		if err := tx.Take(&ph, pid).Error; err != nil {
			return err
		}
		if err := tx.Delete(&ugb.UserPhoto{}, pid).Error; err != nil {
			return err
		}
		res := tx.Model(&ugb.Media{}).Where("id = ?", ph.MediaID).Update("status", "BLOCKED")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errMediaAbsent
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "照片不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listContentMedia：列出内容媒体。
func (h handler) listContentMedia(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	q := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.Media{}).Order("id DESC")
	if uid, ok := queryUserID(c); ok {
		q = q.Where("owner_user_id = ?", uid)
	}
	var rows []ugb.Media
	if err := q.Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, m := range rows {
		items = append(items, gin.H{
			"id":          m.ID,
			"userId":      m.OwnerUserID,
			"ownerUserId": m.OwnerUserID,
			"kind":        m.Kind,
			"path":        m.Path,
			"url":         upload.PublicURL(m.Path),
			"mime":        m.Mime,
			"size":        m.Size,
			"status":      m.Status,
			"createdAt":   m.CreatedAt,
			"updatedAt":   m.UpdatedAt,
		})
	}
	response.Data(c, http.StatusOK, gin.H{"items": items})
}

// quarantineContentMedia：隔离内容媒体。
// 改状态与建待审记录同一事务：只隔离不建记录会让该媒体从审核队列里消失；
// 只建记录不隔离则隔离形同虚设。
func (h handler) quarantineContentMedia(c *gin.Context) {
	mid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ctx := c.Request.Context()
	now := time.Now().UTC()
	err := h.svc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m ugb.Media
		if err := tx.Take(&m, mid).Error; err != nil {
			return err
		}
		res := tx.Model(&m).Update("status", "QUARANTINE")
		if res.Error != nil {
			return res.Error
		}
		audit := MediaAudit{
			MediaID: &mid, UserID: m.OwnerUserID, Biz: "media", URL: m.Path,
			Status: "PENDING", CreatedAt: now, UpdatedAt: now,
		}
		return tx.Create(&audit).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "媒体不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listContentComments：列出内容Comments。
func (h handler) listContentComments(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.TrendComment
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// deleteContentComment：删除内容评论。
func (h handler) deleteContentComment(c *gin.Context) {
	cid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res := h.svc.db.WithContext(c.Request.Context()).Delete(&ugb.TrendComment{}, cid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "评论不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listContentTopics：列出内容话题。
func (h handler) listContentTopics(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.Topic
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

// createContentTopic：创建内容话题。
func (h handler) createContentTopic(c *gin.Context) {
	var body struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "name 必填")
		return
	}
	st := "ACTIVE"
	if body.Status != nil && *body.Status != "" {
		st = strings.ToUpper(*body.Status)
	}
	now := time.Now().UTC()
	row := ugb.Topic{Name: strings.TrimSpace(body.Name), Description: body.Description, Status: st, CreatedAt: now, UpdatedAt: now}
	if err := h.svc.db.WithContext(c.Request.Context()).Create(&row).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "创建失败")
		return
	}
	response.Data(c, http.StatusCreated, row)
}

// patchContentTopic：部分更新内容话题。
func (h handler) patchContentTopic(c *gin.Context) {
	tid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	values := map[string]any{"updated_at": time.Now().UTC()}
	if body.Name != nil {
		values["name"] = *body.Name
	}
	if body.Description != nil {
		values["description"] = *body.Description
	}
	if body.Status != nil {
		values["status"] = strings.ToUpper(*body.Status)
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.Topic{}).Where("id = ?", tid).Updates(values)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "话题不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listContentBackgrounds：列出内容背景。
func (h handler) listContentBackgrounds(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	// row 结构体：row（见实现）。
	type row struct {
		UserID  int64  `json:"userId" gorm:"column:user_id"`
		MediaID int64  `json:"mediaId" gorm:"column:media_id"`
		Path    string `json:"path" gorm:"column:path"`
		Mime    string `json:"mime" gorm:"column:mime"`
		URL     string `json:"url" gorm:"-"`
	}
	var rows []row
	q := h.svc.db.WithContext(c.Request.Context()).Table("ugb_user_background AS b").
		Select("b.user_id, b.media_id, COALESCE(m.path, '') AS path, COALESCE(m.mime, '') AS mime").
		Joins("LEFT JOIN ugb_media AS m ON m.id = b.media_id")
	if uid, ok := queryUserID(c); ok {
		q = q.Where("b.user_id = ?", uid)
	}
	err := q.Order("b.user_id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		// 查询失败不能伪装成「没有背景」：运营会据此误判线上无背景图。
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	for i := range rows {
		if rows[i].Path != "" {
			rows[i].URL = upload.PublicURL(rows[i].Path)
		}
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
