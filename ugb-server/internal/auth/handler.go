package auth

import (
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/auth/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/handler.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt Register /api/auth /api/ugb/mine/password VALIDATION_ERROR
// API: /api/auth /api/ugb/mine/password
// ERR: VALIDATION_ERROR
var phonePattern = regexp.MustCompile(`^1[3-9][0-9]{9}$`)
var codePattern = regexp.MustCompile(`^[0-9]{6}$`)
var consentPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-(?:draft\.)?\d+$`)

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ s *Service }

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/auth、/api/ugb/mine/password。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, s *Service) {
	h := handler{s}
	group := router.Group("/api/auth")
	group.GET("/capabilities", h.capabilities)
	group.POST("/sms/send", h.send)
	group.POST("/sms/login", h.login)
	group.POST("/password/login", h.passwordLogin)
	group.POST("/password/register", h.passwordRegister)
	group.POST("/refresh", h.refresh)
	protected := group.Group("")
	protected.Use(s.RequireAuth())
	protected.POST("/logout", h.logout)
	protected.GET("/me", h.me)
	protected.GET("/sessions", h.sessions)
	protected.DELETE("/sessions/others", h.revokeOthers)
	protected.DELETE("/sessions/:id", h.revoke)
	protected.DELETE("/sessions", h.revokeAll)
	protected.POST("/password", h.changePassword)
	router.POST("/api/ugb/mine/password", s.RequireAuth(), h.changePassword)
}

// capabilities：capabilities（见实现）。
func (h handler) capabilities(c *gin.Context) {
	smsEnabled := h.s.sms != nil || h.s.cfg.SmsDevFixedCode != ""
	state := "DISABLED"
	if smsEnabled {
		state = "AVAILABLE"
	}
	c.JSON(200, gin.H{
		"wechat":   gin.H{"enabled": false, "state": "DISABLED"},
		"sms":      gin.H{"enabled": smsEnabled, "state": state},
		"password": gin.H{"enabled": true, "state": "AVAILABLE"},
	})
}
// send：发送。
func (h handler) send(c *gin.Context) {
	var in struct {
		Phone string `json:"phone"`
	}
	if securejson.Bind(c, &in) != nil || !phonePattern.MatchString(in.Phone) {
		WriteError(c, &Error{Status: 400, Code: "VALIDATION_ERROR", Reason: "AUTH_PHONE_INVALID", Message: "手机号格式不正确"})
		return
	}
	if err := h.s.limit(c, "sms-ip", c.ClientIP(), 30, time.Hour); err != nil {
		WriteError(c, err)
		return
	}
	result, err := h.s.SendCode(c, in.Phone)
	h.write(c, http.StatusCreated, result, err)
}
// login：登录。
func (h handler) login(c *gin.Context) {
	var in LoginInput
	if securejson.Bind(c, &in) != nil || !phonePattern.MatchString(in.Phone) || !codePattern.MatchString(in.Code) || len(in.Device) > 200 || len(in.ClientVersion) < 1 || len(in.ClientVersion) > 64 || !consentPattern.MatchString(in.UserAgreementVersion) || !consentPattern.MatchString(in.PrivacyPolicyVersion) {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	result, err := h.s.Login(c, in)
	h.write(c, 200, result, err)
}
// passwordLogin：密码登录。
func (h handler) passwordLogin(c *gin.Context) {
	var in PasswordLoginInput
	if securejson.Bind(c, &in) != nil || !phonePattern.MatchString(in.Phone) || !validPassword(in.Password) || len(in.Device) > 200 || len(in.ClientVersion) < 1 || len(in.ClientVersion) > 64 || !consentPattern.MatchString(in.UserAgreementVersion) || !consentPattern.MatchString(in.PrivacyPolicyVersion) {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	if err := h.s.limit(c, "pwd-login-ip", c.ClientIP(), 20, 10*time.Minute); err != nil {
		WriteError(c, err)
		return
	}
	result, err := h.s.PasswordLogin(c, in)
	h.write(c, 200, result, err)
}
// passwordRegister：密码注册。
func (h handler) passwordRegister(c *gin.Context) {
	var in PasswordLoginInput
	if securejson.Bind(c, &in) != nil || !phonePattern.MatchString(in.Phone) || !validPassword(in.Password) || !codePattern.MatchString(in.Code) || len(in.Device) > 200 || len(in.ClientVersion) < 1 || len(in.ClientVersion) > 64 || !consentPattern.MatchString(in.UserAgreementVersion) || !consentPattern.MatchString(in.PrivacyPolicyVersion) {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	if err := h.s.limit(c, "pwd-register-ip", c.ClientIP(), 10, 10*time.Minute); err != nil {
		WriteError(c, err)
		return
	}
	result, err := h.s.PasswordRegister(c, in)
	h.write(c, 201, result, err)
}
// refresh：刷新令牌。
func (h handler) refresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
		Device       string `json:"device"`
		RequestID    string `json:"requestId"`
	}
	if securejson.Bind(c, &in) != nil || len(in.RefreshToken) < 20 || len(in.RefreshToken) > 500 || len(in.Device) > 200 {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	if err := h.s.limit(c, "refresh-ip", c.ClientIP(), 60, 10*time.Minute); err != nil {
		WriteError(c, err)
		return
	}
	result, err := h.s.RefreshWithRequest(c, in.RefreshToken, in.Device, in.RequestID)
	h.write(c, 201, result, err)
}
// logout：登出。
func (h handler) logout(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	// Native clients already authenticate this request and historically send no body.
	// An omitted refresh token can only revoke that authenticated session family.
	if c.Request.ContentLength != 0 && securejson.Bind(c, &in) != nil {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	if in.RefreshToken != "" && (len(in.RefreshToken) < 20 || len(in.RefreshToken) > 500) {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	actor := CurrentUser(c)
	if actor.SessionID <= 0 && in.RefreshToken == "" {
		WriteError(c, errInvalidSession)
		return
	}
	result, err := h.s.Logout(c, actor.ID, in.RefreshToken, actor.SessionID)
	h.write(c, 201, result, err)
}
// me：当前用户。
func (h handler) me(c *gin.Context) {
	result, err := h.s.Me(c, CurrentUser(c).ID)
	h.write(c, 200, result, err)
}
// sessions：会话。
func (h handler) sessions(c *gin.Context) {
	actor := CurrentUser(c)
	result, err := h.s.Sessions(c, actor.ID, actor.SessionID)
	h.write(c, 200, result, err)
}
// revoke：吊销。
func (h handler) revoke(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		WriteError(c, failure(400, "INVALID_ENTITY_ID", "实体 ID 格式不正确"))
		return
	}
	actor := CurrentUser(c)
	result, serviceErr := h.s.RevokeSession(c, actor.ID, id, actor.SessionID)
	h.write(c, 200, result, serviceErr)
}
// revokeAll：吊销All。
func (h handler) revokeAll(c *gin.Context) {
	result, err := h.s.RevokeAll(c, CurrentUser(c).ID)
	h.write(c, 200, result, err)
}
// revokeOthers：吊销Others。
func (h handler) revokeOthers(c *gin.Context) {
	result, err := h.s.RevokeOthers(c, CurrentUser(c))
	h.write(c, 200, result, err)
}
// changePassword：change密码。
func (h handler) changePassword(c *gin.Context) {
	var in ChangePasswordInput
	if securejson.Bind(c, &in) != nil {
		WriteError(c, failure(400, "VALIDATION_FAILED", "请求参数不合法"))
		return
	}
	if err := h.s.ChangePassword(c.Request.Context(), CurrentUser(c), in); err != nil {
		WriteError(c, err)
		return
	}
	result := map[string]any{"ok": true, "revokedOthers": true}
	if c.FullPath() == "/api/ugb/mine/password" {
		response.Data(c, 200, result)
	} else {
		h.write(c, 200, result, nil)
	}
}
// write：写入。
func (h handler) write(c *gin.Context, status int, result any, err error) {
	if err != nil {
		WriteError(c, err)
		return
	}
	c.JSON(status, result)
}
