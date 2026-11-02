package cs

import (
	"net"
	"net/url"
	"strings"
	"unicode/utf8"
)

const imagePrefix = "[cs:image]"

// sanitizeInboundContent trims and validates CS message bodies (text / image / voice encodings).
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
