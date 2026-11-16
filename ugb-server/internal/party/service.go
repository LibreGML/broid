package party

import (
	"context"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/upload"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/party/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/service.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 AddFavorite Categories IsFavorite New RemoveFavorite Rooms Service /api/users/media/platform-avatars/
// API: /api/users/media/platform-avatars/
// ERR: （本文件无直接 response.Error/Failure 码）
// categoryStat 结构体：categoryStat（见实现）。
type categoryStat struct {
	Category          string `gorm:"column:category"`
	OpenRoomCount     int    `gorm:"column:openRoomCount"`
	ActiveMemberCount int    `gorm:"column:activeMemberCount"`
}

// roomRow 结构体：房间Row。
type roomRow struct {
	legacy.PartyRoom
	OwnerID               int64   `gorm:"column:ownerId"`
	OwnerNickname         string  `gorm:"column:ownerNickname"`
	OwnerAvatarID         *int64  `gorm:"column:ownerAvatarId"`
	OwnerAvatarPath       *string `gorm:"column:ownerAvatarPath"`
	OwnerAvatarUploadPath *string `gorm:"column:ownerAvatarUploadPath"`
	ListenerCount         int     `gorm:"column:listenerCount"`
}

// previewRow 结构体：previewRow（见实现）。
type previewRow struct {
	RoomID           int64   `gorm:"column:roomId"`
	UserID           int64   `gorm:"column:userId"`
	Nickname         string  `gorm:"column:nickname"`
	AvatarID         *int64  `gorm:"column:avatarId"`
	AvatarPath       *string `gorm:"column:avatarPath"`
	AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
}

// store 接口：store（见实现）（≈ Java interface）。
type store interface {
	categories(context.Context) ([]legacy.PartyCategory, error)
	categoryStats(context.Context) ([]categoryStat, error)
	rooms(context.Context, ListQuery) ([]roomRow, int64, error)
	previews(context.Context, []int64) ([]previewRow, error)
	addFavorite(ctx context.Context, userID, roomID int64) error
	removeFavorite(ctx context.Context, userID, roomID int64) error
	isFavorite(ctx context.Context, userID, roomID int64) (bool, error)
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// categories：categories（见实现）。
func (s gormStore) categories(ctx context.Context) ([]legacy.PartyCategory, error) {
	var rows []legacy.PartyCategory
	err := s.db.WithContext(ctx).Where("enabled = ?", true).Order("sortOrder ASC").Order("id ASC").Find(&rows).Error
	return rows, err
}

// categoryStats：categoryStats（见实现）。
func (s gormStore) categoryStats(ctx context.Context) ([]categoryStat, error) {
	var rows []categoryStat
	err := s.db.WithContext(ctx).Table("PartyRoom AS r").
		Select(`r.category AS category, COUNT(DISTINCT r.id) AS openRoomCount,
			COUNT(pm.id) AS activeMemberCount`).
		Joins("LEFT JOIN PartyMember AS pm ON pm.roomId = r.id AND pm.status = ?", "ACTIVE").
		Where("r.status = ?", "OPEN").Group("r.category").Scan(&rows).Error
	return rows, err
}

// rooms：rooms（见实现）。
func (s gormStore) rooms(ctx context.Context, query ListQuery) ([]roomRow, int64, error) {
	applyFilters := func(db *gorm.DB) *gorm.DB {
		db = db.Where("r.status = ?", "OPEN")
		db = db.Where("(r.visibility <> ? OR r.ownerUserId = ? OR EXISTS (SELECT 1 FROM PartyMember viewer WHERE viewer.roomId = r.id AND viewer.userId = ? AND viewer.status = ?))", "PRIVATE", query.ViewerUser, query.ViewerUser, "ACTIVE")
		if query.FavoriteUser > 0 {
			db = db.Joins("JOIN ugb_room_favorite AS fav ON fav.room_id = r.id AND fav.user_id = ?", query.FavoriteUser)
		}
		if query.Category != "" {
			db = db.Where("r.category = ?", query.Category)
		}
		if query.Keyword != "" {
			keyword := "%" + escapeLike(query.Keyword) + "%"
			db = db.Where(
				"(r.title LIKE ? OR r.announcement LIKE ? OR owner.nickname LIKE ? OR CAST(r.id AS CHAR) LIKE ?)",
				keyword, keyword, keyword, keyword,
			)
		}
		return db
	}

	base := func() *gorm.DB {
		return s.db.WithContext(ctx).Table("PartyRoom AS r").
			Joins("JOIN User AS owner ON owner.id = r.ownerUserId").
			Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = owner.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
			Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = owner.id").
			Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL")
	}
	var total int64
	if err := applyFilters(base()).Distinct("r.id").Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []roomRow
	err := applyFilters(base()).Select(`r.id, r.ownerUserId, r.conversationId, r.title, r.category,
		r.coverUrl, r.announcement, r.status, r.visibility, r.capacity, r.seatCount, r.rtcRoomKey,
		r.createdAt, r.updatedAt, r.closedAt, r.revision,
		owner.id AS ownerId, owner.nickname AS ownerNickname, owner.avatarId AS ownerAvatarId,
		avatar.path AS ownerAvatarPath, media.path AS ownerAvatarUploadPath,
		(SELECT COUNT(*) FROM PartyMember activeMember WHERE activeMember.roomId = r.id AND activeMember.status = 'ACTIVE') AS listenerCount`).
		Order("r.createdAt DESC").Order("r.id DESC").
		Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Scan(&rows).Error
	return rows, total, err
}

// previews：previews（见实现）。
func (s gormStore) previews(ctx context.Context, roomIDs []int64) ([]previewRow, error) {
	if len(roomIDs) == 0 {
		return nil, nil
	}
	var rows []previewRow
	err := s.db.WithContext(ctx).Table("PartyMember AS pm").
		Select(`pm.roomId AS roomId, pm.userId AS userId, u.nickname AS nickname,
			u.avatarId AS avatarId, avatar.path AS avatarPath, media.path AS avatarUploadPath`).
		Joins("JOIN User AS u ON u.id = pm.userId").
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("pm.roomId IN ? AND pm.status = ?", roomIDs, "ACTIVE").
		Order("pm.roomId ASC").Order("pm.id ASC").
		Scan(&rows).Error
	return rows, err
}

// addFavorite：添加Favorite。
func (s gormStore) addFavorite(ctx context.Context, userID, roomID int64) error {
	return s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		tx := gormMembershipTx{db: db}
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		if err := requireRoomRead(ctx, tx, room, []int64{userID}); err != nil {
			return err
		}
		if room.Status != "OPEN" {
			return errRoomNotOpen
		}
		return db.Exec(`INSERT IGNORE INTO ugb_room_favorite (user_id, room_id) VALUES (?, ?)`, userID, roomID).Error
	})
}

// removeFavorite：移除Favorite。
func (s gormStore) removeFavorite(ctx context.Context, userID, roomID int64) error {
	return s.db.WithContext(ctx).Exec(
		`DELETE FROM ugb_room_favorite WHERE user_id = ? AND room_id = ?`,
		userID, roomID,
	).Error
}

// isFavorite：isFavorite（见实现）。
func (s gormStore) isFavorite(ctx context.Context, userID, roomID int64) (bool, error) {
	var n int64
	err := s.db.WithContext(ctx).Raw(
		`SELECT COUNT(1) FROM ugb_room_favorite WHERE user_id = ? AND room_id = ?`,
		userID, roomID,
	).Scan(&n).Error
	return n > 0, err
}

// AddFavorite：添加Favorite。
func (s *Service) AddFavorite(ctx context.Context, userID, roomID int64) error {
	return s.store.addFavorite(ctx, userID, roomID)
}

// RemoveFavorite：移除Favorite。
func (s *Service) RemoveFavorite(ctx context.Context, userID, roomID int64) error {
	return s.store.removeFavorite(ctx, userID, roomID)
}

// IsFavorite：IsFavorite（见实现）。
func (s *Service) IsFavorite(ctx context.Context, userID, roomID int64) (bool, error) {
	return s.store.isFavorite(ctx, userID, roomID)
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store      store
	membership membershipStore
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service {
	return &Service{store: gormStore{db: db}, membership: gormMembershipStore{db: db}}
}

// Categories：Categories（见实现）。
func (s *Service) Categories(ctx context.Context) (CategoryList, error) {
	categories, err := s.store.categories(ctx)
	if err != nil {
		return CategoryList{}, err
	}
	stats, err := s.store.categoryStats(ctx)
	if err != nil {
		return CategoryList{}, err
	}
	statsByCategory := make(map[string]categoryStat, len(stats))
	totals := CategoryTotals{}
	for _, stat := range stats {
		statsByCategory[stat.Category] = stat
		totals.OpenRoomCount += stat.OpenRoomCount
		totals.ActiveMemberCount += stat.ActiveMemberCount
	}
	items := make([]Category, 0, len(categories))
	var latest time.Time
	for _, row := range categories {
		stat := statsByCategory[row.ID]
		items = append(items, Category{
			ID: row.ID, Label: row.Label, Visual: row.Visual, Tone: row.Tone,
			SortOrder: row.SortOrder, Enabled: row.Enabled, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
			OpenRoomCount: stat.OpenRoomCount, ActiveMemberCount: stat.ActiveMemberCount,
		})
		if row.UpdatedAt.After(latest) {
			latest = row.UpdatedAt
		}
	}
	var version *string
	if !latest.IsZero() {
		value := latest.UTC().Format("2006-01-02T15:04:05.000Z")
		version = &value
	}
	return CategoryList{Items: items, Totals: totals, Version: version}, nil
}

// Rooms：Rooms（见实现）。
func (s *Service) Rooms(ctx context.Context, query ListQuery) (RoomList, error) {
	query.Keyword = strings.TrimSpace(query.Keyword)
	rows, total, err := s.store.rooms(ctx, query)
	if err != nil {
		return RoomList{}, err
	}
	roomIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		roomIDs = append(roomIDs, row.ID)
	}
	previewRows, err := s.store.previews(ctx, roomIDs)
	if err != nil {
		return RoomList{}, err
	}
	previews := make(map[int64][]PreviewUser, len(rows))
	for _, row := range previewRows {
		if len(previews[row.RoomID]) >= 5 {
			continue
		}
		previews[row.RoomID] = append(previews[row.RoomID], previewUser(row.UserID, row.Nickname, row.AvatarID, row.AvatarPath, row.AvatarUploadPath))
	}
	items := make([]Room, 0, len(rows))
	for _, row := range rows {
		members := previews[row.ID]
		if members == nil {
			members = []PreviewUser{}
		}
		items = append(items, presentRoom(row, members))
	}
	return RoomList{
		Items: items, Total: total, Page: query.Page, PageSize: query.PageSize,
		NextCursor: nil, HasMore: int64(query.Page*query.PageSize) < total,
	}, nil
}

// presentRoom：present房间。
func presentRoom(row roomRow, members []PreviewUser) Room {
	owner := previewUser(row.OwnerID, row.OwnerNickname, row.OwnerAvatarID, row.OwnerAvatarPath, row.OwnerAvatarUploadPath)
	if len(members) == 0 {
		members = []PreviewUser{owner}
	} else {
		hasOwner := false
		for _, m := range members {
			if m.ID == owner.ID {
				hasOwner = true
				break
			}
		}
		if !hasOwner {
			members = append([]PreviewUser{owner}, members...)
			if len(members) > 5 {
				members = members[:5]
			}
		}
	}
	return Room{
		ID: idString(row.ID), OwnerUserID: idString(row.OwnerUserID), ConversationID: optionalID(row.ConversationID),
		Title: row.Title, Category: row.Category, CoverURL: safeMediaURL(row.CoverURL), Announcement: row.Announcement,
		Status: row.Status, Visibility: row.Visibility, Capacity: row.Capacity, SeatCount: row.SeatCount,
		RTCRoomKey: row.RTCRoomKey, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ClosedAt: row.ClosedAt,
		Revision: row.Revision, Owner: owner,
		ListenerCount: row.ListenerCount, PreviewMembers: members,
	}
}

// previewUser：preview用户。
func previewUser(id int64, nickname string, avatarID *int64, platformPath, uploadPath *string) PreviewUser {
	return PreviewUser{
		ID: idString(id), Nickname: nickname, AvatarID: optionalID(avatarID),
		AvatarURL: resolvePartyAvatarURL(platformPath, uploadPath),
	}
}

// resolvePartyAvatarURL mirrors /me：上传头像覆盖平台预设，语聊房与资料一致。
func resolvePartyAvatarURL(platformPath, uploadPath *string) *string {
	if uploadPath != nil {
		if p := strings.TrimSpace(*uploadPath); p != "" {
			u := upload.PublicURL(p)
			return safeMediaURL(&u)
		}
	}
	return avatarURL(platformPath)
}

// avatarURL：头像URL。
func avatarURL(path *string) *string {
	if path == nil || *path == "" {
		return nil
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
	value := "/api/users/media/platform-avatars/" + *path
	if base != "" {
		value = base + value
	}
	return safeMediaURL(&value)
}

// safeMediaURL：safe媒体URL。
func safeMediaURL(raw *string) *string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	value := strings.TrimSpace(*raw)
	parsed, err := url.Parse(value)
	if err == nil {
		host := strings.ToLower(parsed.Hostname())
		if host == "wemogu.net" || strings.HasSuffix(host, ".wemogu.net") {
			return nil
		}
	}
	return &value
}

// escapeLike：escape点赞。
func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

// optionalID：optionalID（见实现）。
func optionalID(id *int64) *string {
	if id == nil {
		return nil
	}
	value := idString(*id)
	return &value
}

// idString：idString（见实现）。
func idString(id int64) string { return strconv.FormatInt(id, 10) }
