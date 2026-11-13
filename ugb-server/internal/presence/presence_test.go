package presence

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestHeartbeatOnlineLeave(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	tr := New(rdb, "ugb:test:v1:", nil)
	ctx := context.Background()
	const uid int64 = 42
	if tr.Online(ctx, uid) {
		t.Fatal("expected offline before heartbeat")
	}
	if err := tr.Heartbeat(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if !tr.Online(ctx, uid) {
		t.Fatal("expected online after heartbeat")
	}
	mr.FastForward(TTL + time.Second)
	if tr.Online(ctx, uid) {
		t.Fatal("expected offline after TTL")
	}
	_ = tr.Heartbeat(ctx, uid)
	_ = tr.Leave(ctx, uid)
	if tr.Online(ctx, uid) {
		t.Fatal("expected offline after leave")
	}
}

func TestOnlineMany(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	tr := New(rdb, "ugb:test:v1:", nil)
	ctx := context.Background()
	_ = tr.Heartbeat(ctx, 1)
	_ = tr.Heartbeat(ctx, 3)
	got := tr.OnlineMany(ctx, []int64{1, 2, 3})
	if !got[1] || got[2] || !got[3] {
		t.Fatalf("unexpected map: %#v", got)
	}
}
