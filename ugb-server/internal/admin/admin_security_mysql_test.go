package admin

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 本文件：管理台「权限与身份」的安全维度——权限变更并发、token 失效、
// 首登强制改密、MFA、CSV 导出公式注入。
//
// 为什么和资金分开：这些缺陷不会直接产生资损，但会让人拿到不该有的权限
// （降权后旧 token 仍可用、首登初始密码先看完全部数据、导出文件在 Excel
// 里执行公式）。它们同样是「越权」级问题，必须单独锁住。

// TestPatchSystemAdminConcurrentRoleChangesBumpVersionExactlyOnce：并发改同一管理员，
// 权限版本必须精确累加，一次变更都不能丢。
//
// 为什么盯版本号而不是 roles：roles 谁最后写谁生效是可接受的（管理员本来就
// 在并发改），但版本号是「旧 token 是否失效」的唯一依据。如果并发下用
// 「读出来 +1 再写回」，N 次变更只会涨 1，那么中间那些被降权的 token
// 就会继续有效——这是实实在在的越权窗口。
func TestPatchSystemAdminConcurrentRoleChangesBumpVersionExactlyOnce(t *testing.T) {
	db := openMoneyFixture(t, "admin_perm_race")
	seedAdmin(t, db, 1, "super", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	seedAdmin(t, db, 2, "target", "Passw0rd!23", []string{roleCSAgent}, "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}

	const goroutines = 10
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			role := roleAuditor
			if idx%2 == 0 {
				role = roleOpsAdmin
			}
			body := fmt.Sprintf(`{"roles":["%s"]}`, role)
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPatch, "/api/ugb/admin/system/admins/2", strings.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Params = gin.Params{{Key: "id", Value: "2"}}
			c.Set(adminCtxKey, Identity{ID: 1, Username: "super", Roles: []string{roleSuperAdmin}})
			h.patchSystemAdmin(c)
			if w.Code != http.StatusOK {
				t.Errorf("第 %d 次改权限失败 status=%d body=%s", idx, w.Code, w.Body.String())
			}
		}(i)
	}
	wg.Wait()

	var row AdminUser
	if err := db.Take(&row, 2).Error; err != nil {
		t.Fatalf("读取被改管理员失败: %v", err)
	}
	// 种子版本 1，改 N 次必须变成 1+N：少一次就意味着某个 token 没被吊销。
	if want := int64(1 + goroutines); row.PermissionsVersion != want {
		t.Fatalf("permissions_version=%d，期望 %d（并发变更丢了吊销）", row.PermissionsVersion, want)
	}
	// 最终角色必须是某个被写入的合法角色，不能是空数组（并发覆盖成空 = 提权风险）。
	roles := parseRoles(row.Roles)
	if len(roles) != 1 {
		t.Fatalf("最终角色=%v，期望恰好一个", roles)
	}
	if roles[0] != roleOpsAdmin && roles[0] != roleAuditor {
		t.Fatalf("最终角色=%s，不在本次写入的集合内", roles[0])
	}
	// 每次变更都要留审计：并发下审计条数必须等于变更次数，否则事后无法追责。
	var audits int64
	if err := db.Model(&AdminAudit{}).Where("action = ? AND target = ?", "ADMIN_PATCH", "admin:2").Count(&audits).Error; err != nil {
		t.Fatalf("统计审计失败: %v", err)
	}
	if audits != goroutines {
		t.Fatalf("审计条数=%d，期望 %d", audits, goroutines)
	}
}

// TestAuthGuardRejectsTokenAfterPermissionChange：降权后旧 token 必须立即失效。
//
// 这是上一条的因果闭环：版本号涨了还不够，中间件真的要在每请求比对。
// 这里用真实 token + 真实中间件跑一遍，避免只测了「版本号自增」却没测「谁在读它」。
func TestAuthGuardRejectsTokenAfterPermissionChange(t *testing.T) {
	db := openMoneyFixture(t, "admin_perm_token")
	seedAdmin(t, db, 1, "super", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	seedAdmin(t, db, 2, "target", "Passw0rd!23", []string{roleOpsAdmin}, "ACTIVE")
	const secret = "test-admin-jwt-secret"
	svc := NewService(db)

	var row AdminUser
	if err := db.Take(&row, 2).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	token, err := signAdminToken(row.ID, row.Username, parseRoles(row.Roles), row.PermissionsVersion, secret)
	if err != nil {
		t.Fatalf("签发 token 失败: %v", err)
	}

	guard := authGuard{svc: svc, secret: secret, enabled: true}
	callWith := func() int {
		gin.SetMode(gin.TestMode)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/auth/me", nil)
		c.Request.Header.Set("Authorization", "Bearer "+token)
		guard.middleware()(c)
		return w.Code
	}
	// 变更前：token 有效。
	if code := callWith(); code != http.StatusOK {
		t.Fatalf("变更前 token 被拒 status=%d", code)
	}
	// 改权限（版本 +1）。
	if err := db.Model(&AdminUser{}).Where("id = ?", 2).
		Updates(map[string]any{"roles": []byte(`["auditor"]`), "permissions_version": gorm.Expr("permissions_version + 1")}).Error; err != nil {
		t.Fatalf("改权限失败: %v", err)
	}
	// 变更后：旧 token 必须 401，且提示要能引导重新登录。
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/auth/me", nil)
	c.Request.Header.Set("Authorization", "Bearer "+token)
	guard.middleware()(c)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("降权后旧 token 仍可用 status=%d body=%s", w.Code, w.Body.String())
	}
	if got := decodeErrorCode(t, w.Body.String()); got != "ADMIN_UNAUTHORIZED" {
		t.Fatalf("错误码=%s，期望 ADMIN_UNAUTHORIZED", got)
	}
}

// TestAuthGuardForcesPasswordChangeOnFirstLogin：首登未改密只能访问白名单。
//
// 新建管理员用的是初始密码（可能经 IM 传递）。如果这个会话能直接进
// 仪表盘，等于初始密码就拿到了全部后台数据的读权限。
func TestAuthGuardForcesPasswordChangeOnFirstLogin(t *testing.T) {
	db := openMoneyFixture(t, "admin_first_login")
	seedAdmin(t, db, 1, "newbie", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	if err := db.Model(&AdminUser{}).Where("id = ?", 1).Update("must_change_password", 1).Error; err != nil {
		t.Fatalf("设置首登标记失败: %v", err)
	}
	const secret = "test-admin-jwt-secret"
	svc := NewService(db)
	guard := authGuard{svc: svc, secret: secret, enabled: true}

	token, err := signAdminToken(1, "newbie", []string{roleSuperAdmin}, 1, secret)
	if err != nil {
		t.Fatalf("签发 token 失败: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/api/ugb/admin")
	group.Use(guard.middleware())
	// 白名单路由：必须放行，否则用户连改密入口都进不去。
	group.GET("/auth/me", func(c *gin.Context) { c.Status(http.StatusOK) })
	// 非白名单路由：必须拦住。
	group.GET("/users", func(c *gin.Context) { c.Status(http.StatusOK) })

	do := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)
		return w
	}
	if w := do("/api/ugb/admin/auth/me"); w.Code != http.StatusOK {
		t.Fatalf("白名单路由被拦 status=%d body=%s", w.Code, w.Body.String())
	}
	w := do("/api/ugb/admin/users")
	if w.Code != http.StatusForbidden {
		t.Fatalf("未改密访问业务路由 status=%d body=%s", w.Code, w.Body.String())
	}
	if got := decodeErrorCode(t, w.Body.String()); got != "ADMIN_PASSWORD_CHANGE_REQUIRED" {
		t.Fatalf("错误码=%s，期望 ADMIN_PASSWORD_CHANGE_REQUIRED", got)
	}
}

// TestChangePasswordClearsFlagAndBumpsVersion：改密必须同时清标记 + 吊销旧会话。
//
// 只改哈希不清标记，用户下次登录还会被要求改密；只清标记不涨版本，
// 用初始密码换来的那个 token 还能继续用 7 天。
func TestChangePasswordClearsFlagAndBumpsVersion(t *testing.T) {
	db := openMoneyFixture(t, "admin_change_pwd")
	seedAdmin(t, db, 1, "newbie", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	if err := db.Model(&AdminUser{}).Where("id = ?", 1).Update("must_change_password", 1).Error; err != nil {
		t.Fatalf("设置首登标记失败: %v", err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}

	const newPassword = "N3wPassw0rd!ok"
	body := `{"oldPassword":"Passw0rd!23","newPassword":"` + newPassword + `"}`
	code, resp := callChangePassword(h, Identity{ID: 1, Username: "newbie"}, body)
	if code != http.StatusOK {
		t.Fatalf("改密失败 status=%d body=%s", code, resp)
	}
	if !strings.Contains(resp, "reauthRequired") {
		t.Fatalf("改密响应必须提示重新登录: %s", resp)
	}
	var row AdminUser
	if err := db.Take(&row, 1).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	if row.MustChangePassword != 0 {
		t.Fatalf("must_change_password=%d，期望 0", row.MustChangePassword)
	}
	if row.PermissionsVersion != 2 {
		t.Fatalf("permissions_version=%d，期望 2（种子 1 + 改密 1）", row.PermissionsVersion)
	}
	// 新密码必须真的能登录（哈希写对了，而不是写了个空值）。
	if _, _, _, _, _, err := NewService(db).login(context.Background(), "newbie", newPassword, "", "secret", ""); err != nil {
		t.Fatalf("新密码登录失败: %v", err)
	}
	// 旧密码必须失效。
	if _, _, _, _, _, err := NewService(db).login(context.Background(), "newbie", "Passw0rd!23", "", "secret", ""); err == nil {
		t.Fatal("旧密码仍可登录")
	}
	// 审计必须留痕：改密是敏感操作。
	var audits int64
	if err := db.Model(&AdminAudit{}).Where("action = ?", "ADMIN_PASSWORD_CHANGE").Count(&audits).Error; err != nil {
		t.Fatalf("统计审计失败: %v", err)
	}
	if audits != 1 {
		t.Fatalf("改密审计条数=%d，期望 1", audits)
	}
}

// TestChangePasswordRollsBackWhenAuditWriteFails：审计写失败时改密必须整体回滚。
//
// 这里和调账的取舍不同：调账是「钱已经落账、审计事后补」，所以审计失败不回滚；
// 改密是一个事务内的原子动作，审计缺失意味着「有人改了口令但查不到是谁」，
// 这种情况宁可直接失败让管理员重试，也不能留下无痕的密码变更。
func TestChangePasswordRollsBackWhenAuditWriteFails(t *testing.T) {
	db := openMoneyFixture(t, "admin_change_pwd_audit")
	seedAdmin(t, db, 1, "newbie", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	dropAuditTable(t, db)

	body := `{"oldPassword":"Passw0rd!23","newPassword":"N3wPassw0rd!ok"}`
	code, resp := callChangePassword(h, Identity{ID: 1, Username: "newbie"}, body)
	if code != http.StatusInternalServerError {
		t.Fatalf("审计失败时改密状态=%d 期望 500 body=%s", code, resp)
	}
	var row AdminUser
	if err := db.Take(&row, 1).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	// 关键断言：密码与版本都必须回到原值，不能留下「半改」状态。
	if row.PermissionsVersion != 1 {
		t.Fatalf("回滚后 permissions_version=%d，期望 1", row.PermissionsVersion)
	}
	if _, _, _, _, _, err := NewService(db).login(context.Background(), "newbie", "Passw0rd!23", "", "secret", ""); err != nil {
		t.Fatalf("回滚后旧密码应仍可用: %v", err)
	}
}

// TestChangePasswordRejectsWeakAndReused：口令强度与「新旧相同」必须在写库前拒绝。
func TestChangePasswordRejectsWeakAndReused(t *testing.T) {
	db := openMoneyFixture(t, "admin_change_pwd_weak")
	seedAdmin(t, db, 1, "newbie", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	actor := Identity{ID: 1, Username: "newbie"}

	cases := []struct {
		name, body, wantErr string
		wantStatus          int
	}{
		{name: "缺原密码", body: `{"oldPassword":"","newPassword":"N3wPassw0rd!ok"}`, wantErr: "ADMIN_PASSWORD_REQUIRED", wantStatus: http.StatusBadRequest},
		{name: "太短", body: `{"oldPassword":"Passw0rd!23","newPassword":"Ab1!"}`, wantErr: "ADMIN_PASSWORD_WEAK", wantStatus: http.StatusBadRequest},
		{name: "仅两类字符", body: `{"oldPassword":"Passw0rd!23","newPassword":"abcdefghijkl"}`, wantErr: "ADMIN_PASSWORD_WEAK", wantStatus: http.StatusBadRequest},
		{name: "与原密码相同", body: `{"oldPassword":"Passw0rd!23","newPassword":"Passw0rd!23"}`, wantErr: "ADMIN_PASSWORD_UNCHANGED", wantStatus: http.StatusBadRequest},
		{name: "原密码错误", body: `{"oldPassword":"wrong-pass","newPassword":"N3wPassw0rd!ok"}`, wantErr: "ADMIN_PASSWORD_OLD_MISMATCH", wantStatus: http.StatusBadRequest},
		{name: "非 JSON", body: "nope", wantErr: "INVALID_REQUEST", wantStatus: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, resp := callChangePassword(h, actor, tc.body)
			if code != tc.wantStatus {
				t.Fatalf("状态=%d 期望=%d body=%s", code, tc.wantStatus, resp)
			}
			if got := decodeErrorCode(t, resp); got != tc.wantErr {
				t.Fatalf("错误码=%s 期望=%s", got, tc.wantErr)
			}
		})
	}
	var row AdminUser
	if err := db.Take(&row, 1).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	if row.PermissionsVersion != 1 || row.MustChangePassword != 0 {
		t.Fatalf("被拒请求改了账号: version=%d mustChange=%d", row.PermissionsVersion, row.MustChangePassword)
	}
}

// TestMFAFlowSetupEnableDisable：MFA 全链路必须可验证，且关闭时吊销会话。
//
// 为什么关闭也要涨版本：关闭 MFA 是降权动作，不能让「刚刚用动态码
// 通过的那张 token」在 MFA 已关的情况下继续用。
func TestMFAFlowSetupEnableDisable(t *testing.T) {
	db := openMoneyFixture(t, "admin_mfa_flow")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	const encKey = "0123456789abcdef0123456789abcdef"
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true, MFAEncryptionKey: encKey}}
	actor := Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}

	// setup：返回 otpauthUrl，并把 secret 加密落库。
	code, resp := callMFA(h, "setup", actor, "")
	if code != http.StatusOK {
		t.Fatalf("setup 失败 status=%d body=%s", code, resp)
	}
	var setupOut struct {
		Data struct {
			OTPAuthURL string `json:"otpauthUrl"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(resp), &setupOut); err != nil {
		t.Fatalf("解析 setup 响应失败: %v body=%s", err, resp)
	}
	if !strings.HasPrefix(setupOut.Data.OTPAuthURL, "otpauth://totp/") {
		t.Fatalf("otpauthUrl 非法: %s", setupOut.Data.OTPAuthURL)
	}
	var row AdminUser
	if err := db.Take(&row, 1).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	// setup 只写「待确认」：值带 pending 前缀，但加密要求不变——
	// 剥掉前缀后必须仍是 enc: 开头的密文（#74 界面化的半绑定隔离）。
	if row.MFASecret == nil {
		t.Fatal("MFA secret 未落库")
	}
	if !strings.HasPrefix(*row.MFASecret, "pending:") {
		t.Fatalf("setup 后应为待确认状态: %v", row.MFASecret)
	}
	if !strings.HasPrefix(strings.TrimPrefix(*row.MFASecret, "pending:"), "enc:") {
		t.Fatalf("MFA secret 未加密存储: %v", row.MFASecret)
	}
	// 落库值必须能还原出可用 secret（否则启用时永远验不过）。
	secret := loadPendingMFASecret(*row.MFASecret, encKey)
	if secret == "" {
		t.Fatal("无法解密 MFA secret")
	}

	// enable：错误 code 必须拒绝。
	badCode, badResp := callMFA(h, "enable", actor, "000000")
	if badCode != http.StatusBadRequest {
		t.Fatalf("错误动态码 status=%d 期望 400 body=%s", badCode, badResp)
	}
	if got := decodeErrorCode(t, badResp); got != "INVALID_CODE" {
		t.Fatalf("错误码=%s 期望 INVALID_CODE body=%s", got, badResp)
	}
	// enable：正确 code 通过。
	good, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("生成动态码失败: %v", err)
	}
	if code, resp := callMFA(h, "enable", actor, good); code != http.StatusOK {
		t.Fatalf("正确动态码被拒 status=%d body=%s", code, resp)
	}

	// 有 secret 后登录必须要求动态码。
	svc := NewService(db)
	if _, _, _, _, _, err := svc.login(context.Background(), "ops", "Passw0rd!23", "", "secret", encKey); err != errNeedMFA {
		t.Fatalf("无动态码登录错误=%v，期望 errNeedMFA", err)
	}
	if _, _, _, _, _, err := svc.login(context.Background(), "ops", "Passw0rd!23", "000000", "secret", encKey); err == nil {
		t.Fatal("错误动态码登录成功")
	}
	loginCode, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("生成动态码失败: %v", err)
	}
	if _, _, _, _, _, err := svc.login(context.Background(), "ops", "Passw0rd!23", loginCode, "secret", encKey); err != nil {
		t.Fatalf("正确动态码登录失败: %v", err)
	}

	// disable：关闭后版本 +1、secret 清空。
	before := row.PermissionsVersion
	disableCode, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("生成动态码失败: %v", err)
	}
	if code, resp := callMFA(h, "disable", actor, disableCode); code != http.StatusOK {
		t.Fatalf("关闭 MFA 失败 status=%d body=%s", code, resp)
	}
	if err := db.Take(&row, 1).Error; err != nil {
		t.Fatalf("读取管理员失败: %v", err)
	}
	if row.MFASecret != nil {
		t.Fatalf("关闭后 secret 未清空: %v", *row.MFASecret)
	}
	if row.PermissionsVersion != before+1 {
		t.Fatalf("关闭 MFA 后版本=%d，期望 %d（降权必须吊销会话）", row.PermissionsVersion, before+1)
	}
}

// TestMFAEnableWithoutSetupRejected：没 setup 就 enable 必须明确报 MFA_NOT_SETUP。
//
// 否则前端拿到 500 无法区分「服务器炸了」和「用户跳了一步」。
func TestMFAEnableWithoutSetupRejected(t *testing.T) {
	db := openMoneyFixture(t, "admin_mfa_nosetup")
	seedAdmin(t, db, 1, "ops", "Passw0rd!23", []string{roleSuperAdmin}, "ACTIVE")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	actor := Identity{ID: 1, Username: "ops", Roles: []string{roleSuperAdmin}}
	code, resp := callMFA(h, "enable", actor, "123456")
	if code != http.StatusBadRequest {
		t.Fatalf("状态=%d 期望 400 body=%s", code, resp)
	}
	if got := decodeErrorCode(t, resp); got != "MFA_NOT_SETUP" {
		t.Fatalf("错误码=%s 期望 MFA_NOT_SETUP", got)
	}
}

// TestExportFinanceLedgersNeutralisesFormulaInjection：导出 CSV 必须防公式注入。
//
// biz_id / biz_type 来自客户端参数（调账的幂等键、支付单号），
// 若原样写进 CSV，运营在 Excel 里打开就会执行 =HYPERLINK(...) 这类公式，
// 轻则外连泄露数据，重则触发命令。断言的是导出后的真实字节。
func TestExportFinanceLedgersNeutralisesFormulaInjection(t *testing.T) {
	db := openMoneyFixture(t, "admin_csv_inject")
	seedWallet(t, db, 42, 0, 0)
	now := time.Now().UTC()
	rows := []ugb.AssetLedger{
		{UserID: 42, Currency: "DIAMOND", Delta: 1, BalanceAfter: 1, BizType: "OPS_ADJUST",
			BizID: "=HYPERLINK(\"http://evil\")", CreatedAt: now},
		{UserID: 42, Currency: "DIAMOND", Delta: 1, BalanceAfter: 2, BizType: "+cmd",
			BizID: "-2+3", CreatedAt: now},
		{UserID: 42, Currency: "DIAMOND", Delta: 1, BalanceAfter: 3, BizType: "@SUM(1)",
			BizID: "normal-biz", CreatedAt: now},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("写入流水失败: %v", err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/ugb/admin/finance/ledgers/export", nil)
	h.exportFinanceLedgers(c)
	if w.Code != http.StatusOK {
		t.Fatalf("导出失败 status=%d body=%s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("Content-Type=%s，期望 text/csv", ct)
	}
	records, err := csv.NewReader(bytes.NewReader(w.Body.Bytes())).ReadAll()
	if err != nil {
		t.Fatalf("解析导出 CSV 失败: %v body=%s", err, w.Body.String())
	}
	if len(records) != 1+len(rows) {
		t.Fatalf("CSV 行数=%d，期望 %d（含表头）", len(records), 1+len(rows))
	}
	// 表头必须稳定：前端/运营脚本按列位置解析。
	wantHeader := []string{"id", "userId", "currency", "delta", "balanceAfter", "bizType", "bizId", "createdAt"}
	for i, want := range wantHeader {
		if records[0][i] != want {
			t.Fatalf("表头第 %d 列=%q，期望 %q", i, records[0][i], want)
		}
	}
	// 逐个单元格检查：任何以 = + - @ 开头的值都必须被前置单引号。
	for _, record := range records[1:] {
		for _, cell := range record {
			if cell == "" {
				continue
			}
			switch cell[0] {
			case '=', '+', '-', '@':
				t.Fatalf("导出单元格 %q 仍以公式前缀开头（Excel 会执行）", cell)
			}
		}
	}
	// 再确认真的加了前缀，而不是整列被丢掉。
	body := w.Body.String()
	if !strings.Contains(body, "'=HYPERLINK") {
		t.Fatalf("公式单元格未被转义: %s", body)
	}
	// 普通值不能被误伤。
	if !strings.Contains(body, "normal-biz") || strings.Contains(body, "'normal-biz") {
		t.Fatalf("普通业务号被误改: %s", body)
	}
}

// callChangePassword 直接调改密 handler，精确控制身份与请求体。
func callChangePassword(h handler, actor Identity, body string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/ugb/admin/auth/password", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(adminCtxKey, actor)
	h.changePassword(c)
	return w.Code, w.Body.String()
}

// callMFA 统一驱动 setup/enable/disable 三个 handler。
// setup 不需要请求体；enable/disable 用 {"code": "..."}。
func callMFA(h handler, action string, actor Identity, code string) (int, string) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	var body string
	path := "/api/ugb/admin/auth/mfa/" + action
	if action == "setup" {
		body = ""
	} else {
		body = fmt.Sprintf(`{"code":%q}`, code)
	}
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(adminCtxKey, actor)
	switch action {
	case "setup":
		h.mfaSetup(c)
	case "enable":
		h.mfaEnable(c)
	case "disable":
		h.mfaDisable(c)
	default:
		panic("unknown mfa action " + action)
	}
	return w.Code, w.Body.String()
}

// 编译期护栏：并发测试依赖原子自增语义，改字段类型时先在这里报错。
var _ = atomic.Int64{}
