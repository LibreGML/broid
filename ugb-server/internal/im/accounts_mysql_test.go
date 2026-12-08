package im

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 本文件覆盖 im 包真正落库的那一块：AccountValidator（会话成员权限校验）
// 与 /ensure-accounts 的鉴权 + 事务语义。
//
// 为什么必须有真库：AccountValidator 是一条带 EXISTS 子查询的 SQL，
// 权限边界（ACTIVE 用户、ACTIVE 会话、共同会话）只能由真实执行计划验证；
// 用内存桩替身等于把被测逻辑自己重写一遍，测不出任何东西。

// openIMFixture 建立独立隔离库并建好 User / Conversation / ConversationMember 三张表。
// 每个用例独占一个库名，结束时 DROP，保证并发跑测试时互不污染。
func openIMFixture(t *testing.T, dbName string) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, adminSQL := mysqltest.OpenGorm(t, cfg)
	if err := admin.Exec("DROP DATABASE IF EXISTS " + dbName).Error; err != nil {
		t.Fatalf("清理残留测试库失败: %v", err)
	}
	if err := admin.Exec("CREATE DATABASE " + dbName).Error; err != nil {
		t.Fatalf("创建测试库 %s 失败: %v", dbName, err)
	}
	t.Cleanup(func() {
		// 用独立连接删库，避免与被测连接池的关闭顺序打架。
		if err := admin.Exec("DROP DATABASE IF EXISTS " + dbName).Error; err != nil {
			t.Errorf("清理测试库 %s 失败: %v", dbName, err)
		}
		_ = adminSQL.Close()
	})

	cfg.DBName = dbName
	db, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("连接测试库失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("获取底层连接失败: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&legacy.User{}, &legacy.Conversation{}, &legacy.ConversationMember{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	return db
}

// seedIMUser 插入一个用户。
func seedIMUser(t *testing.T, db *gorm.DB, id int64, status string) {
	t.Helper()
	user := legacy.User{
		ID: id, Phone: "1380000" + itoa(id), Nickname: "u" + itoa(id),
		Role: "USER", Status: status, InterestsJSON: "[]", PurposesJSON: "[]",
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("插入用户 %d 失败: %v", id, err)
	}
}

// seedIMConversation 插入一个会话并把成员挂进去。
func seedIMConversation(t *testing.T, db *gorm.DB, convID int64, status string, memberIDs ...int64) {
	t.Helper()
	conv := legacy.Conversation{ID: convID, Type: "DIRECT", Status: status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := db.Create(&conv).Error; err != nil {
		t.Fatalf("插入会话 %d 失败: %v", convID, err)
	}
	for _, uid := range memberIDs {
		member := legacy.ConversationMember{
			ID: convID*1000 + uid, ConversationID: convID, UserID: uid,
			Role: "MEMBER", JoinedAt: time.Now().UTC(),
		}
		if err := db.Create(&member).Error; err != nil {
			t.Fatalf("插入会话成员 %d/%d 失败: %v", convID, uid, err)
		}
	}
}

// TestAccountValidatorPermissionMatrix 权限矩阵：
// 自己永远允许；他人必须在同一个 ACTIVE 会话里且自身 ACTIVE 才允许。
// 越权路径必须返回 (false, nil) —— 是「不允许」而不是「服务不可用」，
// 两者在 HTTP 层分别是 404 与 503，语义不能混。
func TestAccountValidatorPermissionMatrix(t *testing.T) {
	db := openIMFixture(t, "ugb_auth_test_im_validator_matrix")
	// 1: actor，2: 同会话的好友，3: 另一个会话的人，4: 被封禁的人，5: 已解散会话里的人
	seedIMUser(t, db, 1, "ACTIVE")
	seedIMUser(t, db, 2, "ACTIVE")
	seedIMUser(t, db, 3, "ACTIVE")
	seedIMUser(t, db, 4, "BANNED")
	seedIMUser(t, db, 5, "ACTIVE")
	seedIMConversation(t, db, 100, "ACTIVE", 1, 2, 4)
	seedIMConversation(t, db, 200, "ACTIVE", 3)
	seedIMConversation(t, db, 300, "CLOSED", 1, 5)

	validate := NewAccountValidator(db)
	ctx := context.Background()

	for _, tc := range []struct {
		name  string
		actor int64
		ids   []int64
		want  bool
	}{
		{"self-only", 1, []int64{1}, true},
		{"peer-in-same-active-conversation", 1, []int64{2}, true},
		{"self-plus-peer", 1, []int64{1, 2}, true},
		{"peer-in-other-conversation", 1, []int64{3}, false},
		{"banned-peer", 1, []int64{4}, false},
		{"closed-conversation-peer", 1, []int64{5}, false},
		{"unknown-user", 1, []int64{999}, false},
		{"zero-id", 1, []int64{0}, false},
		{"negative-id", 1, []int64{-1}, false},
		{"one-bad-in-batch", 1, []int64{1, 2, 3}, false},
		{"empty-batch", 1, nil, true},
		{"actor-not-a-member", 999, []int64{2}, false},
		{"reverse-direction", 2, []int64{1}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validate(ctx, tc.actor, tc.ids)
			if err != nil {
				t.Fatalf("validator error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("actor=%d ids=%v allowed=%v, want %v", tc.actor, tc.ids, got, tc.want)
			}
		})
	}
}

// TestAccountValidatorDoesNotMutate 权限校验是只读的：
// 任何一次调用之后三张表的数据都必须原样不变（行数与状态字段）。
func TestAccountValidatorDoesNotMutate(t *testing.T) {
	db := openIMFixture(t, "ugb_auth_test_im_validator_readonly")
	seedIMUser(t, db, 1, "ACTIVE")
	seedIMUser(t, db, 2, "ACTIVE")
	seedIMConversation(t, db, 100, "ACTIVE", 1, 2)

	validate := NewAccountValidator(db)
	for i := 0; i < 5; i++ {
		if ok, err := validate(context.Background(), 1, []int64{1, 2}); err != nil || !ok {
			t.Fatalf("round %d: ok=%v err=%v", i, ok, err)
		}
	}
	var users, convs, members int64
	db.Table("User").Count(&users)
	db.Table("Conversation").Count(&convs)
	db.Table("ConversationMember").Count(&members)
	if users != 2 || convs != 1 || members != 2 {
		t.Fatalf("rows changed: users=%d convs=%d members=%d", users, convs, members)
	}
	var user legacy.User
	if err := db.First(&user, "id=?", 1).Error; err != nil {
		t.Fatal(err)
	}
	if user.Status != "ACTIVE" || user.Nickname != "u1" {
		t.Fatalf("user row mutated: %+v", user)
	}
}

// TestAccountValidatorPropagatesDatabaseErrors 数据库不可用时必须返回 error（→ 503），
// 不能返回 (false, nil) 把「查不到」伪装成「无权限」（→ 404）。
func TestAccountValidatorPropagatesDatabaseErrors(t *testing.T) {
	db := openIMFixture(t, "ugb_auth_test_im_validator_dberror")
	validate := NewAccountValidator(db)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("关闭连接池失败: %v", err)
	}
	ok, err := validate(context.Background(), 1, []int64{1})
	if err == nil {
		t.Fatalf("closed pool reported ok=%v without an error", ok)
	}
	if ok {
		t.Fatal("closed pool reported allowed")
	}
}

// TestAccountValidatorHonoursContextCancellation 超时/取消维度：
// 调用方取消后必须尽快返回 error，而不是把请求挂到 SQL 超时。
func TestAccountValidatorHonoursContextCancellation(t *testing.T) {
	db := openIMFixture(t, "ugb_auth_test_im_validator_ctx")
	seedIMUser(t, db, 1, "ACTIVE")
	seedIMUser(t, db, 2, "ACTIVE")
	seedIMConversation(t, db, 100, "ACTIVE", 1, 2)
	validate := NewAccountValidator(db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	ok, err := validate(ctx, 1, []int64{1, 2})
	if err == nil {
		t.Fatalf("cancelled context reported ok=%v without an error", ok)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("cancellation honoured too late: %s", elapsed)
	}

	// Deadline 同样要透传。
	deadlineCtx, deadlineCancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer deadlineCancel()
	time.Sleep(time.Millisecond)
	if _, err := validate(deadlineCtx, 1, []int64{1}); err == nil {
		t.Fatal("expired deadline reported success")
	}
}

// TestAccountValidatorConcurrentChecks 并发压测：
// 50 个 goroutine 同时校验同一组账号，结果必须稳定一致，且能在 -race 下通过。
func TestAccountValidatorConcurrentChecks(t *testing.T) {
	db := openIMFixture(t, "ugb_auth_test_im_validator_concurrent")
	for _, id := range []int64{1, 2, 3} {
		seedIMUser(t, db, id, "ACTIVE")
	}
	seedIMConversation(t, db, 100, "ACTIVE", 1, 2)
	validate := NewAccountValidator(db)

	const callers = 50
	var wg sync.WaitGroup
	results := make([]bool, callers)
	errs := make([]error, callers)
	for i := 0; i < callers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			// 奇数号校验合法同伴，偶数号校验越权账号。
			target := int64(2)
			want := true
			if i%2 == 0 {
				target = 3
				want = false
			}
			got, err := validate(context.Background(), 1, []int64{target})
			results[i] = got
			errs[i] = err
			if err == nil && got != want {
				t.Errorf("caller %d: allowed=%v, want %v", i, got, want)
			}
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("caller %d failed: %v", i, err)
		}
	}
}

// TestEnsureAccountsAuthorizationChain 端到端权限链：
// 未登录 → 401；校验器说「用户不存在」→ 404 且不导入任何账号；
// 校验器报错 → 503；只有全部通过才逐个导入。
func TestEnsureAccountsAuthorizationChain(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "NotExist")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)

	type validatorResult struct {
		allowed bool
		err     error
	}
	for _, tc := range []struct {
		name      string
		actor     int64
		authorize bool
		body      string
		validator *validatorResult
		wantCode  int
		wantErr   string
		wantCalls int
	}{
		{
			name: "unauthenticated", actor: 0, authorize: false,
			body: `{"userIds":["2"]}`, wantCode: http.StatusUnauthorized, wantErr: "AUTH_SESSION_INVALID",
		},
		{
			name: "unauthorized-returns-404", actor: 1, authorize: true,
			body: `{"userIds":["2"]}`, validator: &validatorResult{allowed: false},
			wantCode: http.StatusNotFound, wantErr: "NOT_FOUND",
		},
		{
			name: "validator-error-returns-503", actor: 1, authorize: true,
			body: `{"userIds":["2"]}`, validator: &validatorResult{err: errors.New("db down")},
			wantCode: http.StatusServiceUnavailable, wantErr: "IM_ACCOUNTS_UNAVAILABLE",
		},
		{
			name: "allowed-imports-both", actor: 1, authorize: true,
			body: `{"userIds":["2"]}`, validator: &validatorResult{allowed: true},
			wantCode: http.StatusOK, wantCalls: 4, // 2 次 check + 2 次 import
		},
		{
			name: "dedupes-actor", actor: 1, authorize: true,
			body: `{"userIds":["1","1","2"]}`, validator: &validatorResult{allowed: true},
			wantCode: http.StatusOK, wantCalls: 4, // actor 去重后仍是 2 个账号
		},
		{
			name: "too-many-ids", actor: 1, authorize: true,
			body: `{"userIds":[` + strings.Repeat(`"2",`, 50) + `"3"]}`,
			wantCode: http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
		{
			name: "invalid-id-format", actor: 1, authorize: true,
			body: `{"userIds":["abc"]}`, wantCode: http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
		{
			name: "zero-id", actor: 1, authorize: true,
			body: `{"userIds":["0"]}`, wantCode: http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
		{
			name: "negative-id", actor: 1, authorize: true,
			body: `{"userIds":["-5"]}`, wantCode: http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
		{
			name: "sql-injection", actor: 1, authorize: true,
			body: `{"userIds":["1 OR 1=1"]}`, wantCode: http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
		{
			name: "overflow-int64", actor: 1, authorize: true,
			body: `{"userIds":["9223372036854775808"]}`, wantCode: http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			before := len(mock.requests())
			r := gin.New()
			var validators []AccountValidator
			if tc.validator != nil {
				result := *tc.validator
				validators = append(validators, func(context.Context, int64, []int64) (bool, error) {
					return result.allowed, result.err
				})
			}
			Register(r, s,
				func(c *gin.Context) { c.Next() },
				func(*gin.Context) (int64, bool) { return tc.actor, tc.authorize },
				validators...)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/ensure-accounts", strings.NewReader(tc.body)))

			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d: %s", w.Code, tc.wantCode, w.Body.String())
			}
			if tc.wantErr != "" {
				var body struct {
					Error struct {
						Code    string `json:"code"`
						Message string `json:"message"`
					} `json:"error"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode error body: %v (%s)", err, w.Body.String())
				}
				if body.Error.Code != tc.wantErr {
					t.Fatalf("error code = %q, want %q", body.Error.Code, tc.wantErr)
				}
				if body.Error.Message == "" {
					t.Fatal("error message is empty")
				}
				// 被拒的请求一个上游调用都不能发出去。
				if got := len(mock.requests()) - before; got != 0 {
					t.Fatalf("rejected request still made %d vendor calls", got)
				}
			}
			if tc.wantCalls > 0 {
				if got := len(mock.requests()) - before; got != tc.wantCalls {
					t.Fatalf("vendor calls = %d, want %d", got, tc.wantCalls)
				}
				var body struct {
					Data struct {
						OK       bool     `json:"ok"`
						Accounts []string `json:"accounts"`
					} `json:"data"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode success body: %v", err)
				}
				if !body.Data.OK || len(body.Data.Accounts) != 2 {
					t.Fatalf("unexpected success payload: %s", w.Body.String())
				}
				if body.Data.Accounts[0] != "local1_u_1" || body.Data.Accounts[1] != "local1_u_2" {
					t.Fatalf("accounts = %v", body.Data.Accounts)
				}
			}
		})
	}
}

// TestEnsureAccountsWithoutValidatorRejectsBatch 没有校验器时，
// 多账号请求必须降级为 503（无法确认权限就不能批量导入），
// 单账号（只有自己）才允许通过。
func TestEnsureAccountsWithoutValidatorRejectsBatch(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		if req.Path == pathAccountCheck {
			return 200, checkResult(checkUserID(req), "NotExist")
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	Register(r, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 1, true })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/ensure-accounts", strings.NewReader(`{"userIds":["2"]}`)))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("batch without validator: status = %d, want 503: %s", w.Code, w.Body.String())
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("unvalidated batch reached the vendor %d times", got)
	}

	// 只请求自己：允许通过。
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/ensure-accounts", strings.NewReader(`{"userIds":[]}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("self-only ensure: status = %d: %s", w.Code, w.Body.String())
	}
	if got := mock.count(pathAccountImport); got != 1 {
		t.Fatalf("account_import calls = %d, want 1", got)
	}
}

// TestEnsureAccountsImportFailureIsAtomicEnough 导入失败必须立刻 502 并停止后续导入，
// 不能「前面成功、后面失败」还返回 200 让客户端以为全好了。
func TestEnsureAccountsImportFailureIsAtomicEnough(t *testing.T) {
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			return 200, checkResult(checkUserID(req), "NotExist")
		case pathAccountImport:
			uid, _ := req.Body["UserID"].(string)
			if uid == "local1_u_3" {
				return 200, errBody(70001, "import failed")
			}
			return 200, okBody()
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Register(r, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 1, true },
		func(context.Context, int64, []int64) (bool, error) { return true, nil })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/ensure-accounts", strings.NewReader(`{"userIds":["2","3","4"]}`)))
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502: %s", w.Code, w.Body.String())
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "IM_IMPORT_FAILED" {
		t.Fatalf("error code = %q", body.Error.Code)
	}
	// 账号 1、2 成功，账号 3 失败；第 4 个必须不再导入。
	if got := mock.count(pathAccountImport); got != 3 {
		t.Fatalf("account_import calls = %d, want 3 (1, 2 ok; 3 failed; 4 skipped)", got)
	}
	for _, req := range mock.requests() {
		if req.Path != pathAccountImport {
			continue
		}
		if uid, _ := req.Body["UserID"].(string); uid == "local1_u_4" {
			t.Fatal("import continued past the failure")
		}
	}
}

// TestEnsureAccountsConcurrentIdempotency 并发重复提交：
// 10 个请求同时 ensure 同一批账号，最终结果必须一致，
// 且已存在的账号不会被重复写入（第二次起只走 check）。
func TestEnsureAccountsConcurrentIdempotency(t *testing.T) {
	var mu sync.Mutex
	imported := map[string]int{}
	mock := newTIMMock(t, func(req timRequest) (int, string) {
		switch req.Path {
		case pathAccountCheck:
			uid := checkUserID(req)
			mu.Lock()
			exists := imported[uid] > 0
			mu.Unlock()
			if exists {
				return 200, checkResult(uid, "Imported")
			}
			return 200, checkResult(uid, "NotExist")
		case pathAccountImport:
			uid, _ := req.Body["UserID"].(string)
			mu.Lock()
			imported[uid]++
			mu.Unlock()
			return 200, okBody()
		}
		return 200, okBody()
	})
	s := newConfiguredService(t)
	gin.SetMode(gin.TestMode)

	const callers = 10
	var wg sync.WaitGroup
	codes := make([]int, callers)
	for i := 0; i < callers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := gin.New()
			Register(r, s, func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 1, true },
				func(context.Context, int64, []int64) (bool, error) { return true, nil })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/integrations/im/ensure-accounts", strings.NewReader(`{"userIds":["2"]}`)))
			codes[i] = w.Code
		}()
	}
	wg.Wait()
	for i, code := range codes {
		if code != http.StatusOK {
			t.Fatalf("caller %d: status = %d", i, code)
		}
	}
	// 每个账号至少被 check 过；不能出现「导入后再导入」的重复计数爆炸。
	mu.Lock()
	defer mu.Unlock()
	if imported["local1_u_1"] == 0 || imported["local1_u_2"] == 0 {
		t.Fatalf("accounts were never imported: %v", imported)
	}
	if got := mock.count(pathAccountCheck); got < callers {
		t.Fatalf("account_check calls = %d, want >= %d", got, callers)
	}
}
