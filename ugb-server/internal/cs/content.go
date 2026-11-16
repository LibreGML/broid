package cs

import (
	"net"
	"net/url"
	"strings"
	"unicode/utf8"
)

// 文件 ugb-server/internal/cs/content.go — 本文件职责：内容（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cs/content.go
// 搜: 客服 AI 流式 AI_UNAVAILABLE UGB_CS_AI_API_KEY UGB_CS_AI_BASE_URL stream VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: VALIDATION_FAILED
const imagePrefix = "[cs:image]"

// sanitizeInboundContent：sanitizeInbound内容。
func sanitizeInboundContent(raw string) (string, *serviceError) {
	content := strings.TrimSpace(raw)
	if content == "" {
		return "", &serviceError{Status: 400, Code: "VALIDATION_FAILED", Message: "请输入内容"}
	}
	if utf8.RuneCountInString(content) > maxLen {
		return "", &serviceError{Status: 400, Code: "VALIDATION_FAILED", Message: "消息过长，请精简后重试"}
	}
	switch {
	case strings.HasPrefix(content, imagePrefix+"\n"):
		u := strings.TrimSpace(strings.TrimPrefix(content, imagePrefix+"\n"))
		if !safeMediaURL(u) {
			return "", &serviceError{Status: 400, Code: "VALIDATION_FAILED", Message: "图片地址不合法"}
		}
		return imagePrefix + "\n" + u, nil
	case strings.HasPrefix(content, "[cs:voice:"):
		sec, u, ok := parseVoiceContent(content)
		if !ok || !safeMediaURL(u) {
			return "", &serviceError{Status: 400, Code: "VALIDATION_FAILED", Message: "语音地址不合法"}
		}
		if sec < 1 {
			sec = 1
		}
		if sec > 180 {
			sec = 180
		}
		return "[cs:voice:" + itoa(sec) + "]\n" + u, nil
	default:
		return content, nil
	}
}

// parseVoiceContent：解析Voice内容。
func parseVoiceContent(content string) (sec int, mediaURL string, ok bool) {
	// [cs:voice:12]\nhttps://...
	rest := strings.TrimPrefix(content, "[cs:voice:")
	idx := strings.IndexByte(rest, ']')
	if idx <= 0 {
		return 0, "", false
	}
	secStr := rest[:idx]
	body := strings.TrimSpace(rest[idx+1:])
	body = strings.TrimPrefix(body, "\n")
	body = strings.TrimSpace(body)
	n := 0
	for _, ch := range secStr {
		if ch < '0' || ch > '9' {
			return 0, "", false
		}
		n = n*10 + int(ch-'0')
		if n > 999 {
			return 0, "", false
		}
	}
	if body == "" {
		return 0, "", false
	}
	return n, body, true
}

// safeMediaURL：safe媒体URL。
func safeMediaURL(raw string) bool {
	value := strings.TrimSpace(raw)
	if value == "" || len(value) > 2048 {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.User != nil || u.Opaque != "" {
		return false
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return false
	}
	// Product media hosts only — blocks arbitrary tracking / SSRF-ish client loads.
	return strings.HasSuffix(host, "jsxzygb.com") ||
		strings.HasSuffix(host, "ning.moe")
}

// itoa：itoa（见实现）。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
