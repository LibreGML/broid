package chat

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"gorm.io/gorm"
)

func testEditTextMySQL(t *testing.T, ctx context.Context, db *gorm.DB, svc *Service) {
	t.Run("edit owns original row and serializes competing revisions", func(t *testing.T) {
		must := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		must(db.Exec("CREATE TABLE IF NOT EXISTS ugb_conversation_clear (user_id BIGINT NOT NULL, conversation_id BIGINT NOT NULL, cleared_at DATETIME(3) NOT NULL, PRIMARY KEY(user_id, conversation_id))").Error)
		zero := int64(0)
		one := int64(1)
		created := time.Now().UTC().Truncate(time.Millisecond)
		read := created
		external := "existing-sdk-message"
		row := legacy.MessageRecord{ID: 900, ConversationID: 1, SenderID: 10, Type: "TEXT", ContentJSON: `{"text":"original","_ugbOutboundRequestHash":"preserved"}`, ClientMessageID: "edit-original", Status: "NORMAL", AuditStatus: "APPROVED", DeliveryStatus: "SENT", CreatedAt: created, ReadAt: &read, ExternalMessageID: &external}
		must(db.Create(&row).Error)
		var before int64
		must(db.Model(&legacy.MessageRecord{}).Count(&before).Error)
		var member legacy.ConversationMember
		must(db.Where("conversationId=1 AND userId=20").Take(&member).Error)
		for _, input := range []struct{ conv, actor, id int64 }{{1, 20, 900}, {1, 30, 900}, {2, 10, 900}, {1, 10, 999999}} {
			_, err := svc.EditText(ctx, input.conv, input.actor, input.id, EditTextRequest{"forbidden", &zero})
			var domain *Error
			if !errors.As(err, &domain) || domain.Status != 404 {
				t.Fatalf("foreign resource edit: %v", err)
			}
		}
		for _, request := range []EditTextRequest{{"", &zero}, {"new", nil}, {"ugb_gomoku:123", &zero}} {
			if _, err := svc.EditText(ctx, 1, 10, 900, request); err == nil {
				t.Fatal("invalid edit accepted")
			}
		}
		var wg sync.WaitGroup
		results := make(chan error, 2)
		for _, text := range []string{"version-a", "version-b"} {
			wg.Add(1)
			go func(text string) {
				defer wg.Done()
				_, e := svc.EditText(ctx, 1, 10, 900, EditTextRequest{text, &zero})
				results <- e
			}(text)
		}
		wg.Wait()
		close(results)
		ok, conflict := 0, 0
		for e := range results {
			var domain *Error
			if e == nil {
				ok++
			} else if errors.As(e, &domain) && domain.Status == 409 {
				conflict++
			} else {
				t.Fatal(e)
			}
		}
		if ok != 1 || conflict != 1 {
			t.Fatalf("concurrent edit successes=%d conflicts=%d", ok, conflict)
		}
		must(db.First(&row, 900).Error)
		var content map[string]any
		must(json.Unmarshal([]byte(row.ContentJSON), &content))
		winner := content["text"].(string)
		retry, e := svc.EditText(ctx, 1, 10, 900, EditTextRequest{winner, &zero})
		must(e)
		if retry.ID != "900" || retry.ContentJSON != row.ContentJSON {
			t.Fatal("lost-response retry changed message or revision")
		}
		if content["editedRevision"] != float64(1) || content["editedAt"] == nil || content["_ugbOutboundRequestHash"] != "preserved" {
			t.Fatal("edit metadata/fingerprint missing")
		}
		_, e = svc.EditText(ctx, 1, 10, 900, EditTextRequest{"final text", &one})
		must(e)
		page, e := svc.Messages(ctx, 1, 20, 0, 50)
		must(e)
		found := false
		for _, m := range page.Items {
			if m.ID == "900" {
				found = true
				if m.Content != "final text" {
					t.Fatal("recipient history has stale content")
				}
			}
		}
		if !found {
			t.Fatal("recipient cannot see original row")
		}
		must(db.Exec("CREATE TRIGGER edit_write_failure BEFORE UPDATE ON MessageRecord FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='fixture failure'").Error)
		two := int64(2)
		if _, e = svc.EditText(ctx, 1, 10, 900, EditTextRequest{"must roll back", &two}); e == nil {
			t.Fatal("failed persistence reported success")
		}
		must(db.Exec("DROP TRIGGER edit_write_failure").Error)
		must(db.First(&row, 900).Error)
		must(json.Unmarshal([]byte(row.ContentJSON), &content))
		if content["text"] != "final text" || content["editedRevision"] != float64(2) {
			t.Fatal("failed write changed text/revision")
		}
		var after int64
		must(db.Model(&legacy.MessageRecord{}).Count(&after).Error)
		var memberAfter legacy.ConversationMember
		must(db.Where("conversationId=1 AND userId=20").Take(&memberAfter).Error)
		must(db.First(&row, 900).Error)
		if after != before || memberAfter.UnreadCount != member.UnreadCount || !row.CreatedAt.Equal(created) || row.ReadAt == nil || !row.ReadAt.Equal(read) || row.ExternalMessageID == nil || *row.ExternalMessageID != external || row.ClientMessageID != "edit-original" {
			t.Fatal("edit created a new delivery or altered original metadata")
		}
		for _, change := range []map[string]any{{"senderId": 20}, {"type": "IMAGE"}, {"deliveryStatus": "PENDING"}, {"status": "DELETED"}, {"auditStatus": "REJECTED"}} {
			must(db.Model(&legacy.MessageRecord{}).Where("id=900").Updates(map[string]any{"senderId": 10, "type": "TEXT", "deliveryStatus": "SENT", "status": "NORMAL", "auditStatus": "APPROVED"}).Error)
			must(db.Model(&legacy.MessageRecord{}).Where("id=900").Updates(change).Error)
			if _, e = svc.EditText(ctx, 1, 10, 900, EditTextRequest{"blocked", &one}); e == nil {
				t.Fatalf("invalid message state accepted: %v", change)
			}
		}
		// Do not leave this independent fixture row visible to the authorization scenarios below.
		must(db.Delete(&legacy.MessageRecord{}, 900).Error)
	})
}
