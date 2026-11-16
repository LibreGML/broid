package user

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/user/errors.go — 本域错误类型/哨兵错误。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/user/errors.go
// 搜: 资料 主页 形象照 拉黑 PublicProfile updateInput Error
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// serviceError 结构体：service错误。
type serviceError struct {
	status                 int
	errorCode, reason, msg string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *serviceError) Error() string { return e.msg }

var (
	errProfileInvalid = &serviceError{400, "BAD_REQUEST", "USER_PROFILE_INVALID", "资料参数不正确，请至少提供一个合法字段"}
	errProfileSensitive = &serviceError{400, "BAD_REQUEST", "SENSITIVE_WORD", "包含违禁词，请修改后重试"}
	errAvatarInvalid  = &serviceError{400, "BAD_REQUEST", "USER_AVATAR_PRESET_INVALID", "头像不存在或已下架，请从平台预设头像中重新选择"}
	errAvatarAuditing = &serviceError{400, "BAD_REQUEST", "MEDIA_AUDIT_PENDING", "头像仍在审核中，请稍候再保存"}
	errAvatarBlocked  = &serviceError{400, "BAD_REQUEST", "MEDIA_AUDIT_BLOCKED", "头像未通过审核，请更换后重试"}
	errPhotoInvalid      = &serviceError{400, "BAD_REQUEST", "USER_PHOTO_INVALID", "照片不存在或不可用，请重新上传"}
	errPhotoAuditing     = &serviceError{400, "BAD_REQUEST", "MEDIA_AUDIT_PENDING", "照片仍在审核中，请稍候再添加"}
	errPhotoBlocked      = &serviceError{400, "BAD_REQUEST", "MEDIA_AUDIT_BLOCKED", "照片未通过审核，请更换后重试"}
	errPhotoLimit        = &serviceError{400, "BAD_REQUEST", "USER_PHOTO_LIMIT", "形象照片最多上传6张，请先删除后再上传"}
	errBackgroundInvalid = &serviceError{400, "BAD_REQUEST", "USER_BACKGROUND_INVALID", "主页背景不存在或不可用，请重新上传"}
	errBackgroundAuditing = &serviceError{400, "BAD_REQUEST", "MEDIA_AUDIT_PENDING", "主页背景仍在审核中，请稍候再保存"}
	errBackgroundBlocked  = &serviceError{400, "BAD_REQUEST", "MEDIA_AUDIT_BLOCKED", "主页背景未通过审核，请更换后重试"}
	errInvalidID      = &serviceError{400, "BAD_REQUEST", "", "实体 ID 格式不正确"}
	errUserMissing    = &serviceError{401, "UNAUTHORIZED", "AUTH_USER_NOT_FOUND", "登录用户不存在，请重新登录"}
	errDisabled       = &serviceError{401, "UNAUTHORIZED", "AUTH_ACCOUNT_DISABLED", "账号当前不可登录"}
	errNotFound       = &serviceError{404, "NOT_FOUND", "", "操作对象不存在"}
	errBlocked         = &serviceError{404, "NOT_FOUND", "", "用户不存在或不可访问"}
	errRelationPrivate = &serviceError{403, "RELATION_PRIVATE", "RELATION_PRIVATE", "对方未公开关注与粉丝列表"}
	errLocationInvalid = &serviceError{400, "VALIDATION_ERROR", "LOCATION_INVALID", "定位坐标不合法"}
)

// validationError：validation错误。
func validationError() *serviceError {
	return &serviceError{400, "VALIDATION_ERROR", "USER_PROFILE_INVALID", "资料参数不正确，请至少提供一个合法字段"}
}

// writeError：写入错误。
func writeError(c *gin.Context, err error) {
	var domain *serviceError
	if !errors.As(err, &domain) {
		domain = &serviceError{500, "INTERNAL_ERROR", "", "服务器内部错误"}
	}
	body := gin.H{
		"success":   false,
		"code":      domain.status,
		"error":     domain.errorCode,
		"message":   domain.msg,
		"path":      c.Request.URL.Path,
		"requestId": response.RequestID(c),
		"timestamp": time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}
	if domain.reason != "" {
		body["reason"] = domain.reason
	}
	c.AbortWithStatusJSON(domain.status, body)
}
