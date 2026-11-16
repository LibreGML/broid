package minigame

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/minigame/lifecycle.go — 本文件职责：lifecycle（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/minigame/lifecycle.go
// 搜: 小游戏 行锁 revision WithGameLock 乐观锁 冲突 GAME_BUSY GAME_SUPERSEDED GAME_EXPIRED GET_LOCK 参与者校验 ApplyEnsureFresh ApplyLeave EnsureFresh ErrNotPlayable IsClosedSession IsHotPlaying IsPlayable IsTerminal MarkLeave MarkPresent...
// API: （本文件无直接路由字符串）
// ERR: GAME_ABANDONED GAME_ENDED GAME_EXPIRED GAME_SUPERSEDED
const (
	StatusWaiting    = "WAITING"
	StatusPlaying    = "PLAYING"
	StatusFinished   = "FINISHED"
	StatusDraw       = "DRAW"
	StatusExpired    = "EXPIRED"
	StatusAbandoned  = "ABANDONED"
	StatusSuperseded = "SUPERSEDED"

	InviteTTL     = 10 * time.Minute
	SoftCloseTTL  = 30 * time.Minute
	IdleTTL       = SoftCloseTTL // 无对局动作超过 30m 即中止（与双离场宽限对齐）
	PresenceStale = 2 * time.Minute
)

// Session 结构体：会话/对局。
type Session struct {
	ID              int64
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	HostUserID      int64
	GuestUserID     int64
	HostLastSeenAt  *time.Time
	GuestLastSeenAt *time.Time
	HostAbsent      bool
	GuestAbsent     bool
	SoftCloseAt     *time.Time
}

// IsTerminal：IsTerminal（见实现）。
func IsTerminal(status string) bool {
	switch status {
	case StatusFinished, StatusDraw, StatusExpired, StatusAbandoned, StatusSuperseded:
		return true
	default:
		return false
	}
}

// IsClosedSession：IsClosed会话/对局。
func IsClosedSession(status string) bool {
	switch status {
	case StatusExpired, StatusAbandoned, StatusSuperseded:
		return true
	default:
		return false
	}
}

// IsPlayable：IsPlayable（见实现）。
func IsPlayable(status string) bool {
	return status == StatusWaiting || status == StatusPlaying
}

// ErrNotPlayable：ErrNotPlayable（见实现）。
func ErrNotPlayable(status string) *Error {
	switch status {
	case StatusExpired:
		return Failure(410, "GAME_EXPIRED", "对局邀请已过期，请重新邀请")
	case StatusAbandoned:
		return Failure(410, "GAME_ABANDONED", "对局已中止，请重新邀请")
	case StatusSuperseded:
		return Failure(410, "GAME_SUPERSEDED", "对局已被新邀请替换，请重新进入")
	case StatusFinished, StatusDraw:
		return Failure(409, "GAME_ENDED", "对局已结束")
	default:
		return Failure(409, "GAME_ENDED", "对局不可继续")
	}
}

// sideAbsent：sideAbsent（见实现）。
func sideAbsent(explicit bool, lastSeen *time.Time, now time.Time) bool {
	if explicit {
		return true
	}
	if lastSeen == nil {
		return true
	}
	return now.Sub(*lastSeen) >= PresenceStale
}

// abandon：abandon（见实现）。
func abandon(s *Session) {
	s.Status = StatusAbandoned
	s.SoftCloseAt = nil
}

// EnsureFresh：确保Fresh。
func EnsureFresh(s *Session, now time.Time) bool {
	if s == nil || IsTerminal(s.Status) {
		return false
	}
	changed := false
	switch s.Status {
	case StatusWaiting:
		if now.Sub(s.CreatedAt) >= InviteTTL {
			s.Status = StatusExpired
			s.SoftCloseAt = nil
			return true
		}
	case StatusPlaying:
		// 1) No gameplay activity for IdleTTL → dead (presence alone cannot keep it).
		if now.Sub(s.UpdatedAt) >= IdleTTL {
			abandon(s)
			return true
		}
		// 2) Legacy / ALTER-bumped rows: old create + no fresh mutual presence → dead.
		hostGone := sideAbsent(s.HostAbsent, s.HostLastSeenAt, now)
		guestGone := sideAbsent(s.GuestAbsent, s.GuestLastSeenAt, now)
		if now.Sub(s.CreatedAt) >= SoftCloseTTL && hostGone && guestGone {
			abandon(s)
			return true
		}
		// 3) Soft-close after both absent.
		if hostGone && guestGone {
			start := s.UpdatedAt
			if s.SoftCloseAt != nil {
				start = *s.SoftCloseAt
			} else {
				t := now
				s.SoftCloseAt = &t
				changed = true
				start = t
			}
			if now.Sub(start) >= SoftCloseTTL {
				abandon(s)
				return true
			}
		} else if s.SoftCloseAt != nil {
			// Reconnect only if gameplay clock still fresh; else abandon.
			if now.Sub(s.UpdatedAt) >= SoftCloseTTL {
				abandon(s)
				return true
			}
			s.SoftCloseAt = nil
			changed = true
		}
	}
	return changed
}

// IsHotPlaying：IsHotPlaying（见实现）。
func IsHotPlaying(s *Session, now time.Time) bool {
	if s == nil || s.Status != StatusPlaying {
		return false
	}
	dup := *s
	if EnsureFresh(&dup, now) {
		return false
	}
	return dup.Status == StatusPlaying && dup.SoftCloseAt == nil
}

// MarkPresent：MarkPresent（见实现）。
func MarkPresent(s *Session, me int64, now time.Time) {
	if s == nil || IsTerminal(s.Status) {
		return
	}
	t := now
	switch me {
	case s.HostUserID:
		s.HostAbsent = false
		s.HostLastSeenAt = &t
	case s.GuestUserID:
		s.GuestAbsent = false
		s.GuestLastSeenAt = &t
	}
	if !(sideAbsent(s.HostAbsent, s.HostLastSeenAt, now) && sideAbsent(s.GuestAbsent, s.GuestLastSeenAt, now)) {
		if s.SoftCloseAt != nil && now.Sub(s.UpdatedAt) < SoftCloseTTL {
			s.SoftCloseAt = nil
		}
	}
}

// MarkLeave：Mark离开。
func MarkLeave(s *Session, me int64, now time.Time) {
	if s == nil {
		return
	}
	t := now
	switch me {
	case s.HostUserID:
		s.HostAbsent = true
		s.HostLastSeenAt = &t
	case s.GuestUserID:
		s.GuestAbsent = true
		s.GuestLastSeenAt = &t
	}
	if sideAbsent(s.HostAbsent, s.HostLastSeenAt, now) && sideAbsent(s.GuestAbsent, s.GuestLastSeenAt, now) {
		if s.SoftCloseAt == nil {
			s.SoftCloseAt = &t
		}
	}
}

// presenceUpdates：presenceUpdates（见实现）。
func presenceUpdates(s *Session) map[string]any {
	updates := map[string]any{
		"host_absent":  boolToTiny(s.HostAbsent),
		"guest_absent": boolToTiny(s.GuestAbsent),
	}
	if s.HostLastSeenAt != nil {
		updates["host_last_seen_at"] = *s.HostLastSeenAt
	}
	if s.GuestLastSeenAt != nil {
		updates["guest_last_seen_at"] = *s.GuestLastSeenAt
	}
	if s.SoftCloseAt == nil {
		updates["soft_close_at"] = nil
	} else {
		updates["soft_close_at"] = *s.SoftCloseAt
	}
	return updates
}

// boolToTiny：boolToTiny（见实现）。
func boolToTiny(v bool) int {
	if v {
		return 1
	}
	return 0
}

// PersistLifecycle：PersistLifecycle（见实现）。
func PersistLifecycle(ctx context.Context, db *gorm.DB, table string, s *Session, touchUpdatedAt bool) error {
	if s == nil || s.ID <= 0 {
		return nil
	}
	updates := presenceUpdates(s)
	updates["status"] = s.Status
	if touchUpdatedAt {
		updates["updated_at"] = NextRevision(s.UpdatedAt)
	}
	return db.WithContext(ctx).Table(table).Where("id = ?", s.ID).Updates(updates).Error
}

// ApplyEnsureFresh：应用确保Fresh。
func ApplyEnsureFresh(ctx context.Context, db *gorm.DB, table string, s *Session, now time.Time) error {
	before := s.Status
	if !EnsureFresh(s, now) {
		return nil
	}
	return PersistLifecycle(ctx, db, table, s, s.Status != before)
}

// TouchPresence：TouchPresence（见实现）。
func TouchPresence(ctx context.Context, db *gorm.DB, table string, s *Session, me int64, now time.Time) error {
	if err := ApplyEnsureFresh(ctx, db, table, s, now); err != nil {
		return err
	}
	if IsTerminal(s.Status) {
		return nil
	}
	MarkPresent(s, me, now)
	return PersistLifecycle(ctx, db, table, s, false)
}

// ApplyLeave：应用离开。
func ApplyLeave(ctx context.Context, db *gorm.DB, table string, s *Session, me int64, now time.Time) error {
	if err := ApplyEnsureFresh(ctx, db, table, s, now); err != nil {
		return err
	}
	if IsTerminal(s.Status) {
		return nil
	}
	if s.Status != StatusPlaying && s.Status != StatusWaiting {
		return nil
	}
	MarkLeave(s, me, now)
	if err := PersistLifecycle(ctx, db, table, s, false); err != nil {
		return err
	}
	if s.Status == StatusWaiting {
		return nil
	}
	return ApplyEnsureFresh(ctx, db, table, s, now)
}

// PairLayout 结构体：PairLayout（见实现）。
type PairLayout struct {
	HostCol  string
	GuestCol string
}

var (
	HostGuestPair  = PairLayout{HostCol: "host_user_id", GuestCol: "guest_user_id"}
	BlackWhitePair = PairLayout{HostCol: "black_user_id", GuestCol: "white_user_id"}
)

// SupersedeOpen：Supersede打开。
func SupersedeOpen(ctx context.Context, db *gorm.DB, table string, layout PairLayout, me, peer, conversationID int64, now time.Time) error {
	q := db.WithContext(ctx).Table(table).
		Where("status IN ?", []string{StatusWaiting, StatusPlaying}).
		Where("(("+layout.HostCol+" = ? AND "+layout.GuestCol+" = ?) OR ("+layout.HostCol+" = ? AND "+layout.GuestCol+" = ?))", me, peer, peer, me)
	if conversationID > 0 {
		q = q.Where("conversation_id = ?", conversationID)
	}
	return q.Updates(map[string]any{
		"status":        StatusSuperseded,
		"soft_close_at": nil,
		"updated_at":    now.UTC(),
	}).Error
}

// RequirePlayable：要求Playable。
func RequirePlayable(ctx context.Context, db *gorm.DB, table string, s *Session, now time.Time) error {
	if err := ApplyEnsureFresh(ctx, db, table, s, now); err != nil {
		return err
	}
	if s.Status != StatusPlaying && s.Status != StatusWaiting {
		return ErrNotPlayable(s.Status)
	}
	return nil
}

// RefuseClosed：RefuseClosed（见实现）。
func RefuseClosed(s *Session) error {
	if s != nil && IsClosedSession(s.Status) {
		return ErrNotPlayable(s.Status)
	}
	return nil
}
