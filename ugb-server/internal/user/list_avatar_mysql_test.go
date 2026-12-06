package user

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestListUsersAvatarOwnership：返回上传头像地址时必须绑定归属与用途。
// 关联行可被篡改/复用：media 不属于本人、或不是 avatar、或未放行时，
// 只能退回平台头像，绝不能回显别人的图。
func TestListUsersAvatarOwnership(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated database")
	}
	cfg.ParseTime = true
	admin, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	adminSQL, _ := admin.DB()
	const fixture = "ugb_auth_test_list_avatar_owner"
	if err := admin.Exec("CREATE DATABASE " + fixture).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := admin.Exec("DROP DATABASE " + fixture).Error; err != nil {
			t.Error(err)
		}
		_ = adminSQL.Close()
	})
	cfg.DBName = fixture
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := db.DB()
	t.Cleanup(func() { _ = sql.Close() })
	if err := db.AutoMigrate(&legacy.User{}, &legacy.PlatformAvatar{}, &ugb.UserAvatar{}, &ugb.Media{}); err != nil {
		t.Fatal(err)
	}
	for _, ddl := range []string{
		"CREATE TABLE IF NOT EXISTS ugb_user_ext (user_id BIGINT PRIMARY KEY, birthday DATETIME(3) NULL, voice_type VARCHAR(32) NULL)",
		"CREATE TABLE IF NOT EXISTS BlockRelation (blockerId BIGINT NOT NULL, blockedId BIGINT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS Follow (followerId BIGINT NOT NULL, followingId BIGINT NOT NULL)",
	} {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC()
	users := []legacy.User{
		{ID: 1, Nickname: "查看者", Status: "ACTIVE", InterestsJSON: "[]", PurposesJSON: "[]", CreatedAt: now, UpdatedAt: now},
		{ID: 2, Nickname: "盗用者", Status: "ACTIVE", InterestsJSON: "[]", PurposesJSON: "[]", CreatedAt: now, UpdatedAt: now},
		{ID: 3, Nickname: "本人", Status: "ACTIVE", InterestsJSON: "[]", PurposesJSON: "[]", CreatedAt: now, UpdatedAt: now},
	}
	if err := db.Create(&users).Error; err != nil {
		t.Fatal(err)
	}
	// media3 属于 3，是 avatar 且已放行。
	media3 := ugb.Media{OwnerUserID: 3, Kind: "avatar", Path: "avatar/2026/12/05/a.png",
		Mime: "image/png", Size: 1, Status: "NORMAL", CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&media3).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ugb.UserAvatar{UserID: 3, MediaID: media3.ID, UpdatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	// 2 的关联行指向 3 的媒体：篡改/复用，必须被归属校验挡住。
	if err := db.Create(&ugb.UserAvatar{UserID: 2, MediaID: media3.ID, UpdatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	service := New(db, geo.Config{})
	list, err := service.ListUsers(context.Background(), 1, ListUsersQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]DiscoverUser{}
	for _, item := range list.Items {
		byID[item.ID] = item
	}
	own := byID["3"]
	if own.AvatarURL == nil || !strings.HasPrefix(*own.AvatarURL, "/api/ugb/media/file/avatar/") {
		t.Fatalf("owner avatar=%v", own.AvatarURL)
	}
	stolen := byID["2"]
	if stolen.AvatarURL != nil {
		t.Fatalf("foreign avatar leaked: %s", *stolen.AvatarURL)
	}
}
