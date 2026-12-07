package office

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"github.com/yougeban/ugb-server/migrations"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 联系表单的真实 MySQL 集成测试（#62.1）。
//
// 为什么不用 sqlmock 就够：sqlmock 只验证 SQL 文本，验证不了迁移文件建的
// 表结构是否和代码一致、唯一索引是否真的把重复提交挡成 0 行。这里直接执行
// 迁移 000114 建表，再走两次提交（成功 / 重复），确认库里只有一行。
func TestMySQLOfficeContactDedupe(t *testing.T) {
	cfg := mysqltest.Config(t)
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("isolated connection")
	}
	defer admin.Close()
	fixture := "ugb_auth_test_office_contact_" + time.Now().Format("150405")
	if _, err = admin.Exec("CREATE DATABASE `" + fixture + "`"); err != nil {
		t.Fatal("isolated fixture creation")
	}
	defer admin.Exec("DROP DATABASE `" + fixture + "`")
	cfg.DBName = fixture
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("fixture open")
	}
	conn, _ := db.DB()
	defer conn.Close()

	up, err := migrations.Embedded.ReadFile("000116_office_contact.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Exec(string(up)).Error; err != nil {
		t.Fatal("apply migration 000114")
	}

	svc := New(db)
	ctx := context.Background()
	input := ContactInput{Name: "张三", Email: "A@B.com", Subject: "合作", Message: "你好", ClientIP: "203.0.113.9"}
	first, err := svc.SubmitContact(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if first.Duplicate || first.ID == 0 {
		t.Fatalf("first=%+v want new row", first)
	}
	// 同一份内容在窗口内重复提交：唯一索引保证不插第二行，并回原 ID。
	second, err := svc.SubmitContact(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Duplicate || second.ID != first.ID {
		t.Fatalf("second=%+v want duplicate id=%d", second, first.ID)
	}
	var count int64
	if err = db.Model(&Contact{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows=%d want 1", count)
	}
	// 非法输入在服务层就被拒，且不写库。
	if _, err = svc.SubmitContact(ctx, ContactInput{Name: "张三", Email: "bad", Message: "你好"}); !errors.Is(err, ErrInvalidContact) {
		t.Fatalf("invalid email err=%v", err)
	}
	if err = db.Model(&Contact{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows=%d want 1 after invalid input", count)
	}
}
