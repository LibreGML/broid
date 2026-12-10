// Package presence tracks foreground sessions and publishes changes to observers.
package presence

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	TTL         = 45 * time.Second // Compatibility window for the legacy HTTP client.
	socketTTL   = 24 * time.Second
	dbBumpMin   = 60 * time.Second
	legacyLease = "http"
)

type Tracker struct {
	rdb    redis.UniversalClient
	prefix string
	db     *gorm.DB
	broker broker
}

func New(rdb redis.UniversalClient, prefix string, db *gorm.DB) *Tracker {
	return &Tracker{rdb: rdb, prefix: prefix, db: db}
}

func (t *Tracker) Heartbeat(ctx context.Context, userID int64) error {
	if t == nil || t.rdb == nil || userID <= 0 {
		return t.bumpLastActive(ctx, userID)
	}
	if _, err := t.changeLease(ctx, userID, legacyLease, "renew", TTL); err != nil {
		return err
	}
	return t.recordActivity(ctx, userID)
}

func (t *Tracker) Leave(ctx context.Context, userID int64) error {
	if t == nil || t.rdb == nil || userID <= 0 {
		return nil
	}
	_, err := t.changeLease(ctx, userID, legacyLease, "leave", 0)
	return err
}

func (t *Tracker) Online(ctx context.Context, userID int64) bool {
	return t.OnlineMany(ctx, []int64{userID})[userID]
}

func (t *Tracker) OnlineMany(ctx context.Context, ids []int64) map[int64]bool {
	out, _ := t.onlineMany(ctx, ids)
	return out
}

// Membership is evaluated at read time as well as on expiry publication: an expired
// lease can never appear online while the expiry worker is recovering.
var readOnline = redis.NewScript(redisNow + `
local result = {}
for i = 1, #KEYS, 2 do
    local online = redis.call('EXISTS', KEYS[i+1]) > 0
        or redis.call('ZCOUNT', KEYS[i], '(' .. now, '+inf') > 0
    result[#result+1] = online and 1 or 0
end
return result`)

func (t *Tracker) onlineMany(ctx context.Context, ids []int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(ids))
	if t == nil || t.rdb == nil || len(ids) == 0 {
		return out, nil
	}
	keys := make([]string, 0, len(ids)*2)
	for _, id := range ids {
		uid := strconv.FormatInt(id, 10)
		keys = append(keys, t.leasePrefix()+uid, t.legacyPrefix()+uid)
	}
	values, err := readOnline.Run(ctx, t.rdb, keys).Int64Slice()
	if err != nil {
		return nil, err
	}
	for i, id := range ids {
		out[id] = id > 0 && values[i] == 1
	}
	return out, nil
}

func (t *Tracker) recordActivity(ctx context.Context, userID int64) error {
	if t.db == nil {
		return nil
	}
	ok, err := t.rdb.SetNX(ctx, t.prefix+"presence:bump:"+strconv.FormatInt(userID, 10), "1", dbBumpMin).Result()
	if err != nil || !ok {
		return err
	}
	return t.bumpLastActive(ctx, userID)
}

func (t *Tracker) bumpLastActive(ctx context.Context, userID int64) error {
	if t == nil || t.db == nil || userID <= 0 {
		return nil
	}
	return t.db.WithContext(ctx).Exec(
		"UPDATE `User` SET `lastActiveAt` = ? WHERE `id` = ?", time.Now().UTC(), userID,
	).Error
}
