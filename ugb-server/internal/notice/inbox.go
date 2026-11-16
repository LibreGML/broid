package notice

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/notice/inbox.go — 本文件职责：inbox（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/notice/inbox.go
// 搜: 通知 站内信 FeedItem FeedList InsertUserNotice ListUserNotices MarkAllUserNoticesRead SystemFeed UnreadCount UnreadUserNoticeCount /api/users/media/platform-avatars/
// API: /api/users/media/platform-avatars/
// ERR: （本文件无直接 response.Error/Failure 码）
// FeedItem is one row in the merged 系统消息 list.
// FeedItem 结构体：Feed道具。
type FeedItem struct {
	ID             string     `json:"id"`
	Source         string     `json:"source"` // broadcast | user
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	NoticeType     string     `json:"noticeType,omitempty"`
	EventType      string     `json:"eventType,omitempty"`
	ActorUserID    string     `json:"actorUserId,omitempty"`
	ActorNickname  string     `json:"actorNickname,omitempty"`
	ActorAvatarURL string     `json:"actorAvatarUrl,omitempty"`
	RefType        string     `json:"refType,omitempty"`
	RefID          string     `json:"refId,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	PublishAt      *time.Time `json:"publishAt,omitempty"`
	Read           bool       `json:"read"`
}

// FeedList 结构体：Feed列出。
type FeedList struct {
	Items []FeedItem `json:"items"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}

// UnreadCount 结构体：Unread计数。
type UnreadCount struct {
	Count int64 `json:"count"`
}

// feedRow 结构体：feedRow（见实现）。
type feedRow struct {
	ID                  int64      `gorm:"column:sid"`
	Source              string     `gorm:"column:source"`
	Title               string     `gorm:"column:title"`
	Content             string     `gorm:"column:content"`
	NoticeType          string     `gorm:"column:notice_type"`
	EventType           string     `gorm:"column:event_type"`
	ActorUserID         *int64     `gorm:"column:actor_user_id"`
	ActorNickname       *string    `gorm:"column:actor_nickname"`
	ActorAvatarPath     *string    `gorm:"column:actor_avatar_path"`
	ActorUploadPath     *string    `gorm:"column:actor_upload_path"`
	RefType             *string    `gorm:"column:ref_type"`
	RefID               *string    `gorm:"column:ref_id"`
	CreatedAt           time.Time  `gorm:"column:created_at"`
	PublishAt           *time.Time `gorm:"column:publish_at"`
	ReadAt              *time.Time `gorm:"column:read_at"`
}

// ListUserNotices：列出用户Notices。
func (s gormStore) ListUserNotices(ctx context.Context, userID int64, page, limit int) ([]ugb.UserNotice, int64, error) {
	var rows []ugb.UserNotice
	var total int64
	q := s.db.WithContext(ctx).Model(&ugb.UserNotice{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error
	return rows, total, err
}

// UnreadUserNoticeCount：Unread用户通知计数。
func (s gormStore) UnreadUserNoticeCount(ctx context.Context, userID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&ugb.UserNotice{}).
		Where("user_id = ? AND read_at IS NULL", userID).Count(&n).Error
	return n, err
}

// MarkAllUserNoticesRead：MarkAll用户Notices读取。
func (s gormStore) MarkAllUserNoticesRead(ctx context.Context, userID int64) error {
	now := time.Now()
	return s.db.WithContext(ctx).Model(&ugb.UserNotice{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", now).Error
}

// InsertUserNotice：Insert用户通知。
func (s gormStore) InsertUserNotice(ctx context.Context, row *ugb.UserNotice) error {
	return s.db.WithContext(ctx).Create(row).Error
}

// SystemFeed：系统Feed。
func (s gormStore) SystemFeed(ctx context.Context, userID int64, page, limit int) ([]feedRow, int64, error) {
	var totalBroadcast, totalUser int64
	if err := s.db.WithContext(ctx).Model(&ugb.Notice{}).
		Where("status = ? AND notice_type = ?", 1, "SYSTEM").Count(&totalBroadcast).Error; err != nil {
		return nil, 0, err
	}
	if err := s.db.WithContext(ctx).Model(&ugb.UserNotice{}).
		Where("user_id = ?", userID).Count(&totalUser).Error; err != nil {
		return nil, 0, err
	}
	total := totalBroadcast + totalUser
	offset := (page - 1) * limit
	sql := `
SELECT * FROM (
  SELECT
    n.id AS sid,
    'broadcast' AS source,
    n.title AS title,
    n.content AS content,
    n.notice_type AS notice_type,
    '' AS event_type,
    NULL AS actor_user_id,
    NULL AS actor_nickname,
    NULL AS actor_avatar_path,
    NULL AS actor_upload_path,
    NULL AS ref_type,
    NULL AS ref_id,
    n.created_at AS created_at,
    n.publish_at AS publish_at,
    n.created_at AS sort_at,
    n.created_at AS read_at
  FROM ugb_notice n
  WHERE n.status = 1 AND n.notice_type = 'SYSTEM'
  UNION ALL
  SELECT
    u.id AS sid,
    'user' AS source,
    u.title AS title,
    u.content AS content,
    'SYSTEM' AS notice_type,
    u.event_type AS event_type,
    u.actor_user_id AS actor_user_id,
    actor.nickname AS actor_nickname,
    avatar.path AS actor_avatar_path,
    media.path AS actor_upload_path,
    u.ref_type AS ref_type,
    u.ref_id AS ref_id,
    u.created_at AS created_at,
    NULL AS publish_at,
    u.created_at AS sort_at,
    u.read_at AS read_at
  FROM ugb_user_notice u
  LEFT JOIN ` + "`User`" + ` actor ON actor.id = u.actor_user_id
  LEFT JOIN PlatformAvatar avatar ON avatar.id = actor.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
  LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.actor_user_id
  LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
  WHERE u.user_id = ?
) t
ORDER BY sort_at DESC
LIMIT ? OFFSET ?`
	var rows []feedRow
	err := s.db.WithContext(ctx).Raw(sql, userID, limit, offset).Scan(&rows).Error
	return rows, total, err
}

// derefStr：derefStr（见实现）。
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// avatarPublic：头像Public。
func avatarPublic(path *string) string {
	if path == nil {
		return ""
	}
	p := strings.TrimSpace(*path)
	if p == "" {
		return ""
	}
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") || strings.HasPrefix(p, "/api/") {
		return p
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
	if strings.HasPrefix(p, "avatar-") {
		value := "/api/users/media/platform-avatars/" + p
		if base != "" {
			return base + value
		}
		return value
	}
	if base != "" {
		return base + "/" + p
	}
	return p
}

// toFeedItems：toFeed道具。
func toFeedItems(rows []feedRow) []FeedItem {
	items := make([]FeedItem, 0, len(rows))
	for _, row := range rows {
		prefix := "b:"
		if row.Source == "user" {
			prefix = "u:"
		}
		item := FeedItem{
			ID: prefix + strconv.FormatInt(row.ID, 10),
			Source: row.Source, Title: row.Title, Content: row.Content,
			NoticeType: row.NoticeType, EventType: row.EventType,
			CreatedAt: row.CreatedAt, PublishAt: row.PublishAt,
			Read: row.Source == "broadcast" || row.ReadAt != nil,
		}
		if row.ActorUserID != nil && *row.ActorUserID > 0 {
			item.ActorUserID = strconv.FormatInt(*row.ActorUserID, 10)
		}
		if row.ActorNickname != nil {
			item.ActorNickname = *row.ActorNickname
		}
		if path := strings.TrimSpace(derefStr(row.ActorUploadPath)); path != "" {
			item.ActorAvatarURL = upload.PublicURL(path)
		} else {
			item.ActorAvatarURL = avatarPublic(row.ActorAvatarPath)
		}
		if row.RefType != nil {
			item.RefType = *row.RefType
		}
		if row.RefID != nil {
			item.RefID = *row.RefID
		}
		items = append(items, item)
	}
	return items
}
