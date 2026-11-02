package party

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

func TestEventListRendersSystemMessages(t *testing.T) {
	tx, listener := seatFixture()
	tx.category = enabledCategory()
	owner := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 9007199254740994, Role: "OWNER", Status: "ACTIVE"})
	service := seatActions(tx)

	// Fixture 已有 OPEN 房；一人一间下不再二次 CreateRoom。
	// A fresh user joining writes MEMBER_JOINED; the fixture listener is
	// already ACTIVE, and an idempotent join writes no audit.
	const newcomer = int64(9007199254740996)
	if _, err := service.Join(context.Background(), 9007199254740993, newcomer, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RaiseHand(context.Background(), 9007199254740993, owner.UserID); err != nil {
		t.Fatal(err)
	}

	list, err := service.EventList(context.Background(), 9007199254740993, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	texts := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		if item.Text == "" {
			t.Fatalf("empty text in %#v", list.Items)
		}
		texts = append(texts, item.Text)
	}
	joined := false
	for _, text := range texts {
		if strings.Contains(text, "进入房间") {
			joined = true
		}
	}
	if !joined {
		t.Fatalf("expected a join message, got %v", texts)
	}
	if !strings.Contains(list.Items[len(list.Items)-1].Text, "举手") {
		t.Fatalf("last message = %s", list.Items[len(list.Items)-1].Text)
	}
	for _, id := range []string{list.Items[0].ID, list.Items[len(list.Items)-1].ID} {
		if id == "" {
			t.Fatal("event id missing")
		}
	}
}

func TestEventListCursorAndLimit(t *testing.T) {
	tx, listener := seatFixture()
	// Two seats assigned in sequence; each writes one SEAT_ASSIGNED audit.
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, listener.UserID, 1); err != nil {
		t.Fatal(err)
	}
	first, err := seatActions(tx).EventList(context.Background(), 9007199254740993, 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 {
		t.Fatalf("first load = %d items", len(first.Items))
	}
	second := tx.addMember(&legacy.PartyMember{RoomID: 9007199254740993, UserID: 46, Role: "MEMBER", Status: "ACTIVE"})
	if _, err := seatActions(tx).ApplyForSeat(context.Background(), 9007199254740993, second.UserID, 2); err != nil {
		t.Fatal(err)
	}

	cursor, parseErr := strconv.ParseInt(first.Items[0].ID, 10, 64)
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	secondList, err := seatActions(tx).EventList(context.Background(), 9007199254740993, cursor, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(secondList.Items) != 1 || secondList.Items[0].ID == first.Items[0].ID {
		t.Fatalf("cursor window = %#v", secondList.Items)
	}

	limited, err := seatActions(tx).EventList(context.Background(), 9007199254740993, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(limited.Items) != 1 || limited.Items[0].ID != secondList.Items[0].ID {
		t.Fatalf("limit window = %#v", limited.Items)
	}
}

func TestEventListMissingRoom(t *testing.T) {
	if _, err := seatActions(newFakeTx(nil)).EventList(context.Background(), 5, 0, 0); codeOf(err) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatalf("err = %v", err)
	}
}

func TestEventRouteWireContract(t *testing.T) {
	tx, listener := seatFixture()
	router := newMembershipRouter(t, seatActions(tx), listener.UserID)

	recorder := doJSON(router, http.MethodGet, "/api/party/rooms/9007199254740993/events", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("events status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = doJSON(router, http.MethodGet, "/api/party/rooms/9007199254740993/events?afterId=abc", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("bad cursor status=%d", recorder.Code)
	}
	recorder = doJSON(router, http.MethodGet, "/api/party/rooms/9007199254740993/events?limit=999", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("bad limit status=%d", recorder.Code)
	}
}
