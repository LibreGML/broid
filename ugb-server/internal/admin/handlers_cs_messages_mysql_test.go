package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/cs"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// The exact row written by the admin reply endpoint must be visible through the
// same customer-facing CS service and incremental afterId feed used by Android.
func TestAdminReplyAppearsInClientCustomerServiceFeed(t *testing.T) {
	db := openMoneyFixture(t, "cs_admin_client_roundtrip")
	if err := db.AutoMigrate(&ugb.CsMessage{}); err != nil {
		t.Fatalf("create customer service message table: %v", err)
	}
	guestID := "g_verify_cs_admin_roundtrip_20261212"
	userRow := ugb.CsMessage{
		GuestID: &guestID, Role: "user", Content: "E2E user question",
		Category: "account", CreatedAt: time.Now().UTC(),
	}
	if err := db.Create(&userRow).Error; err != nil {
		t.Fatalf("insert test user message: %v", err)
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/cs/threads/g:"+guestID+"/reply", strings.NewReader(`{"content":"E2E admin reply"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "key", Value: "g:" + guestID}}
	handler{svc: NewService(db)}.csThreadReply(c)
	if w.Code != http.StatusCreated {
		t.Fatalf("admin reply status=%d body=%s", w.Code, w.Body.String())
	}

	customerService := cs.NewService(cs.New(db), db)
	items, err := customerService.ListAfter(context.Background(), 0, guestID, userRow.ID, 20)
	if err != nil {
		t.Fatalf("customer service afterId query: %v", err)
	}
	if len(items) != 1 || items[0].Role != "agent" || items[0].Content != "E2E admin reply" {
		t.Fatalf("reply not visible in client feed: %+v", items)
	}
}
