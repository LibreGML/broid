package im

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// 本文件覆盖 AdminREST 这条「所有 IM 出站操作的唯一出口」的协议与故障分支。
// 现有测试完全没有碰过它：没验过请求形状（签名参数、命令路径），
// 也没验过上游错误码如何透传、超时与畸形响应如何降级。

// TestAdminRESTRejectsUnconfiguredVendor 未配置时必须立刻失败且不发请求：
// 否则每次调用都会打出一个必然失败的 HTTPS 请求，把上游 401 混进业务错误里。
func TestAdminRESTRejectsUnconfiguredVendor(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s, err := New(Config{Environment: "test", DataGeneration: "local1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AdminREST(time.Second, "im_open_login_svc/account_import", map[string]any{}); err == nil {
		t.Fatal("unconfigured vendor accepted an admin call")
	} else if !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unexpected error text: %v", err)
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("unconfigured call still hit the vendor %d times", got)
	}

	// 只配了 SDKAppID、没配密钥：New 已经拒绝，这里直接验证 SecretKey 为空串的分支。
	partial := &Service{cfg: Config{SDKAppID: 1400000001, SecretKey: "   ", DataGeneration: "local1"}, now: time.Now}
	if _, err := partial.AdminREST(time.Second, "x/y", map[string]any{}); err == nil {
		t.Fatal("blank secret accepted an admin call")
	}
}

// TestAdminRESTRequestShape 断言发给腾讯云的请求本身是对的：
// 命令拼进路径、鉴权参数全在 query、body 是 JSON。
// 这些参数错了，上游只会回一个含糊的 10004/10005，线上极难定位。
func TestAdminRESTRequestShape(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)

	out, err := s.AdminREST(5*time.Second, "im_open_login_svc/account_import", map[string]any{"UserID": "local1_u_42", "Nick": "n"})
	if err != nil {
		t.Fatalf("admin rest: %v", err)
	}
	if out == nil || out["ErrorCode"] != float64(0) {
		t.Fatalf("unexpected decoded body: %v", out)
	}

	reqs := mock.requests()
	if len(reqs) != 1 {
		t.Fatalf("requests = %d, want 1", len(reqs))
	}
	req := reqs[0]
	if req.Method != http.MethodPost {
		t.Fatalf("method = %s, want POST", req.Method)
	}
	if req.Path != "/v4/im_open_login_svc/account_import" {
		t.Fatalf("path = %s", req.Path)
	}
	// sdkappid 必须是十进制数字，且与配置一致。
	if got := req.Query.Get("sdkappid"); got != "1400000001" {
		t.Fatalf("sdkappid = %q", got)
	}
	// identifier 默认是 administrator。
	if got := req.Query.Get("identifier"); got != "administrator" {
		t.Fatalf("identifier = %q", got)
	}
	if got := req.Query.Get("contenttype"); got != "json" {
		t.Fatalf("contenttype = %q", got)
	}
	// usersig 必须是能解出管理员身份的合法 UserSig。
	sig := req.Query.Get("usersig")
	if sig == "" {
		t.Fatal("missing usersig")
	}
	doc := decodeDocument(t, sig)
	if doc.Identifier != "administrator" || doc.SDKAppID != 1400000001 || doc.Version != "2.0" {
		t.Fatalf("unexpected admin usersig document: %#v", doc)
	}
	// 固定时钟：TTL 10 分钟，签发时间必须是注入的 1700000000。
	if doc.Time != 1700000000 || doc.Expire != 600 {
		t.Fatalf("usersig time/expire = %d/%d", doc.Time, doc.Expire)
	}
	// random 必须是非负整数：负数会被上游判成参数非法。
	random, convErr := strconv.ParseInt(req.Query.Get("random"), 10, 64)
	if convErr != nil || random < 0 {
		t.Fatalf("random = %q (err=%v)", req.Query.Get("random"), convErr)
	}
	if req.Body["UserID"] != "local1_u_42" || req.Body["Nick"] != "n" {
		t.Fatalf("body not forwarded: %v", req.Body)
	}
}

// TestAdminRESTVendorErrorCodes 表驱动覆盖第三方错误码解码：
// ErrorCode 可能以 number / string 出现（UseNumber 与非 UseNumber 两种解码路径），
// 也可能整体缺失。任何非 0 都必须变成 error，0 与缺失都视为成功。
func TestAdminRESTVendorErrorCodes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		body    string
		wantErr bool
		wantSub string
	}{
		{"success", `{"ErrorCode":0,"ActionStatus":"OK"}`, false, ""},
		{"quota-exceeded-70398", `{"ErrorCode":70398,"ErrorInfo":"account num exceeds"}`, true, "code=70398"},
		{"already-exists-70406", `{"ErrorCode":70406}`, true, "code=70406"},
		{"string-code", `{"ErrorCode":"10021"}`, true, "code=10021"},
		{"negative-code", `{"ErrorCode":-1}`, true, "code=-1"},
		{"huge-code", `{"ErrorCode":9007199254740993}`, true, "code=9.007199254740992e+15"},
		{"missing-code", `{"ActionStatus":"OK"}`, false, ""},
		{"null-code", `{"ErrorCode":null}`, false, ""},
		{"unparsable-code", `{"ErrorCode":"not-a-number"}`, false, ""},
		{"bool-code", `{"ErrorCode":true}`, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newTIMMock(t, func(timRequest) (int, string) { return 200, tc.body })
			s := newConfiguredService(t)
			out, err := s.AdminREST(5*time.Second, "group_open_http_svc/create_group", map[string]any{})
			if tc.wantErr {
				if err == nil {
					t.Fatal("vendor error code was swallowed")
				}
				// 错误文案里必须带命令名与错误码，便于线上按 code 告警。
				if !strings.Contains(err.Error(), "im rest group_open_http_svc/create_group") {
					t.Fatalf("error lost the command: %v", err)
				}
				if !strings.Contains(err.Error(), tc.wantSub) {
					t.Fatalf("error = %v, want substring %q", err, tc.wantSub)
				}
				// 出错时仍然返回已解码的 body，调用方可以据此做降级判断。
				if out == nil {
					t.Fatal("error path dropped the decoded body")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestAdminRESTMalformedResponses 上游返回非法/超大响应时必须给出稳定错误文案，
// 而不是把原始报文拼进 error（既泄漏又不可断言）。
func TestAdminRESTMalformedResponses(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"invalid-json", "<html>502 Bad Gateway</html>", "im rest response invalid"},
		{"empty-body", "", "im rest response invalid"},
		{"truncated-json", `{"ErrorCode":`, "im rest response invalid"},
		{"oversized", strings.Repeat("x", (1<<20)+64), "im rest response unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newTIMMock(t, func(timRequest) (int, string) { return 200, tc.body })
			s := newConfiguredService(t)
			_, err := s.AdminREST(5*time.Second, "im_open_login_svc/account_import", map[string]any{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

// TestAdminRESTTimeoutAndTransportFailure 覆盖超时与连接失败：
// 上游卡住时必须在 ctxDeadline 内返回，且错误归类为 transport，
// 让上层（SendC2C/回调）能把「腾讯云慢」和「业务拒绝」区分开。
func TestAdminRESTTimeoutAndTransportFailure(t *testing.T) {
	t.Run("deadline-exceeded", func(t *testing.T) {
		newTIMMock(t, func(timRequest) (int, string) {
			time.Sleep(300 * time.Millisecond)
			return 200, okBody()
		})
		s := newConfiguredService(t)
		start := time.Now()
		_, err := s.AdminREST(50*time.Millisecond, "openim/sendmsg", map[string]any{})
		elapsed := time.Since(start)
		if err == nil {
			t.Fatal("slow vendor did not time out")
		}
		if !strings.Contains(err.Error(), "im rest transport") {
			t.Fatalf("error not classified as transport: %v", err)
		}
		// 必须按 deadline 返回，而不是等上游睡完。
		if elapsed > 250*time.Millisecond {
			t.Fatalf("timeout honoured too late: %s", elapsed)
		}
	})

	t.Run("zero-deadline-uses-default", func(t *testing.T) {
		// ctxDeadline<=0 时必须回落到 12s 默认值，而不是立即超时。
		newTIMMock(t, func(timRequest) (int, string) {
			time.Sleep(80 * time.Millisecond)
			return 200, okBody()
		})
		s := newConfiguredService(t)
		if _, err := s.AdminREST(0, "openim/sendmsg", map[string]any{}); err != nil {
			t.Fatalf("zero deadline should fall back to the default timeout: %v", err)
		}
	})

	t.Run("connection-refused", func(t *testing.T) {
		original := http.DefaultTransport
		http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial tcp: connection refused")
		})
		t.Cleanup(func() { http.DefaultTransport = original })
		s := newConfiguredService(t)
		_, err := s.AdminREST(time.Second, "openim/sendmsg", map[string]any{})
		if err == nil || !strings.Contains(err.Error(), "im rest transport") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("uncancellable-body", func(t *testing.T) {
		// 请求超时后 body 关闭：这里验证 deadline 极短时仍然返回错误而不是挂死。
		newTIMMock(t, func(timRequest) (int, string) {
			time.Sleep(120 * time.Millisecond)
			return 200, okBody()
		})
		s := newConfiguredService(t)
		if _, err := s.AdminREST(time.Nanosecond, "openim/sendmsg", map[string]any{}); err == nil {
			t.Fatal("nanosecond deadline succeeded")
		}
	})
}

// TestAdminRESTBodyMarshalFailure 覆盖不可序列化的 body：
// 调用方传进 func/channel 时必须立刻报错，且不能把半个请求发出去。
func TestAdminRESTBodyMarshalFailure(t *testing.T) {
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	if _, err := s.AdminREST(time.Second, "openim/sendmsg", map[string]any{"bad": make(chan int)}); err == nil {
		t.Fatal("unmarshalable body accepted")
	}
	if got := len(mock.requests()); got != 0 {
		t.Fatalf("marshal failure still sent %d requests", got)
	}
}

// TestAdminRESTAcceptsHTTPErrorStatusWithZeroCode 记录一个真实的行为边界：
// 当前实现只看响应体里的 ErrorCode，不校验 HTTP 状态码。
// 上游返回 500 但 body 是 {"ErrorCode":0} 时会被当成成功。
// 这条断言把现状固定下来（不是期望行为，属于潜在风险，见测试报告）。
func TestAdminRESTAcceptsHTTPErrorStatusWithZeroCode(t *testing.T) {
	newTIMMock(t, func(timRequest) (int, string) { return http.StatusInternalServerError, okBody() })
	s := newConfiguredService(t)
	if _, err := s.AdminREST(time.Second, "openim/sendmsg", map[string]any{}); err != nil {
		t.Fatalf("current behaviour changed: %v", err)
	}
}

// TestAdminRESTConcurrentCallsShareTransport 并发压测：
// 每个请求都要生成独立签名与 random，不能串味；也不能因为并发而丢请求。
func TestAdminRESTConcurrentCallsShareTransport(t *testing.T) {
	const calls = 40
	mock := newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)

	var wg sync.WaitGroup
	errs := make(chan error, calls)
	for i := 0; i < calls; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.AdminREST(5*time.Second, "im_open_login_svc/account_import", map[string]any{"UserID": "local1_u_" + strconv.Itoa(i)})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent admin rest failed: %v", err)
		}
	}
	reqs := mock.requests()
	if len(reqs) != calls {
		t.Fatalf("requests = %d, want %d", len(reqs), calls)
	}
	// 每个请求都必须带自己的 UserID，不能被并发覆盖。
	seen := map[string]struct{}{}
	for _, req := range reqs {
		id, _ := req.Body["UserID"].(string)
		if id == "" {
			t.Fatal("concurrent request lost its body")
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicated body %q under concurrency", id)
		}
		seen[id] = struct{}{}
	}
}

// TestAdminRESTExtremeDeadline 边界值：math.MaxInt64 纳秒的 timeout 不能溢出成负数。
func TestAdminRESTExtremeDeadline(t *testing.T) {
	newTIMMock(t, func(timRequest) (int, string) { return 200, okBody() })
	s := newConfiguredService(t)
	if _, err := s.AdminREST(time.Duration(math.MaxInt64), "openim/sendmsg", map[string]any{}); err != nil {
		t.Fatalf("max duration deadline failed: %v", err)
	}
}
