package party

import (
	"context"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/party/visibility.go — 本文件职责：visibility（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// requireRoomRead：要求房间读取。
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
