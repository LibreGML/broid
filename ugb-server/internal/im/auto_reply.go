package im

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/presence"
	"github.com/yougeban/ugb-server/internal/social"
	"github.com/yougeban/ugb-server/internal/vip"
)

// AutoReplyDeps wires offline auto-reply for C2C after-send / outbound prepare.
type AutoReplyDeps struct {
	DB       *gorm.DB
	Redis    redis.UniversalClient
	Prefix   string
	Presence *presence.Tracker
	Social   *social.Service
	Chat     *chat.Service
	IM       *Service
}

func (d AutoReplyDeps) ready() bool {
	return d.DB != nil && d.IM != nil && d.Presence != nil && d.Social != nil && d.Chat != nil
}

func (d AutoReplyDeps) cooldownKey(owner, peer int64) string {
	prefix := strings.TrimSpace(d.Prefix)
	if prefix == "" {
		prefix = "ugb:local:v1"
	}
	return fmt.Sprintf("%s:vip:autoreply:%d:%d", prefix, owner, peer)
}

// MaybeAutoReply sends at most one offline reply from receiver → sender.
// Persists a MessageRecord then pushes TIM with a signed envelope so the peer
// ChatActivity refresh shows the bubble (TIM-only ping is invisible in history).
func (d AutoReplyDeps) MaybeAutoReply(ctx context.Context, senderID, receiverID int64) {
	if !d.ready() || senderID <= 0 || receiverID <= 0 || senderID == receiverID {
		return
	}
	// Auto-reply only when the peer is not "foreground-online" (Redis presence).
	// App in OEM background / killed / home → leave → offline → may reply.
	// VIP 在线隐身：对外也是离线，同样可触发。
	rawOnline := d.Presence.Online(ctx, receiverID)
	if vip.AppearsOnline(ctx, d.DB, receiverID, rawOnline) {
		slog.Info("auto-reply skip", "reason", "receiver_in_foreground", "from", senderID, "to", receiverID, "rawOnline", rawOnline)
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

	delivery, perr := d.Chat.PersistAutoReply(ctx, receiverID, senderID, text)
	if perr != nil || delivery.Message == nil {
		slog.Warn("auto-reply persist failed", "from", receiverID, "to", senderID, "err", perr)
		if d.Redis != nil {
			_ = d.Redis.Del(ctx, d.cooldownKey(receiverID, senderID)).Err()
		}
		return
	}
	msg := delivery.Message
	env, eerr := d.IM.SignEnvelope(
		strconv.FormatInt(delivery.ConversationID, 10),
		strconv.FormatInt(msg.ID, 10),
		msg.ClientMessageID,
		strconv.FormatInt(receiverID, 10),
		strconv.FormatInt(senderID, 10),
		msg.ContentJSON,
	)
	if eerr != nil {
		slog.Warn("auto-reply envelope failed", "from", receiverID, "to", senderID, "err", eerr)
		// Still try a bare ping so the peer refreshes history (message is already in MySQL).
		if pingErr := d.IM.SendC2CTextAdmin(receiverID, senderID, text, ""); pingErr != nil {
			slog.Warn("auto-reply ping failed", "from", receiverID, "to", senderID, "err", pingErr)
			if d.Redis != nil {
				_ = d.Redis.Del(ctx, d.cooldownKey(receiverID, senderID)).Err()
			}
			return
		}
		slog.Info("auto-reply sent", "from", receiverID, "to", senderID, "rawOnline", rawOnline, "mode", "ping", "msgId", msg.ID)
		return
	}
	if err := d.IM.SendC2CTextAdmin(receiverID, senderID, text, EnvelopeJSON(env)); err != nil {
		slog.Warn("auto-reply send failed", "from", receiverID, "to", senderID, "err", err)
		if pingErr := d.IM.SendC2CTextAdmin(receiverID, senderID, text, ""); pingErr != nil {
			slog.Warn("auto-reply ping failed", "from", receiverID, "to", senderID, "err", pingErr)
			if d.Redis != nil {
				_ = d.Redis.Del(ctx, d.cooldownKey(receiverID, senderID)).Err()
			}
			return
		}
		slog.Info("auto-reply sent", "from", receiverID, "to", senderID, "rawOnline", rawOnline, "mode", "ping-fallback", "msgId", msg.ID)
		return
	}
	slog.Info("auto-reply sent", "from", receiverID, "to", senderID, "rawOnline", rawOnline, "mode", "envelope", "msgId", msg.ID)
}
