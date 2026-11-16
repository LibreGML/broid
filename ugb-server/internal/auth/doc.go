// Package auth — App 登录、会话、令牌。
//
// 【Java对照】Security Filter + TokenService。
// 【路由】/api/auth ；另有 /api/ugb/mine/password
// 【入口】handler.go → 会话相关实现文件。
// 【表】ugb_auth_session 等
// 【排查】搜 session / RevokeOthers / JWT；踢下线查 Revoke。
package auth
// LOC: ugb-server/internal/auth/doc.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
