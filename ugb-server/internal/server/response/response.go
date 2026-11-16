package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)
// RequestIDKey 上下文请求 ID 键。
const RequestIDKey = "requestID"
// Meta 响应元信息（请求 ID + 分页）。
type Meta struct {
	RequestID  string      `json:"requestId"`
	Timestamp  string      `json:"timestamp"`
	Pagination *Pagination `json:"pagination,omitempty"`
}
// Pagination 游标分页信息。
type Pagination struct {
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}
// envelope 成功响应信封 {data}。
type envelope struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}
// ErrorDetail 错误字段明细。
type ErrorDetail struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}
// errorBody 错误体。
type errorBody struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Details   []ErrorDetail `json:"details,omitempty"`
	RequestID string        `json:"requestId"`
}
// errorEnvelope 错误信封 {error}。
type errorEnvelope struct {
	Error errorBody `json:"error"`
}
// Data 成功响应 {data:...}。
func Data(c *gin.Context, status int, data any) {
	c.JSON(status, envelope{Data: data, Meta: meta(c, nil)})
}
// Paged 游标分页成功响应。
func Paged(c *gin.Context, status int, data any, nextCursor *string, hasMore bool) {
	c.JSON(status, envelope{Data: data, Meta: meta(c, &Pagination{NextCursor: nextCursor, HasMore: hasMore})})
}
// Error 错误响应 {error:{code,message,...}}。
func Error(c *gin.Context, status int, code, message string, details ...ErrorDetail) {
	c.JSON(status, errorEnvelope{Error: errorBody{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: RequestID(c),
	}})
}
// NoContent 204 响应。
func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }
// RequestID 取当前请求 ID。
func RequestID(c *gin.Context) string {
	if value, ok := c.Get(RequestIDKey); ok {
		if id, ok := value.(string); ok && id != "" {
			return id
		}
	}
	return "unknown"
}
// meta 组装响应元信息。
func meta(c *gin.Context, pagination *Pagination) Meta {
	return Meta{
		RequestID:  RequestID(c),
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		Pagination: pagination,
	}
}
