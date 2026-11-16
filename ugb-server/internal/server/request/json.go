// Package request — 严格 JSON 解码。
//
// 【Java对照】ObjectMapper + FAIL_ON_UNKNOWN_PROPERTIES；并拒重复键。
// 【路由】—
// 【入口】json.go：DecodeJSON。
// 【表】—
// 【排查】400 且提示重复键/未知字段 → 查请求体与 DecodeJSON。
package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
)

// 文件 ugb-server/internal/server/request/json.go — 本文件职责：json（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/server/request/json.go
// 搜: JSON 解码 未知字段 重复键 DecodeJSON DecodeBytes DecodeReader ReadBody
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// ReadBody：读取Body。
func ReadBody(c *gin.Context, limit int64) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	return io.ReadAll(c.Request.Body)
}

// DecodeJSON 解 JSON：拒绝重复键和未知字段。
func DecodeJSON(c *gin.Context, dst any, limit int64) error {
	data, err := ReadBody(c, limit)
	if err != nil {
		return err
	}
	return DecodeBytes(data, dst)
}

// DecodeReader：解码Reader。
func DecodeReader(body io.Reader, dst any, limit int64) error {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return err
	}
	if int64(len(data)) > limit {
		return errors.New("JSON exceeds limit")
	}
	return DecodeBytes(data, dst)
}

// DecodeBytes：解码Bytes。
func DecodeBytes(data []byte, dst any) error {
	var err error

	scan := json.NewDecoder(bytes.NewReader(data))
	scan.UseNumber()
	if err = uniqueValue(scan, 0); err != nil {
		return err
	}
	if _, err = scan.Token(); err != io.EOF {
		return errors.New("trailing JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

// uniqueValue：uniqueValue（见实现）。
func uniqueValue(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON nesting exceeds limit")
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	delim, compound := token.(json.Delim)
	if !compound {
		return nil
	}
	switch delim {
	case '{':
		keys := map[string]struct{}{}
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok {
				return errors.New("invalid JSON key")
			}
			// Go DTO decoding matches field names with Unicode case folding.
			// Reject aliases that would silently overwrite the same DTO field.
			name = foldedKey(name)
			if _, exists := keys[name]; exists {
				return errors.New("duplicate JSON key")
			}
			keys[name] = struct{}{}
			if err = uniqueValue(d, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for d.More() {
			if err = uniqueValue(d, depth+1); err != nil {
				return err
			}
		}
	default:
		return errors.New("unexpected JSON delimiter")
	}
	_, err = d.Token()
	return err
}

// foldedKey：foldedKey（见实现）。
func foldedKey(name string) string {
	var folded strings.Builder
	for _, r := range name {
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				folded.WriteRune(next)
				break
			}
			r = next
		}
	}
	return folded.String()
}
