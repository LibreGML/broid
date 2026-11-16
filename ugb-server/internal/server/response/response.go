package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const RequestIDKey = "requestID"

type Meta struct {
	RequestID  string      `json:"requestId"`
	Timestamp  string      `json:"timestamp"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

type Pagination struct {
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

type envelope struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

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

func Data(c *gin.Context, status int, data any) {
	c.JSON(status, envelope{Data: data, Meta: meta(c, nil)})
}

func Paged(c *gin.Context, status int, data any, nextCursor *string, hasMore bool) {
	c.JSON(status, envelope{Data: data, Meta: meta(c, &Pagination{NextCursor: nextCursor, HasMore: hasMore})})
}

func Error(c *gin.Context, status int, code, message string, details ...ErrorDetail) {
	c.JSON(status, errorEnvelope{Error: errorBody{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: RequestID(c),
	}})
}

func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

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
