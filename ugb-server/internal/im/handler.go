// Package im — 腾讯云 IM 账号与回调。
//
// 【Java对照】IM 开放平台适配层。
// 【路由】/api/integrations/im ；callback /api/integrations/im/callback
// 【入口】handler.go / callback.go
// 【表】IM 侧账号映射
// 【排查】收不到 IM：回调 URL/签名；账号导入 accounts。
package im

import (
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/im/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/im/handler.go
// 搜: IM 腾讯云 回调 账号导入 im rest error TIM destroy_group TENCENT_IM_SDK_APP_ID TENCENT_IM_SECRET_KEY TENCENT_IM_CALLBACK_TOKEN envelope CurrentUserID Register /api/integrations/im AUTH_SESSION_INVALID IM_ACCOUNTS_UNAVAILABLE IM...
// API: /api/integrations/im
// ERR: AUTH_SESSION_INVALID IM_ACCOUNTS_UNAVAILABLE IM_IMPORT_FAILED IM_VENDOR_CONFIG_MISSING NOT_FOUND VALIDATION_FAILED
// CurrentUserID：Current用户ID。
type CurrentUserID func(*gin.Context) (int64, bool)

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/integrations/im。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, requireAuth gin.HandlerFunc, currentUserID CurrentUserID, validators ...AccountValidator) {
	group := router.Group("/api/integrations/im")
	group.Use(requireAuth)
	handle := func(c *gin.Context) {
		userID, ok := currentUserID(c)
		if !ok || userID <= 0 {
			response.Error(c, http.StatusUnauthorized, "AUTH_SESSION_INVALID", "登录已失效，请重新登录")
			return
		}
		credential, err := service.GenUserSig(userID)
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, "IM_VENDOR_CONFIG_MISSING", "腾讯 IM 服务暂不可用")
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, credential)
	}
	// /usersig is the exact Nest compatibility route. Keep the documented
	// hyphenated alias so existing UGB clients do not need a flag-day change.
	group.GET("/usersig", handle)
	group.GET("/user-sig", handle)
	group.POST("/ensure-accounts", func(c *gin.Context) {
		userID, ok := currentUserID(c)
		if !ok || userID <= 0 {
			response.Error(c, http.StatusUnauthorized, "AUTH_SESSION_INVALID", "登录已失效，请重新登录")
			return
		}
		var body struct {
			UserIDs []string `json:"userIds"`
		}
		if securejson.Bind(c, &body) != nil || len(body.UserIDs) > 50 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求参数不合法")
			return
		}
		ids := make([]int64, 0, len(body.UserIDs)+1)
		ids = append(ids, userID)
		seen := map[int64]bool{userID: true}
		for _, raw := range body.UserIDs {
			raw = strings.TrimSpace(raw)
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "用户 ID 不合法")
				return
			}
			if !seen[id] {
				ids = append(ids, id)
				seen[id] = true
			}
		}
		if len(validators) > 0 && validators[0] != nil {
			allowed, err := validators[0](c.Request.Context(), userID, ids)
			if err != nil {
				response.Error(c, http.StatusServiceUnavailable, "IM_ACCOUNTS_UNAVAILABLE", "账号检查暂不可用")
				return
			}
			if !allowed {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "用户不存在")
				return
			}
		} else if len(ids) > 1 {
			response.Error(c, http.StatusServiceUnavailable, "IM_ACCOUNTS_UNAVAILABLE", "账号检查暂不可用")
			return
		}
		imported := make([]string, 0, len(ids))
		for _, id := range ids {
			wire := service.WireUserID(id)
			if err := service.ImportAccount(wire, ""); err != nil {
				response.Error(c, http.StatusBadGateway, "IM_IMPORT_FAILED", "IM 账号导入失败，请稍后重试")
				return
			}
			imported = append(imported, wire)
		}
		response.Data(c, http.StatusOK, gin.H{"ok": true, "accounts": imported})
	})
}
