// Package admin — 运营管理台 API。
//
// 【Java对照】后台 AdminController 集合；管理台 JWT。
// 【路由】/api/ugb/admin
// 【入口】register.go → handlers_*.go；鉴权 auth.go
// 【表】ugb_admin_* / ugb_media_audit / ugb_report …
// 【排查】无权限：CurrentAdmin / HasPerm；写操作查 AppendAudit。
package admin
// LOC: ugb-server/internal/admin/doc.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
