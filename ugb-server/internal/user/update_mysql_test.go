package user

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"gorm.io/gorm"
)

// 为什么用真实 MySQL：user.Update 的副作用全在 SQL 里（NULL 语义、updatedAt、
// ugb_user_avatar 关联行的替换、唯一键冲突回滚），fakeStore 只能证明 Go 分支，
// 证明不了「库里到底写成了什么」。这里每个场景用独立隔离库，结束即 DROP。

// userFixture 是本文件统一的真实库夹具：User、平台头像、上传头像关联、
// 拉黑/关注/动态/访客/扩展资料，缺哪张表都会让「合法路径」变成 1146 而不是断言失败。
type userFixture struct {
	db      *gorm.DB
	service *Service
	now     time.Time
}

func newUserFixture(t *testing.T, database string) *userFixture {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, adminSQL := mysqltest.OpenGorm(t, cfg)
	t.Cleanup(func() { _ = adminSQL.Close() })
	if err := admin.Exec("CREATE DATABASE " + database).Error; err != nil {
		t.Fatalf("建库 %s 失败: %v", database, err)
	}
	t.Cleanup(func() {
		if err := admin.Exec("DROP DATABASE " + database).Error; err != nil {
			t.Errorf("清理库 %s 失败: %v", database, err)
		}
	})
	cfg.DBName = database
	db, sqlDB := mysqltest.OpenGorm(t, cfg)
	t.Cleanup(func() { _ = sqlDB.Close() })

	// 按迁移建 ugb_media / ugb_media_audit，避免手写 DDL 与生产 schema 漂移。
	mysqltest.CreateTable(t, db, "000022_create_ugb_media.up.sql", "ugb_media")
	if err := db.Exec("ALTER TABLE ugb_media ADD COLUMN object_key VARCHAR(512) NOT NULL DEFAULT '', ADD COLUMN public_url VARCHAR(1024) NOT NULL DEFAULT ''").Error; err != nil {
		t.Fatalf("补 ugb_media 列失败: %v", err)
	}
	mysqltest.CreateTable(t, db, "000091_admin_console.up.sql", "ugb_media_audit")
	// 主页背景：Update 里「清空背景」会写这张表，缺表会让合法路径变成 1146。
	mysqltest.CreateTable(t, db, "000051_create_ugb_user_background.up.sql", "ugb_user_background")
	// 会员表：资料视图会查它判断在线隐身/人气可见性；缺表只会打 WARN，
	// 但会在 -race 日志里制造噪声，也容易掩盖真实失败，所以按迁移建上。
	mysqltest.CreateTable(t, db, "000055_create_ugb_vip_membership.up.sql", "ugb_vip_membership")
	if err := db.AutoMigrate(
		&legacy.User{}, &legacy.PlatformAvatar{}, &legacy.BlockRelation{}, &legacy.Follow{},
		&ugb.Media{}, &ugb.UserAvatar{}, &ugb.UserExt{}, &ugb.UserPhoto{},
	); err != nil {
		t.Fatalf("迁移夹具表失败: %v", err)
	}
	// 拉黑/关注是 Nest 历史表，迁移目录里没有建表语句；AutoMigrate 只按模型建列，
	// 不会带唯一键。而 store.block/follow 用的都是 INSERT IGNORE——幂等语义完全依赖
	// (blockerId, blockedId)/(followerId, followingId) 上的唯一键。这里显式补上，
	// 与生产一致；如果生产缺这两个唯一键，重复拉黑/关注就会真的插出多行（见报告）。
	for _, ddl := range []string{
		"ALTER TABLE `BlockRelation` ADD UNIQUE KEY uk_blocker_blocked (blockerId, blockedId)",
		"ALTER TABLE `Follow` ADD UNIQUE KEY uk_follower_following (followerId, followingId)",
		// Post 与 ugb_profile_visit 只在 Profile/访客路径用到，手写最小列即可。
		"CREATE TABLE IF NOT EXISTS `Post` (id BIGINT PRIMARY KEY AUTO_INCREMENT, userId BIGINT NOT NULL, content TEXT NOT NULL, mediaJson TEXT NOT NULL, status VARCHAR(16) NOT NULL, visibility VARCHAR(16) NOT NULL, city VARCHAR(64) NULL, auditReason VARCHAR(255) NULL, likesCount INT NOT NULL DEFAULT 0, commentsCount INT NOT NULL DEFAULT 0, favoritesCount INT NOT NULL DEFAULT 0, createdAt DATETIME(3) NOT NULL, updatedAt DATETIME(3) NOT NULL)",
		"CREATE TABLE IF NOT EXISTS `ugb_profile_visit` (id BIGINT PRIMARY KEY AUTO_INCREMENT, host_id BIGINT NOT NULL, visitor_id BIGINT NOT NULL, visit_count INT NOT NULL DEFAULT 0, last_visited_at DATETIME(3) NOT NULL, created_at DATETIME(3) NOT NULL, UNIQUE KEY uk_host_visitor (host_id, visitor_id))",
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("建表失败: %v", err)
		}
	}
	return &userFixture{db: db, service: New(db, geo.Config{}), now: time.Now().UTC()}
}

// seedUser 插入一个 ACTIVE 用户，字段用指针语义（nil = NULL）。
func (f *userFixture) seedUser(t *testing.T, id int64, nickname string) *legacy.User {
	t.Helper()
	publicID := "YG" + strconv.FormatInt(id, 10)
	bio := "简介"
	city := "上海"
	gender := "男"
	birthYear := 1995
	phone := "1380013" + strconv.FormatInt(id%10000, 10)
	row := &legacy.User{
		ID: id, PublicID: &publicID, Phone: phone, Nickname: nickname,
		Role: "USER", Status: "ACTIVE", Bio: &bio, City: &city, Gender: &gender, BirthYear: &birthYear,
		InterestsJSON: "[]", PurposesJSON: "[]",
		NearbyVisible: true, StrangerGreetingEnabled: true, OnboardingCompleted: true,
		CreatedAt: f.now, UpdatedAt: f.now,
	}
	if err := f.db.Create(row).Error; err != nil {
		t.Fatalf("插入用户 %d 失败: %v", id, err)
	}
	return row
}

// mustUser 直接读库，用于断言真实落库值而不是服务层返回值。
func (f *userFixture) mustUser(t *testing.T, id int64) legacy.User {
	t.Helper()
	var row legacy.User
	if err := f.db.Where("id = ?", id).Take(&row).Error; err != nil {
		t.Fatalf("读用户 %d 失败: %v", id, err)
	}
	return row
}

// TestMySQLUpdatePersistsAndClearsFields 覆盖正常路径的副作用：
// 昵称/简介/城市/性别/生日真实落库，空串清空成 NULL，生日同步 birthYear。
func TestMySQLUpdatePersistsAndClearsFields(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_update_persist")
	userID := int64(1001)
	f.seedUser(t, userID, "旧昵称")

	t.Run("正常路径写库", func(t *testing.T) {
		nick := "新昵称"
		bio := "这是我的简介"
		city := "杭州市"
		gender := "女"
		birthday := "2000-05-01"
		interests := []string{"旅行", "音乐"}
		purposes := []string{"同城聊天"}
		persona := []string{"温柔"}
		voice := "甜妹音"

		// 不带 onboardingCompleted：该用户已完成引导，这里是「老用户改资料」的常见路径。
		got, err := f.service.Update(context.Background(), userID, updateInput{
			Nickname: &nick, Bio: ptrToStrPtr(bio), City: ptrToStrPtr(city),
			Gender: ptrToStrPtr(gender), Birthday: ptrToStrPtr(birthday),
			Interests: &interests, Purposes: &purposes, PersonaTags: &persona,
			VoiceType: ptrToStrPtr(voice),
		})
		if err != nil {
			t.Fatalf("更新失败: %v", err)
		}
		// 返回值必须反映新值（不是读旧快照）。
		if got.Nickname != nick || got.Bio == nil || *got.Bio != bio {
			t.Fatalf("返回值未反映新资料: %#v", got.Profile)
		}
		if got.Birthday == nil || *got.Birthday != birthday {
			t.Fatalf("生日 = %v", got.Birthday)
		}
		if got.VoiceType == nil || *got.VoiceType != voice {
			t.Fatalf("声线 = %v", got.VoiceType)
		}

		row := f.mustUser(t, userID)
		if row.Nickname != nick {
			t.Fatalf("库里昵称 = %q", row.Nickname)
		}
		if row.Bio == nil || *row.Bio != bio {
			t.Fatalf("库里简介 = %v", row.Bio)
		}
		// city 经过 SanitizeTrendCity（去「市」），必须是规范化后的值。
		if row.City == nil || *row.City != "杭州" {
			t.Fatalf("库里城市 = %v", row.City)
		}
		if row.Gender == nil || *row.Gender != gender {
			t.Fatalf("库里性别 = %v", row.Gender)
		}
		// 传生日必须同时把 birthYear 改成生日年份，否则交友筛选会按旧年龄算。
		if row.BirthYear == nil || *row.BirthYear != 2000 {
			t.Fatalf("birthYear = %v", row.BirthYear)
		}
		if row.InterestsJSON != `["旅行","音乐"]` || row.PurposesJSON != `["同城聊天"]` {
			t.Fatalf("数组未落库: interests=%s purposes=%s", row.InterestsJSON, row.PurposesJSON)
		}
		if !row.UpdatedAt.After(f.now.Add(-time.Minute)) {
			t.Fatalf("updatedAt 未推进: %v", row.UpdatedAt)
		}
		var ext ugb.UserExt
		if err := f.db.Where("user_id = ?", userID).Take(&ext).Error; err != nil {
			t.Fatalf("扩展资料未写入: %v", err)
		}
		if ext.Birthday == nil || ext.Birthday.Format("2006-01-02") != birthday {
			t.Fatalf("扩展生日 = %v", ext.Birthday)
		}
		if ext.VoiceType == nil || *ext.VoiceType != voice {
			t.Fatalf("扩展声线 = %v", ext.VoiceType)
		}
	})

	t.Run("空串清空成NULL", func(t *testing.T) {
		// 服务层语义：外层指针非 nil、内层指针 nil 才是「显式清空」；
		// decodeUpdate 已把 JSON 里的 ""/null 统一成内层 nil，这里直接构造同一形态。
		var clearBio, clearCity *string
		if _, err := f.service.Update(context.Background(), userID, updateInput{
			Bio: &clearBio, City: &clearCity,
		}); err != nil {
			t.Fatalf("清空失败: %v", err)
		}
		row := f.mustUser(t, userID)
		if row.Bio != nil || row.City != nil {
			t.Fatalf("清空后仍非 NULL: bio=%v city=%v", row.Bio, row.City)
		}
		// 昵称没传，不能被顺手清掉。
		if row.Nickname != "新昵称" {
			t.Fatalf("未传字段被改写: %q", row.Nickname)
		}
	})

	t.Run("非法城市不改库", func(t *testing.T) {
		before := f.mustUser(t, userID)
		// 带数字/符号的城市名不是合法地名，SanitizeTrendCity 会清洗成空串并判非法。
		_, err := f.service.Update(context.Background(), userID, updateInput{City: ptrToStrPtr("上海123")})
		if err == nil {
			t.Fatal("非法城市应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "USER_PROFILE_INVALID")
		after := f.mustUser(t, userID)
		if after.City != nil || after.UpdatedAt != before.UpdatedAt {
			t.Fatalf("非法城市留下副作用: %#v", after)
		}
	})
}

// TestMySQLUpdateAvatarOwnershipAndSwap 覆盖头像归属校验与「上传头像/平台预设」互斥。
func TestMySQLUpdateAvatarOwnershipAndSwap(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_update_avatar")
	owner := int64(2001)
	thief := int64(2002)
	f.seedUser(t, owner, "本人")
	f.seedUser(t, thief, "盗用者")
	platform := legacy.PlatformAvatar{ID: 77, Path: "avatar-01.png", Enabled: true, SortOrder: 1}
	if err := f.db.Create(&platform).Error; err != nil {
		t.Fatal(err)
	}
	owned := ugb.Media{OwnerUserID: owner, Kind: "avatar", Path: "avatar/2026/12/08/own.jpg", Mime: "image/jpeg", Size: 10, Status: "NORMAL", CreatedAt: f.now, UpdatedAt: f.now}
	if err := f.db.Create(&owned).Error; err != nil {
		t.Fatal(err)
	}
	pending := ugb.Media{OwnerUserID: owner, Kind: "avatar", Path: "avatar/2026/12/08/pending.jpg", Mime: "image/jpeg", Size: 10, Status: "AUDITING", CreatedAt: f.now, UpdatedAt: f.now}
	if err := f.db.Create(&pending).Error; err != nil {
		t.Fatal(err)
	}
	blocked := ugb.Media{OwnerUserID: owner, Kind: "avatar", Path: "avatar/2026/12/08/blocked.jpg", Mime: "image/jpeg", Size: 10, Status: "BLOCKED", CreatedAt: f.now, UpdatedAt: f.now}
	if err := f.db.Create(&blocked).Error; err != nil {
		t.Fatal(err)
	}

	t.Run("使用他人头像被拒绝且不写关联行", func(t *testing.T) {
		_, err := f.service.Update(context.Background(), thief, updateInput{AvatarMediaID: &owned.ID})
		if err == nil {
			t.Fatal("盗用他人头像应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "USER_AVATAR_PRESET_INVALID")
		var count int64
		if err := f.db.Model(&ugb.UserAvatar{}).Where("user_id = ?", thief).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("越权后残留关联行 %d 条", count)
		}
	})

	t.Run("审核中头像被拒绝", func(t *testing.T) {
		_, err := f.service.Update(context.Background(), owner, updateInput{AvatarMediaID: &pending.ID})
		if err == nil {
			t.Fatal("审核中头像应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "MEDIA_AUDIT_PENDING")
	})

	t.Run("已封禁头像被拒绝", func(t *testing.T) {
		_, err := f.service.Update(context.Background(), owner, updateInput{AvatarMediaID: &blocked.ID})
		if err == nil {
			t.Fatal("封禁头像应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "MEDIA_AUDIT_BLOCKED")
	})

	t.Run("合法上传头像落库并清空平台预设", func(t *testing.T) {
		// 先设平台预设，再用上传头像覆盖，断言 avatarId 被清空。
		avatarID := platform.ID
		avatarPtr := &avatarID
		if _, err := f.service.Update(context.Background(), owner, updateInput{AvatarID: &avatarPtr}); err != nil {
			t.Fatalf("设平台头像失败: %v", err)
		}
		row := f.mustUser(t, owner)
		if row.AvatarID == nil || *row.AvatarID != platform.ID {
			t.Fatalf("平台头像未落库: %v", row.AvatarID)
		}
		if _, err := f.service.Update(context.Background(), owner, updateInput{AvatarMediaID: &owned.ID}); err != nil {
			t.Fatalf("设上传头像失败: %v", err)
		}
		row = f.mustUser(t, owner)
		if row.AvatarID != nil {
			t.Fatalf("上传头像生效后 avatarId 必须清空，实际 %v", *row.AvatarID)
		}
		var link ugb.UserAvatar
		if err := f.db.Where("user_id = ?", owner).Take(&link).Error; err != nil {
			t.Fatalf("上传头像关联未写入: %v", err)
		}
		if link.MediaID != owned.ID {
			t.Fatalf("关联 mediaId = %d，期望 %d", link.MediaID, owned.ID)
		}
	})

	t.Run("切回平台预设清空上传关联", func(t *testing.T) {
		avatarID := platform.ID
		avatarPtr := &avatarID
		if _, err := f.service.Update(context.Background(), owner, updateInput{AvatarID: &avatarPtr}); err != nil {
			t.Fatalf("切回预设失败: %v", err)
		}
		var count int64
		if err := f.db.Model(&ugb.UserAvatar{}).Where("user_id = ?", owner).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("切回预设后仍残留 %d 条上传关联", count)
		}
	})

	t.Run("不存在的平台头像被拒绝", func(t *testing.T) {
		missing := int64(99999)
		missingPtr := &missing
		_, err := f.service.Update(context.Background(), owner, updateInput{AvatarID: &missingPtr})
		if err == nil {
			t.Fatal("不存在的预设应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "USER_AVATAR_PRESET_INVALID")
	})
}

// TestMySQLUpdateRejectsSensitiveAndEmpty 覆盖违禁词与「无有效字段」两条 400 分支。
func TestMySQLUpdateRejectsSensitiveAndEmpty(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_update_reject")
	userID := int64(3001)
	f.seedUser(t, userID, "守规矩")
	before := f.mustUser(t, userID)

	t.Run("昵称含违禁词", func(t *testing.T) {
		nick := "法轮功宣传"
		_, err := f.service.Update(context.Background(), userID, updateInput{Nickname: &nick})
		if err == nil {
			t.Fatal("违禁昵称应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "SENSITIVE_WORD")
	})

	t.Run("简介含违禁词", func(t *testing.T) {
		_, err := f.service.Update(context.Background(), userID, updateInput{Bio: ptrToStrPtr("这里讲法轮功")})
		if err == nil {
			t.Fatal("违禁简介应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "SENSITIVE_WORD")
	})

	t.Run("标签含违禁词", func(t *testing.T) {
		tags := []string{"正常", "法轮功"}
		_, err := f.service.Update(context.Background(), userID, updateInput{PersonaTags: &tags})
		if err == nil {
			t.Fatal("违禁标签应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "SENSITIVE_WORD")
	})

	t.Run("无任何有效字段", func(t *testing.T) {
		_, err := f.service.Update(context.Background(), userID, updateInput{})
		if err == nil {
			t.Fatal("空更新应被拒绝")
		}
		wantServiceError(t, err, "BAD_REQUEST", "USER_PROFILE_INVALID")
	})

	t.Run("全部拒绝后库未变", func(t *testing.T) {
		after := f.mustUser(t, userID)
		if after.Nickname != before.Nickname || after.UpdatedAt != before.UpdatedAt {
			t.Fatalf("被拒绝的更新留下了副作用: %#v", after)
		}
	})
}

// TestMySQLUpdatePermissionOnDisabledAndMissing 覆盖权限/状态类错误码：
// 已注销（非 ACTIVE）用户改资料必须 401 AUTH_ACCOUNT_DISABLED，且库不被修改。
func TestMySQLUpdatePermissionOnDisabledAndMissing(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_update_perm")
	disabledID := int64(4001)
	missingID := int64(4002)
	f.seedUser(t, disabledID, "已注销")
	if err := f.db.Model(&legacy.User{}).Where("id = ?", disabledID).Update("status", "DISABLED").Error; err != nil {
		t.Fatal(err)
	}
	before := f.mustUser(t, disabledID)

	nick := "改个名"
	_, err := f.service.Update(context.Background(), disabledID, updateInput{Nickname: &nick})
	if err == nil {
		t.Fatal("已禁用账号改资料应被拒绝")
	}
	wantServiceError(t, err, "UNAUTHORIZED", "AUTH_ACCOUNT_DISABLED")

	after := f.mustUser(t, disabledID)
	if after.Nickname != before.Nickname || after.Status != "DISABLED" {
		t.Fatalf("禁用账号被改动: %#v", after)
	}

	_, err = f.service.Update(context.Background(), missingID, updateInput{Nickname: &nick})
	if err == nil {
		t.Fatal("不存在的用户应被拒绝")
	}
	wantServiceError(t, err, "UNAUTHORIZED", "AUTH_USER_NOT_FOUND")

	// Me 同样必须拒绝，避免已注销账号还能拉取完整资料。
	if _, err := f.service.Me(context.Background(), disabledID); err == nil {
		t.Fatal("已禁用账号读 /me 应被拒绝")
	}
}

// TestMySQLUpdateConcurrentSameUser 覆盖并发更新同一用户：不能死锁、不能丢字段、
// 最终每个字段都必须等于某个成功请求写入的值。
func TestMySQLUpdateConcurrentSameUser(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_update_concurrent")
	userID := int64(5001)
	f.seedUser(t, userID, "并发前")

	const writers = 8
	var wg sync.WaitGroup
	errs := make([]error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			nick := "并发昵称" + strconv.Itoa(index)
			bio := "并发简介" + strconv.Itoa(index)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			_, errs[index] = f.service.Update(ctx, userID, updateInput{
				Nickname: &nick, Bio: ptrToStrPtr(bio),
			})
		}(i)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("并发更新超时，疑似死锁")
	}
	for index, err := range errs {
		if err != nil {
			t.Fatalf("并发写 #%d 失败: %v", index, err)
		}
	}
	row := f.mustUser(t, userID)
	if !strings.HasPrefix(row.Nickname, "并发昵称") {
		t.Fatalf("昵称被写坏: %q", row.Nickname)
	}
	if row.Bio == nil || !strings.HasPrefix(*row.Bio, "并发简介") {
		t.Fatalf("简介被写坏: %v", row.Bio)
	}
	// 同一次请求的两个字段必须来自同一个 writer，不能出现「甲昵称+乙简介」。
	if strings.TrimPrefix(row.Nickname, "并发昵称") != strings.TrimPrefix(*row.Bio, "并发简介") {
		t.Fatalf("跨请求字段串写: nickname=%q bio=%q", row.Nickname, *row.Bio)
	}
}

// TestMySQLUpdateContextCancelAndTimeout 覆盖取消/超时：
// 请求被取消后必须返回 context 错误，且不能留下半成品。
func TestMySQLUpdateContextCancelAndTimeout(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_update_ctx")
	userID := int64(6001)
	f.seedUser(t, userID, "超时前")
	before := f.mustUser(t, userID)

	t.Run("已取消的context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		nick := "不该落库"
		_, err := f.service.Update(ctx, userID, updateInput{Nickname: &nick})
		if err == nil {
			t.Fatal("已取消的 context 应返回错误")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("错误 = %v，期望 context.Canceled", err)
		}
	})

	t.Run("超时context", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
		defer cancel()
		<-ctx.Done()
		nick := "超时不该落库"
		_, err := f.service.Update(ctx, userID, updateInput{Nickname: &nick})
		if err == nil {
			t.Fatal("超时的 context 应返回错误")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("错误 = %v，期望 context.DeadlineExceeded", err)
		}
	})

	t.Run("取消后库未被修改", func(t *testing.T) {
		after := f.mustUser(t, userID)
		if after.Nickname != before.Nickname || after.UpdatedAt != before.UpdatedAt {
			t.Fatalf("取消的请求留下副作用: %#v", after)
		}
	})
}

// TestMySQLUpdateTransactionRollbackOnExtFailure 覆盖事务回滚：
// 扩展资料写成功、主表写失败时，整体必须回滚，不能出现「生日写了、昵称没写」的半成品。
func TestMySQLUpdateTransactionRollbackOnExtFailure(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_rollback")
	userID := int64(7001)
	before := f.seedUser(t, userID, "回滚前")
	snapshot := *before

	// 先插一条 ext 基线，确保「回滚」可被观察到。
	if err := f.db.Exec("INSERT INTO ugb_user_ext (user_id, birthday, voice_type) VALUES (?, NULL, '甜妹音')", userID).Error; err != nil {
		t.Fatal(err)
	}
	// 制造主表更新失败：删掉用户行（Update 用 WHERE id 命中 0 行 → ErrRecordNotFound）。
	// 扩展资料在它之前已写，若没有事务包裹就会留下被改写的孤儿 ext 行。
	if err := f.db.Exec("DELETE FROM `User` WHERE id = ?", userID).Error; err != nil {
		t.Fatal(err)
	}
	nick := "回滚后"
	birthday := "2001-03-04"
	_, err := f.service.Update(context.Background(), userID, updateInput{
		Nickname: &nick, Birthday: ptrToStrPtr(birthday),
	})
	if err == nil {
		t.Fatal("用户行已删除，更新必须失败")
	}
	wantServiceError(t, err, "UNAUTHORIZED", "AUTH_USER_NOT_FOUND")

	// 把用户行按原值放回，检查扩展资料没有被「先写后失败」污染。
	if err := f.db.Create(&snapshot).Error; err != nil {
		t.Fatalf("恢复用户行失败: %v", err)
	}
	var ext ugb.UserExt
	if err := f.db.Where("user_id = ?", userID).Take(&ext).Error; err != nil {
		t.Fatalf("读扩展资料失败: %v", err)
	}
	if ext.Birthday != nil {
		t.Fatalf("主表失败后扩展生日仍被写入（无事务回滚）: %v", ext.Birthday)
	}
	if ext.VoiceType == nil || *ext.VoiceType != "甜妹音" {
		t.Fatalf("扩展基线被破坏: %v", ext.VoiceType)
	}
	row := f.mustUser(t, userID)
	if row.Nickname != "回滚前" {
		t.Fatalf("昵称被改动: %q", row.Nickname)
	}
}

// TestMySQLPhotoLimitAndOwnership 覆盖形象照片 6 张上限、越权加照片、越权删照片。
func TestMySQLPhotoLimitAndOwnership(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_photo_limit")
	owner := int64(8001)
	other := int64(8002)
	f.seedUser(t, owner, "照片本人")
	f.seedUser(t, other, "路人")

	mediaIDs := make([]int64, 0, 7)
	for i := 0; i < 7; i++ {
		media := ugb.Media{
			OwnerUserID: owner, Kind: "photo",
			Path: "photo/2026/12/08/p" + strconv.Itoa(i) + ".jpg",
			Mime: "image/jpeg", Size: 10, Status: "NORMAL", CreatedAt: f.now, UpdatedAt: f.now,
		}
		if err := f.db.Create(&media).Error; err != nil {
			t.Fatal(err)
		}
		mediaIDs = append(mediaIDs, media.ID)
	}

	// 前 6 张成功。
	for i := 0; i < 6; i++ {
		list, err := f.service.PhotoAdd(context.Background(), owner, mediaIDs[i])
		if err != nil {
			t.Fatalf("第 %d 张照片失败: %v", i+1, err)
		}
		if len(list.Items) != i+1 || list.MaxCount != 6 {
			t.Fatalf("第 %d 张后列表 = %d 项 max=%d", i+1, len(list.Items), list.MaxCount)
		}
	}
	// 第 7 张必须被上限挡住，且库里仍是 6 行。
	if _, err := f.service.PhotoAdd(context.Background(), owner, mediaIDs[6]); err == nil {
		t.Fatal("第 7 张应被上限拒绝")
	}
	var count int64
	if err := f.db.Model(&ugb.UserPhoto{}).Where("user_id = ?", owner).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 6 {
		t.Fatalf("照片行数 = %d，期望 6", count)
	}

	// 越权：拿别人的照片。
	if _, err := f.service.PhotoAdd(context.Background(), other, mediaIDs[0]); err == nil {
		t.Fatal("加他人照片应被拒绝")
	} else {
		wantServiceError(t, err, "BAD_REQUEST", "USER_PHOTO_INVALID")
	}

	// 越权删：删除他人照片必须失败且原行仍在。
	list, err := f.service.Photos(context.Background(), owner)
	if err != nil {
		t.Fatal(err)
	}
	photoID, err := strconv.ParseInt(list.Items[0].ID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.service.PhotoDelete(context.Background(), other, photoID); err == nil {
		t.Fatal("越权删除照片应被拒绝")
	}
	if err := f.db.Model(&ugb.UserPhoto{}).Where("user_id = ?", owner).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 6 {
		t.Fatalf("越权删除后照片数 = %d", count)
	}
}

// TestMySQLBlockIdempotentAndMutualFollowDrop 覆盖拉黑幂等、互相拉黑后的主页可见性、
// 拉黑时自动解除双向关注。
func TestMySQLBlockIdempotentAndMutualFollowDrop(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_block")
	blocker := int64(9001)
	target := int64(9002)
	f.seedUser(t, blocker, "拉黑者")
	f.seedUser(t, target, "被拉黑者")
	ctx := context.Background()

	// 建立双向关注，拉黑后必须都被解除。
	if err := f.service.Follow(ctx, blocker, target); err != nil {
		t.Fatal(err)
	}
	if err := f.service.Follow(ctx, target, blocker); err != nil {
		t.Fatal(err)
	}
	var followCount int64
	if err := f.db.Model(&legacy.Follow{}).Count(&followCount).Error; err != nil {
		t.Fatal(err)
	}
	if followCount != 2 {
		t.Fatalf("关注行数 = %d", followCount)
	}

	t.Run("拉黑成功并解除双向关注", func(t *testing.T) {
		if err := f.service.Block(ctx, blocker, target); err != nil {
			t.Fatalf("拉黑失败: %v", err)
		}
		var blockCount int64
		if err := f.db.Model(&legacy.BlockRelation{}).Count(&blockCount).Error; err != nil {
			t.Fatal(err)
		}
		if blockCount != 1 {
			t.Fatalf("拉黑行数 = %d", blockCount)
		}
		if err := f.db.Model(&legacy.Follow{}).Count(&followCount).Error; err != nil {
			t.Fatal(err)
		}
		if followCount != 0 {
			t.Fatalf("拉黑后仍残留关注 %d 条", followCount)
		}
	})

	t.Run("重复拉黑幂等", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			if err := f.service.Block(ctx, blocker, target); err != nil {
				t.Fatalf("第 %d 次重复拉黑失败: %v", i+1, err)
			}
		}
		var blockCount int64
		if err := f.db.Model(&legacy.BlockRelation{}).Count(&blockCount).Error; err != nil {
			t.Fatal(err)
		}
		if blockCount != 1 {
			t.Fatalf("重复拉黑产生了 %d 行", blockCount)
		}
	})

	t.Run("对方被拉黑后看不到我的主页", func(t *testing.T) {
		_, err := f.service.Profile(ctx, target, blocker, false)
		if err == nil {
			t.Fatal("被拉黑方应看不到主页")
		}
		wantServiceError(t, err, "NOT_FOUND", "")
	})

	t.Run("我拉黑对方仍可打开对方主页", func(t *testing.T) {
		got, err := f.service.Profile(ctx, blocker, target, false)
		if err != nil {
			t.Fatalf("拉黑方应能打开主页（用于移除黑名单）: %v", err)
		}
		if !got.BlockedByMe {
			t.Fatal("blockedByMe 应为 true")
		}
	})

	t.Run("拉黑自己/不存在的人", func(t *testing.T) {
		wantServiceError(t, f.service.Block(ctx, blocker, blocker), "BAD_REQUEST", "")
		wantServiceError(t, f.service.Block(ctx, blocker, 0), "BAD_REQUEST", "")
		wantServiceError(t, f.service.Block(ctx, blocker, 999999), "NOT_FOUND", "")
	})

	t.Run("取消拉黑幂等边界", func(t *testing.T) {
		if err := f.service.Unblock(ctx, blocker, target); err != nil {
			t.Fatalf("取消拉黑失败: %v", err)
		}
		// 第二次取消：没有可删的行 → NOT_FOUND（与 handler 的 404 一致）。
		err := f.service.Unblock(ctx, blocker, target)
		if err == nil {
			t.Fatal("重复取消拉黑应返回 NOT_FOUND")
		}
		wantServiceError(t, err, "NOT_FOUND", "")
	})
}

// TestMySQLMeMasksPhoneAndHidesOnline 覆盖手机号脱敏与本人始终看真实在线。
func TestMySQLMeMasksPhoneAndHidesOnline(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_me")
	userID := int64(10001)
	row := f.seedUser(t, userID, "脱敏用户")
	row.Phone = "13800138000"
	lastActive := time.Now().UTC()
	row.LastActiveAt = &lastActive
	if err := f.db.Save(row).Error; err != nil {
		t.Fatal(err)
	}

	me, err := f.service.Me(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	if me.Phone != "138****8000" {
		t.Fatalf("手机号未脱敏: %q", me.Phone)
	}
	if !me.Online {
		t.Fatal("本人应看到真实在线状态")
	}
	if me.Status != "ACTIVE" || me.Role != "USER" {
		t.Fatalf("角色/状态 = %s/%s", me.Role, me.Status)
	}

	// 非 11 位手机号原样返回（历史脏数据不能越界截断）。
	cases := map[string]string{
		"13800138000":  "138****8000",
		"":             "",
		"123":          "123",
		"12345678901":  "123****8901",
		"+86138001380": "+86138001380",
	}
	for input, want := range cases {
		if got := maskPhone(input); got != want {
			t.Fatalf("maskPhone(%q) = %q，期望 %q", input, got, want)
		}
	}
}

// TestMySQLUpdateIdempotentSamePayload 覆盖幂等：同一份 payload 重复提交，
// 第二次不应产生额外副作用（业务字段必须一致，扩展资料只能一行）。
func TestMySQLUpdateIdempotentSamePayload(t *testing.T) {
	f := newUserFixture(t, "ugb_auth_test_user_idempotent")
	userID := int64(11001)
	f.seedUser(t, userID, "幂等前")
	nick := "幂等昵称"
	bio := "幂等简介"
	interests := []string{"旅行"}

	var firstNick, firstBio, firstInterests string
	for i := 0; i < 3; i++ {
		if _, err := f.service.Update(context.Background(), userID, updateInput{
			Nickname: &nick, Bio: ptrToStrPtr(bio), Interests: &interests,
		}); err != nil {
			t.Fatalf("第 %d 次提交失败: %v", i+1, err)
		}
		row := f.mustUser(t, userID)
		if i == 0 {
			firstNick, firstBio, firstInterests = row.Nickname, *row.Bio, row.InterestsJSON
			continue
		}
		if row.Nickname != firstNick || *row.Bio != firstBio || row.InterestsJSON != firstInterests {
			t.Fatalf("第 %d 次提交改变了结果: %#v", i+1, row)
		}
	}
	// 扩展资料也只能有一行，不能每次 upsert 出重复行。
	var extCount int64
	if err := f.db.Model(&ugb.UserExt{}).Where("user_id = ?", userID).Count(&extCount).Error; err != nil {
		t.Fatal(err)
	}
	if extCount > 1 {
		t.Fatalf("扩展资料出现 %d 行", extCount)
	}
}
