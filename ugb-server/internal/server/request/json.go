// Package request provides bounded, unambiguous first-party JSON decoding.
// Third-party callbacks must retain their own protocol-compatible decoders.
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
// ReadBody 读取请求体（限长保护）。
func ReadBody(c *gin.Context, limit int64) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	return io.ReadAll(c.Request.Body)
}
// DecodeJSON 解码 JSON 请求体到 dst（重复键按大小写折叠判定拒绝；拒绝未知字段）。
func DecodeJSON(c *gin.Context, dst any, limit int64) error {
	data, err := ReadBody(c, limit)
	if err != nil {
		return err
	}
	return DecodeBytes(data, dst)
}
// DecodeReader 从任意 reader 解码 JSON。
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
// DecodeBytes 解码字节切片 JSON。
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
// uniqueValue 递归校验 JSON 无重复键。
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
// foldedKey 字段名折叠（大小写不敏感匹配）。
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
