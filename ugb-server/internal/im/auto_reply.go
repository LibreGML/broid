package im

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/presence"
	"github.com/yougeban/ugb-server/internal/social"
	"github.com/yougeban/ugb-server/internal/vip"
)

// AutoReplyDeps wires offline auto-reply for C2C after-send.
type AutoReplyDeps struct {
	DB       *gorm.DB
	Redis    redis.UniversalClient
	Prefix   string
	Presence *presence.Tracker
	Social   *social.Service
	IM       *Service
}

func (d AutoReplyDeps) ready() bool {
	return d.DB != nil && d.IM != nil && d.Presence != nil && d.Social != nil
}

func (d AutoReplyDeps) cooldownKey(owner, peer int64) string {
	prefix := strings.TrimSpace(d.Prefix)
	if prefix == "" {
		prefix = "ugb:local:v1"
	}
	return fmt.Sprintf("%s:vip:autoreply:%d:%d", prefix, owner, peer)
}

// MaybeAutoReply sends at most one offline reply from receiver → sender.
func (d AutoReplyDeps) MaybeAutoReply(ctx context.Context, senderID, receiverID int64) {
	if !d.ready() || senderID <= 0 || receiverID <= 0 || senderID == receiverID {
		return
	}
	// Match what peers see: raw offline OR VIP 在线隐身 (appears offline) both qualify.
	rawOnline := d.Presence.Online(ctx, receiverID)
	if vip.AppearsOnline(ctx, d.DB, receiverID, rawOnline) {
		slog.Info("auto-reply skip", "reason", "receiver_appears_online", "from", senderID, "to", receiverID, "rawOnline", rawOnline)
		return
	}
	cfg, err := vip.LoadAutoReply(ctx, d.DB, receiverID)
	if err != nil {
		slog.Warn("auto-reply load failed", "userId", receiverID, "err", err)
		return
	}
	if !cfg.Enabled {
		slog.Info("auto-reply skip", "reason", "disabled_or_inactive", "userId", receiverID, "active", cfg.Active)
		return
	}
	text := vip.EffectiveAutoReplyText(cfg)
	if text == "" {
		slog.Info("auto-reply skip", "reason", "empty_text", "userId", receiverID)
		return
	}
	if cfg.Scope != vip.AutoReplyScopeAll {
		friends, ferr := d.Social.AreFriends(ctx, senderID, receiverID)
		if ferr != nil {
			slog.Warn("auto-reply friend check failed", "err", ferr)
			return
		}
		if friends {
			slog.Info("auto-reply skip", "reason", "friends_scope", "from", senderID, "to", receiverID)
			return
		}
	}

	if d.Redis != nil {
		ok, rerr := d.Redis.SetNX(ctx, d.cooldownKey(receiverID, senderID), "1", 24*time.Hour).Result()
		if rerr != nil {
			slog.Warn("auto-reply cooldown redis failed", "err", rerr)
			return
		}
		if !ok {
			slog.Info("auto-reply skip", "reason", "cooldown", "from", senderID, "to", receiverID)
			return
		}
	}

	if err := d.IM.SendC2CTextAdmin(receiverID, senderID, text, ""); err != nil {
		slog.Warn("auto-reply send failed", "from", receiverID, "to", senderID, "err", err)
		if d.Redis != nil {
			_ = d.Redis.Del(ctx, d.cooldownKey(receiverID, senderID)).Err()
		}
		return
	}
	slog.Info("auto-reply sent", "from", receiverID, "to", senderID, "rawOnline", rawOnline)
}
