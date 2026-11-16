package minigame

import "time"

// 文件 ugb-server/internal/minigame/lifecycle_bind.go — 本文件职责：lifecycle_bind（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
