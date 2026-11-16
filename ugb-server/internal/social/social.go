// Package social — 社交展示与角标。
//
// 【Java对照】Social 查询服务。
// 【路由】/api/ugb/social
// 【入口】social.go
// 【表】ugb 社交角标/已读相关
// 【排查】角标不准：读游标 SocialReadCursor / ProfileVisit。
package social

import (
	"context"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/social/social.go — 本文件职责：社交（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/social/social.go
// 搜: 社交 角标 AreFriends Error FriendItem Friends FriendsList GetRemark ListFriends ListRemarks New NewService Register Relation /api/ugb/social /api/users/media/platform-avatars/ AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_F...
// API: /api/ugb/social /api/users/media/platform-avatars/
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
var (
	socialPresetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	socialManagedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	UpsertRemark(ctx context.Context, ownerID, peerID int64, remark string) error
	ListRemarks(ctx context.Context, ownerID int64) ([]ugb.UserRemark, error)
	GetRemark(ctx context.Context, ownerID, peerID int64) (string, error)
	ListFriends(ctx context.Context, userID int64) ([]friendRow, error)
	Relation(ctx context.Context, viewerID, peerID int64) (following, follower bool, friendsSince *time.Time, err error)
	AreFriends(ctx context.Context, a, b int64) (bool, error)
}

// friendRow 结构体：friendRow（见实现）。
type friendRow struct {
	ID           int64     `gorm:"column:id"`
	Nickname     string    `gorm:"column:nickname"`
	AvatarURL    *string   `gorm:"column:avatarUrl"`
	Bio          *string   `gorm:"column:bio"`
	FriendsSince time.Time `gorm:"column:friendsSince"`
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// UpsertRemark：UpsertRemark（见实现）。
func (s gormStore) UpsertRemark(ctx context.Context, ownerID, peerID int64, remark string) error {
	return s.db.WithContext(ctx).Exec(
		`INSERT INTO ugb_user_remark (owner_user_id, peer_user_id, remark, updated_at)
		 VALUES (?, ?, ?, NOW(3))
		 ON DUPLICATE KEY UPDATE remark = VALUES(remark), updated_at = NOW(3)`,
		ownerID, peerID, remark,
	).Error
}

// ListRemarks：列出Remarks。
func (s gormStore) ListRemarks(ctx context.Context, ownerID int64) ([]ugb.UserRemark, error) {
	var rows []ugb.UserRemark
	err := s.db.WithContext(ctx).Where("owner_user_id = ?", ownerID).Find(&rows).Error
	return rows, err
}

// GetRemark：获取Remark。
func (s gormStore) GetRemark(ctx context.Context, ownerID, peerID int64) (string, error) {
	var row ugb.UserRemark
	err := s.db.WithContext(ctx).Where("owner_user_id = ? AND peer_user_id = ?", ownerID, peerID).Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Remark, nil
}

// ListFriends：列出Friends。
func (s gormStore) ListFriends(ctx context.Context, userID int64) ([]friendRow, error) {
	// 好友 = 双向关注；成为好友时间取两条边较晚的那次（互相关注完成时刻）。
	var rows []friendRow
	err := s.db.WithContext(ctx).Raw(`
		SELECT u.id, u.nickname,
			COALESCE(NULLIF(TRIM(media.path), ''), avatar.path) AS avatarUrl, u.bio,
			GREATEST(f1.createdAt, f2.createdAt) AS friendsSince
		FROM Follow f1
		INNER JOIN Follow f2
			ON f2.followerId = f1.followingId AND f2.followingId = f1.followerId
		INNER JOIN User u ON u.id = f1.followingId
		LEFT JOIN PlatformAvatar avatar
			ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
		WHERE f1.followerId = ?
		ORDER BY friendsSince DESC
		LIMIT 500`, userID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for i := range rows {
		resolved := resolveSocialAvatar(derefStr(rows[i].AvatarURL))
		if resolved == "" {
			rows[i].AvatarURL = nil
		} else {
			rows[i].AvatarURL = &resolved
		}
	}
	return rows, nil
}

// Relation：Relation（见实现）。
func (s gormStore) Relation(ctx context.Context, viewerID, peerID int64) (bool, bool, *time.Time, error) {
	var following, follower int64
	if err := s.db.WithContext(ctx).Table("Follow").
		Where("followerId = ? AND followingId = ?", viewerID, peerID).Count(&following).Error; err != nil {
		return false, false, nil, err
	}
	if err := s.db.WithContext(ctx).Table("Follow").
		Where("followerId = ? AND followingId = ?", peerID, viewerID).Count(&follower).Error; err != nil {
		return false, false, nil, err
	}
	if following == 0 || follower == 0 {
		return following > 0, follower > 0, nil, nil
	}
	var since time.Time
	err := s.db.WithContext(ctx).Raw(`
		SELECT GREATEST(f1.createdAt, f2.createdAt) AS friendsSince
		FROM Follow f1
		INNER JOIN Follow f2
			ON f2.followerId = f1.followingId AND f2.followingId = f1.followerId
		WHERE f1.followerId = ? AND f1.followingId = ?
		LIMIT 1`, viewerID, peerID).Scan(&since).Error
	if err != nil {
		return true, true, nil, err
	}
	return true, true, &since, nil
}

// AreFriends：AreFriends（见实现）。
func (s gormStore) AreFriends(ctx context.Context, a, b int64) (bool, error) {
	if a <= 0 || b <= 0 || a == b {
		return false, nil
	}
	var n int64
	err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(1) FROM Follow f1
		INNER JOIN Follow f2
			ON f2.followerId = f1.followingId AND f2.followingId = f1.followerId
		WHERE f1.followerId = ? AND f1.followingId = ?`, a, b).Scan(&n).Error
	return n > 0, err
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ store Store }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// RemarkItem 结构体：Remark道具。
type RemarkItem struct {
	PeerUserID string `json:"peerUserId"`
	Remark     string `json:"remark"`
}

// SetRemark：设置Remark。
func (s *Service) SetRemark(ctx context.Context, ownerID, peerID int64, remark string) error {
	if peerID <= 0 || peerID == ownerID {
		return &Error{http.StatusBadRequest, "VALIDATION_FAILED", "对象不合法"}
	}
	remark = strings.TrimSpace(remark)
	if utf8.RuneCountInString(remark) > 24 {
		return &Error{http.StatusBadRequest, "VALIDATION_FAILED", "备注最多24字"}
	}
	return s.store.UpsertRemark(ctx, ownerID, peerID, remark)
}

// Remarks：Remarks（见实现）。
func (s *Service) Remarks(ctx context.Context, ownerID int64) ([]RemarkItem, error) {
	rows, err := s.store.ListRemarks(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	out := make([]RemarkItem, 0, len(rows))
	for _, r := range rows {
		if strings.TrimSpace(r.Remark) == "" {
			continue
		}
		out = append(out, RemarkItem{
			PeerUserID: strconv.FormatInt(r.PeerUserID, 10),
			Remark:     r.Remark,
		})
	}
	return out, nil
}

// FriendItem is one mutual-follow peer (消息 Tab「好友」).
// FriendItem 结构体：Friend道具。
type FriendItem struct {
	ID           string  `json:"id"`
	Nickname     string  `json:"nickname"`
	AvatarURL    *string `json:"avatarUrl"`
	Bio          *string `json:"bio"`
	FriendsSince string  `json:"friendsSince"`
	IsFriend     bool    `json:"isFriend"`
}

// FriendsList 结构体：Friends列出。
type FriendsList struct {
	Items []FriendItem `json:"items"`
	Total int          `json:"total"`
}

// RelationView 结构体：RelationView（见实现）。
type RelationView struct {
	UserID       string  `json:"userId"`
	IsFollowing  bool    `json:"isFollowing"`
	IsFollower   bool    `json:"isFollower"`
	IsFriend     bool    `json:"isFriend"`
	FriendsSince *string `json:"friendsSince,omitempty"`
}

// Friends：Friends（见实现）。
func (s *Service) Friends(ctx context.Context, userID int64) (FriendsList, error) {
	rows, err := s.store.ListFriends(ctx, userID)
	if err != nil {
		return FriendsList{}, err
	}
	items := make([]FriendItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, FriendItem{
			ID:           strconv.FormatInt(r.ID, 10),
			Nickname:     r.Nickname,
			AvatarURL:    r.AvatarURL,
			Bio:          r.Bio,
			FriendsSince: r.FriendsSince.UTC().Format(time.RFC3339),
			IsFriend:     true,
		})
	}
	return FriendsList{Items: items, Total: len(items)}, nil
}

// Relation：Relation（见实现）。
func (s *Service) Relation(ctx context.Context, viewerID, peerID int64) (RelationView, error) {
	if peerID <= 0 || peerID == viewerID {
		return RelationView{}, &Error{http.StatusBadRequest, "VALIDATION_FAILED", "用户不合法"}
	}
	following, follower, since, err := s.store.Relation(ctx, viewerID, peerID)
	if err != nil {
		return RelationView{}, err
	}
	view := RelationView{
		UserID:      strconv.FormatInt(peerID, 10),
		IsFollowing: following,
		IsFollower:  follower,
		IsFriend:    following && follower,
	}
	if since != nil {
		v := since.UTC().Format(time.RFC3339)
		view.FriendsSince = &v
	}
	return view, nil
}

// AreFriends：AreFriends（见实现）。
func (s *Service) AreFriends(ctx context.Context, a, b int64) (bool, error) {
	return s.store.AreFriends(ctx, a, b)
}

// derefStr：derefStr（见实现）。
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// resolveSocialAvatar：resolve社交头像。
func resolveSocialAvatar(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "/api/") {
		return path
	}
	if socialPresetFilename.MatchString(path) {
		value := "/api/users/media/platform-avatars/" + path
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			return base + value
		}
		return value
	}
	// avatar/yyyy/mm/hash.jpg 或历史裸哈希文件名
	if socialManagedFilename.MatchString(path) || strings.Contains(path, "/") {
		return upload.PublicURL(path)
	}
	return path
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/social、/api/users/media/platform-avatars/。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	g := router.Group("/api/ugb/social")
	g.Use(authMiddleware)
	g.GET("/remarks", h.listRemarks)
	g.PUT("/remarks/:peerId", h.putRemark)
	g.GET("/friends", h.listFriends)
	g.GET("/relation/:userId", h.relation)
}

// uid：uid（见实现）。
func (h handler) uid(c *gin.Context) (int64, bool) {
	id, ok := h.currentUser(c)
	if !ok || id <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return 0, false
	}
	return id, true
}

// listRemarks：列出Remarks。
func (h handler) listRemarks(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	items, err := h.service.Remarks(c.Request.Context(), uid)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// putRemark：写入Remark。
func (h handler) putRemark(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	peerID, err := strconv.ParseInt(c.Param("peerId"), 10, 64)
	if err != nil || peerID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "用户不存在")
		return
	}
	var body struct {
		Remark string `json:"remark"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	if err := h.service.SetRemark(c.Request.Context(), uid, peerID, body.Remark); err != nil {
		if e, ok := err.(*Error); ok {
			response.Error(c, e.Status, e.Code, e.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"ok": true})
}

// listFriends：列出Friends。
func (h handler) listFriends(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	list, err := h.service.Friends(c.Request.Context(), uid)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, list)
}

// relation：relation（见实现）。
func (h handler) relation(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	peerID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil || peerID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "用户不存在")
		return
	}
	view, err := h.service.Relation(c.Request.Context(), uid, peerID)
	if err != nil {
		if e, ok := err.(*Error); ok {
			response.Error(c, e.Status, e.Code, e.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, view)
}
