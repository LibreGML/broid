package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

func newAdminRow(t *testing.T, db *gorm.DB, password string, mustChange bool) AdminUser {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	row := AdminUser{
		Username: "ops", PasswordHash: string(hash), DisplayName: "运营",
		Roles: []byte(`["ops_admin"]`), Status: "ACTIVE",
		PermissionsVersion: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if mustChange {
		row.MustChangePassword = 1
	}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	return row
}

// newGuardRouter 只挂 middleware，用来断言版本/首登拦截。
func newGuardRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	guard := authGuard{svc: NewService(db), secret: "secret", enabled: true}
	router := gin.New()
	router.Use(guard.middleware())
	router.GET("/api/ugb/admin/dashboard", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/api/ugb/admin/auth/me", func(c *gin.Context) { c.Status(http.StatusOK) })
	return router
}

func callGuard(router *gin.Engine, token, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	return w
}

// TestFirstLoginRequiresPasswordChange：新建管理员登录后只能改密/看本人，不能直接进后台。
// 否则初始密码在流转期间可看完全部数据。
func TestFirstLoginRequiresPasswordChange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openAdminFixture(t, "first_login_gate")
	row := newAdminRow(t, db, "Admin@12345", true)
	token, err := signAdminToken(row.ID, row.Username, []string{"ops_admin"}, row.PermissionsVersion, "secret")
	if err != nil {
		t.Fatal(err)
	}
	router := newGuardRouter(t, db)
	if w := callGuard(router, token, "/api/ugb/admin/dashboard"); w.Code != http.StatusForbidden {
		t.Fatalf("dashboard status=%d body=%s", w.Code, w.Body.String())
	}
	if w := callGuard(router, token, "/api/ugb/admin/auth/me"); w.Code != http.StatusOK {
		t.Fatalf("me status=%d body=%s", w.Code, w.Body.String())
	}
}

// TestPasswordChangeClearsFlagAndBumpsVersion：改密后首登限制解除、旧 token 立即失效。
func TestPasswordChangeClearsFlagAndBumpsVersion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openAdminFixture(t, "password_change")
	row := newAdminRow(t, db, "Admin@12345", true)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	call := func(oldPwd, newPwd string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"oldPassword": oldPwd, "newPassword": newPwd})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/auth/password", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set(adminCtxKey, Identity{ID: row.ID, Username: row.Username, Roles: []string{"ops_admin"}})
		h.changePassword(c)
		return w
	}
	if w := call("Admin@12345", "short1"); w.Code != http.StatusBadRequest {
		t.Fatalf("weak password status=%d", w.Code)
	}
	if w := call("WrongPass1!", "Strong@2026x"); w.Code != http.StatusBadRequest {
		t.Fatalf("wrong old status=%d", w.Code)
	}
	if w := call("Admin@12345", "Strong@2026x"); w.Code != http.StatusOK {
		t.Fatalf("change status=%d body=%s", w.Code, w.Body.String())
	}
	var updated AdminUser
	if err := db.First(&updated, row.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.MustChangePassword != 0 {
		t.Fatal("must_change_password not cleared")
	}
	if updated.PermissionsVersion != row.PermissionsVersion+1 {
		t.Fatalf("version=%d want=%d", updated.PermissionsVersion, row.PermissionsVersion+1)
	}
	// 旧 token（版本 1）必须立刻失效。
	oldToken, _ := signAdminToken(row.ID, row.Username, []string{"ops_admin"}, row.PermissionsVersion, "secret")
	router := newGuardRouter(t, db)
	if w := callGuard(router, oldToken, "/api/ugb/admin/dashboard"); w.Code != http.StatusUnauthorized {
		t.Fatalf("stale token status=%d", w.Code)
	}
}

// TestPermissionVersionRevokesOldToken：降权/改角色后，旧 token 里的旧角色不能继续用。
func TestPermissionVersionRevokesOldToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openAdminFixture(t, "permission_version")
	row := newAdminRow(t, db, "Admin@12345", false)
	token, err := signAdminToken(row.ID, row.Username, []string{"super_admin"}, row.PermissionsVersion, "secret")
	if err != nil {
		t.Fatal(err)
	}
	router := newGuardRouter(t, db)
	if w := callGuard(router, token, "/api/ugb/admin/dashboard"); w.Code != http.StatusOK {
		t.Fatalf("baseline status=%d", w.Code)
	}
	// 模拟 patchSystemAdmin：角色改小 + 版本 +1。
	if err := db.Model(&AdminUser{}).Where("id = ?", row.ID).Updates(map[string]any{
		"roles":               []byte(`["auditor"]`),
		"permissions_version": gorm.Expr("permissions_version + 1"),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if w := callGuard(router, token, "/api/ugb/admin/dashboard"); w.Code != http.StatusUnauthorized {
		t.Fatalf("old token after downgrade status=%d body=%s", w.Code, w.Body.String())
	}
}

// TestVerifyReauthPasswordAndMFA：调账二次校验不能只信前端 confirm。
func TestVerifyReauthPasswordAndMFA(t *testing.T) {
	db := openAdminFixture(t, "reauth")
	row := newAdminRow(t, db, "Admin@12345", false)
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	ctx := context.Background()
	if err := h.verifyReauth(ctx, Identity{ID: row.ID}, "", "", "test-scope"); err != errReauthRequired {
		t.Fatalf("missing password err=%v", err)
	}
	if err := h.verifyReauth(ctx, Identity{ID: row.ID}, "WrongPass1!", "", "test-scope"); err != errReauthInvalid {
		t.Fatalf("wrong password err=%v", err)
	}
	if err := h.verifyReauth(ctx, Identity{ID: row.ID}, "Admin@12345", "", "test-scope"); err != nil {
		t.Fatalf("correct password err=%v", err)
	}
	// MFA 开启后必须给动态码，密码不再单独放行。
	secret, _, err := generateTOTPSecret("UGB-Admin", row.Username)
	if err != nil {
		t.Fatal(err)
	}
	stored := storeMFASecret(secret, "")
	if err := db.Model(&AdminUser{}).Where("id = ?", row.ID).Update("mfa_secret", stored).Error; err != nil {
		t.Fatal(err)
	}
	if err := h.verifyReauth(ctx, Identity{ID: row.ID}, "Admin@12345", "", "test-scope"); err != errReauthRequired {
		t.Fatalf("mfa missing code err=%v", err)
	}
	if err := h.verifyReauth(ctx, Identity{ID: row.ID}, "Admin@12345", "000000", "test-scope"); err != errReauthInvalid {
		t.Fatalf("mfa wrong code err=%v", err)
	}
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := h.verifyReauth(ctx, Identity{ID: row.ID}, "", code, "test-scope"); err != nil {
		t.Fatalf("mfa correct code err=%v", err)
	}
}

// TestWalletAdjustRequiresServerReauth：前端 confirm 不等于授权，错误密码必须 403 且不动账。
func TestWalletAdjustRequiresServerReauth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openAdminFixture(t, "wallet_adjust_reauth")
	row := newAdminRow(t, db, "Admin@12345", false)
	// 目标用户必须是真实存在的 ACTIVE 账号（#75）：
	// 这条用例要用「错误密码」触达二次校验，而不是先被用户存在性挡掉。
	if err := db.AutoMigrate(&legacy.User{}); err != nil {
		t.Fatal(err)
	}
	seedUser(t, db, 9, "二次校验用户", "13900000009", "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: moneyMFAEncKey}}
	body, _ := json.Marshal(map[string]any{
		"pool": "welfare", "delta": 100, "confirm": true,
		"idempotencyKey": "adj-1", "password": "WrongPass1!",
	})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users/9/wallet-adjust", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "9"}}
	c.Set(adminCtxKey, Identity{ID: row.ID, Username: row.Username})
	h.walletAdjust(c)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var walletCount int64
	if err := db.Model(&ugb.Wallet{}).Count(&walletCount).Error; err != nil {
		t.Fatal(err)
	}
	if walletCount != 0 {
		t.Fatalf("wallet rows=%d", walletCount)
	}
}

// TestCreateAdminRequiresStrongPasswordAndFirstLoginFlag：建号弱口令拒绝；
// 建号成功必须带 must_change_password，并把「强制首登改密」写进审计。
func TestCreateAdminRequiresStrongPasswordAndFirstLoginFlag(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openAdminFixture(t, "create_admin_policy")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, Metrics: noopMediaAuditMetrics{}}}
	call := func(username, password string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"username": username, "password": password, "displayName": "客服"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/system/admins", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set(adminCtxKey, Identity{ID: 1, DisplayName: "超级管理员"})
		h.createAdmin(c)
		return w
	}
	if w := call("weak", "123456"); w.Code != http.StatusBadRequest {
		t.Fatalf("weak password status=%d", w.Code)
	}
	if w := call("ops", "Strong@2026x"); w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var row AdminUser
	if err := db.Where("username = ?", "ops").Take(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.MustChangePassword != 1 || row.PermissionsVersion != 1 {
		t.Fatalf("row must=%d version=%d", row.MustChangePassword, row.PermissionsVersion)
	}
	var audit AdminAudit
	if err := db.Where("action = ?", "ADMIN_CREATE").Take(&audit).Error; err != nil {
		t.Fatal(err)
	}
	if audit.Detail == nil || !strings.Contains(*audit.Detail, "mustChangePassword=true") {
		t.Fatalf("audit detail=%v", audit.Detail)
	}
}
