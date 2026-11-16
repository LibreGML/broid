// Package response — 统一 JSON 信封。
//
// 【Java对照】ResponseBodyAdvice：成功 {data,meta}，失败 {error:{code,message,...}}。
// 【路由】（被所有 Handler 调用）
// 【入口】response.go：Data / Paged / Error / NoContent。
// 【表】—
// 【排查】前端报错先看 error.code 与 requestId（meta/error 内）。
package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const RequestIDKey = "requestID"

// Meta 响应元信息：requestId、时间戳、可选分页。
type Meta struct {
	RequestID  string      `json:"requestId"`
	Timestamp  string      `json:"timestamp"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// Pagination 游标分页（nextCursor + hasMore），不是页码分页。
type Pagination struct {
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

type envelope struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

// ErrorDetail 字段级错误，便于前端高亮表单项。
type ErrorDetail struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type errorBody struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Details   []ErrorDetail `json:"details,omitempty"`
	RequestID string        `json:"requestId"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

// Data 成功响应：HTTP 状态码 + {data, meta}。
func Data(c *gin.Context, status int, data any) {
	c.JSON(status, envelope{Data: data, Meta: meta(c, nil)})
}

// Paged 成功响应并带分页 meta。
func Paged(c *gin.Context, status int, data any, nextCursor *string, hasMore bool) {
	c.JSON(status, envelope{Data: data, Meta: meta(c, &Pagination{NextCursor: nextCursor, HasMore: hasMore})})
}

// Error 失败响应：{error:{code,message,details,requestId}}。
func Error(c *gin.Context, status int, code, message string, details ...ErrorDetail) {
	c.JSON(status, errorEnvelope{Error: errorBody{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: RequestID(c),
	}})
}

// NoContent 204，无响应体。
func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// RequestID 从 gin 上下文取请求 ID（中间件写入）。
func RequestID(c *gin.Context) string {
	if value, ok := c.Get(RequestIDKey); ok {
		if id, ok := value.(string); ok && id != "" {
			return id
		}
	}
	return "unknown"
}

func meta(c *gin.Context, pagination *Pagination) Meta {
	return Meta{
		RequestID:  RequestID(c),
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		Pagination: pagination,
	}
}
