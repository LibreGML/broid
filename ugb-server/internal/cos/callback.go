// Package cos — 腾讯云 COS/CI 回调与工具。
//
// 【Java对照】COS SDK 适配。
// 【路由】管理台/集成回调（见 admin register）
// 【入口】callback.go
// 【表】对象键与审核回调字段
// 【排查】回调失败：ParseReviewImageCallback 桶/地域校验。
package cos

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// 文件 ugb-server/internal/cos/callback.go — 第三方回调处理。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cos/callback.go
// 搜: COS CI 图片审核 回调 ParseReviewImageCallback 桶 地域 不一致 IMAGE_AUDIT_CALLBACK_SECRET COS_IMAGE_AUDIT_CALLBACK_URL AuditNotice ParseResult StatusFromResult
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// AuditNotice 结构体：审核通知。
type AuditNotice struct {
	ObjectKey string
	State     string
	Result    int // 0 pass, 1 block, 2 suspect; -1 unknown
	JobID     string
	Label     string
	Score     *int
	Code      int
	Raw       string
}

// ParseResult 结构体：解析Result。
type ParseResult struct {
	Accepted bool
	Ignored  bool // probe / unmanaged / empty
	Notice   AuditNotice
	Reason   string
}

// ParseReviewImageCallback 解析腾讯云图片审核回调，并校验桶/地域。
func ParseReviewImageCallback(contentVersion string, body []byte, bucket, region, cdnBase string) (ParseResult, error) {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" || trimmed == "{}" || trimmed == "null" {
		return ParseResult{Accepted: true, Ignored: true, Reason: "empty_body"}, nil
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(body, &root); err != nil {
		return ParseResult{}, err
	}
	if msgRaw, ok := root["message"]; ok {
		var msg string
		_ = json.Unmarshal(msgRaw, &msg)
		if msg == "Test request when setting callback url" {
			return ParseResult{Accepted: true, Ignored: true, Reason: "test_message"}, nil
		}
	}
	detailed := strings.EqualFold(strings.TrimSpace(contentVersion), "Detail")
	if _, ok := root["JobsDetail"]; ok {
		detailed = true
	}

	var data map[string]any
	var event string
	if detailed {
		var jobs any
		if raw, ok := root["JobsDetail"]; ok {
			_ = json.Unmarshal(raw, &jobs)
			data = asMap(jobs)
		}
		if raw, ok := root["EventName"]; ok {
			_ = json.Unmarshal(raw, &event)
		}
	} else {
		if raw, ok := root["data"]; ok {
			var d any
			_ = json.Unmarshal(raw, &d)
			data = asMap(d)
		}
		event = stringField(data, "event")
	}
	// Bucket auto-audit uses EventName/event=ReviewImage; BatchImageAuditing async
	// callbacks often only carry JobsDetail — accept those when Object is present.
	if event != "" && event != "ReviewImage" {
		return ParseResult{Accepted: false, Reason: "bad_event"}, nil
	}
	if event == "" && !detailed {
		return ParseResult{Accepted: false, Reason: "bad_event"}, nil
	}

	urlStr := stringField(data, pick(detailed, "Url", "url"))
	objectKey := ""
	if detailed {
		objectKey = stringField(data, "Object")
	}
	if objectKey == "" && urlStr != "" {
		if u, err := url.Parse(urlStr); err == nil {
			objectKey = u.EscapedPath()
		}
	}
	objectKey = normalizeObjectKey(objectKey)
	if objectKey == "" {
		return ParseResult{Accepted: true, Ignored: true, Reason: "blank_object"}, nil
	}
	if !ManagedPrefix(objectKey) {
		return ParseResult{Accepted: true, Ignored: true, Reason: "unmanaged_prefix", Notice: AuditNotice{ObjectKey: objectKey}}, nil
	}

	if detailed {
		b := stringField(data, "BucketId")
		r := stringField(data, "Region")
		if (b != "" && bucket != "" && !strings.EqualFold(b, bucket)) ||
			(r != "" && region != "" && !strings.EqualFold(r, region)) {
			return ParseResult{Accepted: false, Reason: "bucket_region_mismatch"}, nil
		}
	}
	if !detailed || stringField(data, "Object") == "" {
		if u, err := url.Parse(urlStr); err == nil && u.Host != "" {
			cosHost := bucket + ".cos." + region + ".myqcloud.com"
			cdnHost := ""
			if cdn, err2 := url.Parse(cdnBase); err2 == nil {
				cdnHost = cdn.Host
			}
			host := strings.ToLower(u.Host)
			if !strings.EqualFold(host, cosHost) && (cdnHost == "" || !strings.EqualFold(host, cdnHost)) {
				return ParseResult{Accepted: false, Reason: "host_mismatch"}, nil
			}
		}
	}

	notice := AuditNotice{ObjectKey: objectKey, Result: -1, Raw: string(body)}
	if detailed {
		notice.State = stringField(data, "State")
		notice.Result = intField(data, "Result", -1)
		notice.JobID = stringField(data, "JobId")
		notice.Label = stringField(data, "Label")
		if s, ok := intPtrField(data, "Score"); ok {
			notice.Score = s
		}
		notice.Code = 0
	} else {
		code := -1
		if raw, ok := root["code"]; ok {
			var n float64
			if json.Unmarshal(raw, &n) == nil {
				code = int(n)
			}
		}
		notice.Code = code
		if code == 0 {
			notice.State = "Success"
		} else {
			notice.State = "Failed"
		}
		notice.Result = intField(data, "result", -1)
		notice.Label = simpleLabel(data)
		notice.Score = simpleScore(data)
	}

	return ParseResult{Accepted: true, Notice: notice}, nil
}

// StatusFromResult：状态FromResult。
func StatusFromResult(result int, state string) string {
	if !strings.EqualFold(state, "Success") && state != "" && result < 0 {
		return "REVIEW"
	}
	switch result {
	case 0:
		return "PASS"
	case 1:
		return "BLOCK"
	case 2:
		return "REVIEW"
	default:
		return "REVIEW"
	}
}

// normalizeObjectKey：normalizeObjectKey（见实现）。
func normalizeObjectKey(objectKey string) string {
	objectKey = strings.TrimSpace(objectKey)
	objectKey = strings.TrimPrefix(objectKey, "/")
	objectKey = strings.ReplaceAll(objectKey, "+", "%2B")
	if decoded, err := url.PathUnescape(objectKey); err == nil {
		objectKey = decoded
	}
	return strings.TrimPrefix(objectKey, "/")
}

// asMap：asMap（见实现）。
func asMap(v any) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		return t
	default:
		return map[string]any{}
	}
}

// stringField：stringField（见实现）。
func stringField(m map[string]any, key string) string {
	if m == nil || key == "" {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

// intField：intField（见实现）。
func intField(m map[string]any, key string, fallback int) int {
	if m == nil {
		return fallback
	}
	v, ok := m[key]
	if !ok || v == nil {
		return fallback
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(t))
		if err != nil {
			return fallback
		}
		return n
	case json.Number:
		n, err := t.Int64()
		if err != nil {
			return fallback
		}
		return int(n)
	default:
		return fallback
	}
}

// intPtrField：intPtrField（见实现）。
func intPtrField(m map[string]any, key string) (*int, bool) {
	if m == nil {
		return nil, false
	}
	if _, ok := m[key]; !ok {
		return nil, false
	}
	n := intField(m, key, 0)
	return &n, true
}

// pick：pick（见实现）。
func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// simpleLabel：simpleLabel（见实现）。
func simpleLabel(data map[string]any) string {
	for _, name := range []string{"porn_info", "ads_info", "terrorism_info", "politics_info"} {
		info := asMap(data[name])
		if intField(info, "hit_flag", 0) != 0 {
			if label := stringField(info, "label"); label != "" {
				return label
			}
			return name
		}
	}
	return ""
}

// simpleScore：simple分数。
func simpleScore(data map[string]any) *int {
	max := -1
	for _, name := range []string{"porn_info", "ads_info", "terrorism_info", "politics_info"} {
		info := asMap(data[name])
		if _, ok := info["score"]; ok {
			s := intField(info, "score", -1)
			if s > max {
				max = s
			}
		}
	}
	if max < 0 {
		return nil
	}
	return &max
}
