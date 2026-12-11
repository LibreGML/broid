package presence

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const redisNow = `
local clock = redis.call('TIME')
local now = tonumber(clock[1])*1000 + math.floor(tonumber(clock[2])/1000)
`

var errTooManySessions = errors.New("too many foreground sessions")

// The expiry index and the event are updated in the lease transaction. The index
// retains a deadline even if Redis expires the data key or the API replica dies.
const leaseTransaction = `
local function change(leases, legacy, deadlines, uid, topic, op, id, ttl)
local announced = redis.call('ZSCORE', deadlines, uid)
if op == 'expire' and (not announced or tonumber(announced) > now) then return 1 end
redis.call('ZREMRANGEBYSCORE', leases, '-inf', now)
local before = redis.call('ZCARD', leases) > 0 or redis.call('EXISTS', legacy) > 0
if op == 'renew' then
    if id == 'http' then
        redis.call('PSETEX', legacy, ttl, '1')
    else
        if not redis.call('ZSCORE', leases, id) and redis.call('ZCARD', leases) >= 8 then return 0 end
        redis.call('ZADD', leases, now + ttl, id)
    end
elseif op == 'leave' then
    if id == 'http' then
        redis.call('DEL', legacy)
    else
        redis.call('ZREM', leases, id)
    end
end
local latest = redis.call('ZREVRANGE', leases, 0, 0, 'WITHSCORES')
local limit = tonumber(latest[2]) or 0
if limit > 0 then redis.call('PEXPIREAT', leases, limit + 60000) end
local legacyTTL = redis.call('PTTL', legacy)
if legacyTTL >= 0 then limit = math.max(limit, now + math.max(1, legacyTTL)) end
if limit > 0 then
    redis.call('ZADD', deadlines, limit, uid)
    if not before or not announced then redis.call('PUBLISH', topic, uid) end
else
    redis.call('ZREM', deadlines, uid)
    if before or announced then redis.call('PUBLISH', topic, uid) end
end
return 1
end`

var leaseScript = redis.NewScript(redisNow + leaseTransaction + `
return change(KEYS[1], KEYS[2], KEYS[3], ARGV[1], ARGV[2], ARGV[3], ARGV[4], tonumber(ARGV[5]))`)

var expiryScript = redis.NewScript(redisNow + leaseTransaction + `
local ids = redis.call('ZRANGEBYSCORE', KEYS[1], '-inf', now, 'LIMIT', 0, 128)
for _, uid in ipairs(ids) do
    change(ARGV[1] .. uid, ARGV[2] .. uid, KEYS[1], uid, ARGV[3], 'expire', '', 0)
end
return #ids`)

func (t *Tracker) leasePrefix() string  { return t.prefix + "presence:sessions:" }
func (t *Tracker) legacyPrefix() string { return t.prefix + "presence:user:" }
func (t *Tracker) deadlines() string    { return t.prefix + "presence:deadlines" }
func (t *Tracker) topic() string        { return t.prefix + "presence:changes" }

func (t *Tracker) changeLease(ctx context.Context, userID int64, id, op string, ttl time.Duration) (bool, error) {
	uid := strconv.FormatInt(userID, 10)
	result, err := leaseScript.Run(ctx, t.rdb, []string{t.leasePrefix() + uid, t.legacyPrefix() + uid, t.deadlines()},
		uid, t.topic(), op, id, ttl.Milliseconds()).Int()
	return result == 1, err
}

func (t *Tracker) renewSocket(ctx context.Context, userID int64, id string) error {
	ok, err := t.changeLease(ctx, userID, id, "renew", socketTTL)
	if err == nil && !ok {
		return errTooManySessions
	}
	return err
}

func (t *Tracker) expireLeases(ctx context.Context) (int, error) {
	return expiryScript.Run(ctx, t.rdb, []string{t.deadlines()},
		t.leasePrefix(), t.legacyPrefix(), t.topic()).Int()
}
