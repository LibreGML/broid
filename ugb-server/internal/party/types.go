// Package party owns voice-room discovery and business-state operations.
package party

import "time"

// 文件 ugb-server/internal/party/types.go — 本域 DTO/视图结构（类似 Java VO/DTO）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/types.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 ApproveHandRequest Category CategoryList CategoryTotals CreateRoomRequest HandItem HandList JoinRequest ListQuery MemberFlagsSnapshot Pr...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// ListQuery 结构体：列出Query。
type ListQuery struct {
	ViewerUser   int64
	Keyword      string
	Category     string
	Page         int
	PageSize     int
	FavoriteUser int64
}

// Category 结构体：Category（见实现）。
type Category struct {
	ID                string    `json:"id"`
	Label             string    `json:"label"`
	Visual            string    `json:"visual"`
	Tone              string    `json:"tone"`
	SortOrder         int       `json:"sortOrder"`
	Enabled           bool      `json:"enabled"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
	OpenRoomCount     int       `json:"openRoomCount"`
	ActiveMemberCount int       `json:"activeMemberCount"`
}

// CategoryTotals 结构体：CategoryTotals（见实现）。
type CategoryTotals struct {
	OpenRoomCount     int `json:"openRoomCount"`
	ActiveMemberCount int `json:"activeMemberCount"`
}

// CategoryList 结构体：Category列出。
type CategoryList struct {
	Items   []Category     `json:"items"`
	Totals  CategoryTotals `json:"totals"`
	Version *string        `json:"version"`
}

// PreviewUser 结构体：Preview用户。
type PreviewUser struct {
	ID        string  `json:"id"`
	Nickname  string  `json:"nickname"`
	AvatarID  *string `json:"avatarId"`
	AvatarURL *string `json:"avatarUrl"`
}

// Room 结构体：房间。
type Room struct {
	ID             string        `json:"id"`
	OwnerUserID    string        `json:"ownerUserId"`
	ConversationID *string       `json:"conversationId"`
	Title          string        `json:"title"`
	Category       string        `json:"category"`
	CoverURL       *string       `json:"coverUrl"`
	WallpaperURL   *string       `json:"wallpaperUrl"`
	Announcement   *string       `json:"announcement"`
	Status         string        `json:"status"`
	Visibility     string        `json:"visibility"`
	Capacity       int           `json:"capacity"`
	SeatCount      int           `json:"seatCount"`
	RTCRoomKey     string        `json:"rtcRoomKey"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	ClosedAt       *time.Time    `json:"closedAt"`
	Revision       int           `json:"revision"`
	Owner          PreviewUser   `json:"owner"`
	ListenerCount  int           `json:"listenerCount"`
	PreviewMembers []PreviewUser `json:"previewMembers"`
}

// RoomList 结构体：房间列出。
type RoomList struct {
	Items      []Room  `json:"items"`
	Total      int64   `json:"total"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

// JoinRequest 结构体：加入Request。
type JoinRequest struct {
	Password string `json:"password"`
}

// CreateRoomRequest 结构体：创建房间Request。
type CreateRoomRequest struct {
	Title        string
	Category     string
	CoverURL     *string
	Announcement *string
	Visibility   string
	Password     string
	Capacity     int
	SeatCount    int
}

// RoomSessionSnapshot 结构体：房间会话/对局Snapshot。
type RoomSessionSnapshot struct {
	RoomID       string     `json:"roomId"`
	RTCRoomKey   string     `json:"rtcRoomKey"`
	Role         string     `json:"role,omitempty"`
	MemberID     string     `json:"memberId,omitempty"`
	MemberStatus string     `json:"memberStatus,omitempty"`
	RoomStatus   string     `json:"roomStatus"`
	Revision     int        `json:"revision"`
	JoinedAt     *time.Time `json:"joinedAt,omitempty"`
}

// SeatSnapshot 结构体：座位Snapshot。
type SeatSnapshot struct {
	ID               string     `json:"id"`
	RoomID           string     `json:"roomId"`
	SeatNo           int        `json:"seatNo"`
	OccupantMemberID *string    `json:"occupantMemberId"`
	Status           string     `json:"status"`
	Muted            bool       `json:"muted"`
	OccupiedAt       *time.Time `json:"occupiedAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	Revision         int        `json:"revision"`
}

// MemberFlagsSnapshot 结构体：成员FlagsSnapshot。
type MemberFlagsSnapshot struct {
	RoomID       string `json:"roomId"`
	RoomStatus   string `json:"roomStatus"`
	MemberID     string `json:"memberId"`
	HandRaised   bool   `json:"handRaised"`
	RoomMuted    bool   `json:"roomMuted"`
	MemberStatus string `json:"memberStatus"`
	Revision     int    `json:"revision"`
}

// SeatFlagRequest 结构体：座位插旗Request。
type SeatFlagRequest struct {
	Muted  *bool `json:"muted"`
	Locked *bool `json:"locked"`
}

// ApproveHandRequest 结构体：通过HandRequest。
type ApproveHandRequest struct {
	SeatNo int `json:"seatNo"`
}

// SeatListItem 结构体：座位列出道具。
type SeatListItem struct {
	ID               string       `json:"id"`
	RoomID           string       `json:"roomId"`
	SeatNo           int          `json:"seatNo"`
	OccupantMemberID *string      `json:"occupantMemberId"`
	Occupant         *PreviewUser `json:"occupant"`
	Status           string       `json:"status"`
	Muted            bool         `json:"muted"`
	OccupiedAt       *time.Time   `json:"occupiedAt"`
	UpdatedAt        time.Time    `json:"updatedAt"`
}

// SeatList 结构体：座位列出。
type SeatList struct {
	Items    []SeatListItem `json:"items"`
	Revision int            `json:"revision"`
}

// HandItem 结构体：Hand道具。
type HandItem struct {
	MemberID  string  `json:"memberId"`
	UserID    string  `json:"userId"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
}

// HandList 结构体：Hand列出。
type HandList struct {
	Items    []HandItem `json:"items"`
	Revision int        `json:"revision"`
}
