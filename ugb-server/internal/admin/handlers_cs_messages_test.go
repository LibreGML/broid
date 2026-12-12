package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openCSMessagesMock(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	db, err := gorm.Open(gormmysql.New(gormmysql.Config{
		Conn:                      raw,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	return db, mock
}

func TestCsThreadMessagesReturnsLatestChronologicallyAndSupportsOlderCursor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock := openCSMessagesMock(t)
	created := time.Date(2026, 12, 12, 1, 2, 3, 0, time.UTC)
	columns := []string{"id", "user_id", "guest_id", "role", "content", "category", "created_at"}
	mock.ExpectQuery("SELECT \\* FROM `ugb_cs_message` WHERE user_id = \\? ORDER BY id DESC LIMIT \\?").
		WithArgs(int64(7), 3).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(3, 7, nil, "agent", "newest", "manual", created).
			AddRow(2, 7, nil, "user", "middle", "account", created.Add(-time.Minute)).
			AddRow(1, 7, nil, "user", "older", "account", created.Add(-2*time.Minute)))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/cs/threads/u:7/messages?limit=2", nil)
	c.Params = gin.Params{{Key: "key", Value: "u:7"}}
	handler{svc: NewService(db)}.csThreadMessages(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var first struct {
		Data struct {
			Items []struct {
				ID        string    `json:"id"`
				Role      string    `json:"role"`
				Content   string    `json:"content"`
				Category  string    `json:"category"`
				CreatedAt time.Time `json:"createdAt"`
			} `json:"items"`
			HasMore bool `json:"hasMore"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &first); err != nil {
		t.Fatalf("decode newest page: %v", err)
	}
	if len(first.Data.Items) != 2 || first.Data.Items[0].ID != "2" || first.Data.Items[1].ID != "3" ||
		first.Data.Items[0].Content != "middle" || first.Data.Items[0].Role != "user" ||
		first.Data.Items[0].Category != "account" || !first.Data.Items[1].CreatedAt.Equal(created) || !first.Data.HasMore {
		t.Fatalf("newest page must be chronological and advertise older history: %+v", first.Data)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery("SELECT \\* FROM `ugb_cs_message` WHERE user_id = \\? AND id < \\? ORDER BY id DESC LIMIT \\?").
		WithArgs(int64(7), int64(2), 3).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, 7, nil, "user", "oldest", "account", created.Add(-2*time.Minute)))
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/cs/threads/u:7/messages?limit=2&beforeId=2", nil)
	c.Params = gin.Params{{Key: "key", Value: "u:7"}}
	handler{svc: NewService(db)}.csThreadMessages(c)
	if w.Code != http.StatusOK {
		t.Fatalf("older page status=%d body=%s", w.Code, w.Body.String())
	}
	var older struct {
		Data struct {
			Items []struct {
				ID        string    `json:"id"`
				Role      string    `json:"role"`
				Content   string    `json:"content"`
				Category  string    `json:"category"`
				CreatedAt time.Time `json:"createdAt"`
			} `json:"items"`
			HasMore bool `json:"hasMore"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &older); err != nil {
		t.Fatalf("decode older page: %v", err)
	}
	if len(older.Data.Items) != 1 || older.Data.Items[0].ID != "1" || older.Data.Items[0].Content != "oldest" || older.Data.HasMore {
		t.Fatalf("older page=%+v", older.Data)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCsThreadReplyPersistsAgentAndReturnsCamelCaseMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock := openCSMessagesMock(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `ugb_cs_message`").
		WithArgs(int64(7), nil, "agent", "已收到，我来帮您处理。", "manual", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(44, 1))
	mock.ExpectCommit()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/cs/threads/u:7/reply", strings.NewReader(`{"content":"  已收到，我来帮您处理。  "}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "key", Value: "u:7"}}
	handler{svc: NewService(db)}.csThreadReply(c)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var response struct {
		Data struct {
			ID        string `json:"id"`
			Role      string `json:"role"`
			Content   string `json:"content"`
			Category  string `json:"category"`
			UserID    int64  `json:"userId"`
			CreatedAt string `json:"createdAt"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode reply response: %v body=%s", err, w.Body.String())
	}
	if response.Data.ID != "44" || response.Data.Role != "agent" || response.Data.Content != "已收到，我来帮您处理。" ||
		response.Data.Category != "manual" || response.Data.UserID != 7 || response.Data.CreatedAt == "" {
		t.Fatalf("reply response fields=%+v", response.Data)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCsThreadMessagesRejectsInvalidCursor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock := openCSMessagesMock(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/cs/threads/u:7/messages?beforeId=bad", nil)
	c.Params = gin.Params{{Key: "key", Value: "u:7"}}
	handler{svc: NewService(db)}.csThreadMessages(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
