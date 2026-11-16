// Package auth — App 登录、会话、令牌。
//
// 【Java对照】Security Filter + TokenService。
// 【路由】/api/auth ；另有 /api/ugb/mine/password
// 【入口】handler.go → 会话相关实现文件。
// 【表】ugb_auth_session 等
// 【排查】搜 session / RevokeOthers / JWT；踢下线查 Revoke。
package auth
