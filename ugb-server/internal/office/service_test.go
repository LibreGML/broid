package office

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openMock(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	db, err := gorm.Open(gormmysql.New(gormmysql.Config{
		Conn:                      raw,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	return db, mock
}

func TestNormalizeContactInputRejectsBadFields(t *testing.T) {
	valid := ContactInput{Name: "张三", Email: "a@b.com", Subject: "合作", Message: "你好", ClientIP: "203.0.113.9"}
	if _, err := normalizeContactInput(valid); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}
	cases := []ContactInput{
		{Name: "", Email: "a@b.com", Message: "x"},
		{Name: strings.Repeat("长", 65), Email: "a@b.com", Message: "x"},
		{Name: "张三", Email: "not-an-email", Message: "x"},
		{Name: "张三", Email: "a@b.com", Message: ""},
		{Name: "张三", Email: "a@b.com", Message: strings.Repeat("长", 2001)},
	}
	for _, in := range cases {
		if _, err := normalizeContactInput(in); !errors.Is(err, ErrInvalidContact) {
			t.Fatalf("input %+v: err=%v want ErrInvalidContact", in, err)
		}
	}
}

func TestContactFingerprintStaysWithinDedupeWindow(t *testing.T) {
	in := ContactInput{Name: "张三", Email: "A@B.com", Subject: "合作", Message: "你好", ClientIP: "203.0.113.9"}
	at := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	same := ContactFingerprint(in, at.Add(9*time.Minute))
	if ContactFingerprint(in, at) != same {
		t.Fatal("同一 10 分钟窗口内指纹应相同（连点/重试只落一行）")
	}
	if ContactFingerprint(in, at.Add(11*time.Minute)) == same {
		t.Fatal("跨窗口指纹必须不同（不同时间可能是两次真实提交）")
	}
	other := in
	other.Message = "另一个诉求"
	if ContactFingerprint(other, at) == ContactFingerprint(in, at) {
		t.Fatal("不同内容指纹必须不同")
	}
}

func TestSubmitContactInsertsOnce(t *testing.T) {
	db, mock := openMock(t)
	// 先按指纹查窗口内是否已有：查不到（空结果 = ErrRecordNotFound）才插入。
	mock.ExpectQuery("SELECT .* FROM `ugb_office_contact`").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `ugb_office_contact`").
		WillReturnResult(sqlmock.NewResult(7, 1))
	mock.ExpectCommit()

	out, err := New(db).SubmitContact(context.Background(), ContactInput{
		Name: "张三", Email: "A@B.com", Subject: "合作", Message: "你好", ClientIP: "203.0.113.9",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Duplicate || out.ID != 7 {
		t.Fatalf("out=%+v want id=7 duplicate=false", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSubmitContactDuplicateReturnsExistingID(t *testing.T) {
	db, mock := openMock(t)
	now := time.Now().UTC()
	// 窗口内已有同一份内容：直接返回原 ID，不再插入第二行。
	mock.ExpectQuery("SELECT .* FROM `ugb_office_contact`").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email", "subject", "message", "client_ip", "fingerprint", "created_at"}).
			AddRow(11, "张三", "a@b.com", "合作", "你好", "203.0.113.9", "x", now))

	out, err := New(db).SubmitContact(context.Background(), ContactInput{
		Name: "张三", Email: "a@b.com", Subject: "合作", Message: "你好", ClientIP: "203.0.113.9",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Duplicate || out.ID != 11 {
		t.Fatalf("out=%+v want duplicate id=11", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestContactHandlerRejectsInvalidBeforeTouchingDB(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	// Service 的 db 为 nil：非法输入必须在访问数据库之前就返回 400。
	Register(router, New(nil))
	req := httptest.NewRequest(http.MethodPost, "/api/ugb/office/contact",
		strings.NewReader(`{"name":"张三","email":"bad","message":"你好"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "INVALID_REQUEST") {
		t.Fatalf("body=%s", w.Body.String())
	}
}

func TestNormalizeClientIP(t *testing.T) {
	cases := map[string]string{
		"1.2.3.4":           "1.2.3.4",
		" 1.2.3.4 ":         "1.2.3.4",
		"1.2.3.4:8080":      "1.2.3.4",
		"[2001:db8::1]":     "2001:db8::1",
		"[2001:db8::1]:443": "2001:db8::1",
		"not-an-ip":         "",
		"":                  "",
	}
	for in, want := range cases {
		if got := NormalizeClientIP(in); got != want {
			t.Fatalf("NormalizeClientIP(%q)=%q want %q", in, got, want)
		}
	}
}

func TestStatsReturnsZeroWhenMissing(t *testing.T) {
	db, mock := openMock(t)
	mock.ExpectQuery("SELECT .* FROM `ugb_office_counter`").
		WithArgs(AndroidAPKDownloadKey, 1).
		WillReturnError(gorm.ErrRecordNotFound)
	stats, err := New(db).Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Clicks != 0 {
		t.Fatalf("clicks=%d want 0", stats.Clicks)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordUniqueIPClickCountsOnce(t *testing.T) {
	db, mock := openMock(t)
	now := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)

	// first click: insert ip + bump counter
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `ugb_office_download_ip`").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO `ugb_office_counter`").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT .* FROM `ugb_office_counter`").
		WithArgs(AndroidAPKDownloadKey, 1).
		WillReturnRows(sqlmock.NewRows([]string{"counter_key", "value", "updated_at"}).
			AddRow(AndroidAPKDownloadKey, 1, now))
	mock.ExpectCommit()

	first, err := New(db).RecordUniqueIPClick(context.Background(), "203.0.113.10")
	if err != nil {
		t.Fatal(err)
	}
	if !first.Counted || first.Clicks != 1 {
		t.Fatalf("first=%+v", first)
	}

	// second click same IP: insert ignored, no bump
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `ugb_office_download_ip`").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT .* FROM `ugb_office_counter`").
		WithArgs(AndroidAPKDownloadKey, 1).
		WillReturnRows(sqlmock.NewRows([]string{"counter_key", "value", "updated_at"}).
			AddRow(AndroidAPKDownloadKey, 1, now))
	mock.ExpectCommit()

	second, err := New(db).RecordUniqueIPClick(context.Background(), "203.0.113.10")
	if err != nil {
		t.Fatal(err)
	}
	if second.Counted || second.Clicks != 1 {
		t.Fatalf("second=%+v", second)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordUniqueIPClickRejectsInvalidIP(t *testing.T) {
	db, mock := openMock(t)
	mock.ExpectQuery("SELECT .* FROM `ugb_office_counter`").
		WithArgs(AndroidAPKDownloadKey, 1).
		WillReturnRows(sqlmock.NewRows([]string{"counter_key", "value", "updated_at"}).
			AddRow(AndroidAPKDownloadKey, 3, time.Now().UTC()))
	out, err := New(db).RecordUniqueIPClick(context.Background(), "not-an-ip")
	if err != nil {
		t.Fatal(err)
	}
	if out.Counted || out.Clicks != 3 {
		t.Fatalf("out=%+v", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
