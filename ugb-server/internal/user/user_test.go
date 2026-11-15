package user

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
)

type fakeStore struct {
	users       map[int64]*legacy.User
	avatarsList []legacy.PlatformAvatar
	active      map[int64]*legacy.PlatformAvatar
	isBlocked   bool
	postRows    []profilePost
	followers   int64
	following   int64
	updated     map[string]any
	ext         map[string]any
	photoCount  int64
}

func (f *fakeStore) user(_ context.Context, id int64) (*legacy.User, error) {
	row := f.users[id]
	if row == nil {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *row
	return &copy, nil
}

func (f *fakeStore) userByPublicID(_ context.Context, publicID string) (*legacy.User, error) {
	for _, row := range f.users {
		if row != nil && row.PublicID != nil && *row.PublicID == publicID {
			copy := *row
			return &copy, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeStore) activeAvatar(_ context.Context, id int64) (*legacy.PlatformAvatar, error) {
	row := f.active[id]
	if row == nil {
		return nil, gorm.ErrRecordNotFound
	}
	copy := *row
	return &copy, nil
}
func (f *fakeStore) followList(_ context.Context, _ int64, _ string) ([]FollowUser, error) {
	return []FollowUser{}, nil
}

func (f *fakeStore) avatarMedia(_ context.Context, _ int64) (*ugb.Media, error) {
	return nil, nil
}

func (f *fakeStore) setAvatarMedia(_ context.Context, _ int64, _ int64) error { return nil }

func (f *fakeStore) clearAvatarMedia(context.Context, int64) error { return nil }

func (f *fakeStore) backgroundMedia(context.Context, int64) (*ugb.Media, error) { return nil, nil }

func (f *fakeStore) setBackgroundMedia(_ context.Context, _ int64, _ int64) error { return nil }

func (f *fakeStore) clearBackgroundMedia(context.Context, int64) error { return nil }

func (f *fakeStore) ownedBackgroundMedia(_ context.Context, _ int64, mediaID int64) (*ugb.Media, error) {
	return &ugb.Media{ID: mediaID, OwnerUserID: 1, Kind: "background", Status: "NORMAL"}, nil
}

func (f *fakeStore) ownedAvatarMedia(_ context.Context, _ int64, mediaID int64) (*ugb.Media, error) {
	return &ugb.Media{ID: mediaID, OwnerUserID: 1, Kind: "avatar", Status: "NORMAL"}, nil
}

func (f *fakeStore) avatars(context.Context) ([]legacy.PlatformAvatar, error) {
	return f.avatarsList, nil
}

func (f *fakeStore) profileExt(context.Context, int64) (*ugb.UserExt, error) { return nil, nil }

func (f *fakeStore) upsertExtProfile(_ context.Context, _ int64, values map[string]any) error {
	if f.ext == nil {
		f.ext = map[string]any{}
	}
	for key, value := range values {
		f.ext[key] = value
	}
	return nil
}

func (f *fakeStore) photos(context.Context, int64) ([]photoRow, error) { return nil, nil }

func (f *fakeStore) ownedPhotoMedia(_ context.Context, _ int64, mediaID int64) (*ugb.Media, error) {
	return &ugb.Media{ID: mediaID, OwnerUserID: 1, Kind: "photo", Status: "NORMAL"}, nil
}

func (f *fakeStore) addPhoto(_ context.Context, _ int64, mediaID int64) (int64, error) {
	f.photoCount++
	return f.photoCount, nil
}

func (f *fakeStore) deletePhoto(context.Context, int64, int64) error { return nil }
func (f *fakeStore) recordProfileVisit(context.Context, int64, int64, time.Time) error {
	return nil
}
func (f *fakeStore) socialReadCursor(context.Context, int64) (time.Time, time.Time, error) {
	epoch := time.Unix(0, 0).UTC()
	return epoch, epoch, nil
}
func (f *fakeStore) markVisitorsRead(context.Context, int64, time.Time) error { return nil }
func (f *fakeStore) markFansRead(context.Context, int64, time.Time) error     { return nil }
func (f *fakeStore) visitorCount(context.Context, int64) (int64, error)       { return 0, nil }
func (f *fakeStore) newVisitorCount(context.Context, int64, time.Time) (int64, error) {
	return 0, nil
}
func (f *fakeStore) newFanCount(context.Context, int64, time.Time) (int64, error) { return 0, nil }
func (f *fakeStore) listInboundVisitors(context.Context, int64, int) ([]ProfileVisitorItem, error) {
	return nil, nil
}
func (f *fakeStore) listOutboundVisits(context.Context, int64, int) ([]ProfileVisitorItem, error) {
	return nil, nil
}
func (f *fakeStore) update(_ context.Context, id int64, values map[string]any) error {
	row := f.users[id]
	if row == nil {
		return gorm.ErrRecordNotFound
	}
	f.updated = values
	if value, ok := values["nickname"].(string); ok {
		row.Nickname = value
	}
	if value, ok := values["avatarId"]; ok {
		if value == nil {
			row.AvatarID = nil
		} else {
			id := value.(int64)
			row.AvatarID = &id
		}
	}
	if value, ok := values["city"]; ok {
		if value == nil {
			row.City = nil
		} else if s, ok := value.(string); ok {
			row.City = &s
		}
	}
	if value, ok := values["gender"]; ok {
		if value == nil {
			row.Gender = nil
		} else if s, ok := value.(string); ok {
			row.Gender = &s
		}
	}
	if value, ok := values["birthYear"]; ok {
		if value == nil {
			row.BirthYear = nil
		} else if y, ok := value.(int); ok {
			row.BirthYear = &y
		}
	}
	if value, ok := values["onboardingCompleted"].(bool); ok {
		row.OnboardingCompleted = value
	}
	return nil
}
func (f *fakeStore) blocked(context.Context, int64, int64) (bool, error) {
	return f.isBlocked, nil
}
func (f *fakeStore) blockedOneWay(context.Context, int64, int64) (bool, error) {
	// isBlocked 表示双向拉黑；Profile 用 one-way(对方→我) 决定是否隐藏。
	return f.isBlocked, nil
}
func (f *fakeStore) blockList(context.Context, int64) ([]BlockUser, error) {
	return []BlockUser{}, nil
}
func (f *fakeStore) block(context.Context, int64, int64) error   { return nil }
func (f *fakeStore) unblock(context.Context, int64, int64) error { return nil }
func (f *fakeStore) posts(context.Context, int64) ([]profilePost, error) {
	return f.postRows, nil
}
func (f *fakeStore) followCounts(context.Context, int64) (int64, int64, error) {
	return f.followers, f.following, nil
}

func (f *fakeStore) isFollowing(context.Context, int64, int64) (bool, error) {
	return false, nil
}

func (f *fakeStore) follow(context.Context, int64, int64) (bool, error) { return true, nil }
func (f *fakeStore) unfollow(context.Context, int64, int64) error { return nil }

func testUser(now time.Time) *legacy.User {
	publicID, bio, city := "YG10000001", "简介", "上海"
	lastActive := now.Add(-10 * time.Second)
	return &legacy.User{
		ID: 9007199254740993, PublicID: &publicID, Phone: "13800138000", Nickname: "旅行者小游",
		Role: "USER", Status: "ACTIVE", Bio: &bio, City: &city, InterestsJSON: `["旅行"]`, PurposesJSON: `["同城聊天"]`,
		NearbyVisible: true, StrangerGreetingEnabled: true, OnboardingCompleted: true, LastActiveAt: &lastActive,
	}
}

func TestMeUsesNestWireShapeAndStringID(t *testing.T) {
	now := time.Date(2026, 9, 14, 10, 0, 0, 0, time.UTC)
	row := testUser(now)
	avatarID := int64(42)
	row.AvatarID = &avatarID
	store := &fakeStore{users: map[int64]*legacy.User{row.ID: row}, active: map[int64]*legacy.PlatformAvatar{}}
	service := &Service{store: store, now: func() time.Time { return now }}

	got, err := service.Me(context.Background(), row.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "9007199254740993" || got.Phone != "138****8000" || !got.Online {
		t.Fatalf("unexpected me view: %#v", got)
	}
	if got.AvatarID == nil || *got.AvatarID != "42" || got.AvatarURL != nil {
		t.Fatalf("disabled/deleted avatar must retain id but hide URL: %#v", got.Profile)
	}
	if len(got.Interests) != 1 || got.Interests[0] != "旅行" || got.PendingProfile != nil {
		t.Fatalf("unexpected arrays or pending profile: %#v", got)
	}
}

func TestUpdateRejectsInactiveAvatarWithoutWriting(t *testing.T) {
	now := time.Now().UTC()
	row := testUser(now)
	store := &fakeStore{users: map[int64]*legacy.User{row.ID: row}, active: map[int64]*legacy.PlatformAvatar{}}
	service := &Service{store: store, now: func() time.Time { return now }}
	id := int64(99)
	avatar := &id
	_, err := service.Update(context.Background(), row.ID, updateInput{AvatarID: &avatar})
	if !errors.Is(err, errAvatarInvalid) {
		t.Fatalf("error = %v", err)
	}
	if store.updated != nil {
		t.Fatalf("inactive avatar caused update: %#v", store.updated)
	}
}

func TestUpdateWhitelistsAndTrimsFields(t *testing.T) {
	input, err := decodeUpdate(strings.NewReader(`{"nickname":"  新昵称  ","interests":[" 旅行 ","音乐"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if input.Nickname == nil || *input.Nickname != "新昵称" || input.Interests == nil || (*input.Interests)[0] != "旅行" {
		t.Fatalf("decoded = %#v", input)
	}
	if _, err := decodeUpdate(strings.NewReader(`{"status":"BANNED"}`)); err == nil {
		t.Fatal("admin field must be rejected")
	}
	if _, err := decodeUpdate(strings.NewReader(`{"onboardingCompleted":true}`)); !errors.Is(err, errProfileInvalid) {
		t.Fatalf("standalone onboarding error = %v", err)
	}
}

func TestDecodeUpdateEmptyOptionalStringsBecomeNull(t *testing.T) {
	input, err := decodeUpdate(strings.NewReader(`{"bio":"","city":"  ","voiceType":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if input.Bio == nil || *input.Bio != nil {
		t.Fatalf("empty bio must decode as null pointer, got %#v", input.Bio)
	}
	if input.City == nil || *input.City != nil {
		t.Fatalf("blank city must decode as null pointer, got %#v", input.City)
	}
}

func TestOnboardingRequiresCoreFieldsAllowsOptionalBlank(t *testing.T) {
	now := time.Date(2026, 11, 13, 10, 0, 0, 0, time.Local)
	row := testUser(now)
	row.OnboardingCompleted = false
	row.City = nil
	row.Gender = nil
	row.BirthYear = nil
	row.AvatarID = nil
	avatar := legacy.PlatformAvatar{ID: 7, Path: "avatar-01.png", Enabled: true}
	store := &fakeStore{
		users:  map[int64]*legacy.User{row.ID: row},
		active: map[int64]*legacy.PlatformAvatar{7: &avatar},
	}
	service := &Service{store: store, now: func() time.Time { return now }}

	nick := "新手小游"
	city := "上海"
	gender := "女"
	birthday := "2000-05-01"
	avatarID := int64(7)
	avatarPtr := &avatarID
	done := true

	// 缺城市 → 失败
	_, err := service.Update(context.Background(), row.ID, updateInput{
		Nickname: &nick, Gender: ptrToStrPtr(gender), Birthday: ptrToStrPtr(birthday),
		AvatarID: &avatarPtr, OnboardingCompleted: &done,
	})
	if !errors.Is(err, errProfileInvalid) {
		t.Fatalf("missing city error = %v", err)
	}

	// 必填齐全、选填全缺 → 成功
	_, err = service.Update(context.Background(), row.ID, updateInput{
		Nickname: &nick, City: ptrToStrPtr(city), Gender: ptrToStrPtr(gender),
		Birthday: ptrToStrPtr(birthday), AvatarID: &avatarPtr, OnboardingCompleted: &done,
	})
	if err != nil {
		t.Fatalf("minimal onboarding update failed: %v", err)
	}
	if !row.OnboardingCompleted {
		t.Fatal("onboardingCompleted not persisted")
	}

	// 带空选填也成功（bio/voice/persona 省略或空）
	row.OnboardingCompleted = false
	emptyPersona := []string{}
	_, err = service.Update(context.Background(), row.ID, updateInput{
		Nickname: &nick, City: ptrToStrPtr(city), Gender: ptrToStrPtr(gender),
		Birthday: ptrToStrPtr(birthday), AvatarID: &avatarPtr,
		PersonaTags: &emptyPersona, OnboardingCompleted: &done,
	})
	if err != nil {
		t.Fatalf("onboarding with empty persona failed: %v", err)
	}
}

func ptrToStrPtr(s string) **string {
	p := s
	pp := &p
	return &pp
}

func TestPublicProfileHidesBlockedUserAndStringifiesPostIDs(t *testing.T) {
	now := time.Now().UTC()
	row := testUser(now)
	store := &fakeStore{users: map[int64]*legacy.User{row.ID: row}, active: map[int64]*legacy.PlatformAvatar{}, isBlocked: true}
	service := &Service{store: store, now: func() time.Time { return now }}
	if _, err := service.Profile(context.Background(), 7, row.ID, false); !errors.Is(err, errBlocked) {
		t.Fatalf("blocked profile error = %v", err)
	}

	store.isBlocked = false
	store.postRows = []profilePost{{ID: 9007199254740992, UserID: row.ID, Content: "动态", MediaJSON: "[]", Status: "APPROVED", Visibility: "PUBLIC", CreatedAt: now, UpdatedAt: now}}
	store.followers, store.following = 3, 4
	got, err := service.Profile(context.Background(), 7, row.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Posts[0].ID != "9007199254740992" || got.Posts[0].UserID != "9007199254740993" || got.FollowersCount != 3 || got.DistanceLabel != "同城附近" {
		t.Fatalf("profile = %#v", got)
	}
}

func TestRegisterRoutesAndNestValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	row := testUser(now)
	store := &fakeStore{users: map[int64]*legacy.User{row.ID: row}, active: map[int64]*legacy.PlatformAvatar{}, avatarsList: []legacy.PlatformAvatar{{ID: 12, Path: "avatar-01.png", Enabled: true, SortOrder: 10}}}
	service := &Service{store: store, now: func() time.Time { return now }}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set(response.RequestIDKey, "req-1") })
	Register(router, service, func(c *gin.Context) {
		c.Set("auth.identity", auth.Identity{ID: row.ID, Role: "USER"})
		c.Next()
	})

	for _, path := range []string{"/api/users/me", "/api/users/me/avatar-presets", "/api/users/9007199254740993"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		responseRecorder := httptest.NewRecorder()
		router.ServeHTTP(responseRecorder, request)
		if responseRecorder.Code != 200 {
			t.Fatalf("GET %s returned %d: %s", path, responseRecorder.Code, responseRecorder.Body.String())
		}
	}

	request := httptest.NewRequest(http.MethodPatch, "/api/users/me", strings.NewReader(`{"role":"ADMIN"}`))
	request.Header.Set("Content-Type", "application/json")
	responseRecorder := httptest.NewRecorder()
	router.ServeHTTP(responseRecorder, request)
	if responseRecorder.Code != 400 {
		t.Fatalf("PATCH returned %d: %s", responseRecorder.Code, responseRecorder.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(responseRecorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "VALIDATION_ERROR" || body["reason"] != "USER_PROFILE_INVALID" || body["requestId"] != "req-1" {
		t.Fatalf("wrong Nest error body: %#v", body)
	}
}
