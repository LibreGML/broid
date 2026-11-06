package upload

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
)

var ErrMediaReference = errors.New("media not found")
var ErrMediaAuditPending = errors.New("media audit pending")
var ErrMediaAuditBlocked = errors.New("media audit blocked")

func ReferencePath(raw string) (string, bool) {
	if len(raw) == 0 || len(raw) > 4096 {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" {
		return "", false
	}
	for _, prefix := range []string{PublicURL(""), "/api/ugb/media/file/", "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/"} {
		if !strings.HasPrefix(raw, prefix) {
			continue
		}
		rel := strings.TrimPrefix(raw, prefix)
		if rel != "" && path.Clean(rel) == rel && !strings.HasPrefix(rel, "/") && !strings.Contains(rel, "..") && !strings.ContainsAny(rel, "\\%:\x00") {
			return rel, true
		}
	}
	return "", false
}

// Reference preserves ordinary forwarding: a non-owner may forward an existing
// non-flash message from a conversation they can read. Knowing a URL alone is
// insufficient. Flash sends and public posts always require ownership.
// Gated images must be NORMAL (audit PASS) before attach/publish.
func Reference(ctx context.Context, db *gorm.DB, actor int64, raw string, kinds []string, allowForward bool) (*ugb.Media, error) {
	media, err := lookupMediaByURL(ctx, db, raw)
	if err != nil {
		return nil, err
	}
	if !kindAllowed(media.Kind, kinds) {
		return nil, ErrMediaReference
	}
	switch strings.ToUpper(media.Status) {
	case "AUDITING":
		return nil, ErrMediaAuditPending
	case "QUARANTINE", "BLOCKED":
		return nil, ErrMediaAuditBlocked
	case "NORMAL":
	default:
		return nil, ErrMediaReference
	}
	if media.OwnerUserID == actor {
		return media, nil
	}
	if !allowForward {
		return nil, ErrMediaReference
	}
	var count int64
	err = db.WithContext(ctx).Table("MessageRecord AS m").
		Joins("JOIN ConversationMember cm ON cm.conversationId=m.conversationId AND cm.userId=?", actor).
		Joins("JOIN Conversation c ON c.id=m.conversationId AND c.status='ACTIVE'").
		Where("m.status<>'DELETED' AND m.type IN ('IMAGE','AUDIO','VOICE')").
		Where("COALESCE(JSON_EXTRACT(m.contentJson,'$.flash'),false)=false").
		Where("JSON_UNQUOTE(JSON_EXTRACT(m.contentJson,'$.url'))=? OR JSON_UNQUOTE(JSON_EXTRACT(m.contentJson,'$.thumbUrl'))=?", raw, raw).Limit(1).Count(&count).Error
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, ErrMediaReference
	}
	return media, nil
}

func lookupMediaByURL(ctx context.Context, db *gorm.DB, raw string) (*ugb.Media, error) {
	raw = strings.TrimSpace(raw)
	var media ugb.Media
	if rel, ok := ReferencePath(raw); ok {
		err := db.WithContext(ctx).Where("path = ?", rel).Take(&media).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMediaReference
		}
		if err != nil {
			return nil, err
		}
		return &media, nil
	}
	// CDN / stored public_url after PASS.
	err := db.WithContext(ctx).Where("public_url = ?", raw).Take(&media).Error
	if err == nil {
		return &media, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if u, parseErr := url.Parse(raw); parseErr == nil && u.Path != "" {
		key := strings.TrimPrefix(u.EscapedPath(), "/")
		if key != "" {
			err = db.WithContext(ctx).Where("object_key = ?", key).Take(&media).Error
			if err == nil {
				return &media, nil
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
		}
	}
	return nil, ErrMediaReference
}

func kindAllowed(kind string, kinds []string) bool {
	if len(kinds) == 0 {
		return true
	}
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}
