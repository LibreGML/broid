package async

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func waitFor(t *testing.T, cond func() bool, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met within deadline")
}

func TestTaskPanicIsRecovered(t *testing.T) {
	e := New("test-panic", 1, 8, time.Second)
	defer e.Close()
	if !e.Submit(func(context.Context) { panic("boom") }) {
		t.Fatal("submit rejected")
	}
	waitFor(t, func() bool { return e.Stats().Panics == 1 }, 2*time.Second)
	// The executor must keep serving after a panic.
	if !e.Submit(func(context.Context) {}) {
		t.Fatal("executor dead after panic")
	}
}

func TestFullQueueDropsInsteadOfBlocking(t *testing.T) {
	release := make(chan struct{})
	e := New("test-drop", 1, 1, 5*time.Second)
	// Release before Close, or the blocked worker keeps the executor open.
	defer func() {
		close(release)
		e.Close()
	}()
	// Occupy the queued slot; the worker may already have taken it, so fill until a submit is rejected.
	if !e.Submit(func(context.Context) { <-release }) {
		t.Fatal("first submit rejected")
	}
	var rejected bool
	for i := 0; i < 4; i++ {
		if e.Submit(func(context.Context) {}) {
			continue
		}
		rejected = true
		break
	}
	if !rejected {
		t.Fatal("queue never reported full")
	}
	start := time.Now()
	if e.Submit(func(context.Context) {}) {
		t.Fatal("submit on a full queue should be dropped")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("submit blocked for %s", elapsed)
	}
	if got := e.Stats().Dropped; got < 1 {
		t.Fatalf("dropped = %d, want >= 1", got)
	}
}

func TestTaskExceedingTimeoutIsCancelled(t *testing.T) {
	var cancelled atomic.Bool
	e := New("test-timeout", 1, 4, 50*time.Millisecond)
	defer e.Close()
	if !e.Submit(func(ctx context.Context) {
		<-ctx.Done()
		cancelled.Store(true)
	}) {
		t.Fatal("submit rejected")
	}
	waitFor(t, cancelled.Load, 2*time.Second)
}

func TestRunStatusIsCounted(t *testing.T) {
	var ran atomic.Int32
	e := New("test-run", 2, 8, time.Second)
	defer e.Close()
	for i := 0; i < 4; i++ {
		e.Submit(func(context.Context) { ran.Add(1) })
	}
	waitFor(t, func() bool { return ran.Load() == 4 }, 2*time.Second)
	if got := e.Stats().Submitted; got != 4 {
		t.Fatalf("submitted = %d, want 4", got)
	}
}
