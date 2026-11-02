package admin

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

// enqueueMediaAudit inserts a PENDING ugb_media_audit row. When Tencent IMS
// credentials are configured, status is marked REVIEW with suggestion
// ims_pending_integration until full HTTP moderation is wired.
func enqueueMediaAudit(ctx context.Context, db *gorm.DB, userID int64, biz, url string, tencentID, tencentKey string) (MediaAudit, error) {
	now := time.Now().UTC()
	status := "PENDING"
	suggestion := ""
	if strings.TrimSpace(tencentID) != "" && strings.TrimSpace(tencentKey) != "" {
		// Stub: real Tencent ImageModeration can replace this branch.
		status = "REVIEW"
		suggestion = "ims_pending_integration"
	}
	row := MediaAudit{
		UserID: userID, Biz: strings.TrimSpace(biz), URL: strings.TrimSpace(url),
		Status: status, Suggestion: suggestion, CreatedAt: now, UpdatedAt: now,
	}
	err := db.WithContext(ctx).Create(&row).Error
	return row, err
}
