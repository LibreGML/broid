// Package cs — 用户侧客服。
//
// 【Java对照】CS Controller/Service。
// 【路由】/api/ugb/cs
// 【入口】cs.go 等
// 【表】ugb_cs_message / ugb_cs_config
// 【排查】游客与登录：guest_id vs user_id 互斥。
package cs

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/cs/ai_stream.go — 本文件职责：ai_stream（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cs/ai_stream.go
// 搜: 客服 AI 流式 AI_UNAVAILABLE UGB_CS_AI_API_KEY UGB_CS_AI_BASE_URL stream INTERNAL_ERROR UNAUTHORIZED VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: AI_UNAVAILABLE INTERNAL_ERROR UNAUTHORIZED VALIDATION_FAILED
const defaultAIBase = "https://frp-mix.com:64363/p/llamacpp"

// Upstream llama.cpp expects the loaded GGUF path; override with UGB_CS_AI_MODEL in prod.
const defaultAIModel = `E:\models\Qwen3.6-35B-A3B-Uncensored-HauhauCS-Aggressive-IQ3_M.gguf`

// aiTurn 结构体：aiTurn（见实现）。
type aiTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// aiStreamRequest 结构体：aiStreamRequest（见实现）。
type aiStreamRequest struct {
	Messages []aiTurn `json:"messages"`
	GuestID  string   `json:"guestId"`
}

// aiStream：aiStream（见实现）。
func (h handler) aiStream(c *gin.Context) {
	userID, guestID, ok := resolveIdentity(c)
	if !ok {
		return
	}
	var req aiStreamRequest
	if err := securejson.Bind(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求参数不合法")
		return
	}
	if userID == 0 {
		if hasBearer(c) {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "登录已失效，请重新登录")
			return
		}
		if guestID == "" {
			guestID = strings.TrimSpace(req.GuestID)
		}
		if guestID == "" {
			guestID = strings.TrimSpace(c.GetHeader("X-Ugb-Guest-Id"))
		}
		if !validGuestID(guestID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请提供有效的访客标识")
			return
		}
	}
	if len(req.Messages) == 0 || len(req.Messages) > 24 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "对话上下文不合法")
		return
	}
	for _, m := range req.Messages {
		role := strings.TrimSpace(m.Role)
		if role != "user" && role != "assistant" && role != "system" {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "对话角色不合法")
			return
		}
		if strings.TrimSpace(m.Content) == "" || utf8.RuneCountInString(m.Content) > maxLen {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "对话内容不合法")
			return
		}
	}

	base := strings.TrimRight(strings.TrimSpace(os.Getenv("UGB_CS_AI_BASE_URL")), "/")
	if base == "" {
		base = defaultAIBase
	}
	model := strings.TrimSpace(os.Getenv("UGB_CS_AI_MODEL"))
	if model == "" {
		model = defaultAIModel
	}

	system := aiTurn{
		Role: "system",
		Content: "你是一个真实、自然的中文聊天伙伴，不是客服、不是工单助手、也不用推销任何 App。" +
			"根据用户【最新一条】消息正常闲聊或回答：可以讲笑话、聊天、科普、创作、讨论任意话题。" +
			"语气轻松有人味；直接回应内容，不要每次自我介绍，不要复读欢迎语，不要说「请问有什么可以帮您」。" +
			"不要输出思考过程或 <think> 标签；少用 Markdown 大标题。",
	}

	trimmed := trimAIHistory(req.Messages)
	upstreamMessages := make([]aiTurn, 0, len(trimmed)+1)
	upstreamMessages = append(upstreamMessages, system)
	lastUser := -1
	for i, m := range trimmed {
		if strings.TrimSpace(m.Role) == "user" {
			lastUser = i
		}
	}
	for i, m := range trimmed {
		role := strings.TrimSpace(m.Role)
		if role == "system" {
			continue
		}
		content := strings.TrimSpace(m.Content)
		// Only the latest user turn gets /no_think — tagging every turn makes Qwen3 drift.
		if role == "user" && i == lastUser {
			if !strings.Contains(content, "/no_think") && !strings.Contains(content, "/think") {
				content = content + "\n/no_think"
			}
		}
		upstreamMessages = append(upstreamMessages, aiTurn{Role: role, Content: content})
	}
	if lastUser < 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "对话上下文不合法")
		return
	}

	upstreamBody, err := json.Marshal(map[string]any{
		"model":       model,
		"messages":    upstreamMessages,
		"temperature": 0.85,
		"top_p":       0.95,
		"max_tokens":  768,
		"stream":      true,
		"chat_template_kwargs": map[string]any{
			"enable_thinking": false,
		},
		"enable_thinking": false,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}

	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	// FRP llama endpoint may present a non-public CA; opt-in via env (default on for current FRP).
	insecure := strings.TrimSpace(os.Getenv("UGB_CS_AI_TLS_INSECURE"))
	if insecure == "" || insecure == "1" || strings.EqualFold(insecure, "true") {
		tlsCfg.InsecureSkipVerify = true
	}
	client := &http.Client{
		Timeout: 180 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: tlsCfg,
		},
	}
	upReq, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, base+"/v1/chat/completions", bytes.NewReader(upstreamBody))
	if err != nil {
		response.Error(c, http.StatusBadGateway, "AI_UNAVAILABLE", "智能客服暂时不可用")
		return
	}
	upReq.Header.Set("Content-Type", "application/json")
	upReq.Header.Set("Accept", "text/event-stream")
	if apiKey := strings.TrimSpace(os.Getenv("UGB_CS_AI_API_KEY")); apiKey != "" {
		upReq.Header.Set("Authorization", "Bearer "+apiKey)
	}
	upResp, err := client.Do(upReq)
	if err != nil {
		response.Error(c, http.StatusBadGateway, "AI_UNAVAILABLE", "智能客服暂时不可用")
		return
	}
	defer upResp.Body.Close()
	if upResp.StatusCode < 200 || upResp.StatusCode >= 300 {
		response.Error(c, http.StatusBadGateway, "AI_UNAVAILABLE", "智能客服暂时不可用")
		return
	}

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	flusher.Flush()

	reader := bufio.NewReaderSize(upResp.Body, 64*1024)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			writeFilteredSSE(c.Writer, flusher, line)
		}
		if err != nil {
			if err != io.EOF {
				return
			}
			break
		}
	}
	_, _ = c.Writer.Write([]byte("data: [DONE]\n\n"))
	flusher.Flush()
}

// writeFilteredSSE：写入FilteredSSE。
func writeFilteredSSE(w http.ResponseWriter, flusher http.Flusher, line []byte) {
	raw := strings.TrimRight(string(line), "\r\n")
	if raw == "" || strings.HasPrefix(raw, ":") {
		return
	}
	if !strings.HasPrefix(raw, "data:") {
		return
	}
	payload := strings.TrimSpace(strings.TrimPrefix(raw, "data:"))
	if payload == "[DONE]" {
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
		flusher.Flush()
		return
	}
	if !strings.HasPrefix(payload, "{") {
		return
	}
	var root map[string]any
	if json.Unmarshal([]byte(payload), &root) != nil {
		return
	}
	if _, hasErr := root["error"]; hasErr {
		return
	}
	choices, _ := root["choices"].([]any)
	if len(choices) == 0 {
		return
	}
	choice, _ := choices[0].(map[string]any)
	delta, _ := choice["delta"].(map[string]any)
	if delta == nil {
		return
	}
	content, _ := delta["content"].(string)
	if content == "" {
		return
	}
	out, err := json.Marshal(map[string]any{
		"choices": []map[string]any{
			{"delta": map[string]any{"content": content}},
		},
	})
	if err != nil {
		return
	}
	_, _ = w.Write([]byte("data: "))
	_, _ = w.Write(out)
	_, _ = w.Write([]byte("\n\n"))
	flusher.Flush()
}

// trimAIHistory：trimAIHistory（见实现）。
func trimAIHistory(in []aiTurn) []aiTurn {
	out := make([]aiTurn, 0, len(in))
	for _, m := range in {
		role := strings.TrimSpace(m.Role)
		content := strings.TrimSpace(m.Content)
		if role == "" || content == "" {
			continue
		}
		if role == "assistant" && isCannedGreeting(content) {
			continue
		}
		out = append(out, aiTurn{Role: role, Content: content})
	}
	const keep = 10
	if len(out) > keep {
		out = out[len(out)-keep:]
	}
	// Ensure we don't start on an orphan assistant turn after trimming.
	for len(out) > 0 && strings.TrimSpace(out[0].Role) == "assistant" {
		out = out[1:]
	}
	return out
}

// isCannedGreeting：isCannedGreeting（见实现）。
func isCannedGreeting(s string) bool {
	if utf8.RuneCountInString(s) > 220 {
		return false
	}
	hasAsk := strings.Contains(s, "请问有什么可以帮") || strings.Contains(s, "有什么可以帮您")
	hasIntro := strings.Contains(s, "智能客服") || strings.Contains(s, "小助手")
	return hasAsk && hasIntro
}
