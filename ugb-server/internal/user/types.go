package user

import "time"

// 文件 ugb-server/internal/user/types.go — 本域 DTO/视图结构（类似 Java VO/DTO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/user/types.go
// 搜: 资料 主页 形象照 拉黑 PublicProfile updateInput AvatarPreset AvatarPresets Me PhotoItem PhotoList PostWire Profile UpdatedProfile
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Profile 对外资料（含萌新/会员标记）。
type Profile struct {
	ID                      string   `json:"id"`
	PublicID                *string  `json:"publicId"`
	Nickname                string   `json:"nickname"`
	AvatarID                *string  `json:"avatarId"`
	AvatarURL               *string  `json:"avatarUrl"`
	BackgroundURL           *string  `json:"backgroundUrl"`
	Bio                     *string  `json:"bio"`
	City                    *string  `json:"city"`
	Region                  *string  `json:"region"`
	Gender                  *string  `json:"gender"`
	BirthYear               *int     `json:"birthYear"`
	Birthday                *string  `json:"birthday"`
	VoiceType               *string  `json:"voiceType"`
	PersonaTags             []string `json:"personaTags"`
	Interests               []string `json:"interests"`
	Purposes                []string `json:"purposes"`
	NearbyVisible           bool     `json:"nearbyVisible"`
	StrangerGreetingEnabled bool     `json:"strangerGreetingEnabled"`
	OnboardingCompleted     bool     `json:"onboardingCompleted"`
	Online                  bool     `json:"online"`
	Verified                bool     `json:"verified"`
	// IsNewbie：注册未满三个月；期满后服务端不再下发 true。
	IsNewbie bool `json:"isNewbie"`
	// VipActive / VipTier：尊贵标识（仅未过期会员为 true；过期仍可能带回历史 tier 名但 active=false）。
	VipActive bool   `json:"vipActive"`
	VipTier   string `json:"vipTier"`
}

// Me 当前用户（手机号、角色、待审字段）。
type Me struct {
	Profile
	Phone          string `json:"phone"`
	Role           string `json:"role"`
	Status         string `json:"status"`
	IDCard         any    `json:"idCard"`
	PendingProfile any    `json:"pendingProfile"`
}

// UpdatedProfile 结构体：UpdatedProfile（见实现）。
type UpdatedProfile struct {
	Profile
	ProfileModeration any `json:"profileModeration"`
}

// AvatarPreset 结构体：头像Preset。
type AvatarPreset struct {
	ID        string  `json:"id"`
	URL       *string `json:"url"`
	SortOrder int     `json:"sortOrder"`
}

// AvatarPresets 结构体：头像Presets。
type AvatarPresets struct {
	Items []AvatarPreset `json:"items"`
}

// PhotoItem is one 形象照片 in wire form; IDs stay decimal strings.
// PhotoItem 结构体：照片道具。
type PhotoItem struct {
	ID  string  `json:"id"`
	URL *string `json:"url"`
}

// PhotoList 结构体：照片列出。
type PhotoList struct {
	Items    []PhotoItem `json:"items"`
	MaxCount int         `json:"maxCount"`
}

// PublicProfile 他人主页（距离/动态/照片/关注/拉黑）。
type PublicProfile struct {
	Profile
	DistanceLabel  string      `json:"distanceLabel"`
	Posts          []PostWire  `json:"posts"`
	Photos         []PhotoItem `json:"photos"`
	FollowersCount int64 `json:"followersCount"`
	FollowingCount int64 `json:"followingCount"`
	IsFollowing    bool  `json:"isFollowing"`
	// BlockedByMe：当前登录用户是否已拉黑该主页用户（用于省略号「移除黑名单」）。
	BlockedByMe bool `json:"blockedByMe"`
	// PopularityLevel 人气档位；对他人在会员隐藏人气时为 0。
	PopularityLevel int `json:"popularityLevel"`
	// FansListVisible：当前访客是否可打开对方关注/粉丝列表。
	FansListVisible bool `json:"fansListVisible"`
}

// PostWire 结构体：提交Wire。
type PostWire struct {
	ID             string    `json:"id"`
	UserID         string    `json:"userId"`
	Content        string    `json:"content"`
	MediaJSON      string    `json:"mediaJson"`
	Status         string    `json:"status"`
	Visibility     string    `json:"visibility"`
	City           *string   `json:"city"`
	AuditReason    *string   `json:"auditReason"`
	LikesCount     int       `json:"likesCount"`
	CommentsCount  int       `json:"commentsCount"`
	FavoritesCount int       `json:"favoritesCount"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// updateInput 资料更新入参。
// 二级指针 *string 等：nil=未传，非 nil 且内层 nil=显式清空（Java 可用 Optional 类比）。
type updateInput struct {
	Nickname                *string
	AvatarID                **int64
	AvatarMediaID           *int64
	BackgroundMediaID       *int64
	ClearBackground         bool
	Bio                     **string
	City                    **string
	Region                  **string
	Gender                  **string
	BirthYear               **int
	Birthday                **string
	VoiceType               **string
	PersonaTags             *[]string
	Interests               *[]string
	Purposes                *[]string
	NearbyVisible           *bool
	StrangerGreetingEnabled *bool
	OnboardingCompleted     *bool
}
