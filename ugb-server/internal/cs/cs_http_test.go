package cs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 本文件覆盖 HTTP 入口：身份解析（游客/登录/Bearer 失效）、请求体安全解码、
// limit 边界、错误码与提示文案原文。Service 逻辑由 cs_service_test.go 覆盖，
// 这里只关心「handler 是否把错误翻成正确的状态码与信封」。

// testIdentity 模拟 auth.OptionalAuth 的结果：带 X-Test-User 视为已登录，
// 带 Authorization 但无 X-Test-User 视为「令牌无效」。
func testIdentity() gin.HandlerFunc {
	return func(c *gin.Context) {
		if raw := c.GetHeader("X-Test-User"); raw != "" {
			id, _ := strconv.ParseInt(raw, 10, 64)
			c.Set("auth.identity", auth.Identity{ID: id})
		}
		c.Next()
	}
}

func newCSRouter(svc *Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, svc, testIdentity())
	return router
}

type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type messageEnvelope struct {
	Data struct {
		Items  []MessageItem `json:"items"`
		Online bool          `json:"online"`
		Notice string        `json:"notice"`
	} `json:"data"`
}

func doJSON(t *testing.T, router *gin.Engine, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func decodeError(t *testing.T, w *httptest.ResponseRecorder) errorEnvelope {
	t.Helper()
	var env errorEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("响应不是错误信封: %s", w.Body.String())
	}
	return env
}

func TestHTTPResolveIdentity(t *testing.T) {
	// 身份解析是权限边界：非法游客标识必须在进业务前 400；
	// 带了 Bearer 却没解析出身份（令牌过期/被踢）必须 401 而不是当成游客，
	// 否则过期令牌会静默降级成游客会话。
	store := &fakeStore{}
	router := newCSRouter(NewService(store, nil))
	guest := validGuest(t)

	cases := []struct {
		name       string
		path       string
		headers    map[string]string
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "query游客标识非法",
			path:       "/api/ugb/cs/messages?guestId=" + strings.Repeat("x", 40),
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_FAILED",
			wantMsg:    "访客标识不合法",
		},
		{
			name:       "query游客标识过短",
			path:       "/api/ugb/cs/messages?guestId=g_abc",
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_FAILED",
			wantMsg:    "访客标识不合法",
		},
		{
			name:       "header游客标识非法",
			path:       "/api/ugb/cs/messages",
			headers:    map[string]string{"X-Ugb-Guest-Id": "g_1"},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_FAILED",
			wantMsg:    "访客标识不合法",
		},
		{
			name:       "Bearer失效",
			path:       "/api/ugb/cs/messages",
			headers:    map[string]string{"Authorization": "Bearer expired-token"},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "UNAUTHORIZED",
			wantMsg:    "登录已失效，请重新登录",
		},
		{
			name:       "Bearer格式错误只算匿名",
			path:       "/api/ugb/cs/messages",
			headers:    map[string]string{"Authorization": "Bearer"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "匿名无游客标识返回空列表",
			path:       "/api/ugb/cs/messages",
			wantStatus: http.StatusOK,
		},
		{
			name:       "登录用户正常",
			path:       "/api/ugb/cs/messages",
			headers:    map[string]string{"X-Test-User": "1001"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "游客正常",
			path:       "/api/ugb/cs/messages?guestId=" + guest,
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doJSON(t, router, http.MethodGet, tc.path, "", tc.headers)
			if w.Code != tc.wantStatus {
				t.Fatalf("status=%d 期望 %d body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			if tc.wantCode == "" {
				var env messageEnvelope
				if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
					t.Fatalf("成功响应不是 data 信封: %s", w.Body.String())
				}
				if env.Data.Notice == "" {
					t.Fatal("成功响应缺少 notice 文案")
				}
				return
			}
			env := decodeError(t, w)
			if env.Error.Code != tc.wantCode || env.Error.Message != tc.wantMsg {
				t.Fatalf("code=%q message=%q 期望 %q/%q", env.Error.Code, env.Error.Message, tc.wantCode, tc.wantMsg)
			}
		})
	}
}

func TestHTTPListLimitBoundary(t *testing.T) {
	// limit 是客户端可控参数：0/-1/101/非数字都必须退回默认 80，
	// 只有 1..100 生效。否则 0 会被当成「不限」，一次拉全表。
	cases := []struct {
		query string
		want  int
	}{
		{"", listLimit},
		{"?limit=0", listLimit},
		{"?limit=-1", listLimit},
		{"?limit=101", listLimit},
		{"?limit=abc", listLimit},
		{"?limit=1", 1},
		{"?limit=100", 100},
		{"?limit=80", 80},
	}
	guest := validGuest(t)
	for _, tc := range cases {
		t.Run("limit"+tc.query, func(t *testing.T) {
			store := &fakeStore{}
			router := newCSRouter(NewService(store, nil))
			path := "/api/ugb/cs/messages"
			if tc.query == "" {
				path += "?guestId=" + guest
			} else {
				path += tc.query + "&guestId=" + guest
			}
			w := doJSON(t, router, http.MethodGet, path, "", nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if store.listLimit != tc.want {
				t.Fatalf("透传 limit=%d 期望 %d", store.listLimit, tc.want)
			}
		})
	}
}

func TestHTTPListAfterIdReturnsOnlyNewerMessages(t *testing.T) {
	guest := validGuest(t)
	store := &fakeStore{}
	for _, content := range []string{"first", "second", "agent reply"} {
		row := &ugb.CsMessage{GuestID: &guest, Role: "agent", Content: content, CreatedAt: time.Now()}
		if err := store.Insert(context.Background(), row); err != nil {
			t.Fatal(err)
		}
	}
	router := newCSRouter(NewService(store, nil))
	w := doJSON(t, router, http.MethodGet, "/api/ugb/cs/messages?guestId="+guest+"&afterId=1&limit=10", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var env messageEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data.Items) != 2 || env.Data.Items[0].Content != "second" || env.Data.Items[1].Content != "agent reply" {
		t.Fatalf("afterId returned wrong messages: %+v", env.Data.Items)
	}

	w = doJSON(t, router, http.MethodGet, "/api/ugb/cs/messages?guestId="+guest+"&afterId=invalid", "", nil)
	if w.Code != http.StatusBadRequest || decodeError(t, w).Error.Code != "INVALID_CURSOR" {
		t.Fatalf("invalid cursor status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestHTTPSendBodySafety(t *testing.T) {
	// 请求体走 securejson：重复键、未知字段、超 64KB 都必须在绑定阶段拒绝，
	// 不能进入业务层。这挡的是参数走私（同一 JSON 两种解释）。
	guest := validGuest(t)
	bigBody := `{"guestId":"` + guest + `","content":"` + strings.Repeat("a", 70*1024) + `"}`
	cases := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{name: "非法JSON", body: "{", wantMsg: "请求参数不合法"},
		{name: "空body", body: "", wantMsg: "请求参数不合法"},
		{name: "重复键", body: `{"guestId":"` + guest + `","content":"a","content":"b"}`, wantMsg: "请求参数不合法"},
		{name: "未知字段", body: `{"guestId":"` + guest + `","content":"a","admin":true}`, wantMsg: "请求参数不合法"},
		{name: "类型错误", body: `{"guestId":"` + guest + `","content":123}`, wantMsg: "请求参数不合法"},
		{name: "超过64KB", body: bigBody, wantMsg: "请求参数不合法"},
		{name: "空内容", body: `{"guestId":"` + guest + `","content":"   "}`, wantMsg: "请输入内容"},
		{name: "超长内容", body: `{"guestId":"` + guest + `","content":"` + strings.Repeat("长", maxLen+1) + `"}`, wantMsg: "消息过长，请精简后重试"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			router := newCSRouter(NewService(store, nil))
			w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages", tc.body, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d 期望 400 body=%s", w.Code, w.Body.String())
			}
			env := decodeError(t, w)
			if env.Error.Code != "VALIDATION_FAILED" || env.Error.Message != tc.wantMsg {
				t.Fatalf("code=%q message=%q 期望 VALIDATION_FAILED/%q", env.Error.Code, env.Error.Message, tc.wantMsg)
			}
			if len(store.snapshot()) != 0 {
				t.Fatal("被拒请求仍落库")
			}
		})
	}
}

func TestHTTPSendSuccessAndIdentityFallback(t *testing.T) {
	// body 里的 guestId 是匿名用户的兜底来源（query/header 都没有时）。
	// 成功响应必须同时给出 userMessage/agentMessage 与 online 标志。
	guest := validGuest(t)
	store := &fakeStore{}
	router := newCSRouter(NewService(store, nil))
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages",
		`{"guestId":"`+guest+`","content":"充值未到账"}`, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var env struct {
		Data SendResult `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("响应解析失败: %s", w.Body.String())
	}
	if env.Data.UserMessage.Content != "充值未到账" || env.Data.UserMessage.Category != "recharge" {
		t.Fatalf("userMessage=%+v", env.Data.UserMessage)
	}
	if !strings.HasPrefix(env.Data.AgentMessage.Content, "已收到您的充值反馈") {
		t.Fatalf("agentMessage=%+v", env.Data.AgentMessage)
	}
	rows := store.snapshot()
	if len(rows) != 2 {
		t.Fatalf("落库 %d 行 期望 2", len(rows))
	}
	if rows[0].GuestID == nil || *rows[0].GuestID != guest {
		t.Fatalf("body guestId 未生效: %+v", rows[0].GuestID)
	}
}

func TestHTTPSendWithoutGuestRejected(t *testing.T) {
	// 匿名且没有任何游客标识：必须在 handler 层 400，不能落到 Service 的默认分支。
	store := &fakeStore{}
	router := newCSRouter(NewService(store, nil))
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages", `{"content":"你好"}`, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	env := decodeError(t, w)
	if env.Error.Message != "请提供有效的访客标识" {
		t.Fatalf("message=%q", env.Error.Message)
	}
	if len(store.snapshot()) != 0 {
		t.Fatal("无身份仍落库")
	}
}

func TestHTTPSendSQLInjectionStoredVerbatim(t *testing.T) {
	// SQL 注入尝试在参数化查询下只是普通文本：必须原样落库并回显，
	// 任何被截断/转义/丢弃都说明拼了 SQL。
	guest := validGuest(t)
	store := &fakeStore{}
	router := newCSRouter(NewService(store, nil))
	payload := `'; DROP TABLE ugb_cs_message; -- " OR 1=1 --`
	body, _ := json.Marshal(map[string]string{"guestId": guest, "content": payload})
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages", string(body), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	rows := store.snapshot()
	if len(rows) != 2 {
		t.Fatalf("落库 %d 行", len(rows))
	}
	if rows[0].Content != payload {
		t.Fatalf("注入文本被改写: %q", rows[0].Content)
	}
}

func TestHTTPPersistAgentRules(t *testing.T) {
	// 无前置用户消息时 persistAgent 必须 400 并给出可读文案；
	// 有前置时返回单条 agent 消息。
	guest := validGuest(t)
	t.Run("无前置用户消息", func(t *testing.T) {
		store := &fakeStore{recent: false}
		router := newCSRouter(NewService(store, nil))
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages/agent",
			`{"guestId":"`+guest+`","content":"AI 回复"}`, nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		env := decodeError(t, w)
		if env.Error.Message != "请先发送消息后再同步回复" {
			t.Fatalf("message=%q", env.Error.Message)
		}
	})
	t.Run("正常", func(t *testing.T) {
		store := &fakeStore{recent: true}
		router := newCSRouter(NewService(store, nil))
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages/agent",
			`{"guestId":"`+guest+`","content":"AI 回复"}`, nil)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		rows := store.snapshot()
		if len(rows) != 1 || rows[0].Category != "ai" {
			t.Fatalf("rows=%+v", rows)
		}
	})
	t.Run("Bearer失效", func(t *testing.T) {
		router := newCSRouter(NewService(&fakeStore{}, nil))
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages/agent",
			`{"content":"AI 回复"}`, map[string]string{"Authorization": "Bearer stale"})
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})
}

func TestHTTPInternalErrorEnvelope(t *testing.T) {
	// 存储层故障必须翻成 500 INTERNAL_ERROR，且不泄漏底层 SQL 文本。
	t.Run("list", func(t *testing.T) {
		router := newCSRouter(NewService(&fakeStore{listErr: errBoom}, nil))
		w := doJSON(t, router, http.MethodGet, "/api/ugb/cs/messages?guestId="+validGuest(t), "", nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status=%d", w.Code)
		}
		env := decodeError(t, w)
		if env.Error.Code != "INTERNAL_ERROR" || env.Error.Message != "服务器内部错误" {
			t.Fatalf("code=%q message=%q", env.Error.Code, env.Error.Message)
		}
		if strings.Contains(w.Body.String(), "boom") {
			t.Fatalf("底层错误泄漏: %s", w.Body.String())
		}
	})
	t.Run("send", func(t *testing.T) {
		router := newCSRouter(NewService(&fakeStore{failAt: 1, insertErr: errBoom}, nil))
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/messages",
			`{"guestId":"`+validGuest(t)+`","content":"你好"}`, nil)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		env := decodeError(t, w)
		if env.Error.Code != "INTERNAL_ERROR" {
			t.Fatalf("code=%q", env.Error.Code)
		}
	})
}

var errBoom = errString("boom: connection refused")

type errString string

func (e errString) Error() string { return string(e) }
