package minigame

import (
	"testing"
	"time"
)

func TestEnsureFreshInviteExpire(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	s := &Session{
		Status: StatusWaiting, CreatedAt: now.Add(-InviteTTL - time.Second),
		UpdatedAt: now.Add(-InviteTTL - time.Second), HostUserID: 1, GuestUserID: 2,
	}
	if !EnsureFresh(s, now) || s.Status != StatusExpired {
		t.Fatalf("want EXPIRED, got %s", s.Status)
	}
}

func TestEnsureFreshIdleAbandonEvenIfPresent(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	seen := now
	s := &Session{
		Status: StatusPlaying, CreatedAt: now.Add(-2 * time.Hour),
		UpdatedAt: now.Add(-IdleTTL - time.Second),
		HostUserID: 1, GuestUserID: 2,
		HostLastSeenAt: &seen, GuestLastSeenAt: &seen,
	}
	if !EnsureFresh(s, now) || s.Status != StatusAbandoned {
		t.Fatalf("want ABANDONED idle, got %s", s.Status)
	}
}

func TestEnsureFreshOldCreateBothAbsent(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	// ALTER-bumped updated_at is fresh, but create is old and nobody really present.
	s := &Session{
		Status: StatusPlaying, CreatedAt: now.Add(-24 * time.Hour),
		UpdatedAt: now.Add(-time.Minute),
		HostUserID: 1, GuestUserID: 2,
	}
	if !EnsureFresh(s, now) || s.Status != StatusAbandoned {
		t.Fatalf("want ABANDONED for old create + absent, got %s", s.Status)
	}
}

func TestEnsureFreshSoftCloseAbandon(t *testing.T) {
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	soft := now.Add(-SoftCloseTTL - time.Second)
	s := &Session{
		Status: StatusPlaying, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Minute),
		HostUserID: 1, GuestUserID: 2,
		HostAbsent: true, GuestAbsent: true, SoftCloseAt: &soft,
	}
	if !EnsureFresh(s, now) || s.Status != StatusAbandoned {
		t.Fatalf("want ABANDONED soft-close, got %s", s.Status)
	}
}

func TestIsHotPlayingRejectsSoftClose(t *testing.T) {
	now := time.Now().UTC()
	soft := now.Add(-time.Minute)
	s := &Session{
		Status: StatusPlaying, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Minute),
		HostUserID: 1, GuestUserID: 2, SoftCloseAt: &soft,
		HostAbsent: true, GuestAbsent: true,
	}
	if IsHotPlaying(s, now) {
		t.Fatal("soft-closing must not be hot")
	}
}

func TestMarkPresentDoesNotReviveStaleGameplay(t *testing.T) {
	now := time.Now().UTC()
	s := &Session{
		Status: StatusPlaying, HostUserID: 1, GuestUserID: 2,
		CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-IdleTTL - time.Minute),
	}
	EnsureFresh(s, now)
	if s.Status != StatusAbandoned {
		t.Fatalf("stale gameplay must abandon before present, got %s", s.Status)
	}
	MarkPresent(s, 1, now)
	if s.Status != StatusAbandoned {
		t.Fatal("MarkPresent must not revive abandoned")
	}
}

func TestMarkLeaveWaitingKeepsInvite(t *testing.T) {
	now := time.Now().UTC()
	s := &Session{
		Status: StatusWaiting, HostUserID: 1, GuestUserID: 2,
		CreatedAt: now.Add(-time.Minute), UpdatedAt: now.Add(-time.Minute),
	}
	MarkLeave(s, 1, now)
	if !s.HostAbsent {
		t.Fatal("host leave must mark absent")
	}
	// Product: leave while WAITING must not expire; InviteTTL still applies via EnsureFresh.
	if s.Status != StatusWaiting {
		t.Fatalf("WAITING leave must keep WAITING, got %s", s.Status)
	}
	if EnsureFresh(s, now) || s.Status != StatusWaiting {
		t.Fatalf("fresh WAITING invite must survive leave, got %s", s.Status)
	}
	if !EnsureFresh(s, now.Add(InviteTTL+time.Second)) || s.Status != StatusExpired {
		t.Fatalf("WAITING must expire only after InviteTTL, got %s", s.Status)
	}
}

func TestRefuseClosedAndErrNotPlayable(t *testing.T) {
	if err := RefuseClosed(&Session{Status: StatusExpired}); err == nil {
		t.Fatal("EXPIRED must refuse")
	}
	if err := RefuseClosed(&Session{Status: StatusPlaying}); err != nil {
		t.Fatal("PLAYING must not refuse")
	}
	e := ErrNotPlayable(StatusAbandoned)
	if e == nil || e.Code != "GAME_ABANDONED" {
		t.Fatalf("want GAME_ABANDONED, got %#v", e)
	}
}

func TestIdleTTLMatchesSoftClose(t *testing.T) {
	if IdleTTL != SoftCloseTTL || SoftCloseTTL != 30*time.Minute || InviteTTL != 10*time.Minute {
		t.Fatalf("TTL mismatch invite=%v soft=%v idle=%v", InviteTTL, SoftCloseTTL, IdleTTL)
	}
}
