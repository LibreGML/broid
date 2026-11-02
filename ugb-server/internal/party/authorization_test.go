package party

import (
	"context"
	"testing"
)

func TestHandActionsRejectInactiveTarget(t *testing.T) {
	for _, approve := range []bool{false, true} {
		tx, listener := seatFixture()
		tx.members[listener.ID].Status = "LEFT"
		tx.members[listener.ID].HandRaised = true
		s := seatActions(tx)
		var err error
		if approve {
			_, err = s.ApproveHand(context.Background(), 9007199254740993, 9007199254740994, listener.ID, 1)
		} else {
			_, err = s.DenyHand(context.Background(), 9007199254740993, 9007199254740994, listener.ID)
		}
		if codeOf(err) != "PARTY_MEMBER_NOT_ACTIVE" {
			t.Fatalf("inactive target accepted: %v", err)
		}
		if tx.seats[1].OccupantMemberID != nil || len(tx.audits) != 0 {
			t.Fatal("denial changed state")
		}
	}
}

func TestPrivateRoomReadRequiresOwnerOrActiveMember(t *testing.T) {
	tx, listener := seatFixture()
	tx.room.Visibility = "PRIVATE"
	s := seatActions(tx)
	ctx := context.Background()
	checks := []func(int64) error{
		func(id int64) error { _, e := s.SeatList(ctx, tx.room.ID, id); return e },
		func(id int64) error { _, e := s.HandList(ctx, tx.room.ID, id); return e },
		func(id int64) error { _, e := s.EventList(ctx, tx.room.ID, 0, 10, id); return e },
		func(id int64) error { _, e := s.RoomDetail(ctx, tx.room.ID, id); return e },
	}
	for _, check := range checks {
		if codeOf(check(12345)) != "PARTY_ROOM_NOT_FOUND" {
			t.Fatal("private room disclosed to nonmember")
		}
		if err := check(tx.room.OwnerUserID); err != nil {
			t.Fatal(err)
		}
		if err := check(listener.UserID); err != nil {
			t.Fatal(err)
		}
	}
	tx.members[listener.ID].Status = "LEFT"
	for _, check := range checks {
		if codeOf(check(listener.UserID)) != "PARTY_ROOM_NOT_FOUND" {
			t.Fatal("private room disclosed to former member")
		}
	}
	tx.room.Visibility = "PUBLIC"
	for _, check := range checks {
		if err := check(12345); err != nil {
			t.Fatal("public room no longer readable", err)
		}
	}
}
