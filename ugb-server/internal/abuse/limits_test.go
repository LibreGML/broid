package abuse

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Exercise the actual middleware on isolated Redis, including normal send
// bursts, per-resource reads, header contracts and its supported rollback flag.
func TestRealRedisNormalTrafficAndRetryContract(t *testing.T) {
	addr := os.Getenv("UGB_AUTH_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("isolated Redis not configured")
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") || !strings.HasSuffix(addr, ":26379") {
		t.Fatal("refusing non-isolated Redis")
	}
	c := redis.NewClient(&redis.Options{Addr: addr})
	defer c.Close()
	ctx := context.Background()
	if c.Ping(ctx).Err() != nil {
		t.Fatal("isolated Redis unavailable")
	}
	t.Setenv("UGB_RASP_MODE", "report")
	t.Setenv("UGB_ABUSE_LIMITS", "")
	prefix := fmt.Sprintf("ugb:test:traffic:%d:", time.Now().UnixNano())
	defer func() {
		var cursor uint64
		for {
			keys, next, err := c.Scan(ctx, cursor, prefix+"*", 100).Result()
			if err != nil {
				return
			}
			if len(keys) > 0 {
				c.Del(ctx, keys...)
			}
			cursor = next
			if cursor == 0 {
				return
			}
		}
	}()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	check := func(g *gin.Context) {
		release, ok := Apply(g, c, prefix, 991)
		if !ok {
			return
		}
		defer release()
		g.Status(204)
	}
	r.POST("/api/conversations/:id/messages/text", check)
	r.POST("/api/ugb/gift/send", check)
	r.GET("/api/ugb/gomoku/:id", check)
	call := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	for i := 0; i < 120; i++ {
		if call("POST", "/api/conversations/42/messages/text").Code != 204 {
			t.Fatalf("normal chat budget rejected at %d", i)
		}
	}
	w := call("POST", "/api/conversations/42/messages/text")
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("missing 429 or retry header")
	}
	for i := 0; i < 10; i++ {
		if call("POST", "/api/ugb/gift/send").Code != 204 {
			t.Fatal("normal ten-gift burst rejected")
		}
	}
	// Pin this test-only window's expiry: a loaded CI host can take >1s
	// for eleven HTTP calls, which is valid traffic across two real windows.
	c.Del(ctx, prefix+"abuse:991:asset-burst")
	for i := 0; i < 10; i++ {
		n, err := counter.Run(ctx, c, []string{prefix + "abuse:991:asset-burst"}, 60, 10).Int()
		if err != nil || n != 0 {
			t.Fatal("normal asset counter failed", err)
		}
	}
	if w := call("POST", "/api/ugb/gift/send"); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("gift burst rejection contract absent")
	}
	for i := 0; i < 10; i++ {
		if call("GET", "/api/ugb/gomoku/42").Code != 204 {
			t.Fatal("normal read burst rejected")
		}
	}
	// The deterministic Redis script test separately verifies the exact burst
	// and 200ms refill; wall-clock HTTP calls can legitimately span refills.
	if call("GET", "/api/ugb/gomoku/43").Code != 204 {
		t.Fatal("resource buckets unexpectedly shared")
	}
	time.Sleep(250 * time.Millisecond)
	if call("GET", "/api/ugb/gomoku/42").Code != 204 {
		t.Fatal("5/sec normal polling did not refill")
	}
	t.Setenv("UGB_ABUSE_LIMITS", "off")
	if call("POST", "/api/conversations/42/messages/text").Code != 204 {
		t.Fatal("frequency rollback flag did not restore normal action")
	}
}

func TestBudgetClassification(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		count        int
	}{
		{"GET", "/api/party/rooms/:roomId", 1},
		{"GET", "/api/ugb/fight/:id", 1},
		{"POST", "/api/conversations/:id/messages/text", 1},
		{"POST", "/api/ugb/gift/send", 2},
		{"POST", "/api/ugb/drawguess/:id/strokes", 2},
		{"GET", "/api/users/me", 0},
	} {
		if got := len(budgets(tc.method, tc.path, "test")); got != tc.count {
			t.Fatalf("%s %s: %d", tc.method, tc.path, got)
		}
	}
}

func TestRealRedisTokenBucketAndUploadLeases(t *testing.T) {
	addr := os.Getenv("UGB_AUTH_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("isolated Redis not configured")
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") || !strings.HasSuffix(addr, ":26379") {
		t.Fatal("refusing non-isolated Redis endpoint")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatal("isolated Redis unavailable")
	}
	base := "ugb:test:security-g:" + strconv.FormatInt(time.Now().UnixNano(), 10)
	keys := []string{base + ":reads", base + ":leases", base + ":window"}
	defer client.Del(ctx, keys...)
	for i := 0; i < 10; i++ {
		n, err := readBucket.Run(ctx, client, keys[:1], 1000).Int()
		if err != nil || n != 0 {
			t.Fatalf("normal burst rejected %d %v", n, err)
		}
	}
	if n, err := readBucket.Run(ctx, client, keys[:1], 1000).Int(); err != nil || n != 1 {
		t.Fatalf("burst unbounded %d %v", n, err)
	}
	if n, err := readBucket.Run(ctx, client, keys[:1], 1200).Int(); err != nil || n != 0 {
		t.Fatalf("5/sec refill failed %d %v", n, err)
	}
	for i := 0; i < 3; i++ {
		n, err := acquire.Run(ctx, client, keys[1:2], 1000, 181000, strconv.Itoa(i)).Int()
		if err != nil || n != 1 {
			t.Fatal("upload concurrency rejected too early", err)
		}
	}
	if n, err := acquire.Run(ctx, client, keys[1:2], 1000, 181000, "four").Int(); err != nil || n != 0 {
		t.Fatal("fourth concurrent upload admitted", err)
	}
	if err := client.ZRem(ctx, keys[1], "1").Err(); err != nil {
		t.Fatal(err)
	}
	if n, err := acquire.Run(ctx, client, keys[1:2], 1000, 181000, "replacement").Int(); err != nil || n != 1 {
		t.Fatal("released lease not reusable", err)
	}
	for i := 0; i < 30; i++ {
		n, err := counter.Run(ctx, client, keys[2:], 600, 30).Int()
		if err != nil || n != 0 {
			t.Fatal("upload budget failed", err)
		}
	}
	if n, err := counter.Run(ctx, client, keys[2:], 600, 30).Int(); err != nil || n < 1 {
		t.Fatal("upload count limit failed", err)
	}
	if ttl, err := client.TTL(ctx, keys[2]).Result(); err != nil || ttl <= 0 || ttl > 600*time.Second {
		t.Fatal("unbounded rate-limit storage", err)
	}
}

func TestRealRedisConfirmedCooldownModes(t *testing.T) {
	addr := os.Getenv("UGB_AUTH_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("isolated Redis not configured")
	}
	if !strings.HasPrefix(addr, "127.0.0.1:") || !strings.HasSuffix(addr, ":26379") {
		t.Fatal("refusing non-isolated Redis")
	}
	c := redis.NewClient(&redis.Options{Addr: addr})
	defer c.Close()
	ctx := context.Background()
	if err := c.Ping(ctx).Err(); err != nil {
		t.Fatal("isolated Redis unavailable")
	}
	base := "ugb:test:cooldown:" + strconv.FormatInt(time.Now().UnixNano(), 10) + ":"
	keys := cooldownKeys(base, "chat")
	defer c.Del(ctx, keys...)
	for _, mode := range []string{"off", "report"} {
		t.Setenv("UGB_RASP_MODE", mode)
		for i := 0; i < 5; i++ {
			noteViolation(ctx, c, base, "chat")
		}
		if n, _ := c.Exists(ctx, keys...).Result(); n != 0 {
			t.Fatal("non-limit mode stored penalties")
		}
	}
	t.Setenv("UGB_RASP_MODE", "limit")
	if currentCooldown(ctx, c, base, "chat") != 0 {
		t.Fatal("normal traffic penalized")
	}
	noteViolation(ctx, c, base, "chat")
	if currentCooldown(ctx, c, base, "chat") != 0 {
		t.Fatal("first existing-budget violation penalized")
	}
	noteViolation(ctx, c, base, "chat")
	if n := currentCooldown(ctx, c, base, "chat"); n < 1 || n > 3 {
		t.Fatal("confirmed cooldown missing or unbounded", n)
	}
	for _, name := range []string{"read:game:1", "login", "rtc", "risk-report"} {
		noteViolation(ctx, c, base, name)
		if currentCooldown(ctx, c, base, name) != 0 {
			t.Fatal("non-abuse operation penalized")
		}
	}
	if ttl, err := c.TTL(ctx, keys[0]).Result(); err != nil || ttl <= 0 || ttl > 60*time.Second {
		t.Fatal("unbounded confirmed-violation state", err)
	}
	t.Setenv("UGB_RASP_MODE", "report")
	if currentCooldown(ctx, c, base, "chat") != 0 {
		t.Fatal("mode rollback failed")
	}
}
