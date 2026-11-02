package chat

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"gorm.io/gorm"
)

// Called only from the guarded, disposable MySQL fixture in security_mysql_test.go.
func testOutboundRetryMySQL(t *testing.T, ctx context.Context, db *gorm.DB, svc *Service) {
	t.Run("outbound retries bind full intent and serialize concurrent requests", func(t *testing.T) {
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		request := OutboundRequest{Type: "TEXT", Text: "retry-one-intent", ClientMsgID: "retry-concurrent-one"}
		var before legacy.ConversationMember
		must(db.Where("conversationId=1 AND userId=20").Take(&before).Error)
		const workers = 12
		var wg sync.WaitGroup
		ids := make(chan string, workers)
		failures := make(chan error, workers)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result, err := svc.PrepareOutbound(ctx, 1, 10, request)
				if err != nil {
					failures <- err
					return
				}
				ids <- result.Message.ID
			}()
		}
		wg.Wait()
		close(ids)
		close(failures)
		for err := range failures {
			t.Fatal(err)
		}
		unique := map[string]bool{}
		for id := range ids {
			unique[id] = true
		}
		if len(unique) != 1 {
			t.Fatalf("same intent produced %d distinct messages", len(unique))
		}
		var id string
		for value := range unique {
			id = value
		}
		var count int64
		must(db.Model(&legacy.MessageRecord{}).Where("conversationId=1 AND senderId=10 AND clientMessageId=?", request.ClientMsgID).Count(&count).Error)
		var after legacy.ConversationMember
		must(db.Where("conversationId=1 AND userId=20").Take(&after).Error)
		if count != 1 || after.UnreadCount != before.UnreadCount+1 {
			t.Fatalf("retry duplicated message/unread: records=%d unread_delta=%d", count, after.UnreadCount-before.UnreadCount)
		}
		changed := request
		changed.Text = "other-body"
		widthChanged := request
		widthChanged.Width = 1 // even an unused parameter belongs to this intent
		for _, different := range []OutboundRequest{changed, widthChanged} {
			_, err := svc.PrepareOutbound(ctx, 1, 10, different)
			var conflict *Error
			if !errors.As(err, &conflict) || conflict.Status != 409 {
				t.Fatalf("changed request did not conflict: %T", err)
			}
		}
		otherActor, err := svc.PrepareOutbound(ctx, 1, 20, request)
		must(err)
		otherConversation, err := svc.PrepareOutbound(ctx, 2, 10, request)
		must(err)
		if otherActor.Message.ID == id || otherConversation.Message.ID == id {
			t.Fatal("retry crossed actor/conversation namespace")
		}
		messageID, err := strconv.ParseInt(id, 10, 64)
		must(err)
		must(svc.ConfirmClientDelivery(ctx, 10, 1, messageID, request.ClientMsgID, "sdk-first-delivery", time.Now().UTC()))
		readAt := time.Now().UTC().Truncate(time.Millisecond)
		must(db.Model(&legacy.MessageRecord{}).Where("id=?", messageID).Update("readAt", readAt).Error)
		confirmed, err := svc.PrepareOutbound(ctx, 1, 10, request)
		must(err)
		if confirmed.Message.ID != id || confirmed.Message.DeliveryStatus != "SENT" ||
			confirmed.Message.ExternalMsgID != "sdk-first-delivery" || confirmed.Message.ReadAt == nil {
			t.Fatal("retry lost authoritative SDK/read receipt")
		}
		must(db.Where("conversationId=1 AND userId=20").Take(&after).Error)
		if after.UnreadCount != before.UnreadCount+1 {
			t.Fatal("confirmed replay bumped unread")
		}
		must(db.Model(&legacy.MessageRecord{}).Where("id=?", messageID).Update("status", "DELETED").Error)
		if _, err := svc.PrepareOutbound(ctx, 1, 10, request); err == nil {
			t.Fatal("retry resurrected a deleted message")
		}
		must(db.Model(&legacy.MessageRecord{}).Where("conversationId=1 AND senderId=10 AND clientMessageId=?", request.ClientMsgID).Count(&count).Error)
		if count != 1 {
			t.Fatal("deleted replay created a new message")
		}
	})

	t.Run("shared global key collision returns private conflict", func(t *testing.T) {
		// Exercise a real MySQL duplicate-key response without altering the shared
		// production schema or assuming its index layout. The trigger is fixture-only.
		err := db.Exec(`CREATE TRIGGER motion_duplicate_outbound BEFORE INSERT ON MessageRecord FOR EACH ROW
		BEGIN IF NEW.clientMessageId = 'retry-global-collision' THEN
		SIGNAL SQLSTATE '23000' SET MYSQL_ERRNO=1062, MESSAGE_TEXT='isolated duplicate';
		END IF; END`).Error
		if err != nil {
			t.Fatal(err)
		}
		defer db.Exec("DROP TRIGGER motion_duplicate_outbound")
		_, err = svc.PrepareOutbound(ctx, 1, 10, OutboundRequest{Text: "collision", ClientMsgID: "retry-global-collision"})
		var conflict *Error
		if !errors.As(err, &conflict) || conflict.Status != 409 {
			t.Fatalf("duplicate key did not return safe conflict: %T", err)
		}
		var count int64
		if err := db.Model(&legacy.MessageRecord{}).Where("clientMessageId=?", "retry-global-collision").Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatal("duplicate failure left a message")
		}
	})

	t.Run("outbound unread failure rolls back insertion and conversation touch", func(t *testing.T) {
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
		}
		var before legacy.Conversation
		must(db.First(&before, 1).Error)
		callback := "motion:reject-unread"
		must(db.Callback().Raw().Before("gorm:raw").Register(callback, func(tx *gorm.DB) {
			if strings.Contains(tx.Statement.SQL.String(), "UPDATE ConversationMember SET unreadCount = unreadCount + 1") {
				tx.AddError(fmt.Errorf("injected isolated unread failure"))
			}
		}))
		defer db.Callback().Raw().Remove(callback)
		request := OutboundRequest{Text: "must rollback", ClientMsgID: "retry-rollback-one"}
		if _, err := svc.PrepareOutbound(ctx, 1, 10, request); err == nil {
			t.Fatal("failed unread mutation was ignored")
		}
		var count int64
		must(db.Model(&legacy.MessageRecord{}).Where("clientMessageId=?", request.ClientMsgID).Count(&count).Error)
		var after legacy.Conversation
		must(db.First(&after, 1).Error)
		sameTime := before.LastMessageAt == nil && after.LastMessageAt == nil ||
			before.LastMessageAt != nil && after.LastMessageAt != nil && before.LastMessageAt.Equal(*after.LastMessageAt)
		if count != 0 || !sameTime {
			t.Fatal("transaction left a message or conversation timestamp behind")
		}
		must(db.Callback().Raw().Remove(callback))
		result, err := svc.PrepareOutbound(ctx, 1, 10, request)
		must(err)
		if result.Message.ID == "" {
			t.Fatal("clean retry after rollback failed")
		}
	})
}
