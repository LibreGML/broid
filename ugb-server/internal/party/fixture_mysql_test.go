package party

import (
	"regexp"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 本文件：party 包「事务/并发/超时」维度集成测试的共用夹具。
//
// 为什么必须用真实 MySQL：派对的正确性几乎全部压在事务语义上——
// LockRoom 的行锁、唯一键兜住并发重复成员、Close 时「清麦+踢人+改状态+
// 写审计」必须同一事务。用 fake tx 只能证明「调用了哪些方法」，
// 证明不了「中途失败会不会留下半个房间」。

const partyFixturePrefix = "ugb_auth_test_party_"

// openPartyFixture 建独立库并迁移派对相关表。
//
// 关键点：PartyMember(roomId,userId) 与 PartySeat(roomId,seatNo) 的唯一键
// 线上由迁移保证，AutoMigrate 不会生成。缺了它们，「并发加入只产生一条成员」
// 和「并发送座不会产生两个 1 号麦」这两条断言就永远是假通过。
func openPartyFixture(t *testing.T, name string) *gorm.DB {
	t.Helper()
	if !regexp.MustCompile(`^[a-z0-9_]+` + `$`).MatchString(name) {
		t.Fatalf("非法夹具名 %q", name)
	}
	cfg := mysqltest.Config(t)
	adminDB, adminSQL := mysqltest.OpenGorm(t, cfg)
	fixture := partyFixturePrefix + name
	if err := adminDB.Exec("DROP DATABASE IF EXISTS " + fixture).Error; err != nil {
		t.Fatalf("清理残留夹具失败: %v", err)
	}
	if err := adminDB.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatalf("创建夹具库失败: %v", err)
	}
	t.Cleanup(func() {
		if err := adminDB.Exec("DROP DATABASE " + fixture).Error; err != nil {
			t.Errorf("清理夹具库 %s 失败: %v", fixture, err)
		}
		_ = adminSQL.Close()
	})
	cfg.DBName = fixture
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{
		// 错误级日志：并发用例失败时必须能看见 1213/1062 这类底层原因。
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		t.Fatalf("连接夹具库失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("获取底层连接失败: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := db.AutoMigrate(
		&legacy.User{}, &legacy.PlatformAvatar{},
		&legacy.PartyCategory{}, &legacy.PartyRoom{}, &legacy.PartyMember{},
		&legacy.PartySeat{}, &legacy.PartyAuditEvent{},
		&ugb.UserAvatar{}, &ugb.Media{},
	); err != nil {
		t.Fatalf("迁移派对表失败: %v", err)
	}
	// 线上唯一键：并发去重的唯一保障，必须补齐。
	uniques := []string{
		"ALTER TABLE PartyMember ADD UNIQUE KEY uq_party_member_room_user (roomId, userId)",
		"ALTER TABLE PartySeat ADD UNIQUE KEY uq_party_seat_room_no (roomId, seatNo)",
	}
	for _, ddl := range uniques {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("补齐唯一键失败: %v", err)
		}
	}
	return db
}

// seedPartyUser 造一个可被 UserProfile 查到的用户（昵称用于列表/审计展示）。
func seedPartyUser(t *testing.T, db *gorm.DB, id int64, nickname string) {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Create(&legacy.User{
		ID: id, Nickname: nickname, Phone: "13800000000", Role: "USER", Status: "ACTIVE",
		InterestsJSON: "[]", PurposesJSON: "[]", CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入用户 %d 失败: %v", id, err)
	}
}

// seedPartyCategory 造一个分类；enabled 对应后台的 visible。
func seedPartyCategory(t *testing.T, db *gorm.DB, id, label string, enabled bool) {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Create(&legacy.PartyCategory{
		ID: id, Label: label, Visual: "city", Tone: "blue", SortOrder: 10,
		Enabled: enabled, CreatedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入分类 %s 失败: %v", id, err)
	}
}

// seedPartyRoom 造一间已存在的房间（跳过 CreateRoom，避免夹具依赖被测逻辑）。
func seedPartyRoom(t *testing.T, db *gorm.DB, roomID, ownerID int64, capacity int, visibility string) {
	t.Helper()
	now := time.Now().UTC()
	room := &legacy.PartyRoom{
		ID: roomID, OwnerUserID: ownerID, Title: "测试房间", Category: "CITY_WALK",
		Status: "OPEN", Visibility: visibility, Capacity: capacity, SeatCount: 8,
		RTCRoomKey: "party-test", CreatedAt: now, UpdatedAt: now,
	}
	if err := db.Create(room).Error; err != nil {
		t.Fatalf("写入房间 %d 失败: %v", roomID, err)
	}
	// 房主必须是 ACTIVE 成员，否则容量/角色语义与线上不一致。
	if err := db.Create(&legacy.PartyMember{
		RoomID: roomID, UserID: ownerID, Role: "OWNER", Status: "ACTIVE",
		JoinedAt: now, UpdatedAt: now,
	}).Error; err != nil {
		t.Fatalf("写入房主成员失败: %v", err)
	}
	// 房间必须自带麦位：线上建房与 Join 都会 EnsureDefaultSeats，
	// 夹具缺麦位会让「上麦/释放麦位」类断言测到不存在的对象。
	seats := make([]legacy.PartySeat, 8)
	for i := range seats {
		seats[i] = legacy.PartySeat{
			RoomID: roomID, SeatNo: i + 1, Status: "OPEN", UpdatedAt: now,
		}
	}
	if err := db.Create(&seats).Error; err != nil {
		t.Fatalf("写入麦位失败: %v", err)
	}
}

// occupySeat 把某成员放到指定麦位（模拟已上麦），返回座位行。
// 夹具房间已预置 8 个麦位，所以这里是更新而不是插入。
func occupySeat(t *testing.T, db *gorm.DB, roomID, seatNo int64, memberID int64) legacy.PartySeat {
	t.Helper()
	now := time.Now().UTC()
	if err := db.Model(&legacy.PartySeat{}).
		Where("roomId = ? AND seatNo = ?", roomID, seatNo).
		Updates(map[string]any{"occupantMemberId": memberID, "occupiedAt": now, "updatedAt": now}).Error; err != nil {
		t.Fatalf("占用麦位失败: %v", err)
	}
	var seat legacy.PartySeat
	if err := db.Where("roomId = ? AND seatNo = ?", roomID, seatNo).Take(&seat).Error; err != nil {
		t.Fatalf("读取麦位失败: %v", err)
	}
	return seat
}

// partyCounts 一次性读出断言需要的全部计数，减少往返也避免读到中间态。
func partyCounts(t *testing.T, db *gorm.DB, roomID int64) (activeMembers, audits, seats int64) {
	t.Helper()
	if err := db.Model(&legacy.PartyMember{}).
		Where("roomId = ? AND status = ?", roomID, "ACTIVE").Count(&activeMembers).Error; err != nil {
		t.Fatalf("统计成员失败: %v", err)
	}
	if err := db.Model(&legacy.PartyAuditEvent{}).Where("roomId = ?", roomID).Count(&audits).Error; err != nil {
		t.Fatalf("统计审计失败: %v", err)
	}
	if err := db.Model(&legacy.PartySeat{}).Where("roomId = ?", roomID).Count(&seats).Error; err != nil {
		t.Fatalf("统计座位失败: %v", err)
	}
	return
}

// readRoomRow 读房间当前状态，用于断言「回滚后还是原样」。
func readRoomRow(t *testing.T, db *gorm.DB, roomID int64) legacy.PartyRoom {
	t.Helper()
	var room legacy.PartyRoom
	if err := db.Where("id = ?", roomID).Take(&room).Error; err != nil {
		t.Fatalf("读取房间失败: %v", err)
	}
	return room
}

// countAuditAction 统计某动作的审计条数（并发下用于证明「只发生一次」）。
func countAuditAction(t *testing.T, db *gorm.DB, roomID int64, action string) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&legacy.PartyAuditEvent{}).
		Where("roomId = ? AND action = ?", roomID, action).Count(&n).Error; err != nil {
		t.Fatalf("统计审计动作失败: %v", err)
	}
	return n
}

// dropTable 移除一张表，构造「事务中途失败」的确定性故障。
func dropTable(t *testing.T, db *gorm.DB, table string) {
	t.Helper()
	if err := db.Exec("DROP TABLE " + table).Error; err != nil {
		t.Fatalf("移除表 %s 失败: %v", table, err)
	}
}
