package minigame

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Dual 1v1 session lifecycle (ADR 0008 / specs/games.md §2.5).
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

// Session is the lifecycle projection shared by host/guest and black/white tables.
// For gomoku: HostUserID=black, GuestUserID=white.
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

func IsTerminal(status string) bool {
	switch status {
	case StatusFinished, StatusDraw, StatusExpired, StatusAbandoned, StatusSuperseded:
		return true
	default:
		return false
	}
}

// IsClosedSession: expired/abandoned/superseded — must not resume play.
func IsClosedSession(status string) bool {
	switch status {
	case StatusExpired, StatusAbandoned, StatusSuperseded:
		return true
	default:
		return false
	}
}

func IsPlayable(status string) bool {
	return status == StatusWaiting || status == StatusPlaying
}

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

func sideAbsent(explicit bool, lastSeen *time.Time, now time.Time) bool {
	if explicit {
		return true
	}
	if lastSeen == nil {
		return true
	}
	return now.Sub(*lastSeen) >= PresenceStale
}

func abandon(s *Session) {
	s.Status = StatusAbandoned
	s.SoftCloseAt = nil
}

// EnsureFresh mutates s in memory: expire invite, abandon soft-close/idle.
// Presence polling must NOT revive a session whose gameplay clock (updated_at)
// or soft-close window has already elapsed.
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

// IsHotPlaying: in-progress and still the live room (resume on re-invite).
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

// MarkPresent clears absent for me and refreshes last_seen; clears soft_close if anyone is back.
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

// MarkLeave sets absent for me; starts soft_close when both gone.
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

func boolToTiny(v bool) int {
	if v {
		return 1
	}
	return 0
}

// PersistLifecycle writes status + presence columns after EnsureFresh / leave / touch.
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

// ApplyEnsureFresh persists if EnsureFresh mutated fields. Only bumps updated_at on status change.
func ApplyEnsureFresh(ctx context.Context, db *gorm.DB, table string, s *Session, now time.Time) error {
	before := s.Status
	if !EnsureFresh(s, now) {
		return nil
	}
	return PersistLifecycle(ctx, db, table, s, s.Status != before)
}

// TouchPresence marks me present and persists; also runs EnsureFresh first.
// Closed sessions are never revived.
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

// ApplyLeave marks leave and may abandon via later EnsureFresh.
// WAITING invites are NOT expired on leave: host often exits to chat and ask peer to join;
// the invite stays until InviteTTL (EnsureFresh) or a newer invite SUPERSEDES it.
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

// PairLayout maps user-id columns for host/guest vs black/white tables.
type PairLayout struct {
	HostCol  string
	GuestCol string
}

var (
	HostGuestPair  = PairLayout{HostCol: "host_user_id", GuestCol: "guest_user_id"}
	BlackWhitePair = PairLayout{HostCol: "black_user_id", GuestCol: "white_user_id"}
)

// SupersedeOpen marks non-terminal open sessions for the pair as SUPERSEDED.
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

// RequirePlayable runs EnsureFresh and errors if the session cannot accept moves.
func RequirePlayable(ctx context.Context, db *gorm.DB, table string, s *Session, now time.Time) error {
	if err := ApplyEnsureFresh(ctx, db, table, s, now); err != nil {
		return err
	}
	if s.Status != StatusPlaying && s.Status != StatusWaiting {
		return ErrNotPlayable(s.Status)
	}
	return nil
}

// RefuseClosed returns ErrNotPlayable for expired/abandoned/superseded after EnsureFresh.
func RefuseClosed(s *Session) error {
	if s != nil && IsClosedSession(s.Status) {
		return ErrNotPlayable(s.Status)
	}
	return nil
}
