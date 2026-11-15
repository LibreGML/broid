package office

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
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

func TestNormalizeClientIP(t *testing.T) {
	cases := map[string]string{
		"1.2.3.4":                 "1.2.3.4",
		" 1.2.3.4 ":               "1.2.3.4",
		"1.2.3.4:8080":            "1.2.3.4",
		"[2001:db8::1]":           "2001:db8::1",
		"[2001:db8::1]:443":       "2001:db8::1",
		"not-an-ip":               "",
		"":                        "",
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
