package async

import (
	"context"
	"sync"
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
	// Park the only worker first; otherwise it can drain the queued slot between the
	// "queue full" probe and the assertion below and the test flakes.
	if !e.Submit(func(context.Context) { <-release }) {
		t.Fatal("first submit rejected")
	}
	waitFor(t, func() bool { return e.Stats().InFlight == 1 }, 2*time.Second)
	if !e.Submit(func(context.Context) {}) {
		t.Fatal("queue slot should accept one task while the worker is busy")
	}
	start := time.Now()
	if e.Submit(func(context.Context) {}) {
		t.Fatal("submit on a full queue should be dropped")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("submit blocked for %s", elapsed)
	}
	if got := e.Stats().Dropped; got != 1 {
		t.Fatalf("dropped = %d, want 1", got)
	}
}

func TestSubmitConcurrentWithCloseDoesNotPanic(t *testing.T) {
	for round := 0; round < 50; round++ {
		e := New("test-close-race", 2, 4, time.Second)
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 100; j++ {
					e.Submit(func(context.Context) {})
				}
			}()
		}
		e.Close()
		wg.Wait()
		e.Close() // idempotent
		if e.Submit(func(context.Context) {}) {
			t.Fatal("submit accepted after Close")
		}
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
