package notice

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type fakeStore struct {
	rows  []ugb.Notice
	total int64
}

func (f *fakeStore) ListPublished(_ context.Context, page, limit int, noticeType string) ([]ugb.Notice, int64, error) {
	filtered := f.rows
	if noticeType != "" {
		filtered = nil
		for _, row := range f.rows {
			if row.NoticeType == noticeType {
				filtered = append(filtered, row)
			}
		}
	}
	start := (page - 1) * limit
	end := start + limit
	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], f.total, nil
}

func (f *fakeStore) Transact(_ context.Context, fn func(store Store) error) error { return fn(f) }

func (f *fakeStore) ListUserNotices(context.Context, int64, int, int) ([]ugb.UserNotice, int64, error) {
	return nil, 0, nil
}
func (f *fakeStore) UnreadUserNoticeCount(context.Context, int64) (int64, error) { return 0, nil }
func (f *fakeStore) MarkAllUserNoticesRead(context.Context, int64) error         { return nil }
func (f *fakeStore) InsertUserNotice(context.Context, *ugb.UserNotice) error     { return nil }
func (f *fakeStore) SystemFeed(context.Context, int64, int, int) ([]feedRow, int64, error) {
	return nil, 0, nil
}

func TestListOrdersNewestFirstWithPagination(t *testing.T) {
	base := time.Date(2026, 9, 17, 8, 0, 0, 0, time.UTC)
	store := &fakeStore{total: 3}
	for i := 0; i < 3; i++ {
		publish := base.Add(time.Duration(i) * time.Hour)
		store.rows = append(store.rows, ugb.Notice{
			ID: int64(100 - i), Title: "公告", Content: "内容", NoticeType: "SYSTEM",
			Status: 1, PublishAt: &publish, CreatedAt: publish,
		})
	}
	list, err := NewService(store).List(context.Background(), 1, 20, "")
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != 3 || len(list.Items) != 3 || list.Page != 1 || list.Limit != 20 {
		t.Fatalf("list = %#v", list)
	}
	// Newest first: id 100 (highest) comes first.
	if list.Items[0].ID != "100" || list.Items[2].ID != "98" {
		t.Fatalf("order = %v/%v", list.Items[0].ID, list.Items[2].ID)
	}

	// Page 2 with limit 2 returns the remaining single row.
	list, err = NewService(store).List(context.Background(), 2, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].ID != "98" {
		t.Fatalf("page2 = %#v", list.Items)
	}
}

func TestListValidatesPage(t *testing.T) {
	service := NewService(&fakeStore{})
	if _, err := service.List(context.Background(), 0, 20, ""); err == nil {
		t.Fatal("page 0 accepted")
	}
	if _, err := service.List(context.Background(), 1, 99, ""); err == nil {
		t.Fatal("limit 99 accepted")
	}
}

func TestNoticeRoutesWireContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeStore{total: 1}
	publish := time.Date(2026, 9, 17, 8, 0, 0, 0, time.UTC)
	store.rows = []ugb.Notice{{
		ID: 1, Title: "维护公告", Content: "今晚维护", NoticeType: "SYSTEM",
		Status: 1, PublishAt: &publish, CreatedAt: publish,
	}}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(response.RequestIDKey, "req-notice")
		c.Next()
	})
	Register(router, NewService(store), func(c *gin.Context) { c.Next() })

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/notice/list?page=1&limit=20", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			Items []NoticeItem `json:"items"`
			Total int64        `json:"total"`
		} `json:"data"`
		Meta struct {
			RequestID string `json:"requestId"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data.Items) != 1 || envelope.Data.Items[0].Title != "维护公告" || envelope.Meta.RequestID != "req-notice" {
		t.Fatalf("envelope = %s", recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/notice/list?page=abc", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("bad page status=%d", recorder.Code)
	}
}
