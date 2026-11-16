package user

import "time"
// Profile 用户资料视图（含新人/会员标识）。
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
// Me 当前登录用户完整视图（含手机号/角色/待审资料）。
type Me struct {
	Profile
	Phone          string `json:"phone"`
	Role           string `json:"role"`
	Status         string `json:"status"`
	IDCard         any    `json:"idCard"`
	PendingProfile any    `json:"pendingProfile"`
}
// UpdatedProfile 更新后的资料（含审核状态）。
type UpdatedProfile struct {
	Profile
	ProfileModeration any `json:"profileModeration"`
}
// AvatarPreset 平台预设头像。
type AvatarPreset struct {
	ID        string  `json:"id"`
	URL       *string `json:"url"`
	SortOrder int     `json:"sortOrder"`
}
// AvatarPresets 预设头像列表。
type AvatarPresets struct {
	Items []AvatarPreset `json:"items"`
}

// PhotoItem is one 形象照片 in wire form; IDs stay decimal strings.
type PhotoItem struct {
	ID  string  `json:"id"`
	URL *string `json:"url"`
}
// PhotoList 形象照片列表（含上限）。
type PhotoList struct {
	Items    []PhotoItem `json:"items"`
	MaxCount int         `json:"maxCount"`
}
// PublicProfile 他人主页视图（含距离/动态/照片/关注态/拉黑态）。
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
// PostWire 主页动态条目。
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
// updateInput 资料更新输入（二级指针区分「未传」与「传 null 清空」）。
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
