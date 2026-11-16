package minigame

import "time"
// NewSession builds a lifecycle projection from common dual-game columns.
// NewSession 从对局行组装生命周期会话。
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
// WriteBack copies lifecycle fields onto the caller's local copies (row structs).
// WriteBack 把会话字段写回对局行结构体。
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
