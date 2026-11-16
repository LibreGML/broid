package minigame

import "time"

// 文件 ugb-server/internal/minigame/lifecycle_bind.go — 本文件职责：lifecycle_bind（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/minigame/lifecycle_bind.go
// 搜: 小游戏 行锁 revision WithGameLock 乐观锁 冲突 GAME_BUSY GAME_SUPERSEDED GAME_EXPIRED GET_LOCK 参与者校验 NewSession WriteBack
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// NewSession 构造器（类似构造方法 / Bean 工厂）。
func NewSession(
	id int64,
	status string,
	createdAt, updatedAt time.Time,
	hostUserID, guestUserID int64,
	hostLastSeen, guestLastSeen *time.Time,
	hostAbsent, guestAbsent bool,
	softCloseAt *time.Time,
) *Session {
	return &Session{
		ID:              id,
		Status:          status,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
		HostUserID:      hostUserID,
		GuestUserID:     guestUserID,
		HostLastSeenAt:  hostLastSeen,
		GuestLastSeenAt: guestLastSeen,
		HostAbsent:      hostAbsent,
		GuestAbsent:     guestAbsent,
		SoftCloseAt:     softCloseAt,
	}
}

// WriteBack：写入Back。
func (s *Session) WriteBack(
	status *string,
	hostLastSeen, guestLastSeen **time.Time,
	hostAbsent, guestAbsent *bool,
	softCloseAt **time.Time,
) {
	if s == nil {
		return
	}
	if status != nil {
		*status = s.Status
	}
	if hostLastSeen != nil {
		*hostLastSeen = s.HostLastSeenAt
	}
	if guestLastSeen != nil {
		*guestLastSeen = s.GuestLastSeenAt
	}
	if hostAbsent != nil {
		*hostAbsent = s.HostAbsent
	}
	if guestAbsent != nil {
		*guestAbsent = s.GuestAbsent
	}
	if softCloseAt != nil {
		*softCloseAt = s.SoftCloseAt
	}
}
