package admin

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/admin/ims.go — 本文件职责：ims（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/ims.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 ApplyMediaAuditDecision AuditSideEffects EnqueueMediaAudit EnqueueMediaAuditInput
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// EnqueueMediaAuditInput 结构体：入队媒体审核Input。
type EnqueueMediaAuditInput struct {
	MediaID    *int64
	UserID     int64
	Biz        string
	URL        string
	ObjectKey  string
	JobID      string
	Status     string
	Suggestion string
}

// AuditSideEffects 结构体：审核SideEffects。
type AuditSideEffects struct {
	Cos     *ugbcos.Client
	Notices *notice.Publisher
}

// EnqueueMediaAudit 进媒体审核队列。
func EnqueueMediaAudit(ctx context.Context, db *gorm.DB, in EnqueueMediaAuditInput) (MediaAudit, error) {
	now := time.Now().UTC()
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status == "" {
		status = "PENDING"
	}
	suggestion := strings.TrimSpace(in.Suggestion)
	row := MediaAudit{
		MediaID: in.MediaID, UserID: in.UserID, Biz: strings.TrimSpace(in.Biz),
		URL: strings.TrimSpace(in.URL), ObjectKey: strings.TrimSpace(in.ObjectKey),
		JobID: strings.TrimSpace(in.JobID), Status: status, Suggestion: suggestion,
		CreatedAt: now, UpdatedAt: now,
	}
	err := db.WithContext(ctx).Create(&row).Error
	return row, err
}

// applyCosAuditNotice：应用COS审核通知。
func applyCosAuditNotice(ctx context.Context, db *gorm.DB, noticePayload ugbcos.AuditNotice, fx AuditSideEffects) error {
	status := ugbcos.StatusFromResult(noticePayload.Result, noticePayload.State)
	suggestion := strings.TrimSpace(noticePayload.Label)
	if suggestion == "" {
		suggestion = "cos_result_" + strings.TrimSpace(strings.ToLower(status))
	}
	now := time.Now().UTC()
	raw := noticePayload.Raw
	updates := map[string]any{
		"status": status, "suggestion": suggestion, "label": noticePayload.Label,
		"updated_at": now, "callback_raw": raw,
	}
	if noticePayload.JobID != "" {
		updates["job_id"] = noticePayload.JobID
	}
	if noticePayload.Score != nil {
		updates["score"] = *noticePayload.Score
	}
	if status == "PASS" || status == "BLOCK" {
		updates["decided_at"] = now
	}

	var row MediaAudit
	// 按 object_key 查最新一条，不论状态：同一个审核任务重复回调时，
	// 第二次不能因为行已 PASS/BLOCK 而查不到、又新建一行（运营会看到重复队列）。
	err := db.WithContext(ctx).
		Where("object_key = ?", noticePayload.ObjectKey).
		Order("id DESC").Limit(1).Find(&row).Error
	if err != nil {
		return err
	}
	if row.ID != 0 {
		current := strings.ToUpper(strings.TrimSpace(row.Status))
		if current == "PASS" || current == "BLOCK" {
			if current != status {
				// 同一 image 收到不同结论：保留首个结论，后续交人工排查（不再改媒体状态）。
				slog.Warn("cos image audit conflicting callback ignored",
					"objectKey", noticePayload.ObjectKey, "existing", current, "incoming", status)
			}
			return nil
		}
	}
	if row.ID == 0 {
		biz := ugbcos.BizFromObjectKey(noticePayload.ObjectKey)
		row = MediaAudit{
			UserID: 0, Biz: biz, URL: "", ObjectKey: noticePayload.ObjectKey, JobID: noticePayload.JobID,
			Label: noticePayload.Label, Score: noticePayload.Score, CallbackRaw: &raw,
			Status: status, Suggestion: suggestion, CreatedAt: now, UpdatedAt: now,
		}
		if status == "PASS" || status == "BLOCK" {
			row.DecidedAt = &now
		}
		// Try attach media_id via object_key on ugb_media.
		var media ugb.Media
		if db.WithContext(ctx).Where("object_key = ?", noticePayload.ObjectKey).Take(&media).Error == nil {
			mid := media.ID
			row.MediaID = &mid
			row.UserID = media.OwnerUserID
			if row.Biz == "" {
				row.Biz = media.Kind
			}
		}
		if err := db.WithContext(ctx).Create(&row).Error; err != nil {
			return err
		}
	} else {
		if err := db.WithContext(ctx).Model(&MediaAudit{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			return err
		}
		if err := db.WithContext(ctx).First(&row, row.ID).Error; err != nil {
			return err
		}
	}
	return ApplyMediaAuditDecision(ctx, db, row, status, noticePayload.Label, fx)
}

// ApplyMediaAuditDecision 审核结论：放行或隔离；驳回通知所有者。
func ApplyMediaAuditDecision(ctx context.Context, db *gorm.DB, row MediaAudit, status, label string, fx AuditSideEffects) error {
	status = strings.ToUpper(strings.TrimSpace(status))
	if row.MediaID == nil || *row.MediaID <= 0 {
		return nil
	}
	mediaID := *row.MediaID
	var media ugb.Media
	if err := db.WithContext(ctx).First(&media, mediaID).Error; err != nil {
		return nil
	}
	now := time.Now().UTC()
	switch status {
	case "PASS":
		updates := map[string]any{"status": "NORMAL", "updated_at": now}
		if strings.TrimSpace(media.ObjectKey) != "" && fx.Cos != nil && fx.Cos.Ready() {
			cdn := fx.Cos.PublicURL(media.ObjectKey)
			updates["public_url"] = cdn
		} else if strings.TrimSpace(media.ObjectKey) != "" {
			// Cos client may be nil in tests; still mark path-ready.
		}
		// 写库失败必须返回错误让回调回 5xx：吞掉就等于「审核通过了但媒体还是 AUDITING」。
		if err := db.WithContext(ctx).Model(&ugb.Media{}).Where("id = ?", mediaID).Updates(updates).Error; err != nil {
			return err
		}
	case "BLOCK":
		if err := db.WithContext(ctx).Model(&ugb.Media{}).Where("id = ?", mediaID).
			Updates(map[string]any{"status": "QUARANTINE", "updated_at": now}).Error; err != nil {
			return err
		}
		if fx.Cos != nil && fx.Cos.Ready() && strings.TrimSpace(media.ObjectKey) != "" {
			// 删对象是外部副作用：失败只记日志，重试整段回调反而会重复删。
			if err := fx.Cos.DeleteObject(ctx, media.ObjectKey); err != nil {
				slog.Warn("media object delete failed", "mediaId", mediaID, "objectKey", media.ObjectKey, "err", err)
			}
		}
		detachMediaAttachments(ctx, db, &media)
		scrubTrendsForMedia(ctx, db, &media)
		notifyMediaBlocked(ctx, fx.Notices, &media, row.Biz, label)
	}
	return nil
}

// detachMediaAttachments：detach媒体Attachments。
func detachMediaAttachments(ctx context.Context, db *gorm.DB, media *ugb.Media) {
	if media == nil {
		return
	}
	switch media.Kind {
	case upload.KindAvatar:
		_ = db.WithContext(ctx).Exec("DELETE FROM ugb_user_avatar WHERE media_id = ?", media.ID).Error
	case upload.KindBackground:
		_ = db.WithContext(ctx).Exec("DELETE FROM ugb_user_background WHERE media_id = ?", media.ID).Error
	case upload.KindPhoto:
		_ = db.WithContext(ctx).Exec("DELETE FROM ugb_user_photo WHERE media_id = ?", media.ID).Error
	}
}

// scrubTrendsForMedia：scrubTrendsForMedia：scrub/Trends/For/媒体。
func scrubTrendsForMedia(ctx context.Context, db *gorm.DB, media *ugb.Media) {
	if media == nil || media.Kind != upload.KindTrend {
		return
	}
	apiURL := upload.PublicURL(media.Path)
	cdnURL := strings.TrimSpace(media.PublicURL)
	var trends []ugb.Trend
	_ = db.WithContext(ctx).Where("status = ? AND media_json IS NOT NULL AND media_json <> ''", "NORMAL").
		Order("id DESC").Limit(200).Find(&trends).Error
	for _, t := range trends {
		if t.MediaJSON == nil {
			continue
		}
		var urls []string
		if json.Unmarshal([]byte(*t.MediaJSON), &urls) != nil {
			continue
		}
		changed := false
		kept := make([]string, 0, len(urls))
		for _, u := range urls {
			if u == apiURL || (cdnURL != "" && u == cdnURL) ||
				(media.ObjectKey != "" && strings.Contains(u, media.ObjectKey)) {
				changed = true
				continue
			}
			kept = append(kept, u)
		}
		if !changed {
			continue
		}
		raw, _ := json.Marshal(kept)
		s := string(raw)
		_ = db.WithContext(ctx).Model(&ugb.Trend{}).Where("id = ?", t.ID).
			Update("media_json", s).Error
	}
}

// notifyMediaBlocked：回调/通知媒体Blocked。
func notifyMediaBlocked(ctx context.Context, pub *notice.Publisher, media *ugb.Media, biz, label string) {
	if pub == nil || media == nil || media.OwnerUserID <= 0 {
		return
	}
	if biz == "" {
		biz = media.Kind
	}
	body := ugbcos.BlockNoticeBody(biz, label)
	pub.Notify(ctx, notice.Event{
		UserID:    media.OwnerUserID,
		Category:  ugb.CategorySystem,
		EventType: ugb.EventMediaAuditBlock,
		Title:     "内容审核",
		Content:   body,
		RefType:   "media",
		RefID:     strconv.FormatInt(media.ID, 10),
		DedupeSec: 60,
	})
}
