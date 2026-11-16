package upload

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/upload/audit.go — 本文件职责：审核（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/upload/audit.go
// 搜: 上传 媒体 审核 看图 403 转码 Media GatedImageKind 转码超时 ffprobe HDR needsMobileEncode 草稿预览 已焚毁 AuditStatusWire AUTH_UNAUTHORIZED INVALID_REQUEST NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: AUTH_UNAUTHORIZED INVALID_REQUEST NOT_FOUND
// AuditStatusWire 结构体：审核状态Wire。
type AuditStatusWire struct {
	MediaID string `json:"mediaId"`
	Status  string `json:"status"` // REVIEW | PASS | BLOCK
	Reason  string `json:"reason,omitempty"`
	URL     string `json:"url"`
	Kind    string `json:"kind"`
}

// mediaAuditStatus：媒体审核状态。
func (h *handler) mediaAuditStatus(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "媒体 id 无效")
		return
	}
	var media ugb.Media
	if err := h.db.WithContext(c.Request.Context()).Where("id = ? AND owner_user_id = ?", id, userID).Take(&media).Error; err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "媒体不存在")
		return
	}
	status, reason := mediaAuditWire(c, h, &media)
	response.Data(c, http.StatusOK, AuditStatusWire{
		MediaID: strconv.FormatInt(media.ID, 10),
		Status:  status,
		Reason:  reason,
		URL:     displayURL(&media),
		Kind:    media.Kind,
	})
}

// mediaAuditWire：媒体审核Wire。
func mediaAuditWire(c *gin.Context, h *handler, media *ugb.Media) (status, reason string) {
	switch strings.ToUpper(media.Status) {
	case "NORMAL":
		return "PASS", ""
	case "QUARANTINE", "BLOCKED":
		reason = latestAuditReason(c, h, media.ID)
		return "BLOCK", reason
	case "AUDITING":
		reason = latestAuditReason(c, h, media.ID)
		// If audit row already BLOCK but media not yet updated, surface BLOCK.
		var row struct {
			Status string
			Label  string
		}
		_ = h.db.WithContext(c.Request.Context()).Table("ugb_media_audit").
			Select("status, label").Where("media_id = ?", media.ID).Order("id DESC").Limit(1).Scan(&row)
		switch strings.ToUpper(row.Status) {
		case "BLOCK":
			return "BLOCK", ugbcos.ReasonZH(firstNonEmpty(row.Label, reason))
		case "PASS":
			return "PASS", ""
		default:
			return "REVIEW", ugbcos.ReasonZH(reason)
		}
	default:
		return "REVIEW", ""
	}
}

// latestAuditReason：latest审核Reason。
func latestAuditReason(c *gin.Context, h *handler, mediaID int64) string {
	var label string
	_ = h.db.WithContext(c.Request.Context()).Table("ugb_media_audit").
		Select("label").Where("media_id = ?", mediaID).Order("id DESC").Limit(1).Scan(&label)
	if label == "" {
		_ = h.db.WithContext(c.Request.Context()).Table("ugb_media_audit").
			Select("suggestion").Where("media_id = ?", mediaID).Order("id DESC").Limit(1).Scan(&label)
	}
	return ugbcos.ReasonZH(label)
}

// displayURL：displayURL（见实现）。
func displayURL(media *ugb.Media) string {
	if media == nil {
		return ""
	}
	if strings.ToUpper(media.Status) == "NORMAL" && strings.TrimSpace(media.PublicURL) != "" {
		return media.PublicURL
	}
	return PublicURL(media.Path)
}

// firstNonEmpty：firstNonEmpty（见实现）。
func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// GatedImageKind 这类图必须审核通过才能用。
func GatedImageKind(kind string) bool {
	switch kind {
	case KindTrend, KindAvatar, KindPhoto, KindBackground, KindChatImage:
		return true
	default:
		return false
	}
}
