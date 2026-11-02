package minigame_test

import (
	"context"
	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/im"
	"github.com/yougeban/ugb-server/internal/minigame"
	"github.com/yougeban/ugb-server/internal/relation"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMySQLInviteParticipantPermissions(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL DSN not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated test database")
	}
	cfg.ParseTime = true
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	admin := db
	adminSQL, _ := admin.DB()
	defer adminSQL.Close()
	if err := admin.Exec("CREATE DATABASE ugb_auth_test_permissions_a2_game").Error; err != nil {
		t.Fatal("cannot create isolated permission fixture", err)
	}
	defer func() {
		if err := admin.Exec("DROP DATABASE ugb_auth_test_permissions_a2_game").Error; err != nil {
			t.Error("cannot remove owned test fixture", err)
		}
	}()
	cfg.DBName = "ugb_auth_test_permissions_a2_game"
	db, err = gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated permission fixture unavailable")
	}
	sql, _ := db.DB()
	defer sql.Close()
	if err := db.AutoMigrate(&legacy.User{}, &legacy.Conversation{}, &legacy.ConversationMember{}); err != nil {
		t.Fatal(err)
	}
	base := time.Now().UnixNano() / 1000
	// Use rollback fixtures so parallel test suites retain their existing rows.
	err = db.Transaction(func(tx *gorm.DB) error {
		// Only identity/status matter to the production validator; avoid global fixture phone indexes.
		for _, id := range []int64{base, base + 1, base + 2} {
			if err := tx.Exec("INSERT INTO User (id, phone, publicId, nickname, status, role, interestsJson, purposesJson) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", id, id, id, "test", "ACTIVE", "USER", "[]", "[]").Error; err != nil {
				return err
			}
		}
		conv := legacy.Conversation{ID: base, Type: "DIRECT", Status: "ACTIVE"}
		if err := tx.Create(&conv).Error; err != nil {
			return err
		}
		for _, id := range []int64{base, base + 1} {
			if err := tx.Create(&legacy.ConversationMember{ConversationID: base, UserID: id, JoinedAt: time.Now()}).Error; err != nil {
				return err
			}
		}
		ctx := context.Background()
		if err := minigame.ValidateInviteParticipants(ctx, tx, base, base+1, base); err != nil {
			t.Fatal(err)
		}
		if ok, err := relation.New(tx).IsConversationMember(ctx, base, base+1); err != nil || !ok {
			t.Fatal("valid relation membership denied", err)
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, base, base+2, base); err == nil {
			t.Fatal("foreign peer accepted")
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, base+2, base+1, base); err == nil {
			t.Fatal("foreign actor accepted")
		}
		if err := tx.Model(&conv).Update("status", "CLOSED").Error; err != nil {
			return err
		}
		if ok, err := relation.New(tx).IsConversationMember(ctx, base, base+1); err != nil || ok {
			t.Fatal("closed relation membership accepted", err)
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, base, base+1, base); err == nil {
			t.Fatal("closed conversation accepted")
		}
		if ok, err := im.NewAccountValidator(tx)(ctx, base, []int64{base + 1}); err != nil || ok {
			t.Fatal("closed conversation authorized import", err)
		}
		if err := tx.Model(&conv).Update("status", "ACTIVE").Error; err != nil {
			return err
		}
		third := legacy.ConversationMember{ConversationID: base, UserID: base + 2, JoinedAt: time.Now()}
		if err := tx.Create(&third).Error; err != nil {
			return err
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, base, base+1, base); err == nil {
			t.Fatal("malformed direct conversation accepted")
		}
		if err := tx.Delete(&third).Error; err != nil {
			return err
		}
		if err := tx.Model(&conv).Update("type", "FAMILY").Error; err != nil {
			return err
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, base, base+1, base); err == nil {
			t.Fatal("group accepted as direct game")
		}
		if err := tx.Model(&legacy.User{}).Where("id=?", base+1).Update("status", "DISABLED").Error; err != nil {
			return err
		}
		if err := minigame.ValidateInviteParticipants(ctx, tx, base, base+1, 0); err == nil {
			t.Fatal("disabled peer accepted")
		}
		accounts := im.NewAccountValidator(tx)
		if ok, err := accounts(ctx, base, []int64{base}); err != nil || !ok {
			t.Fatal("self account unavailable", err)
		}
		if ok, err := accounts(ctx, base, []int64{base + 1}); err != nil || ok {
			t.Fatal("disabled account import allowed", err)
		}
		if ok, err := accounts(ctx, base, []int64{base + 2}); err != nil || ok {
			t.Fatal("unrelated account import allowed", err)
		}
		if err := tx.Model(&legacy.User{}).Where("id=?", base+1).Update("status", "ACTIVE").Error; err != nil {
			return err
		}
		if ok, err := accounts(ctx, base, []int64{base, base + 1}); err != nil || !ok {
			t.Fatal("shared conversation account unavailable", err)
		}
		return gorm.ErrInvalidTransaction // Roll back only this fixture.
	})
	if err != gorm.ErrInvalidTransaction {
		t.Fatal(err)
	}
}
