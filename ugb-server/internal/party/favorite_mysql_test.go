package party

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMySQLFavoriteRoomVisibility(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated DSN")
	}
	admin, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	conn, _ := admin.DB()
	defer conn.Close()
	const fixture = "ugb_auth_test_favorite_private"
	if admin.Exec("CREATE DATABASE "+fixture).Error != nil {
		t.Fatal("cannot create isolated fixture")
	}
	defer func() {
		if admin.Exec("DROP DATABASE "+fixture).Error != nil {
			t.Error("cannot clean isolated fixture")
		}
	}()
	cfg.DBName = fixture
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("cannot open fixture")
	}
	fixtureConn, _ := db.DB()
	defer fixtureConn.Close()
	if err := db.AutoMigrate(&legacy.PartyRoom{}, &legacy.PartyMember{}); err != nil {
		t.Fatal(err)
	}
	if db.Exec("CREATE TABLE ugb_room_favorite (user_id BIGINT NOT NULL, room_id BIGINT NOT NULL, PRIMARY KEY(user_id,room_id))").Error != nil {
		t.Fatal("cannot create favorite fixture")
	}
	rooms := []legacy.PartyRoom{{ID: 1, OwnerUserID: 10, Status: "OPEN", Visibility: "PRIVATE"}, {ID: 2, OwnerUserID: 10, Status: "OPEN", Visibility: "PUBLIC"}, {ID: 3, OwnerUserID: 10, Status: "CLOSED", Visibility: "PUBLIC"}}
	if err := db.Create(&rooms).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&legacy.PartyMember{ID: 1, RoomID: 1, UserID: 20, Status: "ACTIVE", JoinedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}).Error; err != nil {
		t.Fatal(err)
	}
	s := New(db)
	ctx := context.Background()
	for _, id := range []int64{1, 999} {
		if codeOf(s.AddFavorite(ctx, 30, id)) != "PARTY_ROOM_NOT_FOUND" {
			t.Fatal("private or missing room accepted")
		}
	}
	var n int64
	if db.Table("ugb_room_favorite").Count(&n).Error != nil || n != 0 {
		t.Fatal("denial wrote a favorite")
	}
	for _, actor := range []int64{10, 20} {
		for i := 0; i < 2; i++ {
			if err := s.AddFavorite(ctx, actor, 1); err != nil {
				t.Fatal("owner/member or repeated favorite rejected", err)
			}
		}
	}
	if err := s.AddFavorite(ctx, 30, 2); err != nil {
		t.Fatal("public favorite rejected", err)
	}
	if codeOf(s.AddFavorite(ctx, 30, 3)) != "PARTY_ROOM_NOT_OPEN" {
		t.Fatal("closed room accepted")
	}
	if err := db.Model(&legacy.PartyMember{}).Where("id=1").Update("status", "LEFT").Error; err != nil {
		t.Fatal(err)
	}
	if codeOf(s.AddFavorite(ctx, 20, 1)) != "PARTY_ROOM_NOT_FOUND" {
		t.Fatal("former member admitted")
	}
	if err := s.RemoveFavorite(ctx, 20, 1); err != nil {
		t.Fatal("former member cannot remove own stale bookmark", err)
	}
}
