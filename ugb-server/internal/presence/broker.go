package presence

import (
	"context"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const maxStreamsPerReplica = 10_000

// A replica listens on one Redis subscription. Its reverse index fans out only
// to local streams watching the changed user, with at most one pending wakeup.
type broker struct {
	mu     sync.Mutex
	lost   chan struct{}
	count  int
	active sync.WaitGroup
	byUser map[int64]map[*watcher]struct{}
}

type watcher struct {
	lost  <-chan struct{}
	wake  chan struct{}
	ids   []int64
	dirty map[int64]struct{}
}

func (b *broker) available() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lost = make(chan struct{})
	b.byUser = make(map[int64]map[*watcher]struct{})
}

func (b *broker) disconnect() {
	b.mu.Lock()
	defer b.mu.Unlock()
	close(b.lost)
	b.lost = nil
	b.byUser = nil
}

func (b *broker) join() *watcher {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lost == nil || b.count >= maxStreamsPerReplica {
		return nil
	}
	b.count++
	b.active.Add(1)
	return &watcher{lost: b.lost, wake: make(chan struct{}, 1), dirty: make(map[int64]struct{})}
}

func (b *broker) watch(w *watcher, ids []int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if w.lost != b.lost {
		return false
	}
	b.removeInterest(w)
	w.ids = ids
	clear(w.dirty)
	for _, id := range ids {
		if b.byUser[id] == nil {
			b.byUser[id] = make(map[*watcher]struct{})
		}
		b.byUser[id][w] = struct{}{}
	}
	return true
}

func (b *broker) removeInterest(w *watcher) {
	for _, id := range w.ids {
		delete(b.byUser[id], w)
		if len(b.byUser[id]) == 0 {
			delete(b.byUser, id)
		}
	}
}

func (b *broker) leave(w *watcher) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if w.lost == b.lost {
		b.removeInterest(w)
	}
	b.count--
	b.active.Done()
}

func (b *broker) invalidate(id int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for w := range b.byUser[id] {
		w.dirty[id] = struct{}{}
		select {
		case w.wake <- struct{}{}:
		default:
		}
	}
}

func (b *broker) takeChanges(w *watcher) []int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	ids := make([]int64, 0, len(w.dirty))
	for id := range w.dirty {
		ids = append(ids, id)
	}
	clear(w.dirty)
	return ids
}

// VisibilityChanged refreshes watchers after a committed privacy or membership change.
func (t *Tracker) VisibilityChanged(ctx context.Context, userID int64) {
	if t.rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := t.rdb.Publish(ctx, t.topic(), strconv.FormatInt(userID, 10)).Err(); err != nil {
		slog.Warn("presence visibility notification failed", "error", err)
	}
}

// Run owns the Redis subscription and expiry worker for this API replica.
func (t *Tracker) Run(ctx context.Context) {
	if t.rdb == nil {
		return
	}
	defer t.broker.active.Wait()
	go t.runExpiry(ctx)
	for ctx.Err() == nil {
		if err := t.receiveChanges(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("presence broker disconnected", "error", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
}

func (t *Tracker) receiveChanges(ctx context.Context) error {
	sub := t.rdb.Subscribe(ctx, t.topic())
	defer sub.Close()
	stop := context.AfterFunc(ctx, func() { _ = sub.Close() })
	defer stop()
	if _, err := sub.ReceiveTimeout(ctx, 5*time.Second); err != nil {
		return err
	}
	t.broker.available()
	defer t.broker.disconnect()

	pingCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-pingCtx.Done():
				return
			case <-ticker.C:
				if err := sub.Ping(pingCtx); err != nil {
					_ = sub.Close()
					return
				}
			}
		}
	}()
	for {
		msg, err := sub.ReceiveTimeout(ctx, 5*time.Second)
		if err != nil {
			return err
		}
		switch msg := msg.(type) {
		case *redis.Subscription:
			// An automatic resubscribe can have missed events. Force fresh snapshots.
			t.broker.disconnect()
			t.broker.available()
		case *redis.Message:
			if id, err := strconv.ParseInt(msg.Payload, 10, 64); err == nil {
				t.broker.invalidate(id)
			}
		}
	}
}

func (t *Tracker) runExpiry(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			deadline, cancel := context.WithTimeout(ctx, time.Second)
			for deadline.Err() == nil {
				n, err := t.expireLeases(deadline)
				if err != nil || n == 0 {
					break
				}
			}
			cancel()
		}
	}
}
