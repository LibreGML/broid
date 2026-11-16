package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/sensitive"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
	"github.com/yougeban/ugb-server/internal/vip"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/user/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/user/service.go
// 搜: 资料 主页 形象照 拉黑 PublicProfile updateInput AvatarPresets Block BlockUser Blocks CityCatalog Follow FollowUser Followers Following ListVisitors MarkFansRead MarkVisitorsRead /api/users/media/platform-avatars/
// API: /api/users/media/platform-avatars/
// ERR: （本文件无直接 response.Error/Failure 码）
const onlineWindow = 45 * time.Second

// maxPhotos caps the 形象照片 gallery per user (reference copy: 最多上传6张).
const maxPhotos = 6

// livePresence 接口：livePresence（见实现）（≈ Java interface）。
type livePresence interface {
	Online(ctx context.Context, userID int64) bool
	OnlineMany(ctx context.Context, ids []int64) map[int64]bool
}

var (
	presetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	managedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

// photoRow is one joined 形象照片 (photo id + its media path).
// photoRow 结构体：照片Row。
type photoRow struct {
	ID   int64  `gorm:"column:id"`
	Path string `gorm:"column:path"`
}

// profilePost 结构体：profile提交。
type profilePost struct {
	ID             int64     `gorm:"column:id"`
	UserID         int64     `gorm:"column:userId"`
	Content        string    `gorm:"column:content"`
	MediaJSON      string    `gorm:"column:mediaJson"`
	Status         string    `gorm:"column:status"`
	Visibility     string    `gorm:"column:visibility"`
	City           *string   `gorm:"column:city"`
	AuditReason    *string   `gorm:"column:auditReason"`
	LikesCount     int       `gorm:"column:likesCount"`
	CommentsCount  int       `gorm:"column:commentsCount"`
	FavoritesCount int       `gorm:"column:favoritesCount"`
	CreatedAt      time.Time `gorm:"column:createdAt"`
	UpdatedAt      time.Time `gorm:"column:updatedAt"`
}

// store 接口：store（见实现）（≈ Java interface）。
type store interface {
	user(context.Context, int64) (*legacy.User, error)
	userByPublicID(context.Context, string) (*legacy.User, error)
	activeAvatar(context.Context, int64) (*legacy.PlatformAvatar, error)
	avatars(context.Context) ([]legacy.PlatformAvatar, error)
	update(context.Context, int64, map[string]any) error
	blocked(context.Context, int64, int64) (bool, error)
	blockedOneWay(ctx context.Context, blockerID, blockedID int64) (bool, error)
	blockList(ctx context.Context, blockerID int64) ([]BlockUser, error)
	block(ctx context.Context, blockerID, blockedID int64) error
	unblock(ctx context.Context, blockerID, blockedID int64) error
	posts(context.Context, int64) ([]profilePost, error)
	followCounts(context.Context, int64) (followers, following int64, err error)
	isFollowing(context.Context, int64, int64) (bool, error)
	follow(context.Context, int64, int64) (created bool, err error)
	unfollow(context.Context, int64, int64) error
	avatarMedia(context.Context, int64) (*ugb.Media, error)
	setAvatarMedia(context.Context, int64, int64) error
	clearAvatarMedia(context.Context, int64) error
	ownedAvatarMedia(context.Context, int64, int64) (*ugb.Media, error)
	backgroundMedia(context.Context, int64) (*ugb.Media, error)
	setBackgroundMedia(context.Context, int64, int64) error
	clearBackgroundMedia(context.Context, int64) error
	ownedBackgroundMedia(context.Context, int64, int64) (*ugb.Media, error)
	followList(ctx context.Context, userID int64, mode string) ([]FollowUser, error)
	profileExt(context.Context, int64) (*ugb.UserExt, error)
	upsertExtProfile(ctx context.Context, userID int64, values map[string]any) error
	photos(ctx context.Context, userID int64) ([]photoRow, error)
	ownedPhotoMedia(ctx context.Context, userID, mediaID int64) (*ugb.Media, error)
	addPhoto(ctx context.Context, userID, mediaID int64) (int64, error)
	deletePhoto(ctx context.Context, userID, photoID int64) error
	recordProfileVisit(ctx context.Context, hostID, visitorID int64, at time.Time) error
	socialReadCursor(ctx context.Context, userID int64) (visitorsReadAt, fansReadAt time.Time, err error)
	markVisitorsRead(ctx context.Context, userID int64, at time.Time) error
	markFansRead(ctx context.Context, userID int64, at time.Time) error
	visitorCount(ctx context.Context, hostID int64) (int64, error)
	newVisitorCount(ctx context.Context, hostID int64, since time.Time) (int64, error)
	newFanCount(ctx context.Context, userID int64, since time.Time) (int64, error)
	listInboundVisitors(ctx context.Context, hostID int64, limit int) ([]ProfileVisitorItem, error)
	listOutboundVisits(ctx context.Context, visitorID int64, limit int) ([]ProfileVisitorItem, error)
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// user：用户。
func (s gormStore) user(ctx context.Context, id int64) (*legacy.User, error) {
	var row legacy.User
	if err := s.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// userByPublicID：userByPublicID：用户/By/Public/ID。
func (s gormStore) userByPublicID(ctx context.Context, publicID string) (*legacy.User, error) {
	var row legacy.User
	if err := s.db.WithContext(ctx).Where("publicId = ?", publicID).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// activeAvatar：active头像。
func (s gormStore) activeAvatar(ctx context.Context, id int64) (*legacy.PlatformAvatar, error) {
	var row legacy.PlatformAvatar
	if err := s.db.WithContext(ctx).Where("id = ? AND enabled = ? AND deletedAt IS NULL", id, true).Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// avatarMedia：头像媒体。
func (s gormStore) avatarMedia(ctx context.Context, userID int64) (*ugb.Media, error) {
	var media ugb.Media
	err := s.db.WithContext(ctx).
		Table("ugb_user_avatar AS ua").
		Select("m.*").
		Joins("JOIN ugb_media m ON m.id = ua.media_id AND m.status = 'NORMAL'").
		Where("ua.user_id = ?", userID).
		Take(&media).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &media, nil
}

// ownedAvatarMedia：owned头像媒体。
func (s gormStore) ownedAvatarMedia(ctx context.Context, userID, mediaID int64) (*ugb.Media, error) {
	var media ugb.Media
	err := s.db.WithContext(ctx).
		Where("id = ? AND owner_user_id = ? AND kind = ?", mediaID, userID, "avatar").
		Take(&media).Error
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(media.Status) {
	case "NORMAL":
		return &media, nil
	case "AUDITING":
		// 返回 media 指针，便于引导完成时绑定审核中头像；普通资料编辑仍应拒绝。
		return &media, errAvatarAuditing
	case "QUARANTINE", "BLOCKED":
		return nil, errAvatarBlocked
	default:
		return nil, gorm.ErrRecordNotFound
	}
}

// setAvatarMedia：设置头像媒体。
func (s gormStore) setAvatarMedia(ctx context.Context, userID, mediaID int64) error {
	return s.db.WithContext(ctx).Exec(
		"INSERT INTO ugb_user_avatar (user_id, media_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE media_id = VALUES(media_id)",
		userID, mediaID,
	).Error
}

// clearAvatarMedia：清空头像媒体。
func (s gormStore) clearAvatarMedia(ctx context.Context, userID int64) error {
	return s.db.WithContext(ctx).
		Exec("DELETE FROM ugb_user_avatar WHERE user_id = ?", userID).Error
}

// backgroundMedia：背景媒体。
func (s gormStore) backgroundMedia(ctx context.Context, userID int64) (*ugb.Media, error) {
	var media ugb.Media
	err := s.db.WithContext(ctx).
		Table("ugb_user_background AS ub").
		Select("m.*").
		Joins("JOIN ugb_media m ON m.id = ub.media_id AND m.status = 'NORMAL'").
		Where("ub.user_id = ?", userID).
		Take(&media).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &media, nil
}

// ownedBackgroundMedia：owned背景媒体。
func (s gormStore) ownedBackgroundMedia(ctx context.Context, userID, mediaID int64) (*ugb.Media, error) {
	var media ugb.Media
	err := s.db.WithContext(ctx).
		Where("id = ? AND owner_user_id = ? AND kind = ?", mediaID, userID, "background").
		Take(&media).Error
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(media.Status) {
	case "NORMAL":
		return &media, nil
	case "AUDITING":
		return nil, errBackgroundAuditing
	case "QUARANTINE", "BLOCKED":
		return nil, errBackgroundBlocked
	default:
		return nil, gorm.ErrRecordNotFound
	}
}

// setBackgroundMedia：设置背景媒体。
func (s gormStore) setBackgroundMedia(ctx context.Context, userID, mediaID int64) error {
	return s.db.WithContext(ctx).Exec(
		"INSERT INTO ugb_user_background (user_id, media_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE media_id = VALUES(media_id)",
		userID, mediaID,
	).Error
}

// clearBackgroundMedia：清空背景媒体。
func (s gormStore) clearBackgroundMedia(ctx context.Context, userID int64) error {
	return s.db.WithContext(ctx).
		Exec("DELETE FROM ugb_user_background WHERE user_id = ?", userID).Error
}

// avatars：头像。
func (s gormStore) avatars(ctx context.Context) ([]legacy.PlatformAvatar, error) {
	var rows []legacy.PlatformAvatar
	err := s.db.WithContext(ctx).Where("enabled = ? AND deletedAt IS NULL", true).
		Order("sortOrder ASC").Order("createdAt ASC").Find(&rows).Error
	return rows, err
}

// profileExt：profile扩展。
func (s gormStore) profileExt(ctx context.Context, userID int64) (*ugb.UserExt, error) {
	var row ugb.UserExt
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// upsertExtProfile：upsert扩展Profile。
func (s gormStore) upsertExtProfile(ctx context.Context, userID int64, values map[string]any) error {
	now := time.Now().UTC()
	cols := []string{"user_id", "created_at", "updated_at"}
	args := []any{userID, now, now}
	updates := []string{"updated_at = VALUES(updated_at)"}
	for _, col := range []string{"birthday", "voice_type", "persona_tags"} {
		if v, ok := values[col]; ok {
			cols = append(cols, col)
			args = append(args, v)
			updates = append(updates, col+" = VALUES("+col+")")
		}
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	sql := "INSERT INTO ugb_user_ext (" + strings.Join(cols, ", ") + ") VALUES (" + placeholders + ") " +
		"ON DUPLICATE KEY UPDATE " + strings.Join(updates, ", ")
	return s.db.WithContext(ctx).Exec(sql, args...).Error
}

// photos：照片。
func (s gormStore) photos(ctx context.Context, userID int64) ([]photoRow, error) {
	var rows []photoRow
	err := s.db.WithContext(ctx).
		Table("ugb_user_photo AS p").
		Select("p.id AS id, m.path AS path").
		Joins("JOIN ugb_media m ON m.id = p.media_id AND m.status = 'NORMAL'").
		Where("p.user_id = ?", userID).
		Order("p.sort_order ASC, p.id ASC").
		Find(&rows).Error
	return rows, err
}

// ownedPhotoMedia：owned照片媒体。
func (s gormStore) ownedPhotoMedia(ctx context.Context, userID, mediaID int64) (*ugb.Media, error) {
	var media ugb.Media
	err := s.db.WithContext(ctx).
		Where("id = ? AND owner_user_id = ? AND kind = ?", mediaID, userID, "photo").
		Take(&media).Error
	if err != nil {
		return nil, err
	}
	switch strings.ToUpper(media.Status) {
	case "NORMAL":
		return &media, nil
	case "AUDITING":
		return nil, errPhotoAuditing
	case "QUARANTINE", "BLOCKED":
		return nil, errPhotoBlocked
	default:
		return nil, gorm.ErrRecordNotFound
	}
}

// addPhoto：添加照片。
func (s gormStore) addPhoto(ctx context.Context, userID, mediaID int64) (int64, error) {
	var photoID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&ugb.UserPhoto{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
			return err
		}
		if count >= maxPhotos {
			return errPhotoLimit
		}
		row := ugb.UserPhoto{UserID: userID, MediaID: mediaID, SortOrder: int(count)}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		photoID = row.ID
		return nil
	})
	return photoID, err
}

// deletePhoto：删除照片。
func (s gormStore) deletePhoto(ctx context.Context, userID, photoID int64) error {
	result := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", photoID, userID).
		Delete(&ugb.UserPhoto{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// update：更新。
func (s gormStore) update(ctx context.Context, id int64, values map[string]any) error {
	result := s.db.WithContext(ctx).Model(&legacy.User{}).Where("id = ?", id).Updates(values)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// blocked：blocked（见实现）。
func (s gormStore) blocked(ctx context.Context, viewer, target int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("BlockRelation").Where(
		"(blockerId = ? AND blockedId = ?) OR (blockerId = ? AND blockedId = ?)",
		viewer, target, target, viewer,
	).Limit(1).Count(&count).Error
	return count != 0, err
}

// blockedOneWay：blockedOneWay（见实现）。
func (s gormStore) blockedOneWay(ctx context.Context, blockerID, blockedID int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("BlockRelation").
		Where("blockerId = ? AND blockedId = ?", blockerID, blockedID).
		Limit(1).Count(&count).Error
	return count != 0, err
}

// posts：posts（见实现）。
func (s gormStore) posts(ctx context.Context, userID int64) ([]profilePost, error) {
	var rows []profilePost
	err := s.db.WithContext(ctx).Table("Post").Where(
		"userId = ? AND status = ? AND visibility = ?", userID, "APPROVED", "PUBLIC",
	).Order("createdAt DESC").Limit(12).Find(&rows).Error
	return rows, err
}

// followCounts：关注Counts。
func (s gormStore) followCounts(ctx context.Context, userID int64) (int64, int64, error) {
	var followers, following int64
	if err := s.db.WithContext(ctx).Table("Follow").Where("followingId = ?", userID).Count(&followers).Error; err != nil {
		return 0, 0, err
	}
	if err := s.db.WithContext(ctx).Table("Follow").Where("followerId = ?", userID).Count(&following).Error; err != nil {
		return 0, 0, err
	}
	return followers, following, nil
}

// isFollowing：isFollowing（见实现）。
func (s gormStore) isFollowing(ctx context.Context, followerID, targetID int64) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Table("Follow").
		Where("followerId = ? AND followingId = ?", followerID, targetID).Count(&count).Error
	return count > 0, err
}

// FollowUser 结构体：关注用户。
type FollowUser struct {
	ID        int64   `json:"id" gorm:"column:id"`
	Nickname  string  `json:"nickname" gorm:"column:nickname"`
	AvatarURL *string `json:"avatarUrl" gorm:"column:avatarUrl"`
	Bio       *string `json:"bio" gorm:"column:bio"`
}

// BlockUser 结构体：拉黑用户。
type BlockUser struct {
	ID        int64   `json:"id" gorm:"column:id"`
	Nickname  string  `json:"nickname" gorm:"column:nickname"`
	AvatarURL *string `json:"avatarUrl" gorm:"column:avatarUrl"`
	CreatedAt string  `json:"createdAt" gorm:"column:createdAt"`
}

// followList：关注列出。
func (s gormStore) followList(ctx context.Context, userID int64, mode string) ([]FollowUser, error) {
	// mode: "following" = 我关注的人; "followers" = 关注我的人
	var joinCol string
	if mode == "followers" {
		joinCol = "f.followerId"
	} else {
		joinCol = "f.followingId"
	}
	// 与 /me、资料页一致：上传头像覆盖平台预设。
	sql := "SELECT u.id, u.nickname, " +
		"COALESCE(NULLIF(TRIM(media.path), ''), avatar.path) AS avatarUrl, u.bio " +
		"FROM `Follow` f JOIN `User` u ON u.id = " + joinCol + " " +
		"LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL " +
		"LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id " +
		"LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL' " +
		"WHERE f." + otherCol(mode) + " = ? ORDER BY f.createdAt DESC LIMIT 200"
	rows := make([]FollowUser, 0)
	if err := s.db.WithContext(ctx).Raw(sql, userID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].AvatarURL = resolveProfileAvatarURL(deref(rows[i].AvatarURL))
	}
	// 空列表必须是 [] 而不是 null，否则安卓 kotlinx.serialization 炸
	return rows, nil
}

// deref：deref（见实现）。
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// otherCol：otherCol（见实现）。
func otherCol(mode string) string {
	if mode == "followers" {
		return "followingId"
	}
	return "followerId"
}

// follow：关注。
func (s gormStore) follow(ctx context.Context, followerID, targetID int64) (bool, error) {
	result := s.db.WithContext(ctx).
		Exec("INSERT IGNORE INTO `Follow` (followerId, followingId, createdAt) VALUES (?, ?, NOW(3))", followerID, targetID)
	return result.RowsAffected == 1, result.Error
}

// unfollow：unfollow（见实现）。
func (s gormStore) unfollow(ctx context.Context, followerID, targetID int64) error {
	return s.db.WithContext(ctx).
		Exec("DELETE FROM `Follow` WHERE followerId = ? AND followingId = ?", followerID, targetID).Error
}

// recordProfileVisit：recordProfile访问。
func (s gormStore) recordProfileVisit(ctx context.Context, hostID, visitorID int64, at time.Time) error {
	return s.db.WithContext(ctx).Exec(`
		INSERT INTO ugb_profile_visit (host_id, visitor_id, visit_count, last_visited_at, created_at)
		VALUES (?, ?, 1, ?, ?)
		ON DUPLICATE KEY UPDATE visit_count = visit_count + 1, last_visited_at = VALUES(last_visited_at)`,
		hostID, visitorID, at, at,
	).Error
}

// socialReadCursor：社交读取Cursor。
func (s gormStore) socialReadCursor(ctx context.Context, userID int64) (time.Time, time.Time, error) {
	var row ugb.SocialReadCursor
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		epoch := time.Unix(0, 0).UTC()
		return epoch, epoch, nil
	}
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return row.VisitorsReadAt.UTC(), row.FansReadAt.UTC(), nil
}

// markVisitorsRead：markVisitors读取。
func (s gormStore) markVisitorsRead(ctx context.Context, userID int64, at time.Time) error {
	return s.db.WithContext(ctx).Exec(`
		INSERT INTO ugb_social_read_cursor (user_id, visitors_read_at, fans_read_at, updated_at)
		VALUES (?, ?, '1970-01-01 00:00:00.000', ?)
		ON DUPLICATE KEY UPDATE visitors_read_at = VALUES(visitors_read_at), updated_at = VALUES(updated_at)`,
		userID, at, at,
	).Error
}

// markFansRead：markFans读取。
func (s gormStore) markFansRead(ctx context.Context, userID int64, at time.Time) error {
	return s.db.WithContext(ctx).Exec(`
		INSERT INTO ugb_social_read_cursor (user_id, visitors_read_at, fans_read_at, updated_at)
		VALUES (?, '1970-01-01 00:00:00.000', ?, ?)
		ON DUPLICATE KEY UPDATE fans_read_at = VALUES(fans_read_at), updated_at = VALUES(updated_at)`,
		userID, at, at,
	).Error
}

// visitorCount：visitor计数。
func (s gormStore) visitorCount(ctx context.Context, hostID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&ugb.ProfileVisit{}).Where("host_id = ?", hostID).Count(&n).Error
	return n, err
}

// newVisitorCount：构造Visitor计数。
func (s gormStore) newVisitorCount(ctx context.Context, hostID int64, since time.Time) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&ugb.ProfileVisit{}).
		Where("host_id = ? AND last_visited_at > ?", hostID, since).
		Count(&n).Error
	return n, err
}

// newFanCount：构造Fan计数。
func (s gormStore) newFanCount(ctx context.Context, userID int64, since time.Time) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Table("Follow").
		Where("followingId = ? AND createdAt > ?", userID, since).
		Count(&n).Error
	return n, err
}

// profileVisitScanRow 结构体：profileVisitScanRow：profile/访问/Scan/Row。
type profileVisitScanRow struct {
	UserID        int64     `gorm:"column:peer_id"`
	Nickname      string    `gorm:"column:nickname"`
	AvatarPath    *string   `gorm:"column:avatarPath"`
	VisitCount    int       `gorm:"column:visit_count"`
	LastVisitedAt time.Time `gorm:"column:last_visited_at"`
}

// listInboundVisitors：列出InboundVisitors。
func (s gormStore) listInboundVisitors(ctx context.Context, hostID int64, limit int) ([]ProfileVisitorItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []profileVisitScanRow
	err := s.db.WithContext(ctx).Raw(`
		SELECT v.visitor_id AS peer_id, COALESCE(u.nickname, '') AS nickname,
		       COALESCE(NULLIF(TRIM(media.path), ''), avatar.path) AS avatarPath,
		       v.visit_count, v.last_visited_at
		FROM ugb_profile_visit v
		JOIN User u ON u.id = v.visitor_id
		LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
		WHERE v.host_id = ?
		ORDER BY v.last_visited_at DESC
		LIMIT ?`, hostID, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return mapProfileVisitRows(rows), nil
}

// listOutboundVisits：列出Outbound访问。
func (s gormStore) listOutboundVisits(ctx context.Context, visitorID int64, limit int) ([]ProfileVisitorItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []profileVisitScanRow
	err := s.db.WithContext(ctx).Raw(`
		SELECT v.host_id AS peer_id, COALESCE(u.nickname, '') AS nickname,
		       COALESCE(NULLIF(TRIM(media.path), ''), avatar.path) AS avatarPath,
		       v.visit_count, v.last_visited_at
		FROM ugb_profile_visit v
		JOIN User u ON u.id = v.host_id
		LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
		WHERE v.visitor_id = ?
		ORDER BY v.last_visited_at DESC
		LIMIT ?`, visitorID, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return mapProfileVisitRows(rows), nil
}

// mapProfileVisitRows：mapProfileVisitRows：map/Profile/访问/Rows。
func mapProfileVisitRows(rows []profileVisitScanRow) []ProfileVisitorItem {
	out := make([]ProfileVisitorItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, ProfileVisitorItem{
			UserID:        idString(r.UserID),
			Nickname:      r.Nickname,
			AvatarURL:     resolveProfileAvatarURL(deref(r.AvatarPath)),
			VisitCount:    r.VisitCount,
			LastVisitedAt: r.LastVisitedAt.UTC().Format(time.RFC3339),
		})
	}
	return out
}

// blockList：拉黑列出。
func (s gormStore) blockList(ctx context.Context, blockerID int64) ([]BlockUser, error) {
	sql := "SELECT u.id, u.nickname, " +
		"COALESCE(NULLIF(TRIM(media.path), ''), avatar.path) AS avatarUrl, " +
		"DATE_FORMAT(b.createdAt, '%Y-%m-%d') AS createdAt " +
		"FROM `BlockRelation` b JOIN `User` u ON u.id = b.blockedId " +
		"LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL " +
		"LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id " +
		"LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL' " +
		"WHERE b.blockerId = ? ORDER BY b.createdAt DESC LIMIT 200"
	rows := make([]BlockUser, 0)
	if err := s.db.WithContext(ctx).Raw(sql, blockerID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].AvatarURL = resolveProfileAvatarURL(deref(rows[i].AvatarURL))
	}
	return rows, nil
}

// block：拉黑。
func (s gormStore) block(ctx context.Context, blockerID, blockedID int64) error {
	return s.db.WithContext(ctx).Exec(
		"INSERT IGNORE INTO `BlockRelation` (blockerId, blockedId, createdAt) VALUES (?, ?, NOW(3))",
		blockerID, blockedID,
	).Error
}

// unblock：unblock（见实现）。
func (s gormStore) unblock(ctx context.Context, blockerID, blockedID int64) error {
	result := s.db.WithContext(ctx).Exec(
		"DELETE FROM `BlockRelation` WHERE blockerId = ? AND blockedId = ?",
		blockerID, blockedID,
	)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errNotFound
	}
	return nil
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store    store
	db       *gorm.DB
	now      func() time.Time
	geo      geo.Config
	notices  *notice.Publisher
	presence livePresence
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB, geoCfg geo.Config) *Service {
	return &Service{
		store: gormStore{db: db},
		db:    db,
		now:   func() time.Time { return time.Now().UTC() },
		geo:   geoCfg,
	}
}

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// SetPresence：设置Presence。
func (s *Service) SetPresence(p livePresence) { s.presence = p }

// rawOnline：raw在线。
func (s *Service) rawOnline(ctx context.Context, userID int64, lastActiveAt *time.Time) bool {
	if s.presence != nil {
		return s.presence.Online(ctx, userID)
	}
	return lastActiveAt != nil && s.now().Sub(*lastActiveAt) < onlineWindow
}

// Me 当前用户（手机号、角色、待审字段）。
func (s *Service) Me(ctx context.Context, userID int64) (Me, error) {
	row, err := s.currentUser(ctx, userID)
	if err != nil {
		return Me{}, err
	}
	profile, err := s.view(ctx, row)
	if err != nil {
		return Me{}, err
	}
	// 本人始终看真实在线（在线隐身只对他人生效）。
	profile.Online = s.rawOnline(ctx, row.ID, row.LastActiveAt)
	return Me{
		Profile: profile, Phone: maskPhone(row.Phone), Role: row.Role, Status: row.Status,
		IDCard: nil, PendingProfile: nil,
	}, nil
}

const (
	locationReuseTTL     = 2 * time.Hour
	locationReuseMeters  = 5000.0
)

// UpdateLocation：更新Location。
func (s *Service) UpdateLocation(ctx context.Context, userID int64, latitude, longitude float64, cityHint string) (geo.LocationResult, error) {
	if latitude < -90 || latitude > 90 || longitude < -180 || longitude > 180 {
		return geo.LocationResult{}, errLocationInvalid
	}
	// Hint is degrade-only; reject forged junk the same way as trend city.
	cityHint = geo.SanitizeTrendCity(cityHint)
	row, err := s.currentUser(ctx, userID)
	if err != nil {
		return geo.LocationResult{}, err
	}
	if reused := reuseRecentLocation(row, latitude, longitude); reused != nil {
		return *reused, nil
	}
	region, err := geo.ReverseGeocode(ctx, s.geo, latitude, longitude, cityHint)
	if err != nil && !region.Resolved && region.City == "" {
		// Network failure with no hint: still return unresolved empty city.
		return geo.ToLocationResult(region), nil
	}
	now := s.now()
	lat := fmt.Sprintf("%.6f", latitude)
	lng := fmt.Sprintf("%.6f", longitude)
	values := map[string]any{
		"latitude":          lat,
		"longitude":         lng,
		"locationUpdatedAt": now,
		"updatedAt":         now,
	}
	if region.Resolved || region.City != "" {
		if region.Province != "" {
			values["province"] = region.Province
		}
		if cleaned := geo.SanitizeTrendCity(region.City); cleaned != "" {
			values["city"] = cleaned
		}
		if region.District != "" {
			values["district"] = region.District
		}
		if region.Adcode != "" {
			values["adcode"] = region.Adcode
		}
	}
	if err := s.store.update(ctx, row.ID, values); err != nil {
		return geo.LocationResult{}, err
	}
	result := geo.ToLocationResult(region)
	if result.City == nil && row.City != nil {
		result.City = row.City
	}
	return result, nil
}

// reuseRecentLocation：reuseRecentLocation（见实现）。
func reuseRecentLocation(row *legacy.User, latitude, longitude float64) *geo.LocationResult {
	if row == nil || row.City == nil || strings.TrimSpace(*row.City) == "" {
		return nil
	}
	if row.Latitude == nil || row.Longitude == nil || row.LocationUpdatedAt == nil {
		return nil
	}
	prevLat, err1 := strconv.ParseFloat(strings.TrimSpace(*row.Latitude), 64)
	prevLng, err2 := strconv.ParseFloat(strings.TrimSpace(*row.Longitude), 64)
	if err1 != nil || err2 != nil {
		return nil
	}
	if time.Since(*row.LocationUpdatedAt) > locationReuseTTL {
		return nil
	}
	if geo.DistanceMeters(prevLat, prevLng, latitude, longitude) >= locationReuseMeters {
		return nil
	}
	out := geo.LocationResult{RegionResolved: true}
	city := geo.NormalizeCity(*row.City)
	out.City = &city
	if row.Province != nil && strings.TrimSpace(*row.Province) != "" {
		p := strings.TrimSpace(*row.Province)
		out.Province = &p
	}
	if row.District != nil && strings.TrimSpace(*row.District) != "" {
		d := strings.TrimSpace(*row.District)
		out.District = &d
	}
	if row.Adcode != nil && strings.TrimSpace(*row.Adcode) != "" {
		a := strings.TrimSpace(*row.Adcode)
		out.Adcode = &a
	}
	return &out
}

// CityCatalog：City目录。
func (s *Service) CityCatalog() (geo.CityCatalog, error) {
	items, err := geo.Cities()
	if err != nil {
		return geo.CityCatalog{}, err
	}
	return geo.CityCatalog{Hot: geo.HotCities(), Provinces: items}, nil
}

// Following：Following（见实现）。
func (s *Service) Following(ctx context.Context, userID int64) ([]FollowUser, error) {
	return s.store.followList(ctx, userID, "following")
}

// Followers：Followers（见实现）。
func (s *Service) Followers(ctx context.Context, userID int64) ([]FollowUser, error) {
	return s.store.followList(ctx, userID, "followers")
}

// PeerFollowing：对手Following。
func (s *Service) PeerFollowing(ctx context.Context, viewerID, targetID int64) ([]FollowUser, error) {
	if err := s.ensureFansListVisible(ctx, viewerID, targetID); err != nil {
		return nil, err
	}
	return s.store.followList(ctx, targetID, "following")
}

// PeerFollowers：对手Followers。
func (s *Service) PeerFollowers(ctx context.Context, viewerID, targetID int64) ([]FollowUser, error) {
	if err := s.ensureFansListVisible(ctx, viewerID, targetID); err != nil {
		return nil, err
	}
	return s.store.followList(ctx, targetID, "followers")
}

// ensureFansListVisible：确保Fans列出Visible。
func (s *Service) ensureFansListVisible(ctx context.Context, viewerID, targetID int64) error {
	if targetID <= 0 {
		return errNotFound
	}
	if viewerID == targetID {
		return nil
	}
	// 对方拉黑我：与主页同口径不可访问.
	theyBlockedMe, err := s.store.blockedOneWay(ctx, targetID, viewerID)
	if err != nil {
		return err
	}
	if theyBlockedMe {
		return errBlocked
	}
	if !vip.AllowViewFansActive(ctx, s.db, targetID) {
		return errRelationPrivate
	}
	return nil
}

// Follow 关注关系（docs/08 A 类，Go 可写）。
func (s *Service) Follow(ctx context.Context, followerID, targetID int64) error {
	if followerID == targetID || targetID <= 0 {
		return errNotFound
	}
	created, err := s.store.follow(ctx, followerID, targetID)
	if err != nil {
		return err
	}
	if created && s.notices != nil {
		nick := s.notices.Nickname(ctx, followerID)
		s.notices.Notify(ctx, notice.Event{
			UserID: targetID, Category: ugb.CategorySocial, EventType: ugb.EventNewFollower,
			Title: "新的关注", Content: nick + " 关注了你",
			ActorUserID: followerID, RefType: "user", RefID: strconv.FormatInt(followerID, 10),
			DedupeSec: 300,
		})
	}
	return nil
}

// Unfollow：Unfollow（见实现）。
func (s *Service) Unfollow(ctx context.Context, followerID, targetID int64) error {
	if targetID <= 0 {
		return errNotFound
	}
	return s.store.unfollow(ctx, followerID, targetID)
}

// Blocks：Blocks（见实现）。
func (s *Service) Blocks(ctx context.Context, userID int64) ([]BlockUser, error) {
	return s.store.blockList(ctx, userID)
}

// Block：拉黑。
func (s *Service) Block(ctx context.Context, blockerID, blockedID int64) error {
	if blockerID == blockedID || blockedID <= 0 {
		return errInvalidID
	}
	if _, err := s.store.user(ctx, blockedID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errNotFound
		}
		return err
	}
	// Drop mutual follow when blocking (Nest also severs social edges).
	_ = s.store.unfollow(ctx, blockerID, blockedID)
	_ = s.store.unfollow(ctx, blockedID, blockerID)
	return s.store.block(ctx, blockerID, blockedID)
}

// Unblock：Unblock（见实现）。
func (s *Service) Unblock(ctx context.Context, blockerID, blockedID int64) error {
	if blockedID <= 0 {
		return errInvalidID
	}
	return s.store.unblock(ctx, blockerID, blockedID)
}

// AvatarPresets：头像Presets。
func (s *Service) AvatarPresets(ctx context.Context) (AvatarPresets, error) {
	rows, err := s.store.avatars(ctx)
	if err != nil {
		return AvatarPresets{}, err
	}
	items := make([]AvatarPreset, 0, len(rows))
	for _, row := range rows {
		items = append(items, AvatarPreset{ID: idString(row.ID), URL: resolveAvatarURL(row.Path), SortOrder: row.SortOrder})
	}
	return AvatarPresets{Items: items}, nil
}

// Photos lists the caller's 形象照片 gallery.
// Photos：照片。
func (s *Service) Photos(ctx context.Context, userID int64) (PhotoList, error) {
	rows, err := s.store.photos(ctx, userID)
	if err != nil {
		return PhotoList{}, err
	}
	items := make([]PhotoItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, PhotoItem{ID: idString(row.ID), URL: strPtr(upload.PublicURL(row.Path))})
	}
	return PhotoList{Items: items, MaxCount: maxPhotos}, nil
}

// PhotoAdd：照片添加。
func (s *Service) PhotoAdd(ctx context.Context, userID, mediaID int64) (PhotoList, error) {
	if _, err := s.store.ownedPhotoMedia(ctx, userID, mediaID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return PhotoList{}, errPhotoInvalid
		}
		return PhotoList{}, err
	}
	if _, err := s.store.addPhoto(ctx, userID, mediaID); err != nil {
		return PhotoList{}, err
	}
	return s.Photos(ctx, userID)
}

// PhotoDelete：照片删除。
func (s *Service) PhotoDelete(ctx context.Context, userID, photoID int64) error {
	return s.store.deletePhoto(ctx, userID, photoID)
}

// Update：更新。
func (s *Service) Update(ctx context.Context, userID int64, input updateInput) (UpdatedProfile, error) {
	current, err := s.currentUser(ctx, userID)
	if err != nil {
		return UpdatedProfile{}, err
	}
	if input.Nickname != nil && sensitive.ContainsDefault(*input.Nickname) {
		return UpdatedProfile{}, errProfileSensitive
	}
	if input.Bio != nil && *input.Bio != nil && sensitive.ContainsDefault(**input.Bio) {
		return UpdatedProfile{}, errProfileSensitive
	}
	if input.PersonaTags != nil {
		for _, tag := range *input.PersonaTags {
			if sensitive.ContainsDefault(tag) {
				return UpdatedProfile{}, errProfileSensitive
			}
		}
	}
	// 资料引导收尾：必填头像/昵称/城市/性别/生日；交友签名·声线·交友卡片为选填。
	if input.OnboardingCompleted != nil && *input.OnboardingCompleted {
		if err := s.ensureOnboardingCompletable(ctx, current, input); err != nil {
			return UpdatedProfile{}, err
		}
	}
	values := make(map[string]any)
	if input.Nickname != nil {
		values["nickname"] = *input.Nickname
	}
	if input.Bio != nil {
		values["bio"] = nullableString(*input.Bio)
	}
	if input.City != nil {
		raw := *input.City
		if raw == nil {
			values["city"] = nil
		} else {
			cleaned := geo.SanitizeTrendCity(*raw)
			if cleaned == "" && strings.TrimSpace(*raw) != "" {
				return UpdatedProfile{}, errProfileInvalid
			}
			if cleaned == "" {
				values["city"] = nil
			} else {
				values["city"] = cleaned
			}
		}
	}
	if input.Region != nil {
		values["region"] = nullableString(*input.Region)
	}
	if input.Gender != nil {
		values["gender"] = nullableString(*input.Gender)
	}
	if input.BirthYear != nil {
		values["birthYear"] = nullableInt(*input.BirthYear)
	}
	if input.Interests != nil {
		encoded, _ := json.Marshal(*input.Interests)
		values["interestsJson"] = string(encoded)
	}
	if input.Purposes != nil {
		encoded, _ := json.Marshal(*input.Purposes)
		values["purposesJson"] = string(encoded)
	}
	if input.NearbyVisible != nil {
		values["nearbyVisible"] = *input.NearbyVisible
	}
	if input.StrangerGreetingEnabled != nil {
		values["strangerGreetingEnabled"] = *input.StrangerGreetingEnabled
	}
	if input.OnboardingCompleted != nil {
		values["onboardingCompleted"] = *input.OnboardingCompleted
	}
	// 扩展资料（ugb_user_ext）：生日全日期/声线/交友卡片标签。
	extValues := make(map[string]any)
	if input.Birthday != nil {
		if *input.Birthday == nil {
			extValues["birthday"] = nil
		} else {
			day, parseErr := time.Parse("2006-01-02", **input.Birthday)
			if parseErr != nil {
				return UpdatedProfile{}, errProfileInvalid
			}
			extValues["birthday"] = day
			values["birthYear"] = day.Year()
		}
	}
	if input.VoiceType != nil {
		if *input.VoiceType == nil {
			extValues["voice_type"] = nil
		} else {
			extValues["voice_type"] = **input.VoiceType
		}
	}
	if input.PersonaTags != nil {
		encoded, _ := json.Marshal(*input.PersonaTags)
		extValues["persona_tags"] = string(encoded)
	}
	avatarMediaApplied := false
	if input.AvatarMediaID != nil {
		media, err := s.store.ownedAvatarMedia(ctx, userID, *input.AvatarMediaID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return UpdatedProfile{}, errAvatarInvalid
		}
		if errors.Is(err, errAvatarAuditing) {
			// 资料引导收尾：允许绑定审核中头像，避免「开启游个伴」被安审轮询卡住。
			allowPending := input.OnboardingCompleted != nil && *input.OnboardingCompleted
			if !allowPending || media == nil {
				return UpdatedProfile{}, err
			}
			err = nil
		} else if err != nil {
			return UpdatedProfile{}, err
		}
		_ = media
		if err := s.store.setAvatarMedia(ctx, userID, *input.AvatarMediaID); err != nil {
			return UpdatedProfile{}, err
		}
		// 上传头像生效后清空 Nest 平台预设 avatarId，避免两端回显冲突。
		values["avatarId"] = nil
		avatarMediaApplied = true
	}
	backgroundApplied := false
	if input.ClearBackground {
		if err := s.store.clearBackgroundMedia(ctx, userID); err != nil {
			return UpdatedProfile{}, err
		}
		backgroundApplied = true
	} else if input.BackgroundMediaID != nil {
		media, err := s.store.ownedBackgroundMedia(ctx, userID, *input.BackgroundMediaID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return UpdatedProfile{}, errBackgroundInvalid
		} else if err != nil {
			return UpdatedProfile{}, err
		}
		_ = media
		if err := s.store.setBackgroundMedia(ctx, userID, *input.BackgroundMediaID); err != nil {
			return UpdatedProfile{}, err
		}
		backgroundApplied = true
	}
	if input.AvatarID != nil {
		if *input.AvatarID == nil {
			values["avatarId"] = nil
		} else {
			if _, err := s.store.activeAvatar(ctx, **input.AvatarID); errors.Is(err, gorm.ErrRecordNotFound) {
				return UpdatedProfile{}, errAvatarInvalid
			} else if err != nil {
				return UpdatedProfile{}, err
			}
			values["avatarId"] = **input.AvatarID
			// 选平台预设即放弃上传头像覆盖（最后一次操作生效）。
			if err := s.store.clearAvatarMedia(ctx, userID); err != nil {
				return UpdatedProfile{}, err
			}
		}
	}
	if len(values) == 0 && !avatarMediaApplied && !backgroundApplied && len(extValues) == 0 {
		return UpdatedProfile{}, errProfileInvalid
	}
	if len(extValues) > 0 {
		if err := s.store.upsertExtProfile(ctx, userID, extValues); err != nil {
			return UpdatedProfile{}, err
		}
	}
	if len(values) > 0 {
		values["updatedAt"] = s.now()
	}
	if len(values) > 0 {
		if err := s.store.update(ctx, userID, values); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return UpdatedProfile{}, errUserMissing
			}
			return UpdatedProfile{}, err
		}
	}
	row, err := s.currentUser(ctx, userID)
	if err != nil {
		return UpdatedProfile{}, err
	}
	profile, err := s.view(ctx, row)
	if err != nil {
		return UpdatedProfile{}, err
	}
	return UpdatedProfile{Profile: profile, ProfileModeration: nil}, nil
}

// Profile 对外资料（含萌新/会员标记）。
func (s *Service) Profile(ctx context.Context, viewerID, targetID int64, recordVisit bool) (PublicProfile, error) {
	// 仅「对方拉黑我」时隐藏主页；我拉黑对方仍可打开以便移除黑名单。
	theyBlockedMe, err := s.store.blockedOneWay(ctx, targetID, viewerID)
	if err != nil {
		return PublicProfile{}, err
	}
	if theyBlockedMe {
		return PublicProfile{}, errBlocked
	}
	iBlocked, err := s.store.blockedOneWay(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	row, err := s.store.user(ctx, targetID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 客户端偶发把 publicId 当主键传入，再按公开号兜底。
		row, err = s.store.userByPublicID(ctx, strconv.FormatInt(targetID, 10))
	}
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && row.Status != "ACTIVE" {
		return PublicProfile{}, errNotFound
	}
	if err != nil {
		return PublicProfile{}, err
	}
	targetID = row.ID
	profile, err := s.view(ctx, row)
	if err != nil {
		return PublicProfile{}, err
	}
	if viewerID == targetID {
		profile.Online = s.rawOnline(ctx, row.ID, row.LastActiveAt)
	}
	posts, err := s.store.posts(ctx, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	followers, following, err := s.store.followCounts(ctx, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	isFollowing, err := s.store.isFollowing(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	wirePosts := make([]PostWire, 0, len(posts))
	for _, post := range posts {
		wirePosts = append(wirePosts, PostWire{
			ID: idString(post.ID), UserID: idString(post.UserID), Content: post.Content,
			MediaJSON: post.MediaJSON, Status: post.Status, Visibility: post.Visibility,
			City: post.City, AuditReason: post.AuditReason, LikesCount: post.LikesCount,
			CommentsCount: post.CommentsCount, FavoritesCount: post.FavoritesCount,
			CreatedAt: post.CreatedAt, UpdatedAt: post.UpdatedAt,
		})
	}
	distance := "位置未公开"
	if row.City != nil && *row.City != "" {
		distance = "同城附近"
	}
	photoList, err := s.Photos(ctx, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	// 仅显式 recordVisit 时记访客（主页打开）；聊天等旁路不留痕。
	// 会员「匿名访问」：不写访客、不通知。MemberActive 查库失败则跳过记访（不因抖动去匿名化）。
	if recordVisit && viewerID > 0 && viewerID != targetID {
		anonymous, aerr := vip.MemberActive(ctx, s.db, viewerID)
		if aerr != nil {
			slog.Warn("anonymous visit membership lookup failed; skip visit write", "viewerId", viewerID, "err", aerr)
		} else if !anonymous {
			if err := s.store.recordProfileVisit(ctx, targetID, viewerID, s.now()); err == nil && s.notices != nil {
				nick := s.notices.Nickname(ctx, viewerID)
				s.notices.Notify(ctx, notice.Event{
					UserID: targetID, Category: ugb.CategorySocial, EventType: ugb.EventProfileVisit,
					Title: "有人看过你", Content: nick + " 看过你的主页",
					ActorUserID: viewerID, RefType: "user", RefID: strconv.FormatInt(viewerID, 10),
					DedupeSec: 86400,
				})
			}
		}
	}
	popLevel := vip.PopularityLevel(followers)
	if viewerID != targetID && vip.HidePopularityActive(ctx, s.db, targetID) {
		popLevel = 0
	}
	fansVisible := viewerID == targetID || vip.AllowViewFansActive(ctx, s.db, targetID)
	return PublicProfile{
		Profile: profile, DistanceLabel: distance, Posts: wirePosts, Photos: photoList.Items,
		FollowersCount: followers, FollowingCount: following, IsFollowing: isFollowing,
		BlockedByMe: iBlocked, PopularityLevel: popLevel, FansListVisible: fansVisible,
	}, nil
}

// SocialSummary 结构体：社交汇总。
type SocialSummary struct {
	VisitorCount int64 `json:"visitorCount"`
	NewVisitors  int64 `json:"newVisitors"`
	NewFans      int64 `json:"newFans"`
}

// SocialSummary：社交汇总。
func (s *Service) SocialSummary(ctx context.Context, userID int64) (SocialSummary, error) {
	visitorsReadAt, fansReadAt, err := s.store.socialReadCursor(ctx, userID)
	if err != nil {
		return SocialSummary{}, err
	}
	total, err := s.store.visitorCount(ctx, userID)
	if err != nil {
		return SocialSummary{}, err
	}
	newVisitors, err := s.store.newVisitorCount(ctx, userID, visitorsReadAt)
	if err != nil {
		return SocialSummary{}, err
	}
	newFans, err := s.store.newFanCount(ctx, userID, fansReadAt)
	if err != nil {
		return SocialSummary{}, err
	}
	return SocialSummary{
		VisitorCount: total,
		NewVisitors:  newVisitors,
		NewFans:      newFans,
	}, nil
}

// MarkVisitorsRead：MarkVisitors读取。
func (s *Service) MarkVisitorsRead(ctx context.Context, userID int64) error {
	return s.store.markVisitorsRead(ctx, userID, s.now())
}

// MarkFansRead：MarkFans读取。
func (s *Service) MarkFansRead(ctx context.Context, userID int64) error {
	return s.store.markFansRead(ctx, userID, s.now())
}

// ProfileVisitorItem is one row in 谁看过我 / 我看过谁.
type ProfileVisitorItem struct {
	UserID        string  `json:"userId"`
	Nickname      string  `json:"nickname"`
	AvatarURL     *string `json:"avatarUrl"`
	VisitCount    int     `json:"visitCount"`
	LastVisitedAt string  `json:"lastVisitedAt"`
}

// ProfileVisitorList wraps visitor rows for social API.
// Inbound「谁看过我」：非会员仅前 3 条，其余计入 hiddenMore（与 /vip/visitors 同口径）.
// ProfileVisitorList 结构体：ProfileVisitor列出。
type ProfileVisitorList struct {
	Items      []ProfileVisitorItem `json:"items"`
	HiddenMore int                  `json:"hiddenMore"`
	FullAccess bool                 `json:"fullAccess"`
}

// ListVisitors：列出Visitors。
func (s *Service) ListVisitors(ctx context.Context, userID int64, direction string, limit int) (ProfileVisitorList, error) {
	dir := strings.ToLower(strings.TrimSpace(direction))
	var items []ProfileVisitorItem
	var err error
	switch dir {
	case "outbound", "i_saw", "out":
		items, err = s.store.listOutboundVisits(ctx, userID, limit)
		if err != nil {
			return ProfileVisitorList{}, err
		}
		if items == nil {
			items = []ProfileVisitorItem{}
		}
		return ProfileVisitorList{Items: items, FullAccess: true}, nil
	default:
		items, err = s.store.listInboundVisitors(ctx, userID, limit)
	}
	if err != nil {
		return ProfileVisitorList{}, err
	}
	if items == nil {
		items = []ProfileVisitorItem{}
	}
	active, aerr := vip.MemberActive(ctx, s.db, userID)
	if aerr != nil {
		return ProfileVisitorList{}, aerr
	}
	if active {
		return ProfileVisitorList{Items: items, FullAccess: true}, nil
	}
	const freeN = 3
	hidden := 0
	if len(items) > freeN {
		hidden = len(items) - freeN
		items = items[:freeN]
	}
	return ProfileVisitorList{Items: items, HiddenMore: hidden, FullAccess: false}, nil
}

// ResolvePublicID：ResolvePublicID（见实现）。
func (s *Service) ResolvePublicID(ctx context.Context, publicID string) (int64, error) {
	if publicID == "" {
		return 0, errInvalidID
	}
	row, err := s.store.userByPublicID(ctx, publicID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, errNotFound
	}
	if err != nil {
		return 0, err
	}
	return row.ID, nil
}

// currentUser：current用户。
func (s *Service) currentUser(ctx context.Context, id int64) (*legacy.User, error) {
	row, err := s.store.user(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errUserMissing
	}
	if err != nil {
		return nil, err
	}
	if row.Status != "ACTIVE" {
		return nil, errDisabled
	}
	return row, nil
}

// view：view（见实现）。
func (s *Service) view(ctx context.Context, row *legacy.User) (Profile, error) {
	var avatarID, avatarURL *string
	if row.AvatarID != nil {
		id := idString(*row.AvatarID)
		avatarID = &id
		avatar, err := s.store.activeAvatar(ctx, *row.AvatarID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return Profile{}, err
		}
		if err == nil {
			avatarURL = resolveAvatarURL(avatar.Path)
		}
	}
	// 用户上传头像覆盖平台预设（ugb_user_avatar）。
	if media, err := s.store.avatarMedia(ctx, row.ID); err != nil {
		return Profile{}, err
	} else if media != nil {
		if u := strings.TrimSpace(media.PublicURL); u != "" {
			avatarURL = strPtr(u)
		} else {
			avatarURL = strPtr(upload.PublicURL(media.Path))
		}
	}
	// 主页大背景：独立字段，未上传时客户端用默认图，绝不回落头像。
	var backgroundURL *string
	if media, err := s.store.backgroundMedia(ctx, row.ID); err != nil {
		return Profile{}, err
	} else if media != nil {
		backgroundURL = strPtr(upload.PublicURL(media.Path))
	}
	// Go 侧扩展资料（生日/声线/交友卡片标签）。
	var birthday *string
	var voiceType *string
	personaTags := []string{}
	if ext, err := s.store.profileExt(ctx, row.ID); err != nil {
		return Profile{}, err
	} else if ext != nil {
		if ext.Birthday != nil {
			formatted := ext.Birthday.Format("2006-01-02")
			birthday = &formatted
		}
		voiceType = ext.VoiceType
		if ext.PersonaJSON != nil {
			personaTags = parseList(*ext.PersonaJSON)
		}
	}
	vipActive, vipTier, _ := vip.ActiveTier(ctx, s.db, row.ID)
	if vipTier == "" {
		vipTier = "NONE"
	}
	return Profile{
		ID: idString(row.ID), PublicID: row.PublicID, Nickname: row.Nickname,
		AvatarID: avatarID, AvatarURL: avatarURL, BackgroundURL: backgroundURL,
		Bio: row.Bio, City: row.City, Region: row.Region,
		Gender: row.Gender, BirthYear: row.BirthYear, Birthday: birthday, VoiceType: voiceType, PersonaTags: personaTags,
		Interests: parseList(row.InterestsJSON), Purposes: parseList(row.PurposesJSON),
		NearbyVisible: row.NearbyVisible, StrangerGreetingEnabled: row.StrangerGreetingEnabled,
		OnboardingCompleted: row.OnboardingCompleted,
		Online: vip.AppearsOnline(
			ctx, s.db, row.ID,
			s.rawOnline(ctx, row.ID, row.LastActiveAt),
		),
		Verified: row.RealNameEncrypted != nil && *row.RealNameEncrypted != "" && row.IDCardEncrypted != nil && *row.IDCardEncrypted != "",
		IsNewbie: isNewbieSince(row.CreatedAt, s.now()),
		VipActive: vipActive, VipTier: vipTier,
	}, nil
}

// isNewbieSince：注册未满三个月视为萌新。
// isNewbieSince：isNewbieSince（见实现）。
func isNewbieSince(createdAt, now time.Time) bool {
	if createdAt.IsZero() {
		return false
	}
	return createdAt.After(now.AddDate(0, -3, 0))
}

// strPtr：strPtr（见实现）。
func strPtr(s string) *string { return &s }

// parseList：解析列出。
func parseList(raw string) []string {
	var values []string
	if json.Unmarshal([]byte(raw), &values) != nil || values == nil {
		return []string{}
	}
	return values
}

// resolveProfileAvatarURL：resolveProfileAvatarURL：resolve/Profile/头像/URL。
func resolveProfileAvatarURL(path string) *string {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if presetFilename.MatchString(path) {
		return resolveAvatarURL(path)
	}
	// 上传媒体：dated 相对路径或历史裸哈希文件名，一律走 media 公共 URL。
	u := upload.PublicURL(path)
	return &u
}

// resolveAvatarURL：resolve头像URL。
func resolveAvatarURL(path string) *string {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if presetFilename.MatchString(path) {
		value := "/api/users/media/platform-avatars/" + path
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			// Keep path prefix (e.g. https://host/ugb-api); do not strip to origin-only.
			value = base + value
		}
		return &value
	}
	if managedFilename.MatchString(path) || strings.Contains(path, "/") {
		u := upload.PublicURL(path)
		return &u
	}
	return nil
}

// parseOrigin：解析Origin。
func parseOrigin(raw string) (string, error) {
	// url.Parse accepts many relative forms; Nest's new URL() only accepts an absolute URL.
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return "", fmt.Errorf("not absolute")
	}
	parts := strings.SplitN(raw, "/", 4)
	if len(parts) < 3 || parts[2] == "" {
		return "", fmt.Errorf("missing host")
	}
	return parts[0] + "//" + parts[2], nil
}

// idString：idString（见实现）。
func idString(id int64) string { return strconv.FormatInt(id, 10) }
// maskPhone：maskPhone（见实现）。
func maskPhone(phone string) string {
	if len(phone) == 11 {
		return phone[:3] + "****" + phone[7:]
	}
	return phone
}
// nullableString：nullableString（见实现）。
func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
// nullableInt：nullableInt（见实现）。
func nullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

// ensureOnboardingCompletable：确保OnboardingCompletable。
func (s *Service) ensureOnboardingCompletable(ctx context.Context, current *legacy.User, input updateInput) error {
	nick := strings.TrimSpace(current.Nickname)
	if input.Nickname != nil {
		nick = strings.TrimSpace(*input.Nickname)
	}
	if nick == "" {
		return errProfileInvalid
	}

	city := ""
	if current.City != nil {
		city = geo.SanitizeTrendCity(*current.City)
	}
	if input.City != nil {
		if *input.City == nil {
			city = ""
		} else {
			city = geo.SanitizeTrendCity(**input.City)
		}
	}
	if city == "" {
		return errProfileInvalid
	}

	gender := ""
	if current.Gender != nil {
		gender = strings.TrimSpace(*current.Gender)
	}
	if input.Gender != nil {
		if *input.Gender == nil {
			gender = ""
		} else {
			gender = strings.TrimSpace(**input.Gender)
		}
	}
	// 引导页只允许男/女；「其他/保密」不能用来完成首次资料。
	if gender != "男" && gender != "女" {
		return errProfileInvalid
	}

	hasBirthday := false
	if input.Birthday != nil && *input.Birthday != nil && strings.TrimSpace(**input.Birthday) != "" {
		hasBirthday = true
	}
	if !hasBirthday && input.BirthYear != nil && *input.BirthYear != nil {
		hasBirthday = true
	}
	if !hasBirthday && current.BirthYear != nil {
		hasBirthday = true
	}
	if !hasBirthday {
		if ext, err := s.store.profileExt(ctx, current.ID); err != nil {
			return err
		} else if ext != nil && ext.Birthday != nil {
			hasBirthday = true
		}
	}
	if !hasBirthday {
		return errProfileInvalid
	}

	hasAvatar := false
	if input.AvatarMediaID != nil {
		hasAvatar = true
	}
	if !hasAvatar && input.AvatarID != nil && *input.AvatarID != nil {
		hasAvatar = true
	}
	// 显式清空头像不可完成引导
	if input.AvatarID != nil && *input.AvatarID == nil && input.AvatarMediaID == nil {
		hasAvatar = false
	} else if !hasAvatar && current.AvatarID != nil {
		hasAvatar = true
	}
	if !hasAvatar {
		media, err := s.store.avatarMedia(ctx, current.ID)
		if err != nil {
			return err
		}
		if media != nil {
			hasAvatar = true
		}
	}
	if !hasAvatar {
		return errProfileInvalid
	}
	return nil
}
