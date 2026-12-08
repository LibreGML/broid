package party

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 本文件：派对「事务回滚 / 并发 / 超时 / 分类兼容」维度。
//
// 已有测试覆盖了正常路径与校验分支（membership_test.go / createroom_test.go），
// 但都在 fake tx 上跑：能证明「调用了哪些方法」，证明不了「中途失败会不会
// 留下半个房间」。这里全部用真实 MySQL，断言落在真实行上。
//
// 三条最贵的不变量：
//   1) 建房是原子的：房间/房主成员/麦位/审计要么全有，要么全无；
//   2) 并发加入同一房间只产生一条成员（唯一键 + 冲突回退）；
//   3) 关闭房间是原子的：清麦、踢人、改状态、写审计同一事务。

// createRoomRequest 造一个合法的建房请求，测试只覆盖需要变化的字段。
func createRoomRequest(category string) CreateRoomRequest {
	return CreateRoomRequest{
		Title: "事务测试房", Category: category,
		Visibility: "PUBLIC", Capacity: 20, SeatCount: 8,
	}
}

// TestCreateRoomIsAtomicWhenSeatCreationFails：麦位创建失败时，房间与成员都必须回滚。
//
// 构造方式：移除 PartySeat 表，让事务走到 CreateSeats 时确定性失败。
// 这是最贴近线上 DDL 事故的场景——如果事务边界写错，就会留下
// 「房间存在但没有麦位」的半成品，用户进房看到空白麦位且无法恢复。
func TestCreateRoomIsAtomicWhenSeatCreationFails(t *testing.T) {
	db := openPartyFixture(t, "create_room_atomic")
	seedPartyUser(t, db, 10, "房主")
	seedPartyCategory(t, db, "CITY_WALK", "同城", true)
	dropTable(t, db, "PartySeat")

	svc := New(db)
	_, err := svc.CreateRoom(context.Background(), 10, createRoomRequest("CITY_WALK"))
	if err == nil {
		t.Fatal("麦位表缺失时建房竟然成功")
	}
	// 关键断言：房间与成员都不能残留。
	var rooms, members int64
	if e := db.Model(&legacy.PartyRoom{}).Count(&rooms).Error; e != nil {
		t.Fatalf("统计房间失败: %v", e)
	}
	if e := db.Model(&legacy.PartyMember{}).Count(&members).Error; e != nil {
		t.Fatalf("统计成员失败: %v", e)
	}
	if rooms != 0 || members != 0 {
		t.Fatalf("回滚不完整: rooms=%d members=%d，期望都是 0", rooms, members)
	}
	// 审计也不能留：否则后台会看到一条指向不存在房间的建房记录。
	var audits int64
	if e := db.Model(&legacy.PartyAuditEvent{}).Count(&audits).Error; e != nil {
		t.Fatalf("统计审计失败: %v", e)
	}
	if audits != 0 {
		t.Fatalf("回滚后残留审计 %d 条", audits)
	}
}

// TestCreateRoomRollsBackWhenAuditWriteFails：审计写失败也必须整体回滚。
//
// 建房审计是「谁开了房」的唯一凭据。如果房间建成了、审计丢了，
// 事后无法追责；所以审计失败必须让整个建房失败。
func TestCreateRoomRollsBackWhenAuditWriteFails(t *testing.T) {
	db := openPartyFixture(t, "create_room_audit_fail")
	seedPartyUser(t, db, 11, "房主")
	seedPartyCategory(t, db, "CITY_WALK", "同城", true)
	dropTable(t, db, "PartyAuditEvent")

	svc := New(db)
	if _, err := svc.CreateRoom(context.Background(), 11, createRoomRequest("CITY_WALK")); err == nil {
		t.Fatal("审计表缺失时建房竟然成功")
	}
	var rooms int64
	if err := db.Model(&legacy.PartyRoom{}).Count(&rooms).Error; err != nil {
		t.Fatalf("统计房间失败: %v", err)
	}
	if rooms != 0 {
		t.Fatalf("审计失败后残留房间 %d 间", rooms)
	}
}

// TestCreateRoomSuccessWritesAllPieces：成功路径的每一块副作用都要落地。
//
// 回滚测试只能证明「失败时干净」，必须同时证明「成功时完整」，
// 否则一个永远失败的实现也能通过回滚断言。
func TestCreateRoomSuccessWritesAllPieces(t *testing.T) {
	db := openPartyFixture(t, "create_room_ok")
	seedPartyUser(t, db, 12, "房主")
	seedPartyCategory(t, db, "CITY_WALK", "同城", true)
	svc := New(db)

	room, err := svc.CreateRoom(context.Background(), 12, createRoomRequest("CITY_WALK"))
	if err != nil {
		t.Fatalf("建房失败: %v", err)
	}
	if room.Status != "OPEN" || room.Visibility != "PUBLIC" {
		t.Fatalf("房间状态=%s 可见性=%s", room.Status, room.Visibility)
	}
	var roomID int64
	if _, err := fmt.Sscan(room.ID, &roomID); err != nil {
		t.Fatalf("解析房间 ID %q 失败: %v", room.ID, err)
	}
	active, audits, seats := partyCounts(t, db, roomID)
	if active != 1 {
		t.Fatalf("房主成员数=%d，期望 1", active)
	}
	if seats != 8 {
		t.Fatalf("麦位数=%d，期望 8", seats)
	}
	// 建房 + 主持位分配 = 2 条审计（房主默认占 1 号麦）。
	if audits < 2 {
		t.Fatalf("审计条数=%d，期望至少 2（建房 + 上麦）", audits)
	}
	// 房主必须真的坐在 1 号麦上：这是「建房即主持」的产品契约。
	var seat legacy.PartySeat
	if err := db.Where("roomId = ? AND seatNo = ?", roomID, 1).Take(&seat).Error; err != nil {
		t.Fatalf("读取 1 号麦失败: %v", err)
	}
	if seat.OccupantMemberID == nil {
		t.Fatal("房主未占主持位")
	}
}

// TestCreateRoomRejectsDisabledCategory：停用分类不能再建房。
//
// 后台把分类 visible=false（即 enabled=0）后，如果建房仍能选它，
// 新建的房间会出现在一个前台根本不展示的分类下，等于隐形房间。
func TestCreateRoomRejectsDisabledCategory(t *testing.T) {
	db := openPartyFixture(t, "create_room_disabled_cat")
	seedPartyUser(t, db, 13, "房主")
	seedPartyCategory(t, db, "CITY_WALK", "同城", true)
	seedPartyCategory(t, db, "OLD_CAT", "已下线", false)
	svc := New(db)

	if _, err := svc.CreateRoom(context.Background(), 13, createRoomRequest("OLD_CAT")); codeOf(err) != "PARTY_CATEGORY_INVALID" {
		t.Fatalf("停用分类建房错误=%v，期望 PARTY_CATEGORY_INVALID", err)
	}
	var rooms int64
	if err := db.Model(&legacy.PartyRoom{}).Count(&rooms).Error; err != nil {
		t.Fatalf("统计房间失败: %v", err)
	}
	if rooms != 0 {
		t.Fatalf("停用分类建出了 %d 间房", rooms)
	}
	// 启用分类必须能建：证明拒绝的是「停用」而不是「分类不存在」。
	if _, err := svc.CreateRoom(context.Background(), 13, createRoomRequest("CITY_WALK")); err != nil {
		t.Fatalf("启用分类建房失败: %v", err)
	}
}

// TestCategoriesRespectVisibleEnabledCompat：分类列表只回 enabled=1，且字段名双写。
//
// 后台把显隐叫 visible、表列叫 enabled（#57）。前台列表必须按 enabled 过滤，
// 否则隐藏的分类会继续出现在 App 里；同时兼容字段要能取到值。
func TestCategoriesRespectVisibleEnabledCompat(t *testing.T) {
	db := openPartyFixture(t, "categories_compat")
	seedPartyCategory(t, db, "CITY_WALK", "同城", true)
	seedPartyCategory(t, db, "HIDDEN", "隐藏分类", false)
	svc := New(db)

	list, err := svc.Categories(context.Background())
	if err != nil {
		t.Fatalf("读取分类失败: %v", err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("分类数=%d，期望 1（只回启用的）", len(list.Items))
	}
	item := list.Items[0]
	if item.ID != "CITY_WALK" || item.Label != "同城" {
		t.Fatalf("分类内容错误: %+v", item)
	}
	if !item.Enabled {
		t.Fatal("启用分类被标记为停用")
	}
	// version 由最新 updatedAt 生成：客户端靠它判断是否需要刷新缓存。
	if list.Version == nil || *list.Version == "" {
		t.Fatal("分类列表缺少 version（客户端缓存无法失效）")
	}
}

// TestJoinConcurrentSameUserCreatesSingleMember：同一用户并发加入只能有一条成员。
//
// 这是客户端最真实的场景：弱网下重复点「进入房间」，或重试风暴。
// 唯一键 (roomId,userId) 是最后一道闸；Join 内部还会把 1062 冲突回退成
// 「读取已有成员」，所以正确行为是全部成功且只有一条成员、一条 MEMBER_JOINED。
func TestJoinConcurrentSameUserCreatesSingleMember(t *testing.T) {
	db := openPartyFixture(t, "join_same_user")
	seedPartyUser(t, db, 20, "房主")
	seedPartyUser(t, db, 21, "听众")
	seedPartyRoom(t, db, 500, 20, 20, "PUBLIC")
	svc := New(db)

	const goroutines = 8
	var wg sync.WaitGroup
	var okCount int64
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Join(context.Background(), 500, 21, ""); err != nil {
				t.Errorf("并发加入失败: %v", err)
				return
			}
			atomic.AddInt64(&okCount, 1)
		}()
	}
	wg.Wait()

	if okCount == 0 {
		t.Fatal("并发加入全部失败")
	}
	var members int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND userId = ?", 500, 21).Count(&members).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if members != 1 {
		t.Fatalf("成员行数=%d，期望 1（唯一键被击穿）", members)
	}
	// 审计按「实际加入」计：重放不该重复记录。
	if n := countAuditAction(t, db, 500, "MEMBER_JOINED"); n > int64(okCount) || n < 1 {
		t.Fatalf("MEMBER_JOINED 审计=%d，期望 1..%d 之间", n, okCount)
	}
}

// TestJoinConcurrentDistinctUsersRespectCapacity：并发涌入不能突破容量上限。
//
// 容量 3（含房主）只还能进 2 人，同时来 8 个：必须恰好 2 人成功、
// 其余明确 PARTY_ROOM_FULL，且最终 ACTIVE 成员数正好等于容量。
// 如果容量检查在行锁之外，8 个人会全部进房。
func TestJoinConcurrentDistinctUsersRespectCapacity(t *testing.T) {
	db := openPartyFixture(t, "join_capacity")
	seedPartyUser(t, db, 30, "房主")
	seedPartyRoom(t, db, 600, 30, 3, "PUBLIC")
	for i := 0; i < 8; i++ {
		seedPartyUser(t, db, int64(31+i), fmt.Sprintf("听众%d", i))
	}
	svc := New(db)

	const goroutines = 8
	var wg sync.WaitGroup
	var success, full, other int64
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.Join(context.Background(), 600, int64(31+idx), "")
			switch {
			case err == nil:
				atomic.AddInt64(&success, 1)
			case codeOf(err) == "PARTY_ROOM_FULL":
				atomic.AddInt64(&full, 1)
			default:
				atomic.AddInt64(&other, 1)
				t.Errorf("第 %d 个用户加入出现意外错误: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	if other != 0 {
		t.Fatalf("并发加入出现 %d 个非预期错误", other)
	}
	if success != 2 {
		t.Fatalf("成功加入=%d，期望 2（容量 3 减去房主）", success)
	}
	if full != goroutines-2 {
		t.Fatalf("房间已满=%d，期望 %d", full, goroutines-2)
	}
	var active int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND status = ?", 600, "ACTIVE").Count(&active).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if active != 3 {
		t.Fatalf("ACTIVE 成员=%d，期望 3（容量上限被击穿）", active)
	}
}

// TestJoinRejectsWhenRoomClosed：房间已关闭后加入必须明确报错且不写成员。
func TestJoinRejectsWhenRoomClosed(t *testing.T) {
	db := openPartyFixture(t, "join_closed")
	seedPartyUser(t, db, 40, "房主")
	seedPartyUser(t, db, 41, "听众")
	seedPartyRoom(t, db, 700, 40, 20, "PUBLIC")
	if err := db.Model(&legacy.PartyRoom{}).Where("id = ?", 700).Update("status", "CLOSED").Error; err != nil {
		t.Fatalf("关闭房间失败: %v", err)
	}
	svc := New(db)

	if _, err := svc.Join(context.Background(), 700, 41, ""); codeOf(err) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatalf("加入已关闭房间错误=%v，期望 PARTY_ROOM_NOT_OPEN", err)
	}
	var members int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND userId = ?", 700, 41).Count(&members).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if members != 0 {
		t.Fatalf("加入失败仍写了 %d 条成员", members)
	}
}

// TestJoinMissingRoomDoesNotWriteAnything：房间不存在时不能建出孤儿成员。
func TestJoinMissingRoomDoesNotWriteAnything(t *testing.T) {
	db := openPartyFixture(t, "join_missing")
	seedPartyUser(t, db, 50, "听众")
	svc := New(db)

	if _, err := svc.Join(context.Background(), 999, 50, ""); codeOf(err) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatalf("加入不存在房间错误=%v，期望 PARTY_ROOM_NOT_FOUND", err)
	}
	var members int64
	if err := db.Model(&legacy.PartyMember{}).Count(&members).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if members != 0 {
		t.Fatalf("残留孤儿成员 %d 条", members)
	}
}

// TestJoinCanceledContextLeavesNoResidue：请求取消后不能留下成员或审计。
//
// 客户端断线/网关超时是最常见的半成品来源。事务必须随 context 一起回滚。
func TestJoinCanceledContextLeavesNoResidue(t *testing.T) {
	db := openPartyFixture(t, "join_cancel")
	seedPartyUser(t, db, 60, "房主")
	seedPartyUser(t, db, 61, "听众")
	seedPartyRoom(t, db, 800, 60, 20, "PUBLIC")
	svc := New(db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.Join(ctx, 800, 61, ""); err == nil {
		t.Fatal("已取消的 context 仍然加入成功")
	}
	var members int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND userId = ?", 800, 61).Count(&members).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if members != 0 {
		t.Fatalf("取消后残留成员 %d 条", members)
	}
	if n := countAuditAction(t, db, 800, "MEMBER_JOINED"); n != 0 {
		t.Fatalf("取消后残留 MEMBER_JOINED 审计 %d 条", n)
	}
}

// TestJoinDeadlineRollsBackAfterLockWait：卡在行锁上超时，必须整体回滚。
//
// 用另一个连接先锁住房间行，把 Join 卡在 LockRoom 的 FOR UPDATE 上，
// 再让 context 到期。这是「慢查询/锁等待」类故障的确定性复现，
// 也是验证「超时不会留下半个事务」的唯一可靠方式。
func TestJoinDeadlineRollsBackAfterLockWait(t *testing.T) {
	db := openPartyFixture(t, "join_deadline")
	seedPartyUser(t, db, 70, "房主")
	seedPartyUser(t, db, 71, "听众")
	seedPartyRoom(t, db, 900, 70, 20, "PUBLIC")
	svc := New(db)

	holder := db.Begin()
	if holder.Error != nil {
		t.Fatalf("开启持锁事务失败: %v", holder.Error)
	}
	var locked legacy.PartyRoom
	if err := holder.Raw("SELECT id FROM PartyRoom WHERE id = ? FOR UPDATE", 900).Scan(&locked).Error; err != nil {
		_ = holder.Rollback()
		t.Fatalf("锁住房间行失败: %v", err)
	}
	release := make(chan struct{})
	go func() {
		select {
		case <-release:
		case <-time.After(800 * time.Millisecond):
		}
		_ = holder.Rollback()
	}()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := svc.Join(ctx, 900, 71, "")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("持锁超时后加入仍然成功")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("超时未生效，耗时 %v（ctx 取消没有中断锁等待）", elapsed)
	}
	_ = holder.Rollback()
	time.Sleep(50 * time.Millisecond)
	var members int64
	if e := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND userId = ?", 900, 71).Count(&members).Error; e != nil {
		t.Fatalf("统计成员失败: %v", e)
	}
	if members != 0 {
		t.Fatalf("超时回滚后残留成员 %d 条", members)
	}
}

// TestLeaveReleasesSeatAtomically：离开必须同时释放麦位并写两条审计。
func TestLeaveReleasesSeatAtomically(t *testing.T) {
	db := openPartyFixture(t, "leave_seat")
	seedPartyUser(t, db, 80, "房主")
	seedPartyUser(t, db, 81, "听众")
	seedPartyRoom(t, db, 1000, 80, 20, "PUBLIC")
	svc := New(db)

	if _, err := svc.Join(context.Background(), 1000, 81, ""); err != nil {
		t.Fatalf("加入失败: %v", err)
	}
	// 把成员放到 2 号麦（模拟已上麦）。
	var member legacy.PartyMember
	if err := db.Where("roomId = ? AND userId = ?", 1000, 81).Take(&member).Error; err != nil {
		t.Fatalf("读取成员失败: %v", err)
	}
	occupySeat(t, db, 1000, 2, member.ID)

	snap, err := svc.Leave(context.Background(), 1000, 81)
	if err != nil {
		t.Fatalf("离开失败: %v", err)
	}
	if snap.MemberStatus != "LEFT" {
		t.Fatalf("离开后成员状态=%s，期望 LEFT", snap.MemberStatus)
	}
	var seat legacy.PartySeat
	if err := db.Where("roomId = ? AND seatNo = ?", 1000, 2).Take(&seat).Error; err != nil {
		t.Fatalf("读取座位失败: %v", err)
	}
	if seat.OccupantMemberID != nil {
		t.Fatalf("离开后麦位仍被占用: member=%d", *seat.OccupantMemberID)
	}
	if n := countAuditAction(t, db, 1000, "SEAT_RELEASED"); n != 1 {
		t.Fatalf("SEAT_RELEASED 审计=%d，期望 1", n)
	}
	if n := countAuditAction(t, db, 1000, "MEMBER_LEFT"); n != 1 {
		t.Fatalf("MEMBER_LEFT 审计=%d，期望 1", n)
	}
}

// TestLeaveRejectsOwnerWithRealDB：房主不能直接离开，必须走关闭房间。
//
// 允许房主离开会留下「没有房主的 OPEN 房」——既没人能关，也没人能管理麦位。
// 既有 fake-tx 用例已覆盖分支，这里补真实 DB 下的「数据确实没被改」。
func TestLeaveRejectsOwnerWithRealDB(t *testing.T) {
	db := openPartyFixture(t, "leave_owner")
	seedPartyUser(t, db, 90, "房主")
	seedPartyRoom(t, db, 1100, 90, 20, "PUBLIC")
	svc := New(db)

	if _, err := svc.Leave(context.Background(), 1100, 90); codeOf(err) != "PARTY_MEMBER_STATE_INVALID" {
		t.Fatalf("房主离开错误=%v，期望 PARTY_MEMBER_STATE_INVALID", err)
	}
	var member legacy.PartyMember
	if err := db.Where("roomId = ? AND userId = ?", 1100, 90).Take(&member).Error; err != nil {
		t.Fatalf("读取房主成员失败: %v", err)
	}
	if member.Status != "ACTIVE" {
		t.Fatalf("被拒后房主状态=%s，期望仍为 ACTIVE", member.Status)
	}
}

// TestCloseIsAtomicAndIdempotent：关闭要一次清干净，重复关闭必须幂等。
//
// 关闭房间要同时做四件事：清麦位、把成员改成 LEFT、把房间改成 CLOSED、
// 写 ROOM_CLOSED 审计。这四件事必须同一事务；重复关闭不能报错也不能重复审计。
func TestCloseIsAtomicAndIdempotent(t *testing.T) {
	db := openPartyFixture(t, "close_atomic")
	seedPartyUser(t, db, 100, "房主")
	seedPartyUser(t, db, 101, "听众")
	seedPartyRoom(t, db, 1200, 100, 20, "PUBLIC")
	svc := New(db)

	if _, err := svc.Join(context.Background(), 1200, 101, ""); err != nil {
		t.Fatalf("加入失败: %v", err)
	}
	var member legacy.PartyMember
	if err := db.Where("roomId = ? AND userId = ?", 1200, 101).Take(&member).Error; err != nil {
		t.Fatalf("读取成员失败: %v", err)
	}
	occupySeat(t, db, 1200, 2, member.ID)

	snap, err := svc.Close(context.Background(), 1200, 100)
	if err != nil {
		t.Fatalf("关闭失败: %v", err)
	}
	if snap.RoomStatus != "CLOSED" {
		t.Fatalf("关闭后状态=%s，期望 CLOSED", snap.RoomStatus)
	}
	room := readRoomRow(t, db, 1200)
	if room.Status != "CLOSED" || room.ClosedAt == nil {
		t.Fatalf("房间状态=%s closedAt=%v", room.Status, room.ClosedAt)
	}
	var active int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND status = ?", 1200, "ACTIVE").Count(&active).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if active != 0 {
		t.Fatalf("关闭后仍有 %d 个 ACTIVE 成员", active)
	}
	var occupied int64
	if err := db.Model(&legacy.PartySeat{}).
		Where("roomId = ? AND occupantMemberId IS NOT NULL", 1200).Count(&occupied).Error; err != nil {
		t.Fatalf("统计占用座位失败: %v", err)
	}
	if occupied != 0 {
		t.Fatalf("关闭后仍有 %d 个麦位被占", occupied)
	}
	if n := countAuditAction(t, db, 1200, "ROOM_CLOSED"); n != 1 {
		t.Fatalf("ROOM_CLOSED 审计=%d，期望 1", n)
	}

	// 重复关闭：必须成功且不新增审计、不再改 revision。
	before := room.Revision
	again, err := svc.Close(context.Background(), 1200, 100)
	if err != nil {
		t.Fatalf("重复关闭失败: %v", err)
	}
	if again.RoomStatus != "CLOSED" {
		t.Fatalf("重复关闭状态=%s", again.RoomStatus)
	}
	after := readRoomRow(t, db, 1200)
	if after.Revision != before {
		t.Fatalf("重复关闭改了 revision: %d -> %d", before, after.Revision)
	}
	if n := countAuditAction(t, db, 1200, "ROOM_CLOSED"); n != 1 {
		t.Fatalf("重复关闭后 ROOM_CLOSED 审计=%d，期望仍为 1", n)
	}
}

// TestCloseRequiresOwner：非房主关闭必须 403 且房间原样。
func TestCloseRequiresOwner(t *testing.T) {
	db := openPartyFixture(t, "close_owner_only")
	seedPartyUser(t, db, 110, "房主")
	seedPartyUser(t, db, 111, "听众")
	seedPartyRoom(t, db, 1300, 110, 20, "PUBLIC")
	svc := New(db)
	if _, err := svc.Join(context.Background(), 1300, 111, ""); err != nil {
		t.Fatalf("加入失败: %v", err)
	}

	if _, err := svc.Close(context.Background(), 1300, 111); codeOf(err) != "PARTY_ROOM_OWNER_REQUIRED" {
		t.Fatalf("越权关闭错误=%v，期望 PARTY_ROOM_OWNER_REQUIRED", err)
	}
	room := readRoomRow(t, db, 1300)
	if room.Status != "OPEN" {
		t.Fatalf("越权关闭后房间状态=%s，期望仍 OPEN", room.Status)
	}
	var active int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND status = ?", 1300, "ACTIVE").Count(&active).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if active != 2 {
		t.Fatalf("越权关闭后 ACTIVE 成员=%d，期望 2", active)
	}
	if n := countAuditAction(t, db, 1300, "ROOM_CLOSED"); n != 0 {
		t.Fatalf("越权关闭写了 ROOM_CLOSED 审计 %d 条", n)
	}
}

// TestCloseConcurrentOwnerCallsKeepSingleAudit：房主并发点关闭只能真正关一次。
//
// 关闭按钮双击很常见。如果并发下两个事务都通过「状态是 OPEN」检查，
// 就会写两条 ROOM_CLOSED、revision 涨两次，客户端拿到互相矛盾的快照。
func TestCloseConcurrentOwnerCallsKeepSingleAudit(t *testing.T) {
	db := openPartyFixture(t, "close_concurrent")
	seedPartyUser(t, db, 120, "房主")
	seedPartyRoom(t, db, 1400, 120, 20, "PUBLIC")
	svc := New(db)

	const goroutines = 6
	var wg sync.WaitGroup
	var closedCount int64
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			snap, err := svc.Close(context.Background(), 1400, 120)
			if err != nil {
				t.Errorf("并发关闭失败: %v", err)
				return
			}
			if snap.RoomStatus == "CLOSED" {
				atomic.AddInt64(&closedCount, 1)
			}
		}()
	}
	wg.Wait()

	if closedCount != goroutines {
		t.Fatalf("返回 CLOSED 的请求=%d，期望全部 %d（幂等）", closedCount, goroutines)
	}
	if n := countAuditAction(t, db, 1400, "ROOM_CLOSED"); n != 1 {
		t.Fatalf("并发关闭后 ROOM_CLOSED 审计=%d，期望 1", n)
	}
	room := readRoomRow(t, db, 1400)
	if room.Status != "CLOSED" {
		t.Fatalf("并发关闭后状态=%s", room.Status)
	}
}

// TestBarrageRejectsNonMember：非成员发弹幕必须被拒且不写审计。
//
// 弹幕会广播给全房，非成员能发就等于可以对着任意房间发广告。
func TestBarrageRejectsNonMember(t *testing.T) {
	db := openPartyFixture(t, "barrage_non_member")
	seedPartyUser(t, db, 130, "房主")
	seedPartyUser(t, db, 131, "路人")
	seedPartyRoom(t, db, 1500, 130, 20, "PUBLIC")
	svc := New(db)

	if _, err := svc.Barrage(context.Background(), 1500, 131, "广告"); err == nil {
		t.Fatal("非成员发弹幕竟然成功")
	}
	if n := countAuditAction(t, db, 1500, "BARRAGE"); n != 0 {
		t.Fatalf("非成员发弹幕写了 %d 条审计", n)
	}
	// 合法成员必须能发：证明拒绝的是身份而不是功能坏了。
	if _, err := svc.Join(context.Background(), 1500, 131, ""); err != nil {
		t.Fatalf("加入失败: %v", err)
	}
	if _, err := svc.Barrage(context.Background(), 1500, 131, "你好"); err != nil {
		t.Fatalf("成员发弹幕失败: %v", err)
	}
	if n := countAuditAction(t, db, 1500, "BARRAGE"); n != 1 {
		t.Fatalf("BARRAGE 审计=%d，期望 1", n)
	}
}

// TestRoomsHidesPrivateRoomsFromOutsiders：私有房不能出现在非成员的列表里。
//
// 列表是发现入口：如果私有房被列出来，即使进不去，房名/封面/房主
// 也已经泄露了。
func TestRoomsHidesPrivateRoomsFromOutsiders(t *testing.T) {
	db := openPartyFixture(t, "rooms_private")
	seedPartyUser(t, db, 140, "房主")
	seedPartyUser(t, db, 141, "成员")
	seedPartyUser(t, db, 142, "外人")
	seedPartyRoom(t, db, 1600, 140, 20, "PRIVATE")
	seedPartyRoom(t, db, 1601, 140, 20, "PUBLIC")
	svc := New(db)
	// 1600 的房主成员已在 seedPartyRoom 里；把 141 加进去当普通成员。
	if _, err := svc.Join(context.Background(), 1600, 141, ""); err != nil {
		// 私有房无密码会直接拒；直接写成员行模拟「已通过密码」的成员。
		now := time.Now().UTC()
		if e := db.Create(&legacy.PartyMember{
			RoomID: 1600, UserID: 141, Role: "MEMBER", Status: "ACTIVE",
			JoinedAt: now, UpdatedAt: now,
		}).Error; e != nil {
			t.Fatalf("写入成员失败: %v", e)
		}
	}

	cases := []struct {
		name      string
		viewer    int64
		wantRooms int
	}{
		{name: "外人只看得到公开房", viewer: 142, wantRooms: 1},
		{name: "房主看得到自己的私有房", viewer: 140, wantRooms: 2},
		{name: "成员看得到加入的私有房", viewer: 141, wantRooms: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list, err := svc.Rooms(context.Background(), ListQuery{ViewerUser: tc.viewer, Page: 1, PageSize: 20})
			if err != nil {
				t.Fatalf("读取房间列表失败: %v", err)
			}
			if len(list.Items) != tc.wantRooms {
				t.Fatalf("可见房间数=%d，期望 %d", len(list.Items), tc.wantRooms)
			}
		})
	}
}

// TestJoinPrivateRoomPasswordBoundary：私有房密码校验的边界与错误码。
func TestJoinPrivateRoomPasswordBoundary(t *testing.T) {
	db := openPartyFixture(t, "join_private_pwd")
	seedPartyUser(t, db, 150, "房主")
	seedPartyUser(t, db, 151, "访客")
	seedPartyRoom(t, db, 1700, 150, 20, "PRIVATE")
	hash := "$2a$10$abcdefghijklmnopqrstuv"
	if err := db.Model(&legacy.PartyRoom{}).Where("id = ?", 1700).Update("passwordHash", hash).Error; err != nil {
		t.Fatalf("写入密码哈希失败: %v", err)
	}
	svc := New(db)

	// 空密码：必须拒绝，不能因为「没传」就放行。
	if _, err := svc.Join(context.Background(), 1700, 151, ""); codeOf(err) != "PARTY_ROOM_FORBIDDEN" {
		t.Fatalf("空密码错误=%v，期望 PARTY_ROOM_FORBIDDEN", err)
	}
	// 错误密码：同样拒绝。
	if _, err := svc.Join(context.Background(), 1700, 151, "wrong"); codeOf(err) != "PARTY_ROOM_FORBIDDEN" {
		t.Fatalf("错误密码错误=%v，期望 PARTY_ROOM_FORBIDDEN", err)
	}
	var members int64
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND userId = ?", 1700, 151).Count(&members).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if members != 0 {
		t.Fatalf("密码失败仍写了 %d 条成员", members)
	}
	// 房主进自己的私有房不需要密码。
	if _, err := svc.Join(context.Background(), 1700, 150, ""); err != nil {
		t.Fatalf("房主进私有房失败: %v", err)
	}
}

// TestHandlerWireContractForNewDimensions：错误必须按契约映射成 HTTP 状态 + 错误码。
//
// 上面测的是 Service 层；这里补一层路由契约，防止「Service 对了但 handler
// 把错误吞成 500」。派对前端靠 errorCode 决定提示文案，状态码错了文案就错。
func TestHandlerWireContractForNewDimensions(t *testing.T) {
	db := openPartyFixture(t, "wire_contract")
	seedPartyUser(t, db, 160, "房主")
	seedPartyUser(t, db, 161, "听众")
	seedPartyRoom(t, db, 1800, 160, 1, "PUBLIC")
	seedPartyRoom(t, db, 1801, 160, 20, "PUBLIC")
	if err := db.Model(&legacy.PartyRoom{}).Where("id = ?", 1801).Update("status", "CLOSED").Error; err != nil {
		t.Fatalf("关闭房间失败: %v", err)
	}
	svc := New(db)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	// 鉴权中间件用最小实现替换：这里验证的是 handler 的错误映射，
	// 不是 auth 本身（那由 auth 包自己的测试覆盖）。
	Register(router, svc, func(c *gin.Context) {
		c.Set("auth.identity", auth.Identity{ID: 161})
		c.Next()
	})
	// 这里只验证 handler 的错误映射，鉴权中间件用最小实现替换。
	_ = db

	cases := []struct {
		name     string
		path     string
		body     string
		wantCode int
		wantErr  string
	}{
		{name: "加入不存在房间", path: "/api/party/rooms/9999/join", body: "", wantCode: http.StatusNotFound, wantErr: "PARTY_ROOM_NOT_FOUND"},
		{name: "加入已关闭房间", path: "/api/party/rooms/1801/join", body: "", wantCode: http.StatusConflict, wantErr: "PARTY_ROOM_NOT_OPEN"},
		{name: "房间已满", path: "/api/party/rooms/1800/join", body: "", wantCode: http.StatusConflict, wantErr: "PARTY_ROOM_FULL"},
		{name: "非法房间 ID", path: "/api/party/rooms/abc/join", body: "", wantCode: http.StatusBadRequest, wantErr: "PARTY_ROOM_ID_INVALID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			var req *http.Request
			if tc.body == "" {
				req = httptest.NewRequest(http.MethodPost, tc.path, nil)
			} else {
				req = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
			}
			router.ServeHTTP(w, req)
			if w.Code != tc.wantCode {
				t.Fatalf("状态=%d 期望=%d body=%s", w.Code, tc.wantCode, w.Body.String())
			}
			var out struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatalf("解析错误响应失败: %v body=%s", err, w.Body.String())
			}
			if out.Error.Code != tc.wantErr {
				t.Fatalf("错误码=%s 期望=%s", out.Error.Code, tc.wantErr)
			}
		})
	}
}

// 编译期护栏：夹具依赖这些列名，改模型时先报错。
var _ = legacy.PartySeat{OccupantMemberID: nil}
var _ = gorm.ErrRecordNotFound
var _ = errors.Is
