package party

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

type fakeStore struct {
	categoriesRows []legacy.PartyCategory
	statsRows      []categoryStat
	roomRows       []roomRow
	previewRows    []previewRow
	total          int64
	lastQuery      ListQuery
}

func (f *fakeStore) categories(context.Context) ([]legacy.PartyCategory, error) {
	return f.categoriesRows, nil
}
func (f *fakeStore) categoryStats(context.Context) ([]categoryStat, error) {
	return f.statsRows, nil
}
func (f *fakeStore) rooms(_ context.Context, query ListQuery) ([]roomRow, int64, error) {
	f.lastQuery = query
	return f.roomRows, f.total, nil
}
func (f *fakeStore) previews(context.Context, []int64) ([]previewRow, error) {
	return f.previewRows, nil
}
func (f *fakeStore) addFavorite(context.Context, int64, int64) error    { return nil }
func (f *fakeStore) removeFavorite(context.Context, int64, int64) error { return nil }
func (f *fakeStore) isFavorite(context.Context, int64, int64) (bool, error) {
	return false, nil
}

func TestCategoriesIncludesEmptyItemsAndTotals(t *testing.T) {
	older := time.Date(2026, 9, 14, 10, 0, 0, 0, time.UTC)
	latest := older.Add(time.Hour)
	store := &fakeStore{
		categoriesRows: []legacy.PartyCategory{
			{ID: "MUSIC", Label: "音乐", Enabled: true, SortOrder: 10, UpdatedAt: latest},
			{ID: "CHAT", Label: "闲聊", Enabled: true, SortOrder: 20, UpdatedAt: older},
		},
		statsRows: []categoryStat{{Category: "MUSIC", OpenRoomCount: 2, ActiveMemberCount: 7}},
	}
	result, err := (&Service{store: store}).Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || result.Items[1].OpenRoomCount != 0 {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Totals.OpenRoomCount != 2 || result.Totals.ActiveMemberCount != 7 {
		t.Fatalf("totals = %#v", result.Totals)
	}
	if result.Version == nil || *result.Version != "2026-09-14T11:00:00.000Z" {
		t.Fatalf("version = %#v", result.Version)
	}
}

func TestRoomsPreservesBigIDsAndLimitsPreviews(t *testing.T) {
	conversationID := int64(9007199254740992)
	badCover := "https://cdn.wemogu.net/forbidden.png"
	room := legacy.PartyRoom{
		ID: 9007199254740993, OwnerUserID: 9007199254740994, ConversationID: &conversationID,
		Title: "点唱房", Category: "MUSIC", CoverURL: &badCover, Status: "OPEN", Visibility: "PUBLIC",
		Capacity: 20, SeatCount: 8,
	}
	store := &fakeStore{roomRows: []roomRow{{PartyRoom: room, OwnerID: room.OwnerUserID, OwnerNickname: "房主", ListenerCount: 8}}, total: 21}
	for index := 0; index < 7; index++ {
		store.previewRows = append(store.previewRows, previewRow{RoomID: room.ID, UserID: int64(index + 1), Nickname: "听众"})
	}
	result, err := (&Service{store: store}).Rooms(context.Background(), ListQuery{Page: 2, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	got := result.Items[0]
	if got.ID != "9007199254740993" || got.OwnerUserID != "9007199254740994" || *got.ConversationID != "9007199254740992" {
		t.Fatalf("ids were changed: %#v", got)
	}
	if got.CoverURL != nil || len(got.PreviewMembers) != 5 || !result.HasMore {
		t.Fatalf("room presentation = %#v, hasMore=%v", got, result.HasMore)
	}
}

func TestRegisterRoutesAndValidatesPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeStore{}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(response.RequestIDKey, "req-party")
		c.Next()
	})
	Register(router, &Service{store: store}, func(c *gin.Context) { c.Next() })

	request := httptest.NewRequest(http.MethodGet, "/api/party/rooms?category=MUSIC&page=2&pageSize=10", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || store.lastQuery.Category != "MUSIC" || store.lastQuery.Page != 2 || store.lastQuery.PageSize != 10 {
		t.Fatalf("status=%d query=%#v body=%s", recorder.Code, store.lastQuery, recorder.Body.String())
	}
	var success struct {
		Data struct {
			Items []any `json:"items"`
		} `json:"data"`
		Meta struct {
			RequestID  string `json:"requestId"`
			Pagination *struct {
				NextCursor *string `json:"nextCursor"`
				HasMore    bool    `json:"hasMore"`
			} `json:"pagination"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &success); err != nil {
		t.Fatal(err)
	}
	if success.Data.Items == nil || success.Meta.RequestID != "req-party" || success.Meta.Pagination == nil || success.Meta.Pagination.HasMore {
		t.Fatalf("rooms envelope = %s", recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/party/categories", nil)
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("categories status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var categories struct {
		Data struct {
			Items []any `json:"items"`
		} `json:"data"`
		Meta struct {
			RequestID  string `json:"requestId"`
			Pagination any    `json:"pagination"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &categories); err != nil {
		t.Fatal(err)
	}
	if categories.Data.Items == nil || categories.Meta.RequestID != "req-party" || categories.Meta.Pagination != nil {
		t.Fatalf("categories envelope = %s", recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/party/rooms?pageSize=51", nil)
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var failure struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &failure); err != nil {
		t.Fatal(err)
	}
	if failure.Error.Code != "VALIDATION_FAILED" || failure.Error.Message == "" || failure.Error.RequestID != "req-party" {
		t.Fatalf("error body = %s", recorder.Body.String())
	}

	for _, path := range []string{
		"/api/party/rooms?unknown=1",
		"/api/party/rooms?page=1&page=2",
	} {
		request = httptest.NewRequest(http.MethodGet, path, nil)
		recorder = httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("GET %s status=%d body=%s", path, recorder.Code, recorder.Body.String())
		}
	}
}
