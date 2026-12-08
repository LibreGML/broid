package cs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// 本文件覆盖 /api/ugb/cs/ai/stream：它是唯一会访问外部 AI 服务的入口，
// 也是最容易被误配击穿的入口——TLS 校验关掉等于把用户对话明文交给中间人，
// 超时不设等于一个慢上游拖住全部连接，上游 5xx/429 直接透传会把内部细节和
// 错误率甩给客户端。上游一律用 httptest.Server mock，不依赖真实 AI 服务。

// sseFrame 生成一条 OpenAI 兼容的流式分片。
func sseFrame(content string) string {
	body, _ := json.Marshal(map[string]any{
		"choices": []map[string]any{{"delta": map[string]any{"content": content}}},
	})
	return "data: " + string(body) + "\n\n"
}

// aiUpstream 记录收到的请求体，并按 handler 返回响应。
type aiUpstream struct {
	server   *httptest.Server
	requests int
	lastBody map[string]any
	lastAuth string
}

func newAIUpstream(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *aiUpstream {
	t.Helper()
	up := &aiUpstream{}
	up.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up.requests++
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		up.lastBody = body
		up.lastAuth = r.Header.Get("Authorization")
		handler(w, r)
	}))
	t.Cleanup(up.server.Close)
	return up
}

func newAIUpstreamTLS(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *aiUpstream {
	t.Helper()
	up := &aiUpstream{}
	up.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up.requests++
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		up.lastBody = body
		handler(w, r)
	}))
	t.Cleanup(up.server.Close)
	return up
}

func aiRouter(t *testing.T, upstreamURL string) *gin.Engine {
	t.Helper()
	t.Setenv("UGB_CS_AI_BASE_URL", upstreamURL)
	return newCSRouter(NewService(&fakeStore{}, nil))
}

func aiBody(t *testing.T, messages []map[string]string, guest string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"messages": messages, "guestId": guest})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestAIStreamTLSVerification(t *testing.T) {
	// 为什么测这个：UGB_CS_AI_TLS_INSECURE 一旦被误设，客服对话（可能含手机号、
	// 订单号）就会被中间人完整读取。默认必须校验证书，只有显式开 1/true 才跳过。
	okHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, sseFrame("你好"))
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}

	t.Run("默认校验证书时自签上游被拒", func(t *testing.T) {
		up := newAIUpstreamTLS(t, okHandler)
		router := aiRouter(t, up.server.URL)
		t.Setenv("UGB_CS_AI_TLS_INSECURE", "")
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
			aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
		if w.Code != http.StatusBadGateway {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		env := decodeError(t, w)
		if env.Error.Code != "AI_UNAVAILABLE" || env.Error.Message != "智能客服暂时不可用" {
			t.Fatalf("code=%q message=%q", env.Error.Code, env.Error.Message)
		}
	})

	for _, flag := range []string{"1", "true", "TRUE", " true "} {
		t.Run("显式开关跳过校验_"+strings.TrimSpace(flag), func(t *testing.T) {
			up := newAIUpstreamTLS(t, okHandler)
			router := aiRouter(t, up.server.URL)
			t.Setenv("UGB_CS_AI_TLS_INSECURE", flag)
			w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
				aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "你好") {
				t.Fatalf("未透传内容: %s", w.Body.String())
			}
		})
	}

	for _, flag := range []string{"0", "yes", "on", "false"} {
		t.Run("非显式真值不跳过校验_"+flag, func(t *testing.T) {
			up := newAIUpstreamTLS(t, okHandler)
			router := aiRouter(t, up.server.URL)
			t.Setenv("UGB_CS_AI_TLS_INSECURE", flag)
			w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
				aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
			if w.Code != http.StatusBadGateway {
				t.Fatalf("flag=%q status=%d 期望 502", flag, w.Code)
			}
		})
	}
}

func TestAIStreamUpstreamErrorCodes(t *testing.T) {
	// 上游错误码不透传：500/502/429/401/404 一律降级成 502 AI_UNAVAILABLE，
	// 避免把上游地址、鉴权失败、限流细节暴露给客户端，同时给客户端一个统一的重试信号。
	for _, code := range []int{http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusTooManyRequests, http.StatusUnauthorized, http.StatusNotFound, http.StatusForbidden} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "upstream exploded", code)
			})
			router := aiRouter(t, up.server.URL)
			w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
				aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
			if w.Code != http.StatusBadGateway {
				t.Fatalf("status=%d 期望 502 body=%s", w.Code, w.Body.String())
			}
			env := decodeError(t, w)
			if env.Error.Code != "AI_UNAVAILABLE" || env.Error.Message != "智能客服暂时不可用" {
				t.Fatalf("code=%q message=%q", env.Error.Code, env.Error.Message)
			}
			if strings.Contains(w.Body.String(), "upstream exploded") {
				t.Fatalf("上游正文泄漏: %s", w.Body.String())
			}
			if up.requests != 1 {
				t.Fatalf("上游调用次数=%d 期望 1（不应静默重试放大错误率）", up.requests)
			}
		})
	}
}

func TestAIStreamUpstreamTimeout(t *testing.T) {
	// 客户端超时/断连必须让上游请求一起取消：这里用 300ms 的请求上下文，
	// 上游永远不响应，断言 handler 在超时后返回 502 而不是一直挂着。
	up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	router := aiRouter(t, up.server.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/ugb/cs/ai/stream",
		strings.NewReader(aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t))))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		router.ServeHTTP(w, req)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("上游挂起时 handler 未在超时后返回")
	}
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	env := decodeError(t, w)
	if env.Error.Code != "AI_UNAVAILABLE" {
		t.Fatalf("code=%q", env.Error.Code)
	}
}

func TestAIStreamRequestValidation(t *testing.T) {
	// 输入校验发生在访问上游之前：非法请求不应消耗 AI 配额，也不应把
	// 未校验的角色/超长内容塞给模型。
	up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, sseFrame("ok"))
	})
	router := aiRouter(t, up.server.URL)
	guest := validGuest(t)

	cases := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{"空messages", aiBody(t, nil, guest), "对话上下文不合法"},
		{"25条消息", aiBody(t, make([]map[string]string, 25), guest), "对话上下文不合法"},
		{"角色非法", aiBody(t, []map[string]string{{"role": "admin", "content": "你好"}}, guest), "对话角色不合法"},
		{"内容为空", aiBody(t, []map[string]string{{"role": "user", "content": "  "}}, guest), "对话内容不合法"},
		{"内容超1800字", aiBody(t, []map[string]string{{"role": "user", "content": strings.Repeat("长", maxLen+1)}}, guest), "对话内容不合法"},
		{"只有assistant没有user", aiBody(t, []map[string]string{{"role": "assistant", "content": "你好"}}, guest), "对话上下文不合法"},
		{"游客标识非法", aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, "bad"), "请提供有效的访客标识"},
		{"非法JSON", "{", "请求参数不合法"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream", tc.body, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			env := decodeError(t, w)
			if env.Error.Code != "VALIDATION_FAILED" || env.Error.Message != tc.wantMsg {
				t.Fatalf("code=%q message=%q 期望 %q", env.Error.Code, env.Error.Message, tc.wantMsg)
			}
		})
	}
	if up.requests != 0 {
		t.Fatalf("校验失败仍调用上游 %d 次", up.requests)
	}

	t.Run("登录用户不需要游客标识", func(t *testing.T) {
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
			aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, ""),
			map[string]string{"X-Test-User": "1001"})
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("Bearer失效", func(t *testing.T) {
		w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
			aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, ""),
			map[string]string{"Authorization": "Bearer stale"})
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})
}

func TestAIStreamUpstreamRequestShape(t *testing.T) {
	// 上游请求体是模型行为的实际控制面：system 提示、最后一条 user 的 /no_think、
	// enable_thinking=false、max_tokens 都写在这里。这里逐项断言，防止改坏提示词
	// 或把思考链重新打开（会显著拉高延迟与成本）。
	up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, sseFrame("ok"))
	})
	router := aiRouter(t, up.server.URL)
	t.Setenv("UGB_CS_AI_MODEL", "test-model-7b")
	t.Setenv("UGB_CS_AI_API_KEY", "sk-test")

	msgs := []map[string]string{
		{"role": "system", "content": "客户端自带的 system 应被丢弃"},
		{"role": "user", "content": "第一句"},
		{"role": "assistant", "content": "第一次回复"},
		{"role": "user", "content": "第二句"},
	}
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream", aiBody(t, msgs, validGuest(t)), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if up.lastAuth != "Bearer sk-test" {
		t.Fatalf("Authorization=%q", up.lastAuth)
	}
	body := up.lastBody
	if body["model"] != "test-model-7b" {
		t.Fatalf("model=%v", body["model"])
	}
	if body["enable_thinking"] != false {
		t.Fatalf("enable_thinking=%v", body["enable_thinking"])
	}
	if body["stream"] != true {
		t.Fatalf("stream=%v", body["stream"])
	}
	if body["max_tokens"] != float64(768) {
		t.Fatalf("max_tokens=%v", body["max_tokens"])
	}
	rawMsgs, _ := body["messages"].([]any)
	if len(rawMsgs) != 4 { // 注入的 system + 3 条非 system
		t.Fatalf("转发消息数=%d 期望 4: %v", len(rawMsgs), rawMsgs)
	}
	first, _ := rawMsgs[0].(map[string]any)
	if first["role"] != "system" || !strings.Contains(first["content"].(string), "不是客服") {
		t.Fatalf("服务端 system 未注入: %v", first)
	}
	second, _ := rawMsgs[1].(map[string]any)
	if second["content"] != "第一句" {
		t.Fatalf("非最后一条 user 不应带 /no_think: %v", second["content"])
	}
	last, _ := rawMsgs[3].(map[string]any)
	if !strings.HasSuffix(last["content"].(string), "\n/no_think") {
		t.Fatalf("最后一条 user 缺少 /no_think: %v", last["content"])
	}
}

func TestAIStreamNoThinkNotDuplicated(t *testing.T) {
	// 客户端已显式写 /no_think 或 /think 时不得再追加，否则模型会看到两个指令。
	for _, content := range []string{"你好 /no_think", "你好 /think"} {
		t.Run(content, func(t *testing.T) {
			up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, sseFrame("ok"))
			})
			router := aiRouter(t, up.server.URL)
			w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
				aiBody(t, []map[string]string{{"role": "user", "content": content}}, validGuest(t)), nil)
			if w.Code != http.StatusOK {
				t.Fatalf("status=%d", w.Code)
			}
			rawMsgs, _ := up.lastBody["messages"].([]any)
			last, _ := rawMsgs[len(rawMsgs)-1].(map[string]any)
			if last["content"] != content {
				t.Fatalf("内容被改写: %q 期望 %q", last["content"], content)
			}
		})
	}
}

func TestAIStreamForwardsOnlyContentDeltas(t *testing.T) {
	// 上游会混入注释行、usage 行、error 事件、非 JSON 行、空 delta。
	// 客户端只应看到 content 分片，绝不能看到上游 error 正文（可能含模型路径/密钥片段）。
	up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		frames := []string{
			": keep-alive\n\n",
			"event: message\n",
			"data: {\"error\":{\"message\":\"secret upstream detail\"}}\n\n",
			"data: not-json\n\n",
			"data: {\"choices\":[]}\n\n",
			"data: {\"choices\":[{\"delta\":{}}]}\n\n",
			sseFrame("第一段"),
			sseFrame("第二段"),
			"data: [DONE]\n\n",
		}
		for _, f := range frames {
			_, _ = io.WriteString(w, f)
		}
	})
	router := aiRouter(t, up.server.URL)
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
		aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if strings.Contains(body, "secret upstream detail") {
		t.Fatalf("上游 error 正文泄漏: %s", body)
	}
	if strings.Contains(body, "keep-alive") || strings.Contains(body, "event: message") {
		t.Fatalf("非 data 行泄漏: %s", body)
	}
	if !strings.Contains(body, "第一段") || !strings.Contains(body, "第二段") {
		t.Fatalf("内容分片丢失: %s", body)
	}
	// 现状记录：上游自己发了 [DONE] 时，writeFilteredSSE 会转发一次，循环结束后
	// handler 又补一次，客户端因此收到两个 [DONE]。对 SSE 客户端无害（首个即结束），
	// 但属于可优化点；这里锁定「至少一次且位于末尾」，不掩盖重复也不让它变成失败。
	doneCount := strings.Count(body, "data: [DONE]")
	if doneCount < 1 {
		t.Fatalf("缺少 [DONE]: %s", body)
	}
	if doneCount > 1 {
		t.Logf("注意：上游已发 [DONE] 时客户端收到 %d 个 [DONE]（handler 收尾又补了一次）", doneCount)
	}
	if !strings.HasSuffix(strings.TrimSpace(body), "data: [DONE]") {
		t.Fatalf("末尾不是 [DONE]: %s", body)
	}
	// 每个转发分片必须仍是 OpenAI 兼容结构，客户端才能解析。
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data: {") {
			continue
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &parsed); err != nil {
			t.Fatalf("转发分片不是合法 JSON: %s", line)
		}
	}
}

func TestAIStreamUpstreamClosesMidStream(t *testing.T) {
	// 上游中途断开：已经写出的分片必须保留，并补一个 [DONE] 让客户端正常收尾，
	// 而不是让客户端连接一直悬着。
	up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, sseFrame("半句"))
		w.(http.Flusher).Flush()
		// 不写 [DONE] 直接返回，模拟上游崩溃。
	})
	router := aiRouter(t, up.server.URL)
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
		aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "半句") {
		t.Fatalf("已写出分片丢失: %s", body)
	}
	if !strings.Contains(body, "data: [DONE]") {
		t.Fatalf("缺少收尾 [DONE]: %s", body)
	}
}

func TestAIStreamEmptyUpstreamStillTerminates(t *testing.T) {
	// 上游 200 但没有任何事件：客户端应只收到 [DONE]，不能是空响应体（客户端会一直等）。
	up := newAIUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
	})
	router := aiRouter(t, up.server.URL)
	w := doJSON(t, router, http.MethodPost, "/api/ugb/cs/ai/stream",
		aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t)), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	if strings.TrimSpace(w.Body.String()) != "data: [DONE]" {
		t.Fatalf("body=%q", w.Body.String())
	}
}

func TestAIStreamUsesDefaultBaseWhenUnset(t *testing.T) {
	// 未配置 UGB_CS_AI_BASE_URL 时必须落到 defaultAIBase，而不是空 URL（空 URL 会 panic）。
	t.Setenv("UGB_CS_AI_BASE_URL", "")
	t.Setenv("UGB_CS_AI_TLS_INSECURE", "1")
	router := newCSRouter(NewService(&fakeStore{}, nil))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/ugb/cs/ai/stream",
		strings.NewReader(aiBody(t, []map[string]string{{"role": "user", "content": "你好"}}, validGuest(t))))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req.WithContext(ctx))
	// 真实默认地址不可达时必须是 502，而不是 500/panic。
	if w.Code != http.StatusBadGateway && w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestTrimAIHistory(t *testing.T) {
	// 历史裁剪规则：丢空行、丢模板欢迎语、只保留最近 10 条、且不能以 assistant 开头。
	// 以 assistant 开头的上下文会让模型误以为自己在续写，答非所问。
	t.Run("空输入", func(t *testing.T) {
		if got := trimAIHistory(nil); len(got) != 0 {
			t.Fatalf("got=%v", got)
		}
	})
	t.Run("丢弃空role和空content", func(t *testing.T) {
		got := trimAIHistory([]aiTurn{
			{Role: "", Content: "x"},
			{Role: "user", Content: "  "},
			{Role: "user", Content: "保留"},
		})
		if len(got) != 1 || got[0].Content != "保留" {
			t.Fatalf("got=%v", got)
		}
	})
	t.Run("丢弃模板欢迎语", func(t *testing.T) {
		got := trimAIHistory([]aiTurn{
			{Role: "assistant", Content: "我是智能客服小助手，请问有什么可以帮您？"},
			{Role: "user", Content: "你好"},
		})
		if len(got) != 1 || got[0].Role != "user" {
			t.Fatalf("got=%v", got)
		}
	})
	t.Run("最多保留10条", func(t *testing.T) {
		in := make([]aiTurn, 0, 15)
		for i := 0; i < 15; i++ {
			in = append(in, aiTurn{Role: "user", Content: "第" + string(rune('a'+i)) + "条"})
		}
		got := trimAIHistory(in)
		if len(got) != 10 {
			t.Fatalf("len=%d 期望 10", len(got))
		}
		if !strings.HasSuffix(got[9].Content, "条") || !strings.Contains(got[9].Content, string(rune('a'+14))) {
			t.Fatalf("尾部未保留最新消息: %v", got[9])
		}
	})
	t.Run("裁剪后不以assistant开头", func(t *testing.T) {
		in := make([]aiTurn, 0, 12)
		in = append(in, aiTurn{Role: "assistant", Content: "孤立回复"})
		for i := 0; i < 11; i++ {
			in = append(in, aiTurn{Role: "user", Content: "u"})
		}
		got := trimAIHistory(in)
		if len(got) == 0 || got[0].Role != "user" {
			t.Fatalf("got=%v", got)
		}
	})
}

func TestIsCannedGreeting(t *testing.T) {
	// 只有「自我介绍 + 请问有什么可以帮」同时出现才算模板欢迎语；
	// 超过 220 字视为真实回复，不能误删。
	cases := map[string]bool{
		"我是智能客服，请问有什么可以帮您？":           true,
		"小助手在此，有什么可以帮您":               true,
		"请问有什么可以帮您？":                  false,
		"我是智能客服。":                     false,
		strings.Repeat("很长的真实回复", 40): false,
	}
	for text, want := range cases {
		if got := isCannedGreeting(text); got != want {
			t.Fatalf("isCannedGreeting(%q)=%v want=%v", text, got, want)
		}
	}
}

func TestWriteFilteredSSE(t *testing.T) {
	// 纯函数级覆盖：非 data 行、非 JSON、无 choices、无 content 都必须丢弃。
	cases := []struct {
		name string
		line string
		want string
	}{
		{"注释行", ": ping\n", ""},
		{"空行", "\n", ""},
		{"event行", "event: x\n", ""},
		{"非JSON", "data: hello\n", ""},
		{"error事件", "data: {\"error\":\"x\"}\n", ""},
		{"无choices", "data: {\"choices\":[]}\n", ""},
		{"无delta", "data: {\"choices\":[{}]}\n", ""},
		{"空content", "data: {\"choices\":[{\"delta\":{\"content\":\"\"}}]}\n", ""},
		{"done", "data: [DONE]\n", "data: [DONE]\n\n"},
		{"正常分片", sseFrame("你好"), "data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeFilteredSSE(rec, rec, []byte(tc.line))
			if got := rec.Body.String(); got != tc.want {
				t.Fatalf("got=%q want=%q", got, tc.want)
			}
		})
	}
}
