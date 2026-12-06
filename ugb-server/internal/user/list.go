package user

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yougeban/ugb-server/internal/upload"
	"github.com/yougeban/ugb-server/internal/vip"
	"github.com/yougeban/ugb-server/internal/zodiac"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/user/list.go — 本文件职责：列出（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/user/list.go
// 搜: 资料 主页 形象照 拉黑 PublicProfile updateInput DiscoverUser ListUsers ListUsersQuery UserList
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// ListUsersQuery filters the交友页全量用户列表。
// ListUsersQuery 结构体：列出用户Query。
type ListUsersQuery struct {
	Keyword   string
	Gender    string
	City      string
	Interest  string
	Zodiac    string
	VoiceType string
	MinAge    int
	MaxAge    int
	Page      int
	PageSize  int
	Sort      string // ACTIVE | NEWEST
}

// DiscoverUser is one card on the交友用户列表。
// DiscoverUser 结构体：Discover用户。
type DiscoverUser struct {
	ID        string   `json:"id"`
	PublicID  *string  `json:"publicId"`
	Nickname  string   `json:"nickname"`
	AvatarURL *string  `json:"avatarUrl"`
	Bio       *string  `json:"bio"`
	City      *string  `json:"city"`
	Gender    *string  `json:"gender"`
	Age       *int     `json:"age"`
	Zodiac    string   `json:"zodiac,omitempty"`
	Interests []string `json:"interests"`
	Online    bool     `json:"online"`
	Following bool     `json:"isFollowing"`
}

// UserList 结构体：用户列出。
type UserList struct {
	Items    []DiscoverUser `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Total    int64          `json:"total"`
	HasMore  bool           `json:"hasMore"`
}

// discoverRow 结构体：discoverRow（见实现）。
type discoverRow struct {
	ID                 int64      `gorm:"column:id"`
	PublicID           *string    `gorm:"column:publicId"`
	Nickname           string     `gorm:"column:nickname"`
	Bio                *string    `gorm:"column:bio"`
	City               *string    `gorm:"column:city"`
	Gender             *string    `gorm:"column:gender"`
	BirthYear          *int       `gorm:"column:birthYear"`
	Birthday           *time.Time `gorm:"column:birthday"`
	InterestsJSON      string     `gorm:"column:interestsJson"`
	LastActiveAt       *time.Time `gorm:"column:lastActiveAt"`
	PlatformAvatarPath *string    `gorm:"column:platformAvatarPath"`
	UploadAvatarPath   *string    `gorm:"column:uploadAvatarPath"`
}

// ListUsers：列出用户。
func (s *Service) ListUsers(ctx context.Context, viewerID int64, query ListUsersQuery) (UserList, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 50 {
		query.PageSize = 20
	}
	sort := strings.ToUpper(strings.TrimSpace(query.Sort))
	if sort != "NEWEST" {
		sort = "ACTIVE"
	}
	gs, ok := s.store.(gormStore)
	if !ok {
		return UserList{Items: []DiscoverUser{}, Page: query.Page, PageSize: query.PageSize}, nil
	}
	blocked, err := gs.blockedPeerIDs(ctx, viewerID)
	if err != nil {
		return UserList{}, err
	}
	exclude := append([]int64{viewerID}, blocked...)
	year := s.now().Year()

	apply := func(db *gorm.DB) *gorm.DB {
		db = db.Where("u.status = ?", "ACTIVE").Where("u.id NOT IN ?", exclude)
		if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
			if utf8.RuneCountInString(keyword) > 40 {
				keyword = string([]rune(keyword)[:40])
			}
			like := "%" + escapeLike(keyword) + "%"
			cond := gs.db.Where("u.nickname LIKE ?", like).Or("u.publicId LIKE ?", like)
			if id, err := strconv.ParseInt(keyword, 10, 64); err == nil && id > 0 {
				cond = cond.Or("u.id = ?", id)
			}
			db = db.Where(cond)
		}
		if gender := strings.TrimSpace(query.Gender); gender != "" {
			db = db.Where("u.gender = ?", gender)
		}
		if city := strings.TrimSpace(query.City); city != "" {
			if utf8.RuneCountInString(city) > 32 {
				city = string([]rune(city)[:32])
			}
			// Accept both "上海" and "上海市" / region variants.
			base := strings.TrimSuffix(strings.TrimSuffix(city, "市"), "特别行政区")
			db = db.Where(
				"(u.city = ? OR u.city = ? OR u.city = ? OR u.region = ? OR u.region = ?)",
				city, base, base+"市", city, base,
			)
		}
		if interest := strings.TrimSpace(query.Interest); interest != "" {
			if utf8.RuneCountInString(interest) > 50 {
				interest = string([]rune(interest)[:50])
			}
			db = db.Where("u.interestsJson LIKE ?", "%"+escapeLike(interest)+"%")
		}
		if query.MinAge > 0 {
			db = db.Where("u.birthYear IS NOT NULL AND u.birthYear <= ?", year-query.MinAge)
		}
		if query.MaxAge > 0 {
			db = db.Where("u.birthYear IS NOT NULL AND u.birthYear >= ?", year-query.MaxAge)
		}
		if sign := zodiac.Normalize(query.Zodiac); sign != "" {
			db = db.Joins("INNER JOIN ugb_user_ext e ON e.user_id = u.id AND e.birthday IS NOT NULL").
				Where(zodiac.SQLExpr("e.birthday")+" = ?", sign)
		}
		if voice := strings.TrimSpace(query.VoiceType); voice != "" {
			// EXISTS 避免与星座筛选的 ugb_user_ext JOIN 别名冲突
			db = db.Where(
				"EXISTS (SELECT 1 FROM ugb_user_ext ev WHERE ev.user_id = u.id AND ev.voice_type = ?)",
				voice,
			)
		}
		return db
	}

	var total int64
	if err := apply(gs.db.WithContext(ctx).Table("User AS u")).Count(&total).Error; err != nil {
		return UserList{}, err
	}

	order := "u.lastActiveAt DESC, u.id DESC"
	if sort == "NEWEST" {
		order = "u.createdAt DESC, u.id DESC"
	}
	var rows []discoverRow
	err = apply(gs.db.WithContext(ctx).Table("User AS u").
		Select(`u.id, u.publicId, u.nickname, u.bio, u.city, u.gender, u.birthYear, u.interestsJson, u.lastActiveAt,
			ext.birthday AS birthday, avatar.path AS platformAvatarPath, media.path AS uploadAvatarPath`).
		Joins("LEFT JOIN ugb_user_ext AS ext ON ext.user_id = u.id").
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		// 生成地址时绑定归属与用途：关联行可被篡改/复用，media 必须属于本人、
		// 是 avatar 且已审核放行，否则退回平台头像，绝不回显别人的图。
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.owner_user_id = u.id AND media.kind = ? AND media.status = ?", "avatar", "NORMAL")).
		Order(order).
		Offset((query.Page - 1) * query.PageSize).
		Limit(query.PageSize).
		Scan(&rows).Error
	if err != nil {
		return UserList{}, err
	}

	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	live := map[int64]bool{}
	if s.presence != nil {
		live = s.presence.OnlineMany(ctx, ids)
	}
	items := make([]DiscoverUser, 0, len(rows))
	for _, row := range rows {
		following, ferr := s.store.isFollowing(ctx, viewerID, row.ID)
		if ferr != nil {
			return UserList{}, ferr
		}
		var age *int
		if row.BirthYear != nil && *row.BirthYear > 1900 && *row.BirthYear <= year {
			value := year - *row.BirthYear
			age = &value
		}
		sign := ""
		if row.Birthday != nil {
			sign = zodiac.FromTime(*row.Birthday)
		}
		avatarURL := resolveAvatarURL(deref(row.PlatformAvatarPath))
		if path := strings.TrimSpace(deref(row.UploadAvatarPath)); path != "" {
			avatarURL = strPtr(upload.PublicURL(path))
		}
		rawOnline := false
		if s.presence != nil {
			rawOnline = live[row.ID]
		} else {
			rawOnline = row.LastActiveAt != nil && s.now().Sub(*row.LastActiveAt) < onlineWindow
		}
		items = append(items, DiscoverUser{
			ID: strconv.FormatInt(row.ID, 10), PublicID: row.PublicID, Nickname: row.Nickname,
			AvatarURL: avatarURL, Bio: row.Bio, City: row.City, Gender: row.Gender, Age: age,
			Zodiac: sign, Interests: parseList(row.InterestsJSON),
			Online:    vip.AppearsOnline(ctx, s.db, row.ID, rawOnline),
			Following: following,
		})
	}
	return UserList{
		Items: items, Page: query.Page, PageSize: query.PageSize, Total: total,
		HasMore: int64(query.Page*query.PageSize) < total,
	}, nil
}

// blockedPeerIDs：blockedPeerIDs：blocked/对手/I/Ds。
func (s gormStore) blockedPeerIDs(ctx context.Context, userID int64) ([]int64, error) {
	var ids []int64
	err := s.db.WithContext(ctx).Raw(
		`SELECT CASE WHEN blockerId = ? THEN blockedId ELSE blockerId END AS peerId
		 FROM BlockRelation WHERE blockerId = ? OR blockedId = ?`,
		userID, userID, userID,
	).Scan(&ids).Error
	return ids, err
}

// escapeLike：escape点赞。
func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
