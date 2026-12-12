package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func TestListCSThreadsReturnsUserNicknameAndAvatar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock := openCSMessagesMock(t)
	t.Setenv("PROFILE_MEDIA_PUBLIC_BASE_URL", "https://minip.jsxzygb.com/ugb-api")
	created := time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)
	columns := []string{"thread_key", "user_id", "guest_id", "nickname", "avatar_path", "category", "last_content", "last_at", "open"}
	mock.ExpectQuery("SELECT .* FROM ugb_cs_message m").
		WillReturnRows(sqlmock.NewRows(columns).AddRow(
			"u:42", int64(42), nil, "林小满", "avatar-sky.png", "account", "用户的消息预览", created, 1,
		))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/cs/threads", nil)
	handler{svc: NewService(db)}.listCSThreads(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var envelope struct {
		Data struct {
			Items []struct {
				Key         string `json:"key"`
				UserID      string `json:"userId"`
				GuestID     string `json:"guestId"`
				Nickname    string `json:"nickname"`
				AvatarURL   string `json:"avatarUrl"`
				LastContent string `json:"lastContent"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode: %v body=%s", err, w.Body.String())
	}
	if len(envelope.Data.Items) != 1 {
		t.Fatalf("items=%+v", envelope.Data.Items)
	}
	got := envelope.Data.Items[0]
	if got.Key != "u:42" || got.UserID != "42" || got.GuestID != "" || got.Nickname != "林小满" ||
		got.AvatarURL != "https://minip.jsxzygb.com/ugb-api/api/users/media/platform-avatars/avatar-sky.png" ||
		got.LastContent != "用户的消息预览" {
		t.Fatalf("thread profile not mapped: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
