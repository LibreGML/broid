package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	redisclient "github.com/redis/go-redis/v9"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"github.com/yougeban/ugb-server/migrations"
	"golang.org/x/crypto/bcrypt"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Opt-in real InnoDB/Redis tests. The database-name guard runs BEFORE opening
// the connection; production/shared schemas can never be fixture targets.
func TestMySQLSecurity(t *testing.T) {
	cfg := mysqltest.Config(t)
	cfg.MultiStatements = true
	cfg.ParseTime = true
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 60 * time.Second
	cfg.WriteTimeout = 15 * time.Second
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(8)
	if err := db.AutoMigrate(&legacy.User{}); err != nil {
		t.Fatal(err)
	} // test fixture only, guarded above
	if !db.Migrator().HasIndex(&legacy.User{}, "auth_test_phone") {
		if err := db.Exec("CREATE UNIQUE INDEX auth_test_phone ON `User` (phone(32))").Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"000002_create_ugb_auth_session.up.sql", "000003_create_ugb_legal_consent.up.sql", "000042_create_ugb_user_password.up.sql", "000073_security_foundation.up.sql"} {
		sql, err := migrations.Embedded.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(sql)).Error; err != nil {
			t.Fatal(err)
		}
	}
	// 新手机号注册会在同一事务里建钱包、发注册福利（wallet_ensure）：需要钱包、
	// 资产流水与福利池三张表；福利池按迁移 85 建表并播种单行，与 gift 用例同一做法。
	if err := db.AutoMigrate(&ugb.Wallet{}); err != nil { // ugb_asset_ledger 已由上面的迁移 73 建好
		t.Fatal(err)
	}
	// 迁移 84 给 ugb_asset_ledger 加了双池列（delta_welfare/delta_paid/balance_*_after），注册福利入账会写它们；
	// 迁移 73 建的是旧表，这里按模型补列（HasColumn 判断，重复跑同一个库也安全）。
	for _, field := range []string{"DeltaWelfare", "DeltaPaid", "BalanceWelfareAfter", "BalancePaidAfter"} {
		if !db.Migrator().HasColumn(&ugb.AssetLedger{}, field) {
			if err := db.Migrator().AddColumn(&ugb.AssetLedger{}, field); err != nil {
				t.Fatal(err)
			}
		}
	}
	mysqltest.CreateTable(t, db, "000085_vip_dual_tier_gift.up.sql", "ugb_welfare_pool")
	if err := db.Exec("INSERT INTO ugb_welfare_pool (id, total, issued, frozen) VALUES (1, 500000000, 0, 0) ON DUPLICATE KEY UPDATE total=VALUES(total)").Error; err != nil {
		t.Fatal(err)
	}
	client := redisclient.NewClient(&redisclient.Options{Addr: mysqltest.RedisAddr(t)})
	defer client.Close()
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatal("isolated Redis unavailable")
	}
	var serial atomic.Int64
	serial.Store(time.Now().UnixMilli() % 100000000)
	newService := func(t *testing.T, v2 bool) *Service {
		s, err := New(db, client, Config{Environment: "test", AccessSecret: strings.Repeat("a", 32), RefreshSecret: strings.Repeat("b", 32), HMACSecret: strings.Repeat("c", 32), AccessTTL: 15 * time.Minute, RefreshTTL: 24 * time.Hour, UserAgreementVersion: "2026-08-31-draft.1", PrivacyPolicyVersion: "2026-08-31-draft.1", SmsDevFixedCode: "123456", SecuritySessionV2: v2}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	newUser := func(t *testing.T) *legacy.User {
		n := serial.Add(1)
		phone := fmt.Sprintf("139%08d", n)
		u, err := legacy.NewUserRepository(db).Create(ctx, legacy.CreateUserParams{Phone: phone, PublicID: fmt.Sprintf("TEST%d", n), Nickname: "隔离测试", InterestsJSON: "[]", PurposesJSON: "[]"})
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	issue := func(t *testing.T, s *Service, u *legacy.User) map[string]any {
		v, err := s.issue(ctx, u, nil, "test")
		if err != nil {
			t.Fatal(err)
		}
		return v.(map[string]any)
	}
	actor := func(t *testing.T, s *Service, r map[string]any) Identity {
		v, err := s.Authenticate(ctx, r["accessToken"].(string))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	refresh := func(t *testing.T, s *Service, r map[string]any, id string) map[string]any {
		v, err := s.RefreshWithRequest(ctx, r["refreshToken"].(string), "test", id)
		if err != nil {
			t.Fatal(err)
		}
		return v.(map[string]any)
	}

	t.Run("authenticated_empty_body_logout_revokes_only_current_family", func(t *testing.T) {
		s := newService(t, true)
		u := newUser(t)
		first := issue(t, s, u)
		other := issue(t, s, u)
		router := gin.New()
		Register(router, s)
		call := func(body string, token string) *httptest.ResponseRecorder {
			var reqBody *bytes.Reader
			if body != "" {
				reqBody = bytes.NewReader([]byte(body))
			}
			request := httptest.NewRequest("POST", "/api/auth/logout", nil)
			if reqBody != nil {
				request = httptest.NewRequest("POST", "/api/auth/logout", reqBody)
			}
			if token != "" {
				request.Header.Set("Authorization", "Bearer "+token)
			}
			out := httptest.NewRecorder()
			router.ServeHTTP(out, request)
			return out
		}
		if out := call("", ""); out.Code != 401 {
			t.Fatal("unauthenticated logout accepted", out.Code)
		}
		if out := call(`{"sessionId":"123","refreshToken":""}`, first["accessToken"].(string)); out.Code != 400 {
			t.Fatal("unknown target field accepted", out.Code)
		}
		if _, err := s.Authenticate(ctx, first["accessToken"].(string)); err != nil {
			t.Fatal("rejected logout modified session", err)
		}
		if out := call("", first["accessToken"].(string)); out.Code != 201 {
			t.Fatal("native no-body logout failed", out.Code)
		}
		if _, err := s.Authenticate(ctx, first["accessToken"].(string)); err == nil {
			t.Fatal("logout left access family valid")
		}
		if _, err := s.RefreshWithRequest(ctx, first["refreshToken"].(string), "test", "logout-retry"); err == nil {
			t.Fatal("logout left refresh family valid")
		}
		if _, err := s.Authenticate(ctx, other["accessToken"].(string)); err != nil {
			t.Fatal("logout revoked another login", err)
		}
		body := fmt.Sprintf(`{"refreshToken":%q}`, other["refreshToken"].(string))
		if out := call(body, other["accessToken"].(string)); out.Code != 201 {
			t.Fatal("legacy refresh-body logout failed", out.Code)
		}
		if _, err := s.Authenticate(ctx, other["accessToken"].(string)); err == nil {
			t.Fatal("legacy logout left family valid")
		}
	})

	t.Run("session_target_concealed_without_revoking_other_identity", func(t *testing.T) {
		svc := newService(t, true)
		one := newUser(t)
		two := newUser(t)
		first := issue(t, svc, one)
		second := issue(t, svc, two)
		identity, err := svc.Authenticate(ctx, second["accessToken"].(string))
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []int64{identity.SessionID, 9223372036854775806} {
			_, err := svc.RevokeSession(ctx, one.ID, id, 0)
			var domain *Error
			if !errors.As(err, &domain) || domain.Status != 404 {
				t.Fatal("private session target not concealed", err)
			}
		}
		if _, err := svc.Authenticate(ctx, first["accessToken"].(string)); err != nil {
			t.Fatal("rejected target invalidated current login")
		}
		if _, err := svc.Authenticate(ctx, second["accessToken"].(string)); err != nil {
			t.Fatal("rejected target revoked another identity")
		}
	})

	t.Run("registration_requires_verified_code_and_is_atomic", func(t *testing.T) {
		s := newService(t, false)
		u := newUser(t)
		in := PasswordLoginInput{Phone: u.Phone, Password: "  secret123  ", ClientVersion: "test", UserAgreementVersion: s.cfg.UserAgreementVersion, PrivacyPolicyVersion: s.cfg.PrivacyPolicyVersion}
		if _, err := s.PasswordRegister(ctx, in); err == nil {
			t.Fatal("unverified first password accepted")
		}
		var count int64
		db.Model(&ugb.UserPassword{}).Where("user_id=?", u.ID).Count(&count)
		if count != 0 {
			t.Fatal("password written before proof")
		}
		in.Code = "000000"
		if _, err := s.PasswordRegister(ctx, in); err == nil {
			t.Fatal("wrong code accepted")
		}
		in.Code = "123456"
		if _, err := s.PasswordRegister(ctx, in); err != nil {
			t.Fatal(err)
		}
		var row ugb.UserPassword
		if err := db.First(&row, "user_id=?", u.ID).Error; err != nil {
			t.Fatal(err)
		}
		if bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(in.Password)) != nil {
			t.Fatal("password whitespace was modified")
		}
		if _, err := s.PasswordRegister(ctx, in); err == nil {
			t.Fatal("existing password overwritten")
		}
		in.Phone = fmt.Sprintf("138%08d", serial.Add(1))
		if _, err := s.PasswordRegister(ctx, in); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("same_request_concurrent_retry_is_one_rotation", func(t *testing.T) {
		s := newService(t, true)
		u := newUser(t)
		r := issue(t, s, u)
		sid := actor(t, s, r).SessionID
		var wg sync.WaitGroup
		tokens := make(chan string, 6)
		errs := make(chan error, 6)
		for i := 0; i < 6; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				v, e := s.RefreshWithRequest(ctx, r["refreshToken"].(string), "test", "shared_request")
				if e != nil {
					errs <- e
					return
				}
				tokens <- v.(map[string]any)["refreshToken"].(string)
			}()
		}
		wg.Wait()
		close(tokens)
		close(errs)
		for err := range errs {
			t.Fatal(err)
		}
		one := ""
		for token := range tokens {
			if one != "" && one != token {
				t.Fatal("retry rotated more than once")
			}
			one = token
		}
		if one == r["refreshToken"] {
			t.Fatal("token was not rotated")
		}
		claims, err := s.parseToken(one, s.cfg.RefreshSecret, "refresh")
		if err != nil || claims.SessionID != sid {
			t.Fatal("session ID changed")
		}
		var receipt ugb.AuthRefreshRetry
		if err := db.First(&receipt, "session_id=? AND request_id=?", sid, "shared_request").Error; err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(receipt.ResultCipher, []byte(one)) {
			t.Fatal("plaintext token in SQL receipt")
		}
		if _, err := s.RefreshWithRequest(ctx, r["refreshToken"].(string), "test", "different_request"); err == nil {
			t.Fatal("replay accepted")
		}
		if _, err := s.Authenticate(ctx, r["accessToken"].(string)); err == nil {
			t.Fatal("replay revocation did not commit")
		}
	})
	t.Run("bridge_legacy_upgrade_and_flag_off_cannot_downgrade", func(t *testing.T) {
		u := newUser(t)
		old := newService(t, false)
		r := issue(t, old, u)
		oldSID := actor(t, old, r).SessionID
		upgraded := refresh(t, newService(t, true), r, "upgrade")
		if actor(t, old, upgraded).SessionID != oldSID {
			t.Fatal("legacy upgrade changed session ID")
		}
		latest := refresh(t, old, upgraded, "v2_while_off")
		claims, err := old.parseToken(latest["refreshToken"].(string), old.cfg.RefreshSecret, "refresh")
		if err != nil || claims.Nonce == "" {
			t.Fatal("flag off downgraded v2 token")
		}
		if _, err := old.RefreshWithRequest(ctx, r["refreshToken"].(string), "test", "legacy_replay"); err == nil {
			t.Fatal("legacy replay accepted")
		}
		if _, err := old.Authenticate(ctx, latest["accessToken"].(string)); err == nil {
			t.Fatal("legacy replay did not revoke v2 family")
		}
		legacy := issue(t, old, newUser(t))
		next := refresh(t, old, legacy, "")
		if actor(t, old, next).SessionID == actorFromToken(t, old, legacy["accessToken"].(string)) {
			t.Fatal("flag off altered old rotation contract")
		}
	})
	t.Run("no_id_and_expired_receipt_revoke_family", func(t *testing.T) {
		for _, id := range []string{"", "expires"} {
			s := newService(t, true)
			r := issue(t, s, newUser(t))
			a := actor(t, s, r)
			refresh(t, s, r, id)
			if id != "" {
				if err := db.Model(&ugb.AuthRefreshRetry{}).Where("session_id=? AND request_id=?", a.SessionID, id).Update("expires_at", time.Now().Add(-time.Second)).Error; err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.RefreshWithRequest(ctx, r["refreshToken"].(string), "", id); err == nil {
				t.Fatal("old token accepted beyond retry policy")
			}
			if _, err := s.Authenticate(ctx, r["accessToken"].(string)); err == nil {
				t.Fatal("family remains active")
			}
		}
	})
	t.Run("password_and_other_session_revocation_share_transaction", func(t *testing.T) {
		s := newService(t, true)
		u := newUser(t)
		current := issue(t, s, u)
		other := issue(t, s, u)
		a := actor(t, s, current)
		if err := s.ChangePassword(ctx, a, ChangePasswordInput{NewPassword: "  password9  "}); err == nil {
			t.Fatal("missing proof accepted")
		}
		if err := s.ChangePassword(ctx, a, ChangePasswordInput{Code: "123456", NewPassword: "  password9  "}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Authenticate(ctx, other["accessToken"].(string)); err == nil {
			t.Fatal("other session not revoked")
		}
		actor(t, s, current)
		if err := s.ChangePassword(ctx, a, ChangePasswordInput{OldPassword: "password9", NewPassword: "replacement9"}); err == nil {
			t.Fatal("trimmed old password accepted")
		}
		if err := s.ChangePassword(ctx, a, ChangePasswordInput{OldPassword: "  password9  ", NewPassword: "replacement9"}); err != nil {
			t.Fatal(err)
		}
		other = issue(t, s, u)
		if _, err := s.RevokeOthers(ctx, a); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Authenticate(ctx, other["accessToken"].(string)); err == nil {
			t.Fatal("revoke others failed")
		}
		actor(t, s, current)
		listed, err := s.Sessions(ctx, u.ID, a.SessionID)
		if err != nil {
			t.Fatal(err)
		}
		rows := listed.([]map[string]any)
		if len(rows) != 1 || rows[0]["isCurrent"] != true {
			t.Fatal("current session marker wrong")
		}
	})
	t.Run("password_failure_rolls_back_password_and_revocations", func(t *testing.T) {
		s := newService(t, true)
		u := newUser(t)
		current := issue(t, s, u)
		other := issue(t, s, u)
		a := actor(t, s, current)
		if err := s.ChangePassword(ctx, a, ChangePasswordInput{Code: "123456", NewPassword: "original9"}); err != nil {
			t.Fatal(err)
		}
		other = issue(t, s, u)
		var before ugb.UserPassword
		if err := db.First(&before, "user_id=?", u.ID).Error; err != nil {
			t.Fatal(err)
		}
		trigger := `CREATE TRIGGER auth_test_fail_revoke BEFORE UPDATE ON ugb_auth_session FOR EACH ROW BEGIN IF NEW.revoked_at IS NOT NULL THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='isolated rollback fault'; END IF; END`
		if err := db.Exec(trigger).Error; err != nil {
			t.Fatal(err)
		}
		defer db.Exec("DROP TRIGGER IF EXISTS auth_test_fail_revoke")
		if err := s.ChangePassword(ctx, a, ChangePasswordInput{OldPassword: "original9", NewPassword: "replacement9"}); err == nil {
			t.Fatal("faulted revoke unexpectedly committed")
		}
		var after ugb.UserPassword
		if err := db.First(&after, "user_id=?", u.ID).Error; err != nil {
			t.Fatal(err)
		}
		if after.PasswordHash != before.PasswordHash {
			t.Fatal("password update survived failed transaction")
		}
		actor(t, s, other)
		actor(t, s, current)
	})
	t.Run("failed_login_backoff_retry_header_and_success_reset", func(t *testing.T) {
		s := newService(t, false)
		u := newUser(t)
		in := PasswordLoginInput{Phone: u.Phone, Code: "123456", Password: "password9", ClientVersion: "test", UserAgreementVersion: s.cfg.UserAgreementVersion, PrivacyPolicyVersion: s.cfg.PrivacyPolicyVersion}
		if _, err := s.PasswordRegister(ctx, in); err != nil {
			t.Fatal(err)
		}
		in.Password = "wrong_password"
		var rejected error
		for i := 0; i < 3; i++ {
			_, rejected = s.PasswordLogin(ctx, in)
			if rejected == nil {
				t.Fatal("wrong password accepted")
			}
		}
		var domain *Error
		if !errors.As(rejected, &domain) || domain.Status != 429 || domain.RetryAfterSeconds < 1 {
			t.Fatal("threshold did not return backoff")
		}
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/api/auth/password/login", nil)
		WriteError(c, rejected)
		if w.Header().Get("Retry-After") == "" {
			t.Fatal("missing Retry-After")
		}
		in.Password = "password9"
		if _, err := s.PasswordLogin(ctx, in); err == nil {
			t.Fatal("backoff did not block correct password")
		}
		time.Sleep(2100 * time.Millisecond)
		if _, err := s.PasswordLogin(ctx, in); err != nil {
			t.Fatal(err)
		}
		if n, err := client.Exists(ctx, s.key("login:failures", u.Phone), s.key("login:block", u.Phone)).Result(); err != nil || n != 0 {
			t.Fatal("successful login did not reset failures")
		}
	})
}

func actorFromToken(t *testing.T, s *Service, token string) int64 {
	t.Helper()
	c, err := s.parseToken(token, s.cfg.AccessSecret, "access")
	if err != nil {
		t.Fatal(err)
	}
	return c.SessionID
}
