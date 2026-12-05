package relation

import (
	"context"
	"testing"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMySQLPrivateRelationConcealment(t *testing.T) {
	cfg := mysqltest.Config(t)
	admin, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	conn, _ := admin.DB()
	defer conn.Close()
	const fixture = "ugb_auth_test_relation_private"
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
	if err := db.AutoMigrate(&ugb.IntimateRelation{}); err != nil {
		t.Fatal(err)
	}
	row := ugb.IntimateRelation{ID: 1, UserLowID: 10, UserHighID: 20, RequesterID: 10, ResponderID: 20, Status: "PENDING", RelationType: "buddy"}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewService(New(db), nil)
	for _, action := range []func(context.Context, int64, int64) (Item, error){svc.Accept, svc.Reject, svc.Dissolve} {
		for _, id := range []int64{1, 999} {
			_, err := action(context.Background(), 30, id)
			if e, ok := err.(*Error); !ok || e.Status != 404 {
				t.Fatalf("private relation distinguishable: %v", err)
			}
		}
	}
	_, err = svc.Accept(context.Background(), 10, 1)
	if e, ok := err.(*Error); !ok || e.Status != 403 {
		t.Fatal("existing requester role contract changed")
	}
	var after ugb.IntimateRelation
	if db.First(&after, 1).Error != nil || after.Status != "PENDING" {
		t.Fatal("rejected operation changed relation")
	}
}
