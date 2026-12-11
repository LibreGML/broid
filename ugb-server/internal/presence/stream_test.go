package presence

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/auth"
)

func TestStreamInitialSnapshotIncludesSelf(t *testing.T) {
	tr := testReplica(t, miniredis.RunT(t).Addr())
	router := gin.New()
	Register(router, tr, nil, testStreamAuth, nil)
	endpoint := testStreamURL(t, router)
	_, resp, err := websocket.DefaultDialer.Dial(endpoint, nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated upgrade: response=%v error=%v", resp, err)
	}
	defer resp.Body.Close()
	conn := openStream(t, endpoint, "42")
	snapshot := subscribe(t, conn, 1, "9007199254740993")
	peer, known := snapshot.Items["9007199254740993"]
	if !snapshot.Items["42"] || !known || peer {
		t.Fatalf("first snapshot must contain self online and the absent peer offline: %+v", snapshot)
	}
}

func TestStreamPushesAcrossReplicasAndTracksLastDevice(t *testing.T) {
	rdbAddr := miniredis.RunT(t).Addr()
	one := testReplica(t, rdbAddr)
	two := testReplica(t, rdbAddr)
	var hidden atomic.Bool
	privacy := func(_ context.Context, ids []int64) (map[int64]time.Time, error) {
		if hidden.Load() && len(ids) == 1 && ids[0] == 84 {
			return map[int64]time.Time{84: {}}, nil
		}
		return nil, nil
	}
	urlOne := testStreamEndpoint(t, one, privacy)
	urlTwo := testStreamEndpoint(t, two, privacy)
	viewer := openStream(t, urlOne, "42")
	if subscribe(t, viewer, 1, "84").Items["84"] {
		t.Fatal("peer started online")
	}
	first := openStream(t, urlTwo, "84")
	subscribe(t, first, 1)
	assertDelta(t, viewer, 1, "84", true)
	second := openStream(t, urlOne, "84")
	subscribe(t, second, 1)
	_ = first.Close()
	waitFor(t, func() bool { return one.rdb.ZCard(t.Context(), one.leasePrefix()+"84").Val() == 1 })
	if !subscribe(t, viewer, 2, "84").Items["84"] {
		t.Fatal("closing one device marked the peer offline")
	}

	hidden.Store(true)
	two.VisibilityChanged(t.Context(), 84)
	assertDelta(t, viewer, 2, "84", false)
	if !subscribe(t, second, 2).Items["84"] {
		t.Fatal("the hidden user must still see their own status")
	}
	hidden.Store(false)
	two.VisibilityChanged(t.Context(), 84)
	assertDelta(t, viewer, 2, "84", true)
	_ = second.Close()
	assertDelta(t, viewer, 2, "84", false)
}

func TestStreamPublishesExpiredLeaseWithoutClientRequest(t *testing.T) {
	mr := miniredis.RunT(t)
	now := time.Now()
	mr.SetTime(now)
	tr := testReplica(t, mr.Addr())
	url := testStreamEndpoint(t, tr, func(context.Context, []int64) (map[int64]time.Time, error) {
		return nil, nil
	})
	viewer := openStream(t, url, "42")
	if err := tr.renewSocket(t.Context(), 84, "expired-replica"); err != nil {
		t.Fatal(err)
	}
	mr.SetTime(now.Add(time.Second))
	if !subscribe(t, viewer, 1, "84").Items["84"] {
		t.Fatal("active lease missing from initial snapshot")
	}
	if err := tr.renewSocket(t.Context(), 42, "healthy-connection"); err != nil {
		t.Fatal(err)
	}
	mr.SetTime(now.Add(socketTTL + time.Millisecond))
	assertDelta(t, viewer, 1, "84", false)
}

func testReplica(t *testing.T, addr string) *Tracker {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	tr := New(rdb, "ugb:test:", nil)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		tr.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		_ = rdb.Close()
	})
	waitFor(t, func() bool {
		w := tr.broker.join()
		if w == nil {
			return false
		}
		tr.broker.leave(w)
		return true
	})
	return tr
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); !cond(); {
		if time.Now().After(deadline) {
			t.Fatal("presence condition timed out")
		}
		time.Sleep(time.Millisecond)
	}
}

func testStreamAuth(c *gin.Context) {
	id, err := strconv.ParseInt(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "), 10, 64)
	if err != nil || id <= 0 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	c.Set("auth.identity", auth.Identity{ID: id})
}

func testStreamEndpoint(t *testing.T, tr *Tracker, privacy func(context.Context, []int64) (map[int64]time.Time, error)) string {
	t.Helper()
	router := gin.New()
	h := handler{tracker: tr, onlinePrivacy: privacy}
	router.GET("/api/ugb/presence/stream", testStreamAuth, h.stream)
	return testStreamURL(t, router)
}

func testStreamURL(t *testing.T, router http.Handler) string {
	t.Helper()
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/ugb/presence/stream"
}

func openStream(t *testing.T, url, id string) *websocket.Conn {
	t.Helper()
	conn, resp, err := websocket.DefaultDialer.Dial(url, http.Header{"Authorization": {"Bearer " + id}})
	if err != nil {
		t.Fatalf("open foreground stream: %v (%v)", err, resp)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func subscribe(t *testing.T, conn *websocket.Conn, revision int, ids ...string) update {
	t.Helper()
	if err := conn.WriteJSON(watchRequest{Revision: revision, IDs: ids}); err != nil {
		t.Fatal(err)
	}
	msg := readUpdate(t, conn)
	if !msg.Snapshot || msg.Revision != revision {
		t.Fatalf("expected snapshot for revision %d, got %+v", revision, msg)
	}
	return msg
}

func assertDelta(t *testing.T, conn *websocket.Conn, revision int, peer string, online bool) {
	t.Helper()
	msg := readUpdate(t, conn)
	got, known := msg.Items[peer]
	if msg.Snapshot || msg.Revision != revision || !known || got != online || len(msg.Items) != 1 {
		t.Fatalf("expected revision %d, %s online=%v, got %+v", revision, peer, online, msg)
	}
}

func readUpdate(t *testing.T, conn *websocket.Conn) update {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var msg update
	if err := conn.ReadJSON(&msg); err != nil {
		t.Fatal(err)
	}
	return msg
}
