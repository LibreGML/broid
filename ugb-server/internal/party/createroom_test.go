package party

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

func enabledCategory() *legacy.PartyCategory {
	return &legacy.PartyCategory{ID: "CITY_WALK", Label: "交友", Enabled: true, SortOrder: 10}
}

func createRequest() CreateRoomRequest {
	return CreateRoomRequest{
		Title: "测试房间", Category: "CITY_WALK", Visibility: "PUBLIC",
		Capacity: 20, SeatCount: 8,
	}
}

func createService(tx *fakeMembershipTx) *Service {
	tx.category = enabledCategory()
	return joinService(tx)
}

func TestCreateRoomBuildsRoomSeatsOwnerAndAudit(t *testing.T) {
	tx := newFakeTx(nil)
	created, err := createService(tx).CreateRoom(context.Background(), 9007199254740995, createRequest())
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "9007199254740000" || created.OwnerUserID != "9007199254740995" {
		t.Fatalf("ids = %#v", created)
	}
	if created.Status != "OPEN" || created.Visibility != "PUBLIC" || created.Capacity != 20 || created.SeatCount != 8 {
		t.Fatalf("room = %#v", created)
	}
	if !strings.HasPrefix(created.RTCRoomKey, "party-") || len(created.RTCRoomKey) != len("party-")+32 {
		t.Fatalf("rtcRoomKey = %s", created.RTCRoomKey)
	}
	if created.Owner.ID != "9007199254740995" || created.Owner.Nickname == "" || len(created.PreviewMembers) != 1 {
		t.Fatalf("owner = %#v", created.Owner)
	}
	if created.ListenerCount != 1 || created.ConversationID != nil {
		t.Fatalf("listeners/conversation = %#v", created)
	}
	if len(tx.seats) != 8 {
		t.Fatalf("seats = %d", len(tx.seats))
	}
	host := tx.seats[1]
	if host == nil || host.OccupantMemberID == nil {
		t.Fatalf("host seat = %#v", host)
	}
	for seatNo := 2; seatNo <= 8; seatNo++ {
		seat := tx.seats[int64(seatNo)]
		if seat == nil || seat.Status != "OPEN" || seat.Muted || seat.OccupantMemberID != nil {
			t.Fatalf("seat %d = %#v", seatNo, seat)
		}
	}
	ownerRows := 0
	for _, member := range tx.members {
		if member.Role == "OWNER" && member.Status == "ACTIVE" {
			ownerRows++
		}
	}
	if ownerRows != 1 {
		t.Fatalf("owner members = %d", ownerRows)
	}
	actions := make([]string, 0, len(tx.audits))
	for _, audit := range tx.audits {
		actions = append(actions, audit.Action)
	}
	if len(actions) < 1 || actions[len(actions)-1] != "ROOM_CREATED" {
		t.Fatalf("audits = %#v", tx.audits)
	}
}

func TestCreateRoomPrivateHashesPassword(t *testing.T) {
	tx := newFakeTx(nil)
	request := createRequest()
	request.Visibility = "PRIVATE"
	request.Password = "party123"
	created, err := createService(tx).CreateRoom(context.Background(), 9007199254740995, request)
	if err != nil {
		t.Fatal(err)
	}
	stored := tx.room.PasswordHash
	if stored == nil || bcrypt.CompareHashAndPassword([]byte(*stored), []byte("party123")) != nil {
		t.Fatalf("passwordHash mismatch: %v", stored)
	}
	if strings.Contains(created.ID, *stored) {
		t.Fatal("hash leaked into wire")
	}
}

func TestCreateRoomRejectsWhenOpenExists(t *testing.T) {
	tx := newFakeTx(nil)
	service := createService(tx)
	first, err := service.CreateRoom(context.Background(), 9007199254740995, createRequest())
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateRoom(context.Background(), 9007199254740995, createRequest())
	if codeOf(err) != "PARTY_ROOM_ALREADY_OPEN" {
		t.Fatalf("second create err = %v", err)
	}
	mine, mineErr := service.MyOpenRoom(context.Background(), 9007199254740995)
	if mineErr != nil {
		t.Fatal(mineErr)
	}
	if mine == nil || mine.ID != first.ID {
		t.Fatalf("mine-open = %#v want %s", mine, first.ID)
	}
	createdCount := 0
	for _, a := range tx.audits {
		if a.Action == "ROOM_CREATED" {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Fatalf("ROOM_CREATED audits=%d want 1", createdCount)
	}
}

func TestMyOpenRoomEmpty(t *testing.T) {
	tx := newFakeTx(nil)
	mine, err := createService(tx).MyOpenRoom(context.Background(), 9007199254740995)
	if err != nil {
		t.Fatal(err)
	}
	if mine != nil {
		t.Fatalf("expected nil, got %#v", mine)
	}
}

func TestCreateRoomValidations(t *testing.T) {
	tx := newFakeTx(nil)
	service := createService(tx)

	bad := createRequest()
	bad.Capacity = 4
	bad.SeatCount = 8
	if _, err := service.CreateRoom(context.Background(), 1, bad); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("capacity err = %v", err)
	}

	private := createRequest()
	private.Visibility = "PRIVATE"
	if _, err := service.CreateRoom(context.Background(), 1, private); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("private password err = %v", err)
	}

	public := createRequest()
	public.Password = "oops"
	if _, err := service.CreateRoom(context.Background(), 1, public); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("public password err = %v", err)
	}

	missing := createRequest()
	missing.Category = "NOPE"
	if _, err := service.CreateRoom(context.Background(), 1, missing); codeOf(err) != "PARTY_CATEGORY_INVALID" {
		t.Fatalf("category err = %v", err)
	}

	disabled := newFakeTx(nil)
	disabled.category = &legacy.PartyCategory{ID: "CITY_WALK", Enabled: false}
	if _, err := joinService(disabled).CreateRoom(context.Background(), 1, createRequest()); codeOf(err) != "PARTY_CATEGORY_INVALID" {
		t.Fatalf("disabled category err = %v", err)
	}

	tooManySeats := createRequest()
	tooManySeats.SeatCount = 9
	if _, err := service.CreateRoom(context.Background(), 1, tooManySeats); codeOf(err) != "VALIDATION_FAILED" {
		t.Fatalf("seat range err = %v", err)
	}
}

func TestCreateRoomDatabaseErrorPropagates(t *testing.T) {
	tx := newFakeTx(nil)
	tx.category = enabledCategory()
	tx.failOn = "CreateSeats"
	if _, err := joinService(tx).CreateRoom(context.Background(), 1, createRequest()); err == nil {
		t.Fatal("expected raw store error")
	}
}

func TestCreateRoomRouteWireContract(t *testing.T) {
	tx := newFakeTx(nil)
	service := createService(tx)
	router := newMembershipRouter(t, service, 9007199254740995)

	recorder := doJSON(router, http.MethodPost, "/api/party/rooms",
		`{"title":"测试房间","category":"CITY_WALK","capacity":20,"seatCount":8,"unknown":1}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d", recorder.Code)
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms", `{"category":"CITY_WALK"}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("missing title status=%d", recorder.Code)
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms", `{"title":"测试房间","category":"CITY_WALK"}`)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			ID         string `json:"id"`
			Status     string `json:"status"`
			RTCRoomKey string `json:"rtcRoomKey"`
			Owner      struct {
				ID string `json:"id"`
			} `json:"owner"`
		} `json:"data"`
		Meta struct {
			RequestID string `json:"requestId"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data.ID == "" || envelope.Data.Status != "OPEN" || envelope.Data.Owner.ID != "9007199254740995" {
		t.Fatalf("create envelope = %s", recorder.Body.String())
	}

	// Defaults apply when optional fields are absent: seatCount 8 rows exist.
	if len(tx.seats) != 8 {
		t.Fatalf("default seats = %d", len(tx.seats))
	}

	// The freshly created room answers the discovery contract on join.
	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740000/join", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("owner rejoin status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
