package im

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"
)

// 本文件为 internal/im 提供「不真连腾讯云」的上游桩。
//
// 为什么必须这么做：AdminREST 把 https://console.tim.qq.com/v4/<command> 写死在代码里，
// 但 http.Client 未指定 Transport，因此走 http.DefaultTransport。测试用一层
// 只改写目标地址的 RoundTripper 把请求转投到 httptest.Server：
//   - 业务代码零改动（不引入仅测试可见的 base URL 开关，避免为测试污染生产路径）；
//   - 仍然经过真实的 HTTP 客户端栈（超时、响应体读取、JSON 解码全部照常执行），
//     而不是用函数变量替身跳过这些真实分支。
// 由于 http.DefaultTransport 是进程级全局量，本包涉及 mock 的用例一律不使用 t.Parallel()。

// timRequest 是一次被截获的上游请求快照。
type timRequest struct {
	Method string
	Path   string
	Query  url.Values
	Body   map[string]any
	Raw    string
}

// timMock 记录请求并按 respond 脚本返回响应。
type timMock struct {
	mu      sync.Mutex
	reqs    []timRequest
	respond func(timRequest) (status int, body string)
}

// requests 返回请求快照的副本，避免调用方与 handler 竞争同一个底层数组。
func (m *timMock) requests() []timRequest {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]timRequest, len(m.reqs))
	copy(out, m.reqs)
	return out
}

// count 返回命中某个 command 路径的次数。
func (m *timMock) count(path string) int {
	n := 0
	for _, req := range m.requests() {
		if req.Path == path {
			n++
		}
	}
	return n
}

// paths 返回按发生顺序排列的路径序列，用于断言调用顺序。
func (m *timMock) paths() []string {
	reqs := m.requests()
	out := make([]string, 0, len(reqs))
	for _, req := range reqs {
		out = append(out, req.Path)
	}
	return out
}

// roundTripFunc 让函数满足 http.RoundTripper。
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// newTIMMock 启动上游桩并把默认 Transport 重定向到它；用例结束时自动恢复。
func newTIMMock(t *testing.T, respond func(timRequest) (int, string)) *timMock {
	t.Helper()
	mock := &timMock{respond: respond}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		req := timRequest{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Body: body, Raw: string(raw)}

		mock.mu.Lock()
		mock.reqs = append(mock.reqs, req)
		respondFn := mock.respond
		mock.mu.Unlock()

		status, out := respondFn(req)
		if status == 0 {
			status = http.StatusOK
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(out))
	}))
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse stub url: %v", err)
	}

	// baseTransport 是真正出网的传输层（进程内只取一次）。
	// 每个 mock 只在目标仍是腾讯云域名时改写地址，否则直接透传：
	// 这样一个测试函数里连续创建多个 mock 时不会互相套娃，
	// 请求总能落到「最后安装」的那个桩上。
	base := baseTransport()
	original := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != tencentIMHost {
			return base.RoundTrip(req)
		}
		clone := req.Clone(req.Context())
		clone.URL.Scheme = target.Scheme
		clone.URL.Host = target.Host
		return base.RoundTrip(clone)
	})
	t.Cleanup(func() {
		http.DefaultTransport = original
		server.Close()
	})
	return mock
}

// tencentIMHost 是 AdminREST 里写死的上游域名，mock 只改写这个目标。
const tencentIMHost = "console.tim.qq.com"

// baseTransport 返回真正的出网传输层；首次调用时从 DefaultTransport 快照，
// 避免被后续安装的 mock 包装后取到自身。
var baseTransport = func() func() http.RoundTripper {
	var once sync.Once
	var transport http.RoundTripper
	return func() http.RoundTripper {
		once.Do(func() { transport = http.DefaultTransport })
		return transport
	}
}()

// newConfiguredService 构造一个「已配置腾讯 IM」的服务实例，固定时钟便于断言签名时间戳。
func newConfiguredService(t *testing.T) *Service {
	t.Helper()
	s, err := New(Config{
		Environment:    "test",
		SDKAppID:       1400000001,
		SecretKey:      testSecret,
		UserSigTTL:     10 * time.Minute,
		DataGeneration: "local1",
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	s.now = func() time.Time { return time.Unix(1700000000, 0) }
	return s
}

// checkResult 构造 account_check 的响应体。
func checkResult(userID, status string) string {
	payload, _ := json.Marshal(map[string]any{
		"ActionStatus": "OK",
		"ErrorCode":    0,
		"ResultItem":   []map[string]any{{"UserID": userID, "AccountStatus": status}},
	})
	return string(payload)
}

// okBody 构造成功响应。
func okBody() string { return `{"ActionStatus":"OK","ErrorCode":0,"ErrorInfo":""}` }

// errBody 构造指定错误码的失败响应。
func errBody(code int, info string) string {
	payload, _ := json.Marshal(map[string]any{"ActionStatus": "FAIL", "ErrorCode": code, "ErrorInfo": info})
	return string(payload)
}

// mustJSON 把任意值序列化成 JSON 字符串，失败直接 panic（只用于测试夹具）。
func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// checkUserID 从 account_check 请求体里取出被检查的账号。
func checkUserID(req timRequest) string {
	items, _ := req.Body["CheckItem"].([]any)
	if len(items) == 0 {
		return ""
	}
	item, _ := items[0].(map[string]any)
	value, _ := item["UserID"].(string)
	return value
}

// firstMemberAccount 从群组请求体里取出首个成员账号。
func firstMemberAccount(req timRequest) string {
	list, _ := req.Body["MemberList"].([]any)
	if len(list) == 0 {
		return ""
	}
	item, _ := list[0].(map[string]any)
	value, _ := item["Member_Account"].(string)
	return value
}
