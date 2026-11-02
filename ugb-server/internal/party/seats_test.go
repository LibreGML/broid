package party

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// seatFixture builds an OPEN room with owner (user ...994) plus 8 seats and a
// listener member occupying nothing. Returns the tx and the listener member id.
func seatFixture() (*fakeMembershipTx, *legacy.PartyMember) {
	tx := newFakeTx(openRoom())
	owner := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740994, Role: "OWNER", Status: "ACTIVE"})
	listener := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740995, Role: "MEMBER", Status: "ACTIVE"})
	for seatNo := 1; seatNo <= 8; seatNo++ {
		tx.seats[int64(seatNo)] = &legacy.PartySeat{ID: int64(seatNo), RoomID: 9007199254740993, SeatNo: seatNo, Status: "OPEN"}
	}
	_ = owner
	return tx, listener
}

func seatActions(tx *fakeMembershipTx) *Service { return joinService(tx) }

func auditActions(tx *fakeMembershipTx) []string {
	actions := make([]string, 0, len(tx.audits))
	for _, event := range tx.audits {
		actions = append(actions, event.Action)
	}
	return actions
}

func TestApplyForSeatClaimsAndAudits(t *testing.T) {
	tx, listener := seatFixture()
	snapshot, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.ID != "2" || snapshot.SeatNo != 2 || snapshot.OccupantMemberID == nil || *snapshot.OccupantMemberID != idString(listener.ID) {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	if snapshot.RoomID != "9007199254740993" || snapshot.Revision != 8 {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	if auditActions(tx)[0] != "SEAT_ASSIGNED" {
		t.Fatalf("audits = %v", auditActions(tx))
	}
}

func TestApplyForSeatRejectsLockedOccupiedAndDuplicate(t *testing.T) {
	tx, listener := seatFixture()
	seat := tx.seats[3]
	seat.Status = "LOCKED"
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 3); codeOf(err) != "PARTY_SEAT_LOCKED" {
		t.Fatalf("locked err = %v", err)
	}

	other := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 43, Role: "MEMBER", Status: "ACTIVE"})
	occupant := other.ID
	tx.seats[4].OccupantMemberID = &occupant
	tx.seats[4].OccupiedAt = &time.Time{}
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 4); codeOf(err) != "PARTY_SEAT_OCCUPIED" {
		t.Fatalf("occupied err = %v", err)
	}

	// A second seat for the same member is rejected even though it is free.
	tx.seats[5].OccupantMemberID = &other.ID
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, other.UserID, 6); codeOf(err) != "PARTY_SEAT_STATE_INVALID" {
		t.Fatalf("duplicate seat err = %v", err)
	}

	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 9); codeOf(err) != "PARTY_SEAT_INVALID" {
		t.Fatalf("range err = %v", err)
	}
}

func TestApplyForSeatRequiresOpenRoomAndActiveMember(t *testing.T) {
	tx, listener := seatFixture()
	tx.room.Status = "CLOSED"
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 1); codeOf(err) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatalf("closed err = %v", err)
	}

	tx, _ = seatFixture()
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, 42, 1); codeOf(err) != "PARTY_MEMBER_NOT_ACTIVE" {
		t.Fatalf("member err = %v", err)
	}
}

func TestLeaveSeatReleasesOnlyOwnSeat(t *testing.T) {
	tx, listener := seatFixture()
	occupant := listener.ID
	tx.seats[2].OccupantMemberID = &occupant
	tx.seats[2].Muted = true
	listener.RoomMuted = true
	listener.HandRaised = true

	snapshot, err := seatActions(tx).LeaveSeat(context.Background(), 9007199254740993, listener.UserID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.OccupantMemberID != nil || snapshot.Muted || snapshot.Revision != 8 {
		t.Fatalf("snapshot = %#v", snapshot)
	}
	if tx.members[listener.ID].RoomMuted || tx.members[listener.ID].HandRaised {
		t.Fatalf("flags not reset: %#v", tx.members[listener.ID])
	}
	if auditActions(tx)[0] != "SEAT_RELEASED" {
		t.Fatalf("audits = %v", auditActions(tx))
	}

	if _, err := seatActions(tx).LeaveSeat(context.Background(), 9007199254740993, listener.UserID, 2); codeOf(err) != "PARTY_SEAT_STATE_INVALID" {
		t.Fatalf("not occupant err = %v", err)
	}
}

func TestSetMySeatMutedRequiresOccupancy(t *testing.T) {
	tx, listener := seatFixture()
	occupant := listener.ID
	tx.seats[1].OccupantMemberID = &occupant

	snapshot, err := seatActions(tx).SetMySeatMuted(context.Background(), 9007199254740993, listener.UserID, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.Muted || !tx.seats[1].Muted {
		t.Fatalf("snapshot = %#v seat = %#v", snapshot, tx.seats[1])
	}

	if _, err := seatActions(tx).SetMySeatMuted(context.Background(), 9007199254740993, listener.UserID, 2, true); codeOf(err) != "PARTY_SEAT_STATE_INVALID" {
		t.Fatalf("not occupant err = %v", err)
	}
}

func TestRaiseAndCancelHandFlow(t *testing.T) {
	tx, listener := seatFixture()
	service := seatActions(tx)

	snapshot, err := service.RaiseHand(context.Background(), 9007199254740993, listener.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.HandRaised || snapshot.Revision != 8 || auditActions(tx)[0] != "HAND_RAISED" {
		t.Fatalf("raise snapshot = %#v audits = %v", snapshot, auditActions(tx))
	}

	// Raising again is idempotent: no second audit, revision unchanged.
	snapshot, err = service.RaiseHand(context.Background(), 9007199254740993, listener.UserID)
	if err != nil || snapshot.Revision != 8 || len(tx.audits) != 1 {
		t.Fatalf("idempotent raise = %#v audits=%d err=%v", snapshot, len(tx.audits), err)
	}

	snapshot, err = service.CancelHand(context.Background(), 9007199254740993, listener.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.HandRaised || auditActions(tx)[1] != "HAND_CANCELLED" {
		t.Fatalf("cancel snapshot = %#v audits = %v", snapshot, auditActions(tx))
	}

	// Cancelling without a raise is idempotent too.
	if _, err := service.CancelHand(context.Background(), 9007199254740993, listener.UserID); err != nil || len(tx.audits) != 2 {
		t.Fatalf("idempotent cancel err = %v audits=%d", err, len(tx.audits))
	}
}

func TestRaiseHandRejectedWhileOnSeat(t *testing.T) {
	tx, listener := seatFixture()
	occupant := listener.ID
	tx.seats[1].OccupantMemberID = &occupant
	if _, err := seatActions(tx).RaiseHand(context.Background(), 9007199254740993, listener.UserID); codeOf(err) != "PARTY_SEAT_STATE_INVALID" {
		t.Fatalf("err = %v", err)
	}
}

func TestApproveHandRequiresOwnerRaisedHandAndFreeSeat(t *testing.T) {
	tx, listener := seatFixture()
	intruder := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 42, Role: "MEMBER", Status: "ACTIVE"})
	listener.HandRaised = true
	service := seatActions(tx)

	if _, err := service.ApproveHand(context.Background(), 9007199254740993, intruder.UserID, listener.ID, 3); codeOf(err) != "PARTY_ROOM_OWNER_REQUIRED" {
		t.Fatalf("non-owner err = %v", err)
	}
	if _, err := service.ApproveHand(context.Background(), 9007199254740993, 9007199254740994, listener.ID, 3); err != nil {
		t.Fatal(err)
	}
	if tx.seats[3].OccupantMemberID == nil || *tx.seats[3].OccupantMemberID != listener.ID {
		t.Fatalf("seat = %#v", tx.seats[3])
	}
	if tx.members[listener.ID].HandRaised {
		t.Fatal("hand still raised")
	}
	if auditActions(tx)[0] != "SEAT_ASSIGNED" {
		t.Fatalf("audits = %v", auditActions(tx))
	}

	listener.HandRaised = false
	if _, err := service.ApproveHand(context.Background(), 9007199254740993, 9007199254740994, listener.ID, 4); codeOf(err) != "PARTY_MEMBER_STATE_INVALID" {
		t.Fatalf("no-hand err = %v", err)
	}
}

func TestDenyHand(t *testing.T) {
	tx, listener := seatFixture()
	listener.HandRaised = true
	service := seatActions(tx)

	if _, err := service.DenyHand(context.Background(), 9007199254740993, 9007199254740994, listener.ID); err != nil {
		t.Fatal(err)
	}
	if tx.members[listener.ID].HandRaised || auditActions(tx)[0] != "HAND_DENIED" {
		t.Fatalf("member = %#v audits = %v", tx.members[listener.ID], auditActions(tx))
	}
}

func TestLockUnlockSeatOwnerOnly(t *testing.T) {
	tx, _ := seatFixture()
	intruder := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 42, Role: "MEMBER", Status: "ACTIVE"})
	service := seatActions(tx)

	if _, err := service.SetSeatLocked(context.Background(), 9007199254740993, intruder.UserID, 1, true); codeOf(err) != "PARTY_ROOM_OWNER_REQUIRED" {
		t.Fatalf("non-owner err = %v", err)
	}
	snapshot, err := service.SetSeatLocked(context.Background(), 9007199254740993, 9007199254740994, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Status != "LOCKED" || tx.seats[1].Status != "LOCKED" || auditActions(tx)[0] != "SEAT_LOCKED" {
		t.Fatalf("snapshot = %#v audits = %v", snapshot, auditActions(tx))
	}
	if _, err := service.SetSeatLocked(context.Background(), 9007199254740993, 9007199254740994, 1, false); err != nil {
		t.Fatal(err)
	}
	if tx.seats[1].Status != "OPEN" {
		t.Fatalf("unlock failed: %#v", tx.seats[1])
	}
}

func TestHostMuteSeat(t *testing.T) {
	tx, listener := seatFixture()
	occupant := listener.ID
	tx.seats[2].OccupantMemberID = &occupant
	service := seatActions(tx)

	if _, err := service.HostMuteSeat(context.Background(), 9007199254740993, 9007199254740994, 1, true); codeOf(err) != "PARTY_SEAT_STATE_INVALID" {
		t.Fatalf("empty seat err = %v", err)
	}
	snapshot, err := service.HostMuteSeat(context.Background(), 9007199254740993, 9007199254740994, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.RoomMuted || !tx.members[listener.ID].RoomMuted || !tx.seats[2].Muted {
		t.Fatalf("snapshot = %#v member = %#v", snapshot, tx.members[listener.ID])
	}
	if auditActions(tx)[0] != "HOST_SEAT_MUTED" {
		t.Fatalf("audits = %v", auditActions(tx))
	}
}

func TestKickFromSeat(t *testing.T) {
	tx, listener := seatFixture()
	occupant := listener.ID
	tx.seats[2].OccupantMemberID = &occupant
	listener.RoomMuted = true
	intruder := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 42, Role: "MEMBER", Status: "ACTIVE"})
	service := seatActions(tx)

	if _, err := service.KickFromSeat(context.Background(), 9007199254740993, intruder.UserID, 2); codeOf(err) != "PARTY_ROOM_OWNER_REQUIRED" {
		t.Fatalf("non-owner err = %v", err)
	}
	snapshot, err := service.KickFromSeat(context.Background(), 9007199254740993, 9007199254740994, 2)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.OccupantMemberID != nil || tx.members[listener.ID].RoomMuted || auditActions(tx)[0] != "SEAT_KICKED" {
		t.Fatalf("snapshot = %#v audits = %v", snapshot, auditActions(tx))
	}
}

func TestSeatListReadsSeatsOccupantsAndMissingRoom(t *testing.T) {
	tx, listener := seatFixture()
	occupant := listener.ID
	tx.seats[2].OccupantMemberID = &occupant
	service := seatActions(tx)

	list, err := service.SeatList(context.Background(), 9007199254740993)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 8 || list.Revision != 7 {
		t.Fatalf("list = %d items revision %d", len(list.Items), list.Revision)
	}
	seatTwo := list.Items[1]
	if seatTwo.SeatNo != 2 || seatTwo.OccupantMemberID == nil || seatTwo.Occupant == nil {
		t.Fatalf("seat two = %#v", seatTwo)
	}
	if seatTwo.Occupant.ID != idString(listener.UserID) || seatTwo.Occupant.Nickname == "" {
		t.Fatalf("occupant = %#v", seatTwo.Occupant)
	}
	if list.Items[0].Occupant != nil || list.Items[0].Status != "OPEN" {
		t.Fatalf("empty seat = %#v", list.Items[0])
	}

	// Closed rooms stay readable.
	tx.room.Status = "CLOSED"
	if _, err := service.SeatList(context.Background(), 9007199254740993); err != nil {
		t.Fatalf("closed room read err = %v", err)
	}

	if _, err := service.SeatList(context.Background(), 1234567890123456789); codeOf(err) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatalf("missing room err = %v", err)
	}
}

func TestHandListReturnsRaisedOnlySorted(t *testing.T) {
	tx, listener := seatFixture()
	second := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 46, Role: "MEMBER", Status: "ACTIVE"})
	listener.HandRaised = true
	second.HandRaised = true
	// A LEFT member with a raised flag must not appear.
	left := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 47, Role: "MEMBER", Status: "LEFT", HandRaised: true})

	list, err := seatActions(tx).HandList(context.Background(), 9007199254740993)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 2 {
		t.Fatalf("items = %#v", list.Items)
	}
	if list.Items[0].MemberID != idString(listener.ID) || list.Items[1].MemberID != idString(second.ID) {
		t.Fatalf("order = %#v", list.Items)
	}
	if list.Items[0].UserID != idString(listener.UserID) || list.Items[0].Nickname == "" {
		t.Fatalf("item = %#v", list.Items[0])
	}
	_ = left

	if _, err := seatActions(tx).HandList(context.Background(), 42); codeOf(err) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatalf("missing room err = %v", err)
	}
}

func TestSeatRoutesWireContract(t *testing.T) {
	tx, _ := seatFixture()
	service := seatActions(tx)
	router := newMembershipRouter(t, service, 9007199254740995)

	recorder := doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/seats/abc/apply", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("seatNo invalid status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/seats/0/apply", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("seatNo zero status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/seats/2/apply", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("apply status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var seatEnvelope struct {
		Data struct {
			ID               string  `json:"id"`
			RoomID           string  `json:"roomId"`
			OccupantMemberID *string `json:"occupantMemberId"`
		} `json:"data"`
		Meta struct {
			RequestID string `json:"requestId"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &seatEnvelope); err != nil {
		t.Fatal(err)
	}
	if seatEnvelope.Data.ID != "2" || seatEnvelope.Data.RoomID != "9007199254740993" || seatEnvelope.Data.OccupantMemberID == nil || seatEnvelope.Meta.RequestID != "req-membership" {
		t.Fatalf("apply envelope = %s", recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/seats/2/mute", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("mute without flag status=%d", recorder.Code)
	}
	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/seats/2/mute", `{"muted":true,"unknown":1}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("mute unknown field status=%d", recorder.Code)
	}
	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/seats/2/mute", `{"muted":true}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("mute status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/hands", "")
	if recorder.Code != http.StatusConflict {
		t.Fatalf("raise while on seat status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = doJSON(router, http.MethodDelete, "/api/party/rooms/9007199254740993/hands", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("cancel hand status=%d", recorder.Code)
	}

	recorder = doJSON(router, http.MethodPost, "/api/party/rooms/9007199254740993/hands/not-a-number/deny", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("memberId invalid status=%d", recorder.Code)
	}

	recorder = doJSON(router, http.MethodGet, "/api/party/rooms/9007199254740993/seats", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("seat list status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = doJSON(router, http.MethodGet, "/api/party/rooms/9007199254740993/hands", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("hand list status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = doJSON(router, http.MethodGet, "/api/party/rooms/1234567890123456789/seats", "")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("missing room list status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func codeOf(err error) string {
	var domain *serviceError
	if errors.As(err, &domain) {
		return domain.errorCode
	}
	return ""
}
