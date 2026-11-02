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
func Reference(ctx context.Context, db *gorm.DB, actor int64, raw string, kinds []string, allowForward bool) (*ugb.Media, error) {
	rel, ok := ReferencePath(raw)
	if !ok {
		return nil, ErrMediaReference
	}
	var media ugb.Media
	err := db.WithContext(ctx).Where("path=? AND status=? AND kind IN ?", rel, "NORMAL", kinds).Take(&media).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMediaReference
	}
	if err != nil {
		return nil, err
	}
	if media.OwnerUserID == actor {
		return &media, nil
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
	return &media, nil
}
