package gift

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/party"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

type fakeStore struct {
	gifts   map[int64]*ugb.Gift
	records map[string]*ugb.GiftRecord
	wallets map[int64]*ugb.Wallet
	blocked map[[2]int64]bool
	recent  []RecentRecordRow
	failOn  string
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		gifts: map[int64]*ugb.Gift{
			1: {ID: 1, GiftCode: "rose", Name: "玫瑰", PriceDiamond: 1, Status: 1},
			2: {ID: 2, GiftCode: "rocket", Name: "火箭", PriceDiamond: 100, Status: 1},
			3: {ID: 3, GiftCode: "off", Name: "下架礼物", PriceDiamond: 5, Status: 0},
		},
		records: map[string]*ugb.GiftRecord{},
		wallets: map[int64]*ugb.Wallet{},
	}
}

func (f *fakeStore) Catalog(_ context.Context) ([]ugb.Gift, error) {
	gifts := make([]ugb.Gift, 0)
	for _, gift := range f.gifts {
		if gift.Status == 1 {
			gifts = append(gifts, *gift)
		}
	}
	sort.Slice(gifts, func(i, j int) bool {
		if gifts[i].SortOrder == gifts[j].SortOrder {
			return gifts[i].ID < gifts[j].ID
		}
		return gifts[i].SortOrder < gifts[j].SortOrder
	})
	return gifts, nil
}

func (f *fakeStore) GiftByID(_ context.Context, giftID int64) (*ugb.Gift, error) {
	if gift, ok := f.gifts[giftID]; ok && gift.Status == 1 {
		found := *gift
		return &found, nil
	}
	return nil, nil
}

func (f *fakeStore) RecordByNo(_ context.Context, recordNo string) (*ugb.GiftRecord, error) {
	if record, ok := f.records[recordNo]; ok {
		found := *record
		return &found, nil
	}
	return nil, nil
}

func (f *fakeStore) ResolveReceiver(_ context.Context, roomID, memberID, userID int64) (int64, int64, error) {
	if roomID > 0 && memberID > 0 {
		if userID > 0 && userID != memberID {
			return 0, 0, ErrInvalidRequest
		}
		return memberID, memberID, nil
	}
	return userID, memberID, nil
}

func (f *fakeStore) RecentRecords(_ context.Context, limit int) ([]RecentRecordRow, error) {
	if f.failOn == "RecentRecords" {
		return nil, context.DeadlineExceeded
	}
	if len(f.recent) > limit {
		return f.recent[:limit], nil
	}
	return f.recent, nil
}

func (f *fakeStore) EnsureWallet(_ context.Context, userID int64) error {
	if _, ok := f.wallets[userID]; !ok {
		f.wallets[userID] = &ugb.Wallet{UserID: userID}
	}
	return nil
}

func (f *fakeStore) WalletForUpdate(_ context.Context, userID int64) (*ugb.Wallet, error) {
	wallet, ok := f.wallets[userID]
	if !ok {
		return nil, nil
	}
	found := *wallet
	return &found, nil
}

func (f *fakeStore) DeductBalance(_ context.Context, userID, amount int64) (bool, error) {
	if f.failOn == "DeductBalance" {
		return false, errors.New("db down")
	}
	wallet, ok := f.wallets[userID]
	if !ok || wallet.BalanceDiamond < amount {
		return false, nil
	}
	wallet.BalanceDiamond -= amount
	return true, nil
}

func (f *fakeStore) CreditBalance(_ context.Context, userID, amount int64) error {
	if amount <= 0 {
		return ErrInvalidRequest
	}
	if err := f.EnsureWallet(context.Background(), userID); err != nil {
		return err
	}
	wallet, ok := f.wallets[userID]
	if !ok {
		return ErrWalletInvariant
	}
	wallet.BalanceDiamond += amount
	return nil
}

func (f *fakeStore) BlockedEitherWay(_ context.Context, userA, userB int64) (bool, error) {
	if f.blocked == nil {
		return false, nil
	}
	if f.blocked[[2]int64{userA, userB}] || f.blocked[[2]int64{userB, userA}] {
		return true, nil
	}
	return false, nil
}

func (f *fakeStore) InsertRecord(_ context.Context, record *ugb.GiftRecord) error {
	if _, exists := f.records[record.RecordNo]; exists {
		return errDuplicateRecord
	}
	stored := *record
	f.records[record.RecordNo] = &stored
	return nil
}

func (f *fakeStore) Transact(_ context.Context, fn func(store Store) error) error { return fn(f) }

type fakeMembership struct {
	active     bool
	roomOpen   bool
	receiverOK bool
	audits     []string
}

func (m *fakeMembership) ActiveMemberID(_ context.Context, _, _ int64) (int64, error) {
	if !m.roomOpen {
		return 0, party.RoomNotOpenError()
	}
	if !m.active {
		return 0, party.MemberNotActiveError()
	}
	return 77, nil
}

func (m *fakeMembership) RoomMemberActive(_ context.Context, _, _ int64) (bool, error) {
	return m.receiverOK, nil
}

func (m *fakeMembership) AppendGiftAudit(_ context.Context, _, _ int64, _ *int64, giftName string, count int, _ int64, _, _, _ string) error {
	m.audits = append(m.audits, giftName)
	return nil
}

func giftService(store Store, membership *fakeMembership) *Service {
	return NewService(store, membership)
}

func TestCatalogListsEnabledOnly(t *testing.T) {
	items, err := giftService(newFakeStore(), &fakeMembership{}).Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].GiftCode != "rose" || items[1].GiftCode != "rocket" {
		t.Fatalf("items = %#v", items)
	}
	if items[0].ID != "1" {
		t.Fatalf("wire id = %s", items[0].ID)
	}
}

func TestWalletLazilyCreatesZeroBalance(t *testing.T) {
	balance, err := giftService(newFakeStore(), &fakeMembership{}).Wallet(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if balance.UserID != "3" || balance.BalanceDiamond != 0 {
		t.Fatalf("balance = %#v", balance)
	}
}

func TestSendSettlesLedgerAndBalance(t *testing.T) {
	store := newFakeStore()
	membership := &fakeMembership{active: true, roomOpen: true, receiverOK: true}
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 500}
	service := giftService(store, membership)

	result, err := service.Send(context.Background(), 3, SendRequest{
		RoomID: 9007199254740993, GiftID: 2, Count: 2, ReceiverMemberID: 9, RequestID: "req-gift-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.RecordNo != "req-gift-1" || result.BalanceDiamond != 300 || result.TotalDiamond != 200 || result.GiftName != "火箭" {
		t.Fatalf("result = %#v", result)
	}
	if len(membership.audits) != 1 || membership.audits[0] != "火箭" {
		t.Fatalf("audits = %#v", membership.audits)
	}
}

func TestSendPrivateCreditsReceiverU(t *testing.T) {
	store := newFakeStore()
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 50}
	service := giftService(store, &fakeMembership{})
	result, err := service.Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 3, ReceiverUserID: 9, RequestID: "req-dm-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.CreditedU != 3 || result.BalanceU != 47 || result.ReceiverUserID != "9" {
		t.Fatalf("result = %#v", result)
	}
	if store.wallets[9] == nil || store.wallets[9].BalanceDiamond != 3 {
		t.Fatalf("receiver wallet = %#v", store.wallets[9])
	}
	// idempotent: no double credit
	_, err = service.Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 3, ReceiverUserID: 9, RequestID: "req-dm-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.wallets[9].BalanceDiamond != 3 || store.wallets[3].BalanceDiamond != 47 {
		t.Fatalf("after replay recv=%d sender=%d", store.wallets[9].BalanceDiamond, store.wallets[3].BalanceDiamond)
	}
}

func TestSendPrivateRequiresReceiver(t *testing.T) {
	store := newFakeStore()
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 50}
	_, err := giftService(store, &fakeMembership{}).Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 1, RequestID: "req-dm-missing",
	})
	if err != ErrReceiverRequired {
		t.Fatalf("err = %v", err)
	}
}

func TestSendIsIdempotentOnRepeatedRequestID(t *testing.T) {
	store := newFakeStore()
	membership := &fakeMembership{active: true, roomOpen: true}
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 300}
	service := giftService(store, membership)
	request := SendRequest{RoomID: 1, GiftID: 2, Count: 2, RequestID: "req-gift-1"}

	first, err := service.Send(context.Background(), 3, request)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := service.Send(context.Background(), 3, request)
	if err != nil {
		t.Fatal(err)
	}
	// The replay reports the current balance and writes no duplicate audit.
	if replay.BalanceDiamond != first.BalanceDiamond || replay.TotalDiamond != first.TotalDiamond {
		t.Fatalf("replay = %#v first = %#v", replay, first)
	}
	if store.wallets[3].BalanceDiamond != 100 || len(store.records) != 1 || len(membership.audits) != 1 {
		t.Fatalf("balance=%d records=%d audits=%d", store.wallets[3].BalanceDiamond, len(store.records), len(membership.audits))
	}
}

func TestSendInsufficientBalanceLeavesNoRecord(t *testing.T) {
	store := newFakeStore()
	membership := &fakeMembership{active: true, roomOpen: true}
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 1}
	service := giftService(store, membership)

	_, err := service.Send(context.Background(), 3, SendRequest{RoomID: 1, GiftID: 2, Count: 1, RequestID: "req-2"})
	if !errors.Is(err, ErrInsufficientBalance) {
		t.Fatalf("err = %v", err)
	}
	if len(store.records) != 0 || store.wallets[3].BalanceDiamond != 1 {
		t.Fatalf("state changed: records=%d balance=%d", len(store.records), store.wallets[3].BalanceDiamond)
	}
}

func TestSendValidations(t *testing.T) {
	store := newFakeStore()
	membership := &fakeMembership{active: true, roomOpen: true, receiverOK: true}
	service := giftService(store, membership)

	if _, err := service.Send(context.Background(), 3, SendRequest{RoomID: 1, GiftID: 1, Count: 0, RequestID: "r"}); !errors.Is(err, ErrInvalidCount) {
		t.Fatalf("count err = %v", err)
	}
	if _, err := service.Send(context.Background(), 3, SendRequest{RoomID: 1, GiftID: 1, Count: 1, RequestID: ""}); !errors.Is(err, ErrInvalidCount) {
		t.Fatalf("requestId err = %v", err)
	}
	if _, err := service.Send(context.Background(), 3, SendRequest{RoomID: 1, GiftID: 3, Count: 1, RequestID: "r2"}); !errors.Is(err, ErrGiftNotFound) {
		t.Fatalf("disabled gift err = %v", err)
	}

	membershipInactive := &fakeMembership{active: false, roomOpen: true}
	_, err := giftService(store, membershipInactive).Send(context.Background(), 3, SendRequest{RoomID: 1, GiftID: 1, Count: 1, RequestID: "r3"})
	if !party.IsMemberNotActive(err) {
		t.Fatalf("membership err = %v", err)
	}

	membershipReceiver := &fakeMembership{active: true, roomOpen: true, receiverOK: false}
	_, err = giftService(store, membershipReceiver).Send(context.Background(), 3, SendRequest{RoomID: 1, GiftID: 1, Count: 1, ReceiverMemberID: 9, RequestID: "r4"})
	if !errors.Is(err, ErrReceiverNotMember) {
		t.Fatalf("receiver err = %v", err)
	}
}

func giftRouter(t *testing.T, service *Service, membership *fakeMembership) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(response.RequestIDKey, "req-gift")
		c.Next()
	})
	Register(router, service, membership, func(c *gin.Context) { c.Next() },
		func(c *gin.Context) (int64, bool) { return 3, true })
	return router
}

func TestGiftRoutesWireContract(t *testing.T) {
	store := newFakeStore()
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 500}
	membership := &fakeMembership{active: true, roomOpen: true, receiverOK: true}
	router := giftRouter(t, giftService(store, membership), membership)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/gift/list", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("catalog status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var catalog struct {
		Data []CatalogItem `json:"data"`
		Meta struct {
			RequestID string `json:"requestId"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Data) != 2 || catalog.Meta.RequestID != "req-gift" {
		t.Fatalf("catalog envelope = %s", recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/wallet/me", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("wallet status=%d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/ugb/gift/send",
		strings.NewReader(`{"roomId":"9007199254740993","giftId":"2","count":2,"receiverMemberId":"9","requestId":"req-gift-1"}`)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("send status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var result struct {
		Data SendResult `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Data.RecordNo != "req-gift-1" || result.Data.BalanceDiamond != 300 {
		t.Fatalf("send result = %#v", result.Data)
	}

	membershipInactive := &fakeMembership{active: false, roomOpen: true}
	inactiveRouter := giftRouter(t, giftService(store, membershipInactive), membershipInactive)
	recorder = httptest.NewRecorder()
	inactiveRouter.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/ugb/gift/send",
		strings.NewReader(`{"roomId":"1","giftId":"2","count":2,"requestId":"req-gift-2"}`)))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("membership mapping status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestGiftRecentRoute(t *testing.T) {
	store := newFakeStore()
	title := "倾城之恋"
	nickname := "忽晚"
	now := time.Now().UTC()
	// Fake store already mimics gormStore.RecentRecords (OPEN+PUBLIC only).
	store.recent = []RecentRecordRow{
		{ID: 2, RecordNo: "r2", RoomID: 9007199254740993, RoomTitle: &title, SenderUserID: 3, SenderNickname: &nickname, GiftName: "星愿", GiftCount: 1, CreatedAt: now.Add(-time.Minute)},
		{ID: 1, RecordNo: "r1", RoomID: 12, GiftName: "玫瑰", GiftCount: 3, CreatedAt: now.Add(-2 * time.Minute)},
		// Stale row must be dropped by recentGiftMaxAge even if store returns it.
		{ID: 3, RecordNo: "r-old", RoomID: 99, GiftName: "过期玫瑰", GiftCount: 1, CreatedAt: now.Add(-3 * time.Hour)},
	}
	membership := &fakeMembership{active: true, roomOpen: true, receiverOK: true}
	router := giftRouter(t, giftService(store, membership), membership)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/gift/recent?limit=1", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("recent status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			Items []RecentGiftItem `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data.Items) != 1 {
		t.Fatalf("limit not applied: %s", recorder.Body.String())
	}
	first := envelope.Data.Items[0]
	if first.RoomID != "9007199254740993" || first.RoomTitle != "倾城之恋" ||
		first.SenderNickname != "忽晚" || first.GiftName != "星愿" || first.GiftCount != 1 || !first.Joinable {
		t.Fatalf("recent item mismatch: %+v", first)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/gift/recent?limit=8", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("fresh recent status=%d", recorder.Code)
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data.Items) != 2 {
		t.Fatalf("stale gift must be filtered, got %s", recorder.Body.String())
	}
	for _, item := range envelope.Data.Items {
		if item.RecordNo == "r-old" {
			t.Fatalf("stale gift leaked: %+v", item)
		}
	}

	store.recent = nil
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/gift/recent?limit=8", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("empty recent status=%d", recorder.Code)
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data.Items) != 0 {
		t.Fatalf("closed/private filtered feed must be empty, got %s", recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/gift/recent?limit=99", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("bad limit status=%d", recorder.Code)
	}

	store.failOn = "RecentRecords"
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/ugb/gift/recent", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("store failure status=%d", recorder.Code)
	}
}

func TestSendRejectsSelfGiftAndBlockedPeer(t *testing.T) {
	store := newFakeStore()
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 50}
	svc := giftService(store, &fakeMembership{active: true, roomOpen: true, receiverOK: true})
	if _, err := svc.Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 1, ReceiverUserID: 3, RequestID: "self-dm",
	}); !errors.Is(err, ErrSelfGift) {
		t.Fatalf("private self = %v", err)
	}
	if _, err := svc.Send(context.Background(), 3, SendRequest{
		RoomID: 1, GiftID: 1, Count: 1, ReceiverMemberID: 3, RequestID: "self-room",
	}); !errors.Is(err, ErrSelfGift) {
		t.Fatalf("room self = %v", err)
	}
	store.blocked = map[[2]int64]bool{{3, 9}: true}
	if _, err := svc.Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 1, ReceiverUserID: 9, RequestID: "blocked-dm",
	}); !errors.Is(err, ErrBlockedPeer) {
		t.Fatalf("blocked = %v", err)
	}
	if len(store.records) != 0 || store.wallets[3].BalanceDiamond != 50 {
		t.Fatalf("rejected sends mutated state records=%d bal=%d", len(store.records), store.wallets[3].BalanceDiamond)
	}
}

func TestSendLastUCoinOnlyOneWins(t *testing.T) {
	store := newFakeStore()
	store.wallets[3] = &ugb.Wallet{UserID: 3, BalanceDiamond: 1}
	svc := giftService(store, &fakeMembership{})
	ok, err := svc.Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 1, ReceiverUserID: 9, RequestID: "last-u-1",
	})
	if err != nil || ok.CreditedU != 1 || ok.BalanceU != 0 {
		t.Fatalf("first = %#v err=%v", ok, err)
	}
	_, err = svc.Send(context.Background(), 3, SendRequest{
		RoomID: 0, GiftID: 1, Count: 1, ReceiverUserID: 9, RequestID: "last-u-2",
	})
	if !errors.Is(err, ErrInsufficientBalance) {
		t.Fatalf("second = %v", err)
	}
	if store.wallets[3].BalanceDiamond != 0 || store.wallets[9].BalanceDiamond != 1 || len(store.records) != 1 {
		t.Fatalf("conservation fail sender=%d recv=%d records=%d",
			store.wallets[3].BalanceDiamond, store.wallets[9].BalanceDiamond, len(store.records))
	}
}
