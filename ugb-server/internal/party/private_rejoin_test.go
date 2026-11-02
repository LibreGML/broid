package party

import (
	"context"
	"errors"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"golang.org/x/crypto/bcrypt"
	"testing"
	"time"
)

func privateRejoinFixture(t *testing.T) (*fakeMembershipTx, *legacy.PartyMember) {
	t.Helper()
	tx, member := seatFixture()
	hash, err := bcrypt.GenerateFromPassword([]byte("room-secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	tx.room.Visibility = "PRIVATE"
	value := string(hash)
	tx.room.PasswordHash = &value
	return tx, member
}

func TestPrivateActiveRejoinIsIdempotentWithoutPasswordEvenWhenFull(t *testing.T) {
	for _, password := range []string{"", "wrong"} {
		tx, member := privateRejoinFixture(t)
		tx.room.Capacity = 1
		tx.members[member.ID].HandRaised = true
		tx.members[member.ID].RoomMuted = true
		before := *tx.members[member.ID]
		snapshot, err := joinService(tx).Join(context.Background(), tx.room.ID, member.UserID, password)
		if err != nil {
			t.Fatal(err)
		}
		if snapshot.MemberID != idString(member.ID) || snapshot.Revision != tx.room.Revision || snapshot.MemberStatus != "ACTIVE" {
			t.Fatalf("bad snapshot %#v", snapshot)
		}
		if *tx.members[member.ID] != before || len(tx.audits) != 0 {
			t.Fatal("idempotent join changed membership")
		}
	}
}

func TestPrivateOwnerRestoresWithoutPasswordAndUsesOwnerAuthority(t *testing.T) {
	for _, state := range []string{"ACTIVE", "LEFT", "MISSING"} {
		t.Run(state, func(t *testing.T) {
			tx, _ := privateRejoinFixture(t)
			for id, member := range tx.members {
				if member.UserID == tx.room.OwnerUserID {
					if state == "MISSING" {
						delete(tx.members, id)
					} else {
						member.Status = state
						member.Role = "MEMBER"
						member.HandRaised = true
						member.RoomMuted = true
						if state == "LEFT" {
							now := time.Now()
							member.LeftAt = &now
						}
					}
				}
			}
			snapshot, err := joinService(tx).Join(context.Background(), tx.room.ID, tx.room.OwnerUserID, "")
			if err != nil {
				t.Fatal(err)
			}
			if snapshot.Role != "OWNER" || snapshot.MemberStatus != "ACTIVE" {
				t.Fatalf("owner not restored %#v", snapshot)
			}
			if state == "ACTIVE" && len(tx.audits) != 0 {
				t.Fatal("active owner join not idempotent")
			}
			if state != "ACTIVE" {
				for _, member := range tx.members {
					if member.UserID == tx.room.OwnerUserID && (member.Role != "OWNER" || member.Status != "ACTIVE" || member.LeftAt != nil || member.HandRaised || member.RoomMuted) {
						t.Fatal("restored owner state invalid")
					}
				}
			}
		})
	}
}

func TestPrivateFormerAndNewMembersStillRequirePassword(t *testing.T) {
	for _, former := range []bool{false, true} {
		for _, password := range []string{"", "wrong", "room-secret"} {
			tx, member := privateRejoinFixture(t)
			if former {
				tx.members[member.ID].Status = "LEFT"
			} else {
				delete(tx.members, member.ID)
			}
			snapshot, err := joinService(tx).Join(context.Background(), tx.room.ID, member.UserID, password)
			if password != "room-secret" {
				if err != errRoomPassword || len(tx.audits) != 0 {
					t.Fatalf("unauthorized join accepted: %v", err)
				}
				for _, row := range tx.members {
					if row.UserID == member.UserID && row.Status == "ACTIVE" {
						t.Fatal("former member silently reactivated")
					}
				}
			} else if err != nil || snapshot.MemberStatus != "ACTIVE" {
				t.Fatalf("correct password failed: %v", err)
			}
		}
	}
}

type failingActiveRead struct {
	membershipTx
	failure error
}

func (tx failingActiveRead) ActiveMember(context.Context, int64, int64) (*legacy.PartyMember, error) {
	return nil, tx.failure
}

type rejoinStore struct{ tx membershipTx }

func (s rejoinStore) Transact(_ context.Context, fn func(membershipTx) error) error { return fn(s.tx) }

func TestPrivateJoinKeepsClosedAndCapacityAndDatabaseGuards(t *testing.T) {
	tx, member := privateRejoinFixture(t)
	tx.room.Status = "CLOSED"
	if _, err := joinService(tx).Join(context.Background(), tx.room.ID, member.UserID, ""); err != errRoomNotOpen {
		t.Fatal("closed active room accepted", err)
	}
	tx.room.Status = "OPEN"
	tx.room.Capacity = 1
	tx.members[member.ID].Status = "LEFT"
	if _, err := joinService(tx).Join(context.Background(), tx.room.ID, member.UserID, "room-secret"); err != errRoomFull {
		t.Fatal("capacity bypassed", err)
	}
	dbFailure := errors.New("membership read failed")
	svc := &Service{membership: rejoinStore{tx: failingActiveRead{membershipTx: tx, failure: dbFailure}}}
	for _, id := range []int64{member.UserID, tx.room.OwnerUserID} {
		if _, err := svc.Join(context.Background(), tx.room.ID, id, ""); !errors.Is(err, dbFailure) {
			t.Fatal("database error swallowed", err)
		}
	}
}
