package relation

import (
	"context"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"testing"
)

type permissionStore struct {
	Store
	members map[int64]bool
	writes  int
}

func (s *permissionStore) FindActiveOrPending(context.Context, int64, int64, string) (*ugb.IntimateRelation, error) {
	return nil, nil
}
func (s *permissionStore) IsConversationMember(_ context.Context, _ int64, id int64) (bool, error) {
	return s.members[id], nil
}
func (s *permissionStore) Insert(context.Context, *ugb.IntimateRelation) error {
	s.writes++
	return nil
}

func TestApplyConversationRequiresBothParticipantsBeforeWrite(t *testing.T) {
	for _, members := range []map[int64]bool{{1: true}, {2: true}, {}} {
		store := &permissionStore{members: members}
		_, err := NewService(store, nil).Apply(context.Background(), 1, ApplyRequest{PeerUserID: "2", RelationType: "buddy", ConversationID: "42"})
		domain, ok := err.(*Error)
		if !ok || domain.Status != 404 || store.writes != 0 {
			t.Fatalf("denied request changed state: %v writes=%d", err, store.writes)
		}
	}
	store := &permissionStore{members: map[int64]bool{1: true, 2: true}}
	_, err := NewService(store, nil).Apply(context.Background(), 1, ApplyRequest{PeerUserID: "2", RelationType: "buddy", ConversationID: "bad"})
	if e, ok := err.(*Error); !ok || e.Status != 400 || store.writes != 0 {
		t.Fatal("malformed conversation accepted", err)
	}
}
