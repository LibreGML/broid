package office

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 本文件覆盖 /api/ugb/office 的 HTTP 入口：
// 错误码与提示文案、请求来源 IP 的解析（XFF / X-Real-IP / 回退）、
// 公开接口不得泄漏底层错误，以及成功/重复两种结果在响应体里的区分。
//
// 关于「权限不足」：office 的三个接口都是公开端点（官网无需登录），
// 因此权限维度体现为——不泄漏数据库错误细节、不返回他人提交的内容、
// 非法输入在进库前就被拒。对应的断言写在各用例里。

type officeErrEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type officeDataEnvelope struct {
	Data struct {
		ID        uint64 `json:"id"`
		Duplicate bool   `json:"duplicate"`
		Clicks    int64  `json:"clicks"`
		Counted   bool   `json:"counted"`
	} `json:"data"`
}

func newOfficeRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, New(db))
	return router
}

func postJSON(t *testing.T, router *gin.Engine, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestHTTPContactValidationEnvelope(t *testing.T) {
	// 非法输入必须在进库前被拒，并给出可读的 400 INVALID_REQUEST。
	// db 故意传 nil：任何走到数据库的路径都会 panic，从而证明校验在前。
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, New(nil))

	cases := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{name: "非法JSON", body: "{", wantMsg: "参数错误"},
		{name: "空body", body: "", wantMsg: "参数错误"},
		{name: "类型错误", body: `{"name":123,"email":"a@b.com","message":"x"}`, wantMsg: "参数错误"},
		{name: "数组body", body: "[]", wantMsg: "参数错误"},
		{name: "称呼为空", body: `{"name":"","email":"a@b.com","message":"x"}`, wantMsg: "联系表单内容不合法: 称呼需为 1-64 个字"},
		{name: "邮箱非法", body: `{"name":"张三","email":"bad","message":"x"}`, wantMsg: "联系表单内容不合法: 邮箱格式不正确"},
		{name: "留言为空", body: `{"name":"张三","email":"a@b.com","message":""}`, wantMsg: "联系表单内容不合法: 留言需为 1-2000 个字"},
		{name: "留言超2000字", body: `{"name":"张三","email":"a@b.com","message":"` + strings.Repeat("长", 2001) + `"}`, wantMsg: "联系表单内容不合法: 留言需为 1-2000 个字"},
		{name: "主题超190字", body: `{"name":"张三","email":"a@b.com","subject":"` + strings.Repeat("主", 191) + `","message":"x"}`, wantMsg: "联系表单内容不合法: 主题不能超过 190 个字"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := postJSON(t, router, "/api/ugb/office/contact", tc.body, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			var env officeErrEnvelope
			if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
				t.Fatalf("响应不是错误信封: %s", w.Body.String())
			}
			if env.Error.Code != "INVALID_REQUEST" {
				t.Fatalf("code=%q", env.Error.Code)
			}
			if env.Error.Message != tc.wantMsg {
				t.Fatalf("message=%q 期望 %q", env.Error.Message, tc.wantMsg)
			}
		})
	}
}

func TestHTTPContactUnknownFieldIgnored(t *testing.T) {
	// 现状记录：office 的 contact 用 gin 的 ShouldBindJSON（不是 cs 用的 securejson），
	// 因此未知字段被静默忽略、重复键不报错。这不构成越权（body 结构体只取四个字段），
	// 但与 cs 的「重复键/未知字段一律 400」策略不一致，锁定现状以便后续统一。
	db := openOfficeFixture(t, "unknown")
	router := newOfficeRouter(t, db)

	body := `{"name":"张三","email":"a@b.com","message":"你好","isAdmin":true,"clientIp":"1.1.1.1"}`
	w := postJSON(t, router, "/api/ugb/office/contact", body, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var stored Contact
	if err := db.First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	// body 里的 clientIp 不得影响入库 IP：httptest 的 RemoteAddr 是 192.0.2.1，
	// 既不是空也不是 body 里的 1.1.1.1，证明 IP 只认请求来源。
	if stored.ClientIP == "1.1.1.1" {
		t.Fatalf("body 字段污染了 client_ip: %q", stored.ClientIP)
	}
	if stored.ClientIP != "192.0.2.1" {
		t.Fatalf("client_ip=%q 期望回退到连接地址 192.0.2.1", stored.ClientIP)
	}
	if stored.Name != "张三" || stored.Message != "你好" {
		t.Fatalf("stored=%+v", stored)
	}
}

func TestHTTPContactLargeBodyHasNoSizeCap(t *testing.T) {
	// 现状记录（风险点）：office 的 contact 用 gin 的 ShouldBindJSON，没有
	// http.MaxBytesReader 之类的 body 上限，1MB 的请求体会被完整读入再交给
	// normalizeContactInput 拒绝。cs 的 send 走 securejson（64KB 上限）不会这样。
	// 公开端点因此依赖网关/中间件的 body 限制；这里锁定现状，便于后续加限流时
	// 有对照用例。
	db := openOfficeFixture(t, "bigbody")
	router := newOfficeRouter(t, db)

	huge := strings.Repeat("a", 1<<20) // 1 MiB
	body := `{"name":"张三","email":"a@b.com","message":"` + huge + `"}`
	w := postJSON(t, router, "/api/ugb/office/contact", body, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d 期望 400（正文超 2000 字）", w.Code)
	}
	var env officeErrEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(env.Error.Message, "留言需为 1-2000 个字") {
		t.Fatalf("message=%q", env.Error.Message)
	}
	// 关键断言：大 body 没有被落库。
	if got := countRows(t, db, "ugb_office_contact"); got != 0 {
		t.Fatalf("超长正文仍落库 %d 行", got)
	}
}

func TestHTTPContactSuccessAndDuplicate(t *testing.T) {
	// 成功与重复必须能从响应体区分：前端据此分别提示「已提交」和「请勿重复提交」。
	db := openOfficeFixture(t, "handler")
	router := newOfficeRouter(t, db)
	body := `{"name":"张三","email":"a@b.com","subject":"合作","message":"你好"}`

	w := postJSON(t, router, "/api/ugb/office/contact", body, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var first officeDataEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &first); err != nil {
		t.Fatalf("响应解析失败: %s", w.Body.String())
	}
	if first.Data.ID == 0 || first.Data.Duplicate {
		t.Fatalf("首次提交=%+v", first.Data)
	}

	w = postJSON(t, router, "/api/ugb/office/contact", body, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	var second officeDataEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &second); err != nil {
		t.Fatalf("响应解析失败: %s", w.Body.String())
	}
	if !second.Data.Duplicate || second.Data.ID != first.Data.ID {
		t.Fatalf("重复提交=%+v 期望 duplicate id=%d", second.Data, first.Data.ID)
	}
	if got := countRows(t, db, "ugb_office_contact"); got != 1 {
		t.Fatalf("行数=%d 期望 1", got)
	}
}

func TestHTTPContactClientIPFromHeaders(t *testing.T) {
	// 来源 IP 决定去重粒度：XFF 取第一段（最靠近客户端），X-Real-IP 次之，
	// 都没有才用连接地址。取错会让所有用户共用一个指纹，把真实提交判成重复。
	db := openOfficeFixture(t, "ipheader")
	router := newOfficeRouter(t, db)

	cases := []struct {
		name    string
		headers map[string]string
		wantIP  string
	}{
		{name: "XFF单值", headers: map[string]string{"X-Forwarded-For": "203.0.113.5"}, wantIP: "203.0.113.5"},
		{name: "XFF多值取第一个", headers: map[string]string{"X-Forwarded-For": "203.0.113.6, 10.0.0.1, 10.0.0.2"}, wantIP: "203.0.113.6"},
		{name: "XFF带空格", headers: map[string]string{"X-Forwarded-For": "  203.0.113.7  "}, wantIP: "203.0.113.7"},
		{name: "XRealIP", headers: map[string]string{"X-Real-IP": "203.0.113.8"}, wantIP: "203.0.113.8"},
		{name: "XFF优先于XRealIP", headers: map[string]string{"X-Forwarded-For": "203.0.113.9", "X-Real-IP": "203.0.113.99"}, wantIP: "203.0.113.9"},
	}

	for idx, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"name":"张三","email":"a@b.com","message":"不同内容 %d"}`, idx)
			w := postJSON(t, router, "/api/ugb/office/contact", body, tc.headers)
			if w.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			var env officeDataEnvelope
			if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			var stored Contact
			if err := db.First(&stored, env.Data.ID).Error; err != nil {
				t.Fatal(err)
			}
			if stored.ClientIP != tc.wantIP {
				t.Fatalf("client_ip=%q 期望 %q", stored.ClientIP, tc.wantIP)
			}
		})
	}
}

func TestHTTPInternalErrorDoesNotLeak(t *testing.T) {
	// 公开接口的存储故障必须翻成 500 INTERNAL_ERROR，且响应体不得出现
	// SQL 语句、表名或驱动错误原文——这是公开端点最基本的信息隔离。
	t.Run("contact", func(t *testing.T) {
		router := newOfficeRouter(t, brokenDB(t))
		w := postJSON(t, router, "/api/ugb/office/contact",
			`{"name":"张三","email":"a@b.com","message":"你好"}`, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var env officeErrEnvelope
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.Error.Code != "INTERNAL_ERROR" || env.Error.Message != "服务器内部错误" {
			t.Fatalf("code=%q message=%q", env.Error.Code, env.Error.Message)
		}
		body := w.Body.String()
		for _, leak := range []string{"ugb_office_contact", "SELECT", "INSERT", "sql", "mysql"} {
			if strings.Contains(body, leak) {
				t.Fatalf("泄漏内部细节 %q: %s", leak, body)
			}
		}
	})
	t.Run("stats", func(t *testing.T) {
		router := newOfficeRouter(t, brokenDB(t))
		req := httptest.NewRequest(http.MethodGet, "/api/ugb/office/download-stats", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "ugb_office_counter") {
			t.Fatalf("泄漏表名: %s", w.Body.String())
		}
	})
	t.Run("click", func(t *testing.T) {
		router := newOfficeRouter(t, brokenDB(t))
		w := postJSON(t, router, "/api/ugb/office/download-click", "", map[string]string{"X-Real-IP": "203.0.113.60"})
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})
}

func TestHTTPDownloadStatsAndClick(t *testing.T) {
	// 下载统计的公开读写：空表返回 0；点击一次后为 1；同一 IP 再点仍为 1。
	db := openOfficeFixture(t, "dlhttp")
	router := newOfficeRouter(t, db)

	req := httptest.NewRequest(http.MethodGet, "/api/ugb/office/download-stats", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var env officeDataEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Clicks != 0 {
		t.Fatalf("空表 clicks=%d", env.Data.Clicks)
	}

	headers := map[string]string{"X-Real-IP": "203.0.113.61"}
	w = postJSON(t, router, "/api/ugb/office/download-click", "", headers)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var click officeDataEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &click); err != nil {
		t.Fatal(err)
	}
	if !click.Data.Counted || click.Data.Clicks != 1 {
		t.Fatalf("首次点击=%+v", click.Data)
	}

	w = postJSON(t, router, "/api/ugb/office/download-click", "", headers)
	var again officeDataEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if again.Data.Counted || again.Data.Clicks != 1 {
		t.Fatalf("重复点击=%+v", again.Data)
	}
}

func TestHTTPDownloadClickInvalidIPStillServes(t *testing.T) {
	// 拿不到合法 IP 时不能报错（否则代理后面的用户全部 500），
	// 而是返回当前计数并标记 counted=false。
	db := openOfficeFixture(t, "badip")
	router := newOfficeRouter(t, db)
	if _, err := New(db).RecordUniqueIPClick(t.Context(), "203.0.113.62"); err != nil {
		t.Fatal(err)
	}

	w := postJSON(t, router, "/api/ugb/office/download-click", "", map[string]string{"X-Real-IP": "not-an-ip"})
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var env officeDataEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Counted || env.Data.Clicks != 1 {
		t.Fatalf("out=%+v", env.Data)
	}
}

// brokenDB 返回一个「库存在但没有表」的句柄：任何查询都会报 1146，
// 用于验证 handler 的错误隔离。刻意不连不存在的库——那种情况下 gorm.Open
// 会返回半初始化的句柄，调用时直接 panic，测不到错误映射。
func brokenDB(t *testing.T) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatalf("隔离连接失败: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	name := fmt.Sprintf("ugb_auth_test_office_broken_%d", time.Now().UnixNano()%1_000_000)
	if _, err := admin.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatalf("建隔离库失败: %v", err)
	}
	t.Cleanup(func() { _, _ = admin.Exec("DROP DATABASE `" + name + "`") })

	cfg.DBName = name
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("打开空库失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("取底层连接失败: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}
