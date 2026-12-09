package fate

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/fate/planet.go — 本文件职责：planet（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/fate/planet.go
// 搜: 缘分 匹配次数 day_key fate quota failed match log insert unlock unlimited PlanetPeer PlanetPreview
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const (
	planetDisplayCap = 20
	planetAgeMin     = 18
	planetAgeMax     = 65
)

// normalizeFateAgeBand 把客户端年龄筛选夹到平台合法区间（18~65）。
// 返回 (0,0) 表示不限；min > max 时交换，避免客户端传反导致空结果。
func normalizeFateAgeBand(minAge, maxAge int) (int, int) {
	if minAge <= 0 && maxAge <= 0 {
		return 0, 0
	}
	if minAge <= 0 {
		minAge = planetAgeMin
	}
	if maxAge <= 0 {
		maxAge = planetAgeMax
	}
	if minAge > maxAge {
		minAge, maxAge = maxAge, minAge
	}
	if minAge < planetAgeMin {
		minAge = planetAgeMin
	}
	if maxAge > planetAgeMax {
		maxAge = planetAgeMax
	}
	if minAge > planetAgeMax || maxAge < planetAgeMin {
		// 整段落在合法区间外：按边界夹紧，仍然返回合法的人，而不是空结果。
		minAge = planetAgeMin
		maxAge = planetAgeMax
	}
	return minAge, maxAge
}

// PlanetPeer is one avatar on the 缘分星球 preview wheel.
// PlanetPeer 结构体：Planet对手。
type PlanetPeer struct {
	ID        string  `json:"id"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
	Age       *int    `json:"age"`
	City      *string `json:"city"`
	Gender    *string `json:"gender"`
}

// PlanetPreview 结构体：PlanetPreview（见实现）。
type PlanetPreview struct {
	Items   []PlanetPeer `json:"items"`
	Total   int          `json:"total"`
	Limit   int          `json:"limit"`
	SelfAge *int         `json:"selfAge,omitempty"`
}

// planetRow 结构体：planetRow（见实现）。
type planetRow struct {
	ID           int64   `gorm:"column:id"`
	Nickname     string  `gorm:"column:nickname"`
	City         *string `gorm:"column:city"`
	Gender       *string `gorm:"column:gender"`
	BirthYear    *int    `gorm:"column:birthYear"`
	PlatformPath *string `gorm:"column:platformPath"`
	UploadPath   *string `gorm:"column:uploadPath"`
}

// PlanetPreview：PlanetPreview（见实现）。
// gender 与 minAge/maxAge 同时生效：传了年龄带就只在该带内取人（不再按自身年龄扩龄），
// 没传年龄带则保持原行为（按自己年龄逐级扩龄凑满 cap）。
func (s *Service) PlanetPreview(ctx context.Context, userID int64, gender string, minAge, maxAge int) (PlanetPreview, error) {
	gs, ok := s.store.(gormStore)
	if !ok {
		return PlanetPreview{Items: []PlanetPeer{}, Limit: planetDisplayCap}, nil
	}
	year := s.now().Year()
	selfAge, err := gs.viewerAge(ctx, userID, year)
	if err != nil {
		return PlanetPreview{}, err
	}
	g := normalizeFateGender(gender)
	ageLo, ageHi := normalizeFateAgeBand(minAge, maxAge)
	if ageLo > 0 {
		// 明确指定了年龄带：池子统计与取人都限制在带内，组合筛选才真实生效。
		total, err := gs.countPlanetPeersBand(ctx, userID, g, year, ageLo, ageHi, false)
		if err != nil {
			return PlanetPreview{}, err
		}
		if total == 0 {
			return PlanetPreview{Items: []PlanetPeer{}, Total: 0, Limit: planetDisplayCap, SelfAge: selfAge}, nil
		}
		limit := planetDisplayCap
		if total <= planetDisplayCap {
			limit = int(total)
		}
		rows, err := gs.listPlanetPeers(ctx, userID, g, year, selfAge, ageLo, ageHi, false, limit)
		if err != nil {
			return PlanetPreview{}, err
		}
		items := make([]PlanetPeer, 0, len(rows))
		for _, row := range rows {
			items = append(items, mapPlanetPeer(row, year))
		}
		return PlanetPreview{Items: items, Total: int(total), Limit: planetDisplayCap, SelfAge: selfAge}, nil
	}
	total, err := gs.countPlanetPool(ctx, userID, g)
	if err != nil {
		return PlanetPreview{}, err
	}
	if total == 0 {
		return PlanetPreview{Items: []PlanetPeer{}, Total: 0, Limit: planetDisplayCap, SelfAge: selfAge}, nil
	}

	limit := planetDisplayCap
	if total <= planetDisplayCap {
		limit = int(total)
	}

	var rows []planetRow
	if selfAge == nil {
		rows, err = gs.listPlanetPeers(ctx, userID, g, year, nil, 0, 0, true, limit)
	} else {
		rows, err = gs.listPlanetPeersExpanding(ctx, userID, g, year, *selfAge, limit)
	}
	if err != nil {
		return PlanetPreview{}, err
	}

	items := make([]PlanetPeer, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapPlanetPeer(row, year))
	}
	return PlanetPreview{Items: items, Total: int(total), Limit: planetDisplayCap, SelfAge: selfAge}, nil
}

// mapPlanetPeer：mapPlanet对手。
func mapPlanetPeer(row planetRow, year int) PlanetPeer {
	var age *int
	if row.BirthYear != nil && *row.BirthYear > 1900 && *row.BirthYear <= year {
		v := year - *row.BirthYear
		age = &v
	}
	resolved := ""
	if path := strings.TrimSpace(derefStr(row.UploadPath)); path != "" {
		resolved = resolveAvatar(path)
	} else {
		resolved = resolveAvatar(derefStr(row.PlatformPath))
	}
	var avatar *string
	if resolved != "" {
		avatar = &resolved
	}
	return PlanetPeer{
		ID: strconv.FormatInt(row.ID, 10), Nickname: row.Nickname,
		AvatarURL: avatar, Age: age, City: row.City, Gender: row.Gender,
	}
}

// viewerAge：viewerAge（见实现）。
func (s gormStore) viewerAge(ctx context.Context, userID int64, year int) (*int, error) {
	var row struct {
		BirthYear *int `gorm:"column:birthYear"`
	}
	err := s.db.WithContext(ctx).Table("User").Select("birthYear").Where("id = ?", userID).Take(&row).Error
	if err != nil {
		return nil, err
	}
	if row.BirthYear == nil || *row.BirthYear <= 1900 || *row.BirthYear > year {
		return nil, nil
	}
	age := year - *row.BirthYear
	return &age, nil
}

// countPlanetPool：计数Planet池/台球。
func (s gormStore) countPlanetPool(ctx context.Context, userID int64, gender string) (int64, error) {
	q := s.db.WithContext(ctx).Table("User AS u").Where("u.status = ? AND u.id <> ?", "ACTIVE", userID)
	q = applyFateGender(q, gender)
	var n int64
	err := q.Count(&n).Error
	return n, err
}

// applyFateGender：应用缘分Gender。
func applyFateGender(db *gorm.DB, gender string) *gorm.DB {
	if gender == "" {
		return db
	}
	return db.Where("(u.gender = ? OR u.gender = ?)", gender, fateGenderLegacy(gender))
}

// listPlanetPeersExpanding：listPlanetPeersExpanding：列出/Planet/Peers/Expanding。
func (s gormStore) listPlanetPeersExpanding(ctx context.Context, userID int64, gender string, year, selfAge, limit int) ([]planetRow, error) {
	for gap := 0; gap <= planetAgeMax-planetAgeMin; gap++ {
		minAge := selfAge - gap
		maxAge := selfAge + gap
		if minAge < planetAgeMin {
			minAge = planetAgeMin
		}
		if maxAge > planetAgeMax {
			maxAge = planetAgeMax
		}
		includeNull := minAge <= planetAgeMin && maxAge >= planetAgeMax
		n, err := s.countPlanetPeersBand(ctx, userID, gender, year, minAge, maxAge, includeNull)
		if err != nil {
			return nil, err
		}
		if int(n) >= limit || includeNull {
			return s.listPlanetPeers(ctx, userID, gender, year, &selfAge, minAge, maxAge, includeNull, limit)
		}
	}
	return s.listPlanetPeers(ctx, userID, gender, year, &selfAge, planetAgeMin, planetAgeMax, true, limit)
}

// countPlanetPeersBand：countPlanetPeersBand：计数/Planet/Peers/Band。
func (s gormStore) countPlanetPeersBand(ctx context.Context, userID int64, gender string, year, minAge, maxAge int, includeNull bool) (int64, error) {
	q := s.planetBase(ctx, userID, gender)
	q = applyAgeBand(q, year, minAge, maxAge, includeNull)
	var n int64
	err := q.Count(&n).Error
	return n, err
}

// listPlanetPeers：列出PlanetPeers。
func (s gormStore) listPlanetPeers(ctx context.Context, userID int64, gender string, year int, selfAge *int, minAge, maxAge int, includeNull bool, limit int) ([]planetRow, error) {
	if limit < 1 {
		limit = planetDisplayCap
	}
	q := s.planetBase(ctx, userID, gender).
		Select(`u.id, COALESCE(u.nickname,'') AS nickname, u.city, u.gender, u.birthYear,
			avatar.path AS platformPath, media.path AS uploadPath`).
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL")
	if minAge > 0 || maxAge > 0 {
		q = applyAgeBand(q, year, minAge, maxAge, includeNull)
	}
	if selfAge != nil {
		// Null birthYear ranks last; otherwise prefer smaller |age − self|.
		q = q.Order(gorm.Expr(
			"CASE WHEN u.birthYear IS NULL OR u.birthYear <= 1900 OR u.birthYear > ? THEN 1 ELSE 0 END ASC, ABS((? - u.birthYear) - ?) ASC, u.lastActiveAt DESC, u.id DESC",
			year, year, *selfAge,
		))
	} else {
		q = q.Order("u.lastActiveAt DESC, u.id DESC")
	}
	var rows []planetRow
	err := q.Limit(limit).Scan(&rows).Error
	return rows, err
}

// planetBase：planetBase（见实现）。
func (s gormStore) planetBase(ctx context.Context, userID int64, gender string) *gorm.DB {
	q := s.db.WithContext(ctx).Table("User AS u").Where("u.status = ? AND u.id <> ?", "ACTIVE", userID)
	return applyFateGender(q, gender)
}

// applyAgeBand：应用AgeBand。
func applyAgeBand(db *gorm.DB, year, minAge, maxAge int, includeNull bool) *gorm.DB {
	if minAge < planetAgeMin {
		minAge = planetAgeMin
	}
	if maxAge > planetAgeMax {
		maxAge = planetAgeMax
	}
	if minAge > maxAge {
		minAge, maxAge = maxAge, minAge
	}
	maxBirth := year - minAge
	minBirth := year - maxAge
	inBand := "(u.birthYear IS NOT NULL AND u.birthYear > 1900 AND u.birthYear <= ? AND u.birthYear <= ? AND u.birthYear >= ?)"
	if includeNull {
		return db.Where(
			"("+inBand+" OR u.birthYear IS NULL OR u.birthYear <= 1900 OR u.birthYear > ?)",
			year, maxBirth, minBirth, year,
		)
	}
	return db.Where(inBand, year, maxBirth, minBirth)
}

// nextAgeBand：nextAgeBand（见实现）。
func nextAgeBand(selfAge, gap int) (minAge, maxAge int, full bool) {
	minAge = selfAge - gap
	maxAge = selfAge + gap
	if minAge < planetAgeMin {
		minAge = planetAgeMin
	}
	if maxAge > planetAgeMax {
		maxAge = planetAgeMax
	}
	full = minAge <= planetAgeMin && maxAge >= planetAgeMax
	return minAge, maxAge, full
}

// agePeer is a lightweight stand-in for unit-testing band expand + cap (no DB / no 虚增生产账号).
// agePeer 结构体：age对手。
type agePeer struct {
	ID  int64
	Age *int
}

// absInt：absInt（见实现）。
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// peerInBand：对手InBand。
func peerInBand(age *int, minAge, maxAge int, includeNull bool) bool {
	if age == nil {
		return includeNull
	}
	return *age >= minAge && *age <= maxAge
}

// sortPeersByProximity：sortPeersByProximity（见实现）。
func sortPeersByProximity(selfAge *int, peers []agePeer) []agePeer {
	out := append([]agePeer(nil), peers...)
	sort.SliceStable(out, func(i, j int) bool {
		ai, aj := out[i].Age, out[j].Age
		if selfAge == nil {
			return out[i].ID < out[j].ID
		}
		if ai == nil && aj == nil {
			return out[i].ID < out[j].ID
		}
		if ai == nil {
			return false
		}
		if aj == nil {
			return true
		}
		di, dj := absInt(*ai-*selfAge), absInt(*aj-*selfAge)
		if di != dj {
			return di < dj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// selectPlanetByAgeExpand mirrors SQL 逐级扩龄 + 凑满 cap：池 ≤cap 全显；否则扩到够人后取年龄最近的 cap 个。
func selectPlanetByAgeExpand(selfAge *int, peers []agePeer, cap int) []agePeer {
	if cap < 1 {
		cap = planetDisplayCap
	}
	if len(peers) <= cap {
		return sortPeersByProximity(selfAge, peers)
	}
	if selfAge == nil {
		return sortPeersByProximity(nil, peers)[:cap]
	}
	for gap := 0; gap <= planetAgeMax-planetAgeMin; gap++ {
		minAge, maxAge, full := nextAgeBand(*selfAge, gap)
		band := make([]agePeer, 0, len(peers))
		for _, p := range peers {
			if peerInBand(p.Age, minAge, maxAge, full) {
				band = append(band, p)
			}
		}
		if len(band) >= cap || full {
			sorted := sortPeersByProximity(selfAge, band)
			if len(sorted) > cap {
				return sorted[:cap]
			}
			return sorted
		}
	}
	sorted := sortPeersByProximity(selfAge, peers)
	if len(sorted) > cap {
		return sorted[:cap]
	}
	return sorted
}
