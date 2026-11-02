package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func mockAuthDB(t *testing.T) (*Service, sqlmock.Sqlmock) {
	t.Helper()
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { raw.Close() })
	db, err := gorm.Open(gormmysql.New(gormmysql.Config{Conn: raw, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := testService(t)
	s.db = db
	return s, mock
}
func expectAuthDomain(mock sqlmock.Sqlmock) {
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `ugb_user_domain_lock`").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT .*ugb_user_domain_lock").WillReturnRows(sqlmock.NewRows([]string{"user_id", "domain"}).AddRow(1, "auth"))
}
func expectSession(mock sqlmock.Sqlmock) {
	mock.ExpectQuery("SELECT .*ugb_auth_session").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "expires_at"}).AddRow(9, 1, time.Now().Add(time.Hour)))
}
func requireUnavailable(t *testing.T, err error, mock sqlmock.Sqlmock) {
	t.Helper()
	var domain *Error
	if !errors.As(err, &domain) || domain.Status != 503 {
		t.Fatalf("database outage must return 503, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
func TestDatabaseErrorsDoNotInvalidateCredentials(t *testing.T) {
	ctx := context.Background()
	fault := errors.New("injected database outage")
	for _, stage := range []string{"session", "user"} {
		t.Run("authenticate_"+stage, func(t *testing.T) {
			s, mock := mockAuthDB(t)
			token, err := s.signToken(&legacy.User{ID: 1, Role: "USER"}, 9, time.Hour, s.cfg.AccessSecret, "access")
			if err != nil {
				t.Fatal(err)
			}
			if stage == "session" {
				mock.ExpectQuery("SELECT .*ugb_auth_session").WillReturnError(fault)
			} else {
				expectSession(mock)
				mock.ExpectQuery("SELECT .*User").WillReturnError(fault)
			}
			_, err = s.Authenticate(ctx, token)
			requireUnavailable(t, err, mock)
		})
	}
	t.Run("missing_session_remains_401", func(t *testing.T) {
		s, mock := mockAuthDB(t)
		token, _ := s.signToken(&legacy.User{ID: 1}, 9, time.Hour, s.cfg.AccessSecret, "access")
		mock.ExpectQuery("SELECT .*ugb_auth_session").WillReturnRows(sqlmock.NewRows([]string{"id"}))
		_, err := s.Authenticate(ctx, token)
		var domain *Error
		if !errors.As(err, &domain) || domain.Status != 401 {
			t.Fatal("missing credentials must remain 401")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("refresh_user", func(t *testing.T) {
		s, mock := mockAuthDB(t)
		token, _ := s.signTokenVersion(&legacy.User{ID: 1}, 9, time.Hour, s.cfg.RefreshSecret, "refresh", true)
		expectAuthDomain(mock)
		expectSession(mock)
		mock.ExpectQuery("SELECT .*User").WillReturnError(fault)
		mock.ExpectRollback()
		_, err := s.RefreshWithRequest(ctx, token, "", "one")
		requireUnavailable(t, err, mock)
	})
	t.Run("change_password_user", func(t *testing.T) {
		s, mock := mockAuthDB(t)
		mock.ExpectQuery("SELECT .*User").WillReturnError(fault)
		err := s.ChangePassword(ctx, Identity{ID: 1, SessionID: 9}, ChangePasswordInput{OldPassword: "original9", NewPassword: "changed9"})
		requireUnavailable(t, err, mock)
	})
	t.Run("change_password_current", func(t *testing.T) {
		s, mock := mockAuthDB(t)
		mock.ExpectQuery("SELECT .*User").WillReturnRows(sqlmock.NewRows([]string{"id", "phone", "status"}).AddRow(1, "18952131770", "ACTIVE"))
		expectAuthDomain(mock)
		mock.ExpectQuery("SELECT .*ugb_auth_session").WillReturnError(fault)
		mock.ExpectRollback()
		err := s.ChangePassword(ctx, Identity{ID: 1, SessionID: 9}, ChangePasswordInput{OldPassword: "original9", NewPassword: "changed9"})
		requireUnavailable(t, err, mock)
	})
	t.Run("revoke_others_current", func(t *testing.T) {
		s, mock := mockAuthDB(t)
		expectAuthDomain(mock)
		mock.ExpectQuery("SELECT .*ugb_auth_session").WillReturnError(fault)
		mock.ExpectRollback()
		_, err := s.RevokeOthers(ctx, Identity{ID: 1, SessionID: 9})
		requireUnavailable(t, err, mock)
	})
	t.Run("me_user", func(t *testing.T) {
		s, mock := mockAuthDB(t)
		mock.ExpectQuery("SELECT .*User").WillReturnError(fault)
		_, err := s.Me(ctx, 1)
		requireUnavailable(t, err, mock)
	})
}
