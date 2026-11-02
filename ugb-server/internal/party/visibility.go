package party

import (
	"context"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

func requireRoomRead(ctx context.Context, tx membershipTx, room *legacy.PartyRoom, viewers []int64) error {
	if room == nil {
		return errRoomNotFound
	}
	if room.Visibility != "PRIVATE" {
		return nil
	}
	if len(viewers) == 0 || viewers[0] <= 0 {
		return errRoomNotFound
	}
	if room.OwnerUserID == viewers[0] {
		return nil
	}
	member, err := tx.ActiveMember(ctx, room.ID, viewers[0])
	if err != nil {
		return err
	}
	if member == nil {
		return errRoomNotFound
	}
	return nil
}
