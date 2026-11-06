// Package party owns voice-room discovery and business-state operations.
package party

import "time"

type ListQuery struct {
	ViewerUser   int64
	Keyword      string
	Category     string
	Page         int
	PageSize     int
	FavoriteUser int64
}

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

type CategoryTotals struct {
	OpenRoomCount     int `json:"openRoomCount"`
	ActiveMemberCount int `json:"activeMemberCount"`
}

type CategoryList struct {
	Items   []Category     `json:"items"`
	Totals  CategoryTotals `json:"totals"`
	Version *string        `json:"version"`
}

type PreviewUser struct {
	ID        string  `json:"id"`
	Nickname  string  `json:"nickname"`
	AvatarID  *string `json:"avatarId"`
	AvatarURL *string `json:"avatarUrl"`
}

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

type RoomList struct {
	Items      []Room  `json:"items"`
	Total      int64   `json:"total"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

// JoinRequest carries the optional PRIVATE-room password; every other field
// (userId, role, ownerUserId) is derived from the authenticated caller.
type JoinRequest struct {
	Password string `json:"password"`
}

// CreateRoomRequest mirrors the Nest CreatePartyDto field names exactly.
// Absent optional fields fall back to the Nest defaults before validation.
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

// RoomSessionSnapshot is the post-transaction room state for join/leave/close.
// Every identifier is a decimal string; passwordHash never appears here.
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

// SeatSnapshot mirrors a PartySeat row after a seat transaction.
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

// MemberFlagsSnapshot carries member-level voice flags after hand/mute flows.
type MemberFlagsSnapshot struct {
	RoomID       string `json:"roomId"`
	RoomStatus   string `json:"roomStatus"`
	MemberID     string `json:"memberId"`
	HandRaised   bool   `json:"handRaised"`
	RoomMuted    bool   `json:"roomMuted"`
	MemberStatus string `json:"memberStatus"`
	Revision     int    `json:"revision"`
}

// SeatFlagRequest bodies: mute toggles seat.muted, lock toggles seat.status.
type SeatFlagRequest struct {
	Muted  *bool `json:"muted"`
	Locked *bool `json:"locked"`
}

// ApproveHandRequest names the seat the approved member should occupy.
type ApproveHandRequest struct {
	SeatNo int `json:"seatNo"`
}

// SeatListItem is one seat in the read model, with the occupant's public
// summary for direct rendering.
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

type SeatList struct {
	Items    []SeatListItem `json:"items"`
	Revision int            `json:"revision"`
}

// HandItem is one raised hand in the read model.
type HandItem struct {
	MemberID  string  `json:"memberId"`
	UserID    string  `json:"userId"`
	Nickname  string  `json:"nickname"`
	AvatarURL *string `json:"avatarUrl"`
}

type HandList struct {
	Items    []HandItem `json:"items"`
	Revision int        `json:"revision"`
}
