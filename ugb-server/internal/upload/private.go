package upload

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
)

func privateKind(rel string) bool {
	return strings.HasPrefix(rel, KindChatImage+"/") ||
		strings.HasPrefix(rel, KindChatVoice+"/") ||
		strings.HasPrefix(rel, KindChatVideo+"/")
}

// CanReadPrivateMedia does not treat possession of a URL as authorization.
// Upload owners may preview drafts. Other readers need a live, approved message
// in an active conversation they belong to. Burned/deleted media is never read.
func CanReadPrivateMedia(ctx context.Context, db *gorm.DB, actor int64, rel string) (bool, error) {
	if actor <= 0 || db == nil || !privateKind(rel) {
		return false, nil
	}
	var media ugb.Media
	if err := db.WithContext(ctx).Where("path=? AND status=?", rel, "NORMAL").Take(&media).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	if media.OwnerUserID == actor {
		return true, nil
	}
	urls := []string{PublicURL(rel), "/api/ugb/media/file/" + rel, "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/" + rel}
	var messageID int64
	err := db.WithContext(ctx).Table("MessageRecord AS m").Select("m.id").
		Joins("JOIN ConversationMember cm ON cm.conversationId=m.conversationId AND cm.userId=?", actor).
		Joins("JOIN Conversation c ON c.id=m.conversationId AND c.status='ACTIVE'").
		Where("m.status='NORMAL' AND m.auditStatus='APPROVED'").
		Where("m.type IN ('IMAGE','AUDIO','VOICE','VIDEO','FLASH','FLASH_IMAGE')").
		Where("COALESCE(JSON_UNQUOTE(JSON_EXTRACT(IF(JSON_VALID(m.contentJson),m.contentJson,'{}'),'$.flashStatus')),'PENDING')<>'DESTROYED'").
		Where("JSON_UNQUOTE(JSON_EXTRACT(IF(JSON_VALID(m.contentJson),m.contentJson,'{}'),'$.url')) IN ? OR JSON_UNQUOTE(JSON_EXTRACT(IF(JSON_VALID(m.contentJson),m.contentJson,'{}'),'$.thumbUrl')) IN ?", urls, urls).
		Where("(m.type NOT IN ('FLASH','FLASH_IMAGE') AND COALESCE(JSON_EXTRACT(IF(JSON_VALID(m.contentJson),m.contentJson,'{}'),'$.flash'),false)=false) OR (c.type='DIRECT' AND m.senderId<>?)", actor).
		Limit(1).Scan(&messageID).Error
	return messageID > 0, err
}

func (h *handler) privateRead(head bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := h.currentUser(c)
		rel := strings.TrimPrefix(c.Param("filepath"), "/")
		allowed, err := CanReadPrivateMedia(c.Request.Context(), h.db, actor, rel)
		if !ok || err != nil || !allowed {
			// Conceal existence; a failed authorization must not redirect to a public URL.
			c.Status(404)
			return
		}
		c.Set("ugb.privateMedia", true)
		c.Header("Cache-Control", "private, no-store")
		if head {
			h.serveHead(c)
		} else {
			h.serve(c)
		}
	}
}
