// Package trend owns the plaza feed (动态流): posts, likes and comments.
// All data lives in Go-owned ugb_trend* tables; author nicknames/avatars are
// read-only JOINs on User + PlatformAvatar，上传头像 ugb_user_avatar 覆盖预设。
package trend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/sensitive"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
	"github.com/yougeban/ugb-server/internal/vip"
)

// 文件 ugb-server/internal/trend/trend.go — 本文件职责：动态（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/trend/trend.go
// 搜: 动态 帖子 评论 点赞 AuthorProfileCity BumpCounters Comment CommentByID CommentItem CommentRow CommentWithMedia Comments CountActiveByUser CountLikes Delete Detail /api/users/media/platform-avatars/ MEDIA_AUDIT_BLOCKED MEDIA_A...
// API: /api/users/media/platform-avatars/
// ERR: MEDIA_AUDIT_BLOCKED MEDIA_AUDIT_PENDING MEDIA_INVALID SENSITIVE_WORD TREND_CLEANUP_REQUIRED TREND_FORBIDDEN TREND_LIMIT_REACHED TREND_NOT_FOUND VALIDATION_FAILED
const FreeTrendLimit = 20

var (
	errTrendText      = &serviceError{status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED", message: "动态内容不能为空且不超过 2000 字"}
	errTrendSensitive = &serviceError{status: http.StatusBadRequest, errorCode: "SENSITIVE_WORD", message: sensitive.TipBlocked}
	errTrendAbsent    = &serviceError{status: http.StatusNotFound, errorCode: "TREND_NOT_FOUND", message: "动态不存在或已删除"}
	errForbidden      = &serviceError{status: http.StatusForbidden, errorCode: "TREND_FORBIDDEN", message: "只能操作自己的动态"}
	errComment        = &serviceError{status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED", message: "评论内容不能为空且不超过 200 字"}
	errMediaPending   = &serviceError{status: http.StatusBadRequest, errorCode: "MEDIA_AUDIT_PENDING", message: "图片仍在审核中，请稍候再发布"}
	errMediaBlocked   = &serviceError{status: http.StatusBadRequest, errorCode: "MEDIA_AUDIT_BLOCKED", message: "图片未通过审核，请更换后重试"}
	errTrendMedia     = &serviceError{status: http.StatusBadRequest, errorCode: "MEDIA_INVALID", message: "媒体无效或已失效，请移除后重新上传"}
	// 评论附件独立文案：附件问题不能再回落成「评论内容不能为空且不超过 200 字」。
	errCommentMedia        = &serviceError{status: http.StatusBadRequest, errorCode: "MEDIA_INVALID", message: "评论附件无效或已失效，请重新添加"}
	errCommentMediaPending = &serviceError{status: http.StatusBadRequest, errorCode: "MEDIA_AUDIT_PENDING", message: "图片仍在审核中，请稍候再发送"}
	errCommentMediaBlocked = &serviceError{status: http.StatusBadRequest, errorCode: "MEDIA_AUDIT_BLOCKED", message: "图片未通过审核，请更换后重试"}
	errTrendLimit          = &serviceError{status: http.StatusPaymentRequired, errorCode: "TREND_LIMIT_REACHED", message: "普通用户最多保留 20 条动态，请先删除后再发或开通会员"}
	errTrendCleanup        = &serviceError{status: http.StatusPaymentRequired, errorCode: "TREND_CLEANUP_REQUIRED", message: "会员已到期，动态超过 20 条，请先清理到 20 条以内或续费会员"}

	trendPresetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	trendManagedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

// serviceError 结构体：service错误。
type serviceError struct {
	status    int
	errorCode string
	message   string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *serviceError) Error() string { return e.message }

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	Feed(ctx context.Context, beforeID int64, limit int) ([]FeedRow, error)
	feed(ctx context.Context, beforeID int64, limit int, filter feedFilter) ([]FeedRow, error)
	Topics(ctx context.Context, limit int) ([]TopicRow, error)
	TopicInfo(ctx context.Context, topic string) (int64, string, error)
	TrendByID(ctx context.Context, id int64) (*ugb.Trend, error)
	Insert(ctx context.Context, trend *ugb.Trend) error
	// AuthorProfileCity returns User.city for GPS-miss publish fallback.
	AuthorProfileCity(ctx context.Context, userID int64) (string, error)
	// PurgeOwn hard-deletes the owner's trend and cascades likes/comments/notices/media refs.
	PurgeOwn(ctx context.Context, trendID, userID int64, mediaJSON string) error
	Liked(ctx context.Context, trendID, userID int64) (bool, error)
	LikedBatch(ctx context.Context, trendIDs []int64, userID int64) (map[int64]bool, error)
	// FollowingBatch: viewer 是否已关注这些作者（authorIDs）。
	FollowingBatch(ctx context.Context, authorIDs []int64, viewerID int64) (map[int64]bool, error)
	Like(ctx context.Context, trendID, userID int64) (bool, error)
	Unlike(ctx context.Context, trendID, userID int64) (bool, error)
	CountLikes(ctx context.Context, trendID int64) (int, error)
	// ReconcileLikesCount recomputes denormalized likes_count from ugb_trend_like (低频对账).
	ReconcileLikesCount(ctx context.Context, trendID int64) error
	Likers(ctx context.Context, trendID int64, limit int) ([]LikerRow, error)
	Comments(ctx context.Context, trendID int64, limit int) ([]CommentRow, error)
	CommentByID(ctx context.Context, id int64) (*ugb.TrendComment, error)
	InsertComment(ctx context.Context, comment *ugb.TrendComment) error
	BumpCounters(ctx context.Context, trendID int64, likes, comments int) error
	DeleteComment(ctx context.Context, actor, trendID, commentID int64) error
	// CountActiveByUser counts NORMAL trends for quota (includes audit-pending content still NORMAL).
	CountActiveByUser(ctx context.Context, userID int64) (int64, error)
	Transact(ctx context.Context, fn func(Store) error) error
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// FeedRow 结构体：FeedRow（见实现）。
type FeedRow struct {
	ugb.Trend
	Nickname         string  `gorm:"column:nickname"`
	AvatarPath       *string `gorm:"column:avatarPath"`
	AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
}

// CommentRow 结构体：评论Row。
type CommentRow struct {
	ugb.TrendComment
	Nickname         string  `gorm:"column:nickname"`
	AvatarPath       *string `gorm:"column:avatarPath"`
	AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
	ReplyToNickname  *string `gorm:"column:replyToNickname"`
}

// LikerRow 结构体：LikerRow（见实现）。
type LikerRow struct {
	UserID           int64   `gorm:"column:user_id"`
	Nickname         string  `gorm:"column:nickname"`
	AvatarPath       *string `gorm:"column:avatar_path"`
	AvatarUploadPath *string `gorm:"column:avatar_upload_path"`
	Bio              *string `gorm:"column:bio"`
}

// Feed：Feed（见实现）。
func (s gormStore) Feed(ctx context.Context, beforeID int64, limit int) ([]FeedRow, error) {
	return s.feed(ctx, beforeID, limit, feedFilter{})
}

// feed：feed（见实现）。
func (s gormStore) feed(ctx context.Context, beforeID int64, limit int, filter feedFilter) ([]FeedRow, error) {
	var rows []FeedRow
	query := s.db.WithContext(ctx).
		Table("ugb_trend t").
		Select("t.*, u.nickname AS nickname, avatar.path AS avatarPath, media.path AS avatarUploadPath").
		Joins("JOIN `User` u ON u.id = t.user_id").
		Joins("LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("t.status = ?", "NORMAL")
	if beforeID > 0 {
		query = query.Where("t.id < ?", beforeID)
	}
	if filter.AuthorID > 0 {
		query = query.Where("t.user_id = ?", filter.AuthorID)
	}
	if filter.Topic != "" {
		// 话题以 #话题# 双井号形式写入 content。
		query = query.Where("content LIKE ?", "%#"+filter.Topic+"#%")
	}
	if filter.City != "" && filter.AuthorID == 0 {
		base := geo.NormalizeCity(filter.City)
		// filter.City is already SanitizeTrendCity'd in Service.Feed.
		// Keep in sync with geo.FeedCityMatch (normalized base / legacy「市」).
		query = query.Where(
			"(t.city = ? OR t.city = ? OR TRIM(TRAILING '市' FROM t.city) = ?)",
			base, base+"市", base,
		)
	}
	if filter.Hot {
		query = query.Order("t.likes_count DESC")
	}
	// Public discover/city feed: light VIP freshness boost (not hard pin).
	// Author / topic feeds stay pure chronological / hot.
	if !filter.Hot && filter.AuthorID == 0 && filter.Topic == "" {
		query = query.
			Joins("LEFT JOIN ugb_vip_membership vm ON vm.user_id = t.user_id").
			Order(`CASE
				WHEN t.created_at > (UTC_TIMESTAMP(3) - INTERVAL 7 DAY)
				 AND (
					(UPPER(TRIM(vm.tier)) = 'PURPLE' AND vm.expire_at IS NULL)
					OR (vm.expire_at IS NOT NULL AND vm.expire_at > UTC_TIMESTAMP(3))
				 )
				THEN TIMESTAMPADD(MINUTE, 45, t.created_at)
				ELSE t.created_at
			END DESC`).
			Order("t.id DESC")
	} else {
		query = query.Order("t.id DESC")
	}
	fetch := limit
	if !filter.Hot && filter.AuthorID == 0 && filter.Topic == "" && limit > 0 {
		fetch = limit * 2
		if fetch > 100 {
			fetch = 100
		}
	}
	err := query.Limit(fetch).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	if fetch > limit {
		rows = applyVipAuthorCooldownoldown(rows, limit)
	}
	return rows, nil
}

// applyVipAuthorCooldownoldown：应用会员AuthorCooldownoldown。
func applyVipAuthorCooldownoldown(rows []FeedRow, limit int) []FeedRow {
	if limit <= 0 || len(rows) <= limit {
		if len(rows) > limit && limit > 0 {
			return rows[:limit]
		}
		return rows
	}
	out := make([]FeedRow, 0, limit)
	authorBoosted := map[int64]int{}
	for _, row := range rows {
		if len(out) >= limit {
			break
		}
		// Soft cap: at most 2 early slots per author on a page to avoid one VIP flooding.
		if authorBoosted[row.UserID] >= 2 && len(out) < limit/2 {
			continue
		}
		out = append(out, row)
		authorBoosted[row.UserID]++
	}
	if len(out) < limit {
		seen := map[int64]struct{}{}
		for _, row := range out {
			seen[row.ID] = struct{}{}
		}
		for _, row := range rows {
			if len(out) >= limit {
				break
			}
			if _, ok := seen[row.ID]; ok {
				continue
			}
			out = append(out, row)
		}
	}
	return out
}

// CountActiveByUser：计数ActiveBy用户。
func (s gormStore) CountActiveByUser(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("ugb_trend").
		Where("user_id = ? AND status = ?", userID, "NORMAL").
		Count(&count).Error
	return count, err
}

// TopicInfo：话题Info。
func (s gormStore) TopicInfo(ctx context.Context, topic string) (int64, string, error) {
	var count int64
	if err := s.db.WithContext(ctx).
		Table("ugb_trend").
		Where("status = ? AND content LIKE ?", "NORMAL", "%#"+topic+"#%").
		Count(&count).Error; err != nil {
		return 0, "", err
	}
	var row ugb.Topic
	err := s.db.WithContext(ctx).Where("name = ? AND status = ?", topic, "ACTIVE").Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return count, "", nil
	}
	if err != nil {
		return 0, "", err
	}
	return count, deref(row.Description), nil
}

// TopicRow 结构体：话题Row。
type TopicRow struct {
	TrendID   int64     `gorm:"column:trendId"`
	Content   string    `gorm:"column:content"`
	CreatedAt time.Time `gorm:"column:createdAt"`
}

// Topics：话题。
func (s gormStore) Topics(ctx context.Context, limit int) ([]TopicRow, error) {
	var rows []TopicRow
	err := s.db.WithContext(ctx).
		Table("ugb_trend").
		Select("id AS trendId, content, created_at AS createdAt").
		Where("status = ?", "NORMAL").
		Order("id DESC").Limit(500).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	// Go 层用正则从 content 聚合 #话题#（SQL 字符串解析不可移植）。
	return rows, nil
}

// TrendByID：动态ByID。
func (s gormStore) TrendByID(ctx context.Context, id int64) (*ugb.Trend, error) {
	var trend ugb.Trend
	err := s.db.WithContext(ctx).Where("id = ? AND status = ?", id, "NORMAL").Take(&trend).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &trend, nil
}

// Insert：Insert（见实现）。
func (s gormStore) Insert(ctx context.Context, trend *ugb.Trend) error {
	return s.db.WithContext(ctx).Create(trend).Error
}

// AuthorProfileCity：AuthorProfileCity（见实现）。
func (s gormStore) AuthorProfileCity(ctx context.Context, userID int64) (string, error) {
	var row struct {
		City *string `gorm:"column:city"`
	}
	err := s.db.WithContext(ctx).Table("`User`").Select("city").Where("id = ?", userID).Take(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil
		}
		return "", err
	}
	if row.City == nil {
		return "", nil
	}
	return strings.TrimSpace(*row.City), nil
}

// PurgeOwn：PurgeOwn（见实现）。
func (s gormStore) PurgeOwn(ctx context.Context, trendID, userID int64, mediaJSON string) error {
	db := s.db.WithContext(ctx)
	if err := db.Exec(`DELETE FROM ugb_trend_like WHERE trend_id = ?`, trendID).Error; err != nil {
		return err
	}
	if err := db.Exec(`DELETE FROM ugb_trend_comment WHERE trend_id = ?`, trendID).Error; err != nil {
		return err
	}
	refID := strconv.FormatInt(trendID, 10)
	if err := db.Exec(
		`DELETE FROM ugb_user_notice WHERE (ref_type = 'trend' AND ref_id = ?)
			OR (event_type IN (?, ?, ?) AND ref_id = ?)`,
		refID, ugb.EventTrendLike, ugb.EventTrendComment, ugb.EventTrendReply, refID,
	).Error; err != nil {
		return err
	}
	disableTrendMedia(db, userID, mediaJSON)
	res := db.Exec(`DELETE FROM ugb_trend WHERE id = ? AND user_id = ?`, trendID, userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errTrendAbsent
	}
	return nil
}

// disableTrendMedia：disable动态媒体。
func disableTrendMedia(db *gorm.DB, ownerID int64, mediaJSON string) {
	mediaJSON = strings.TrimSpace(mediaJSON)
	if mediaJSON == "" {
		return
	}
	var refs []string
	if json.Unmarshal([]byte(mediaJSON), &refs) != nil || len(refs) == 0 {
		return
	}
	paths := make([]string, 0, len(refs))
	for _, raw := range refs {
		rel, ok := upload.ReferencePath(raw)
		if ok {
			paths = append(paths, rel)
		}
	}
	if len(paths) == 0 {
		return
	}
	_ = db.Model(&ugb.Media{}).
		Where("owner_user_id = ? AND status = ? AND kind IN ? AND path IN ?", ownerID, "NORMAL", []string{upload.KindTrend, upload.KindTrendVoice}, paths).
		Update("status", "DISABLED").Error
}

// Liked：Liked（见实现）。
func (s gormStore) Liked(ctx context.Context, trendID, userID int64) (bool, error) {
	if userID <= 0 || trendID <= 0 {
		return false, nil
	}
	var count int64
	err := s.db.WithContext(ctx).Model(&ugb.TrendLike{}).
		Where("trend_id = ? AND user_id = ?", trendID, userID).Limit(1).Count(&count).Error
	return count > 0, err
}

// LikedBatch：Liked批量。
func (s gormStore) LikedBatch(ctx context.Context, trendIDs []int64, userID int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(trendIDs))
	if userID <= 0 || len(trendIDs) == 0 {
		return out, nil
	}
	var likedIDs []int64
	err := s.db.WithContext(ctx).Model(&ugb.TrendLike{}).
		Where("trend_id IN ? AND user_id = ?", trendIDs, userID).
		Pluck("trend_id", &likedIDs).Error
	if err != nil {
		return out, err
	}
	for _, id := range likedIDs {
		out[id] = true
	}
	return out, nil
}

// FollowingBatch：Following批量。
func (s gormStore) FollowingBatch(ctx context.Context, authorIDs []int64, viewerID int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(authorIDs))
	if viewerID <= 0 || len(authorIDs) == 0 {
		return out, nil
	}
	var followingIDs []int64
	err := s.db.WithContext(ctx).Table("Follow").
		Where("followerId = ? AND followingId IN ?", viewerID, authorIDs).
		Pluck("followingId", &followingIDs).Error
	if err != nil {
		return out, err
	}
	for _, id := range followingIDs {
		out[id] = true
	}
	return out, nil
}

// Like：点赞。
func (s gormStore) Like(ctx context.Context, trendID, userID int64) (bool, error) {
	res := s.db.WithContext(ctx).
		Exec("INSERT IGNORE INTO ugb_trend_like (trend_id, user_id, created_at) VALUES (?, ?, NOW(3))", trendID, userID)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	if err := s.BumpCounters(ctx, trendID, 1, 0); err != nil {
		return false, err
	}
	return true, nil
}

// Unlike：Unlike（见实现）。
func (s gormStore) Unlike(ctx context.Context, trendID, userID int64) (bool, error) {
	res := s.db.WithContext(ctx).
		Exec("DELETE FROM ugb_trend_like WHERE trend_id = ? AND user_id = ?", trendID, userID)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	if err := s.db.WithContext(ctx).Exec(`
UPDATE ugb_trend SET likes_count = GREATEST(likes_count - 1, 0) WHERE id = ?`, trendID).Error; err != nil {
		return false, err
	}
	return true, nil
}

// CountLikes：计数点赞。
func (s gormStore) CountLikes(ctx context.Context, trendID int64) (int, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&ugb.TrendLike{}).
		Where("trend_id = ?", trendID).Count(&count).Error
	return int(count), err
}

// ReconcileLikesCount：Reconcile点赞计数。
func (s gormStore) ReconcileLikesCount(ctx context.Context, trendID int64) error {
	return s.db.WithContext(ctx).Exec(`
UPDATE ugb_trend t
SET t.likes_count = (SELECT COUNT(*) FROM ugb_trend_like l WHERE l.trend_id = t.id)
WHERE t.id = ?`, trendID).Error
}

// Likers：Likers（见实现）。
func (s gormStore) Likers(ctx context.Context, trendID int64, limit int) ([]LikerRow, error) {
	if limit <= 0 {
		limit = 30
	}
	var rows []LikerRow
	err := s.db.WithContext(ctx).
		Table("ugb_trend_like l").
		Select("l.user_id AS user_id, u.nickname AS nickname, avatar.path AS avatar_path, media.path AS avatar_upload_path, u.bio AS bio").
		Joins("JOIN `User` u ON u.id = l.user_id").
		Joins("LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("l.trend_id = ?", trendID).
		Order("l.created_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// Comments：Comments（见实现）。
func (s gormStore) Comments(ctx context.Context, trendID int64, limit int) ([]CommentRow, error) {
	var rows []CommentRow
	err := s.db.WithContext(ctx).
		Table("ugb_trend_comment c").
		Select("c.*, u.nickname AS nickname, avatar.path AS avatarPath, media.path AS avatarUploadPath, ru.nickname AS replyToNickname").
		Joins("JOIN `User` u ON u.id = c.user_id").
		Joins("LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Joins("LEFT JOIN `User` ru ON ru.id = c.reply_to_user_id").
		Where("c.trend_id = ? AND (c.status = ? OR (c.status = ? AND c.parent_id IS NULL AND EXISTS (SELECT 1 FROM ugb_trend_comment child WHERE child.parent_id=c.id AND child.status='NORMAL')))", trendID, "NORMAL", "DELETED").
		Order("c.id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// CommentByID：评论ByID。
func (s gormStore) CommentByID(ctx context.Context, id int64) (*ugb.TrendComment, error) {
	var row ugb.TrendComment
	err := s.db.WithContext(ctx).Where("id = ? AND status = ?", id, "NORMAL").Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// InsertComment：Insert评论。
func (s gormStore) InsertComment(ctx context.Context, comment *ugb.TrendComment) error {
	return s.db.WithContext(ctx).Create(comment).Error
}

// BumpCounters：BumpCounters（见实现）。
func (s gormStore) BumpCounters(ctx context.Context, trendID int64, likes, comments int) error {
	if likes == 0 && comments == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Model(&ugb.Trend{}).Where("id = ?", trendID).
		Updates(map[string]any{
			"likes_count":    gorm.Expr("likes_count + ?", likes),
			"comments_count": gorm.Expr("comments_count + ?", comments),
		}).Error
}

// ---------- wire types ----------
// TrendItem 结构体：动态道具。
type TrendItem struct {
	ID            string    `json:"id"`
	UserID        string    `json:"userId"`
	Nickname      string    `json:"nickname"`
	AvatarURL     string    `json:"avatarUrl"`
	Content       string    `json:"content"`
	MediaJSON     string    `json:"mediaJson"`
	City          string    `json:"city"`
	LikesCount    int       `json:"likesCount"`
	CommentsCount int       `json:"commentsCount"`
	Liked         bool      `json:"liked"`
	Following     bool      `json:"following"`
	CreatedAt     time.Time `json:"createdAt"`
}

// CommentItem 结构体：评论道具。
type CommentItem struct {
	ID              string        `json:"id"`
	UserID          string        `json:"userId"`
	AvatarURL       string        `json:"avatarUrl"`
	Nickname        string        `json:"nickname"`
	Content         string        `json:"content"`
	ParentID        string        `json:"parentId,omitempty"`
	ReplyToUserID   string        `json:"replyToUserId,omitempty"`
	ReplyToNickname string        `json:"replyToNickname,omitempty"`
	CreatedAt       time.Time     `json:"createdAt"`
	Media           *CommentMedia `json:"media,omitempty"`
	Text            *string       `json:"text,omitempty"`
	Deleted         bool          `json:"deleted,omitempty"`
}

// LikerItem 结构体：Liker道具。
type LikerItem struct {
	UserID    string `json:"userId"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatarUrl"`
	Bio       string `json:"bio"`
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store   Store
	notices *notice.Publisher
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// gormDB：gormDB（见实现）。
func (s *Service) gormDB() *gorm.DB {
	if gs, ok := s.store.(gormStore); ok {
		return gs.db
	}
	return nil
}

// Quota 结构体：Quota（见实现）。
type Quota struct {
	Limit        int   `json:"limit"`
	Used         int64 `json:"used"`
	Remaining    int64 `json:"remaining"`
	VipActive    bool  `json:"vipActive"`
	CanPublish   bool  `json:"canPublish"`
	NeedsCleanup bool  `json:"needsCleanup"`
	Unlimited    bool  `json:"unlimited"`
}

// Quota：Quota（见实现）。
func (s *Service) Quota(ctx context.Context, userID int64) (Quota, error) {
	used, err := s.store.CountActiveByUser(ctx, userID)
	if err != nil {
		return Quota{}, err
	}
	active := false
	if db := s.gormDB(); db != nil {
		active, err = vip.MemberActive(ctx, db, userID)
		if err != nil {
			return Quota{}, err
		}
	}
	out := Quota{
		Limit:     FreeTrendLimit,
		Used:      used,
		VipActive: active,
		Unlimited: active,
	}
	if active {
		out.Remaining = -1
		out.CanPublish = true
		return out, nil
	}
	remaining := int64(FreeTrendLimit) - used
	if remaining < 0 {
		remaining = 0
	}
	out.Remaining = remaining
	out.NeedsCleanup = used > int64(FreeTrendLimit)
	out.CanPublish = used < int64(FreeTrendLimit)
	return out, nil
}

// toItems：to道具。
func toItems(rows []FeedRow, viewerID int64, store Store) []TrendItem {
	likedMap := map[int64]bool{}
	followingMap := map[int64]bool{}
	if viewerID > 0 && len(rows) > 0 {
		ids := make([]int64, 0, len(rows))
		authors := make([]int64, 0, len(rows))
		seenAuthor := map[int64]struct{}{}
		for _, row := range rows {
			ids = append(ids, row.ID)
			if _, ok := seenAuthor[row.UserID]; !ok {
				seenAuthor[row.UserID] = struct{}{}
				authors = append(authors, row.UserID)
			}
		}
		if batch, err := store.LikedBatch(context.Background(), ids, viewerID); err == nil {
			likedMap = batch
		}
		if batch, err := store.FollowingBatch(context.Background(), authors, viewerID); err == nil {
			followingMap = batch
		}
	}
	items := make([]TrendItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, TrendItem{
			ID:            strconv.FormatInt(row.ID, 10),
			UserID:        strconv.FormatInt(row.UserID, 10),
			Nickname:      row.Nickname,
			AvatarURL:     resolveAuthorAvatarURL(row.AvatarPath, row.AvatarUploadPath),
			Content:       row.Content,
			MediaJSON:     deref(row.MediaJSON),
			City:          deref(row.City),
			LikesCount:    row.LikesCount,
			CommentsCount: row.CommentsCount,
			Liked:         likedMap[row.ID],
			Following:     followingMap[row.UserID],
			CreatedAt:     row.CreatedAt,
		})
	}
	return items
}

// resolveAuthorAvatarURL mirrors /me 与语聊房：上传头像覆盖平台预设。
func resolveAuthorAvatarURL(platformPath, uploadPath *string) string {
	if uploadPath != nil {
		if p := strings.TrimSpace(*uploadPath); p != "" {
			return upload.PublicURL(p)
		}
	}
	return avatarURL(platformPath)
}

// avatarURL：头像URL。
func avatarURL(path *string) string {
	if path == nil || *path == "" {
		return ""
	}
	raw := *path
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		if containsWemogu(raw) {
			return ""
		}
		return raw
	}
	if trendPresetFilename.MatchString(raw) {
		value := "/api/users/media/platform-avatars/" + raw
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			return base + value
		}
		return value
	}
	if trendManagedFilename.MatchString(raw) {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			return base + "/" + raw
		}
	}
	return ""
}

// containsWemogu：containsWemogu（见实现）。
func containsWemogu(s string) bool {
	return len(s) >= 7 && (s[:7] == "http://" || s[:8] == "https://") &&
		(len(s) > 11 && (s[8:11] == "wem" || containsSub(s, "wemogu")))
}

// containsSub：containsSub（见实现）。
func containsSub(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// deref：deref（见实现）。
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Feed lists the public plaza feed, newest first, cursor = beforeID.
// authorID>0 时只返回该用户发布的动态（个人主页 / 我的动态 Tab）。
// city 非空且无 authorID 时按同城过滤（接受「杭州」「杭州市」等变体）。
// Feed：Feed（见实现）。
func (s *Service) Feed(ctx context.Context, viewerID, beforeID, limit, authorID int64, city string) ([]TrendItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	filter := feedFilter{AuthorID: authorID}
	if authorID == 0 {
		raw := strings.TrimSpace(city)
		if raw != "" {
			base := geo.SanitizeTrendCity(raw)
			if base == "" {
				// Junk filter must not widen to the global feed.
				return []TrendItem{}, nil
			}
			filter.City = base
		}
	}
	rows, err := s.store.feed(ctx, beforeID, int(limit), filter)
	if err != nil {
		return nil, err
	}
	return toItems(rows, viewerID, s.store), nil
}

// topicPattern matches "#话题#" 双井号话题标签。
var topicPattern = regexp.MustCompile(`#\s*([^#\s]{1,24})\s*#`)

// TopicAgg 结构体：话题Agg。
type TopicAgg struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Topics：话题。
func (s *Service) Topics(ctx context.Context, limit int) ([]TopicAgg, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.store.Topics(ctx, 500)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	order := make([]string, 0, 8)
	for _, row := range rows {
		for _, m := range topicPattern.FindAllStringSubmatch(row.Content, -1) {
			name := m[1]
			if _, seen := counts[name]; !seen {
				order = append(order, name)
			}
			counts[name]++
		}
	}
	items := make([]TopicAgg, 0, len(order))
	for _, name := range order {
		items = append(items, TopicAgg{Name: name, Count: counts[name]})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Count > items[j].Count })
	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

// feedFilter 结构体：feedFilter（见实现）。
type feedFilter struct {
	AuthorID int64
	Topic    string
	City     string
	Hot      bool
}

// TopicFeed：话题Feed。
func (s *Service) TopicFeed(ctx context.Context, viewerID int64, topic string, beforeID, limit int64, hot bool) ([]TrendItem, error) {
	if topic == "" || len([]rune(topic)) > 24 {
		return nil, errTrendAbsent
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.store.feed(ctx, beforeID, int(limit), feedFilter{Topic: topic, Hot: hot})
	if err != nil {
		return nil, err
	}
	return toItems(rows, viewerID, s.store), nil
}

// TopicInfo 结构体：话题Info。
type TopicInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	TrendCount  int64  `json:"trendCount"`
}

// TopicInfo：话题Info。
func (s *Service) TopicInfo(ctx context.Context, topic string) (TopicInfo, error) {
	if topic == "" || len([]rune(topic)) > 24 {
		return TopicInfo{}, errTrendAbsent
	}
	count, description, err := s.store.TopicInfo(ctx, topic)
	if err != nil {
		return TopicInfo{}, err
	}
	return TopicInfo{Name: topic, Description: description, TrendCount: count}, nil
}

// Publish：Publish（见实现）。
func (s *Service) Publish(ctx context.Context, userID int64, content, mediaJSON, city string) (TrendItem, error) {
	if len([]rune(content)) == 0 || len([]rune(content)) > 2000 {
		return TrendItem{}, errTrendText
	}
	if err := CheckContent(content); err != nil {
		return TrendItem{}, err
	}
	quota, err := s.Quota(ctx, userID)
	if err != nil {
		return TrendItem{}, err
	}
	if !quota.CanPublish {
		if quota.NeedsCleanup {
			return TrendItem{}, errTrendCleanup
		}
		return TrendItem{}, errTrendLimit
	}
	if mediaJSON != "" {
		var references []string
		if json.Unmarshal([]byte(mediaJSON), &references) != nil || len(references) > 9 {
			return TrendItem{}, errTrendMedia
		}
		if gs, ok := s.store.(gormStore); ok {
			videos, audios := 0, 0
			for _, raw := range references {
				media, err := upload.Reference(ctx, gs.db, userID, raw, []string{upload.KindTrend, upload.KindTrendVoice}, false)
				if errors.Is(err, upload.ErrMediaAuditPending) {
					return TrendItem{}, errMediaPending
				}
				if errors.Is(err, upload.ErrMediaAuditBlocked) {
					return TrendItem{}, errMediaBlocked
				}
				if errors.Is(err, upload.ErrMediaReference) {
					return TrendItem{}, errTrendMedia
				}
				if err != nil {
					return TrendItem{}, err
				}
				switch {
				case media.Mime == "video/mp4":
					videos++
				case strings.HasPrefix(media.Mime, "audio/"):
					audios++
				case strings.HasPrefix(media.Mime, "image/"):
					// ok
				default:
					return TrendItem{}, errTrendMedia
				}
			}
			// 1 video (+ optional JPEG poster), or images + at most 1 trend_voice; never mix video with audio.
			if videos > 1 || audios > 1 || (videos > 0 && audios > 0) || (videos == 1 && len(references) > 2) {
				return TrendItem{}, errTrendMedia
			}
		}
	}
	trend := &ugb.Trend{
		UserID:    userID,
		Content:   content,
		Status:    "NORMAL",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if mediaJSON != "" {
		trend.MediaJSON = &mediaJSON
	}
	normalizedCity := geo.SanitizeTrendCity(city)
	if normalizedCity == "" {
		if profileCity, err := s.store.AuthorProfileCity(ctx, userID); err == nil {
			normalizedCity = geo.SanitizeTrendCity(profileCity)
		}
	}
	if normalizedCity != "" {
		trend.City = &normalizedCity
	}
	if err := s.store.Insert(ctx, trend); err != nil {
		return TrendItem{}, err
	}
	return TrendItem{
		ID:        strconv.FormatInt(trend.ID, 10),
		UserID:    strconv.FormatInt(userID, 10),
		Content:   content,
		MediaJSON: mediaJSON,
		City:      normalizedCity,
		CreatedAt: trend.CreatedAt,
	}, nil
}

// Detail：Detail（见实现）。
func (s *Service) Detail(ctx context.Context, viewerID, trendID int64) (TrendItem, []CommentItem, error) {
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return TrendItem{}, nil, err
	}
	if trend == nil {
		return TrendItem{}, nil, errTrendAbsent
	}
	rows, err := s.store.feed(ctx, trend.ID+1, 1, feedFilter{})
	if err != nil {
		return TrendItem{}, nil, err
	}
	var item TrendItem
	if len(rows) == 1 && rows[0].ID == trend.ID {
		item = toItems(rows, viewerID, s.store)[0]
	} else {
		liked, _ := s.store.Liked(ctx, trend.ID, viewerID)
		following := false
		if batch, err := s.store.FollowingBatch(ctx, []int64{trend.UserID}, viewerID); err == nil {
			following = batch[trend.UserID]
		}
		item = TrendItem{
			ID: strconv.FormatInt(trend.ID, 10), UserID: strconv.FormatInt(trend.UserID, 10),
			Content: trend.Content, MediaJSON: deref(trend.MediaJSON), City: deref(trend.City),
			LikesCount: trend.LikesCount, CommentsCount: trend.CommentsCount, Liked: liked,
			Following: following, CreatedAt: trend.CreatedAt,
		}
	}
	commentRows, err := s.store.Comments(ctx, trendID, 50)
	if err != nil {
		return item, nil, err
	}
	comments := make([]CommentItem, 0, len(commentRows))
	for _, row := range commentRows {
		comments = append(comments, toCommentItem(row))
	}
	return item, comments, nil
}

// Delete：删除。
func (s *Service) Delete(ctx context.Context, userID, trendID int64) error {
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return err
	}
	if trend == nil {
		return errTrendAbsent
	}
	if trend.UserID != userID {
		return errForbidden
	}
	mediaJSON := deref(trend.MediaJSON)
	return s.store.Transact(ctx, func(tx Store) error {
		return tx.PurgeOwn(ctx, trendID, userID, mediaJSON)
	})
}

// Like：点赞。
func (s *Service) Like(ctx context.Context, userID, trendID int64) (int, error) {
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return 0, err
	}
	if trend == nil {
		return 0, errTrendAbsent
	}
	created, err := s.store.Like(ctx, trendID, userID)
	if err != nil {
		return 0, err
	}
	if created && s.notices != nil && trend.UserID != userID {
		nick := s.notices.Nickname(ctx, userID)
		s.notices.Notify(ctx, notice.Event{
			UserID: trend.UserID, Category: ugb.CategorySocial, EventType: ugb.EventTrendLike,
			Title: "收到点赞", Content: nick + " 赞了你的动态",
			ActorUserID: userID, RefType: "trend", RefID: notice.TrendIDString(trendID),
			DedupeSec: 60,
		})
	}
	if refreshed, err := s.store.TrendByID(ctx, trendID); err == nil && refreshed != nil {
		return refreshed.LikesCount, nil
	}
	if created {
		return trend.LikesCount + 1, nil
	}
	return trend.LikesCount, nil
}

// Unlike：Unlike（见实现）。
func (s *Service) Unlike(ctx context.Context, userID, trendID int64) (int, error) {
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return 0, err
	}
	if trend == nil {
		return 0, errTrendAbsent
	}
	removed, err := s.store.Unlike(ctx, trendID, userID)
	if err != nil {
		return 0, err
	}
	if refreshed, err := s.store.TrendByID(ctx, trendID); err == nil && refreshed != nil {
		return refreshed.LikesCount, nil
	}
	if removed && trend.LikesCount > 0 {
		return trend.LikesCount - 1, nil
	}
	return trend.LikesCount, nil
}

// Likers：Likers（见实现）。
func (s *Service) Likers(ctx context.Context, trendID int64, limit int) ([]LikerItem, error) {
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return nil, err
	}
	if trend == nil {
		return nil, errTrendAbsent
	}
	rows, err := s.store.Likers(ctx, trendID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]LikerItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, LikerItem{
			UserID:    strconv.FormatInt(row.UserID, 10),
			Nickname:  row.Nickname,
			AvatarURL: resolveAuthorAvatarURL(row.AvatarPath, row.AvatarUploadPath),
			Bio:       deref(row.Bio),
		})
	}
	return out, nil
}

// Comments：Comments（见实现）。
func (s *Service) Comments(ctx context.Context, trendID int64) ([]CommentItem, error) {
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return nil, err
	}
	if trend == nil {
		return nil, errTrendAbsent
	}
	// 取最新 50 条而不是最旧 50 条：按 id 升序 LIMIT 50 会让热门动态永远停在最早那批，
	// 新评论对所有人不可见；这里按 id 降序取出后再还原成对话顺序。
	rows, err := s.store.Comments(ctx, trendID, 50)
	if err != nil {
		return nil, err
	}
	items := make([]CommentItem, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		items = append(items, toCommentItem(rows[i]))
	}
	return items, nil
}

// toCommentItem：to评论道具。
func toCommentItem(row CommentRow) CommentItem {
	authorAvatar := resolveAuthorAvatarURL(row.AvatarPath, row.AvatarUploadPath)
	if row.Status == "DELETED" {
		return CommentItem{ID: strconv.FormatInt(row.ID, 10), UserID: strconv.FormatInt(row.UserID, 10), Nickname: row.Nickname, AvatarURL: authorAvatar, Content: "该评论已删除", Deleted: true, CreatedAt: row.CreatedAt}
	}
	content, media := decodeComment(row.Content)
	item := CommentItem{
		ID: strconv.FormatInt(row.ID, 10), UserID: strconv.FormatInt(row.UserID, 10),
		Nickname: row.Nickname, AvatarURL: authorAvatar, Content: commentSummary(content, media), Media: media, CreatedAt: row.CreatedAt,
	}
	if media != nil {
		item.Text = &content
	}
	if row.ParentID != nil && *row.ParentID > 0 {
		item.ParentID = strconv.FormatInt(*row.ParentID, 10)
	}
	if row.ReplyToUserID != nil && *row.ReplyToUserID > 0 {
		item.ReplyToUserID = strconv.FormatInt(*row.ReplyToUserID, 10)
	}
	if row.ReplyToNickname != nil {
		item.ReplyToNickname = *row.ReplyToNickname
	}
	return item
}

// Comment：评论。
func (s *Service) Comment(ctx context.Context, userID, trendID int64, content string, parentID int64) (CommentItem, error) {
	return s.CommentWithMedia(ctx, userID, trendID, content, parentID, nil)
}

// CommentWithMedia：评论With媒体。
func (s *Service) CommentWithMedia(ctx context.Context, userID, trendID int64, content string, parentID int64, media *CommentMedia) (CommentItem, error) {
	content = strings.TrimSpace(content)
	if (content == "" && media == nil) || len([]rune(content)) > 200 || strings.Contains(content, commentMediaPrefix) {
		return CommentItem{}, errComment
	}
	// 评论同样要过统一内容检查：不然敏感词会从评论区绕过发布审核。
	if err := CheckContent(content); err != nil {
		return CommentItem{}, &serviceError{
			status: http.StatusBadRequest, errorCode: "SENSITIVE_CONTENT", message: "评论包含敏感词",
		}
	}
	trend, err := s.store.TrendByID(ctx, trendID)
	if err != nil {
		return CommentItem{}, err
	}
	if trend == nil {
		return CommentItem{}, errTrendAbsent
	}
	stored, err := s.encodeComment(ctx, userID, content, media)
	if err != nil {
		return CommentItem{}, err
	}
	comment := &ugb.TrendComment{
		TrendID: trendID, UserID: userID, Content: stored,
		Status: "NORMAL", CreatedAt: time.Now(),
	}
	if parentID > 0 {
		parent, err := s.store.CommentByID(ctx, parentID)
		if err != nil {
			return CommentItem{}, err
		}
		if parent == nil || parent.TrendID != trendID {
			return CommentItem{}, &serviceError{
				status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED", message: "回复的评论不存在",
			}
		}
		// 两级树：挂在根评论下；reply_to 仍指向被点「回复」的那条作者
		rootID := parent.ID
		if parent.ParentID != nil && *parent.ParentID > 0 {
			rootID = *parent.ParentID
		}
		rid := parent.UserID
		comment.ParentID = &rootID
		comment.ReplyToUserID = &rid
	}
	var item CommentItem
	err = s.store.Transact(ctx, func(store Store) error {
		if err := store.InsertComment(ctx, comment); err != nil {
			return err
		}
		if err := store.BumpCounters(ctx, trendID, 0, 1); err != nil {
			return err
		}
		item = CommentItem{
			ID: strconv.FormatInt(comment.ID, 10), UserID: strconv.FormatInt(userID, 10),
			Content: commentSummary(content, media), Media: media, CreatedAt: comment.CreatedAt,
		}
		if media != nil {
			item.Text = &content
		}
		if comment.ParentID != nil {
			item.ParentID = strconv.FormatInt(*comment.ParentID, 10)
		}
		if comment.ReplyToUserID != nil {
			item.ReplyToUserID = strconv.FormatInt(*comment.ReplyToUserID, 10)
		}
		return nil
	})
	if err != nil {
		return CommentItem{}, err
	}
	// 昵称由 JOIN 解析；回显场景（发布者本人）单独查一次。
	rows, err := s.store.Comments(ctx, trendID, 50)
	if err == nil {
		for _, row := range rows {
			if row.ID == comment.ID {
				item = toCommentItem(row)
				break
			}
		}
	}
	if s.notices != nil {
		nick := s.notices.Nickname(ctx, userID)
		summary := notice.Truncate(commentSummary(content, media), 40)
		ref := notice.TrendIDString(trendID)
		if comment.ReplyToUserID != nil && *comment.ReplyToUserID > 0 {
			s.notices.Notify(ctx, notice.Event{
				UserID: *comment.ReplyToUserID, Category: ugb.CategorySocial, EventType: ugb.EventTrendReply,
				Title: "收到回复", Content: nick + " 回复了你：" + summary,
				ActorUserID: userID, RefType: "trend", RefID: ref,
			})
			replyTo := *comment.ReplyToUserID
			if trend.UserID != userID && trend.UserID != replyTo {
				s.notices.Notify(ctx, notice.Event{
					UserID: trend.UserID, Category: ugb.CategorySocial, EventType: ugb.EventTrendComment,
					Title: "收到评论", Content: nick + " 回复了你的动态：" + summary,
					ActorUserID: userID, RefType: "trend", RefID: ref,
				})
			}
		} else if trend.UserID != userID {
			s.notices.Notify(ctx, notice.Event{
				UserID: trend.UserID, Category: ugb.CategorySocial, EventType: ugb.EventTrendComment,
				Title: "收到评论", Content: nick + " 评论了你的动态：" + summary,
				ActorUserID: userID, RefType: "trend", RefID: ref,
			})
		}
	}
	return item, nil
}
