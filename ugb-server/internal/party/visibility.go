package party

import (
	"context"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/party/visibility.go — 本文件职责：visibility（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/visibility.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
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
