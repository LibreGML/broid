// Package legacy — 历史业务表模型（会话/用户/社交等）。
//
// 【Java对照】JPA Entity；表名来自早期栈，现网仅 Go 使用（原 Nest 已下线）。
// 【路由】—
// 【入口】conversation.go / user.go / social.go …
// 【表】Conversation / User 等历史表
// 【排查】结构变更走迁移（docs/08）；勿再按「Nest 共库」假设排障。
package legacy

// LOC: ugb-server/internal/store/mysql/legacy/doc.go
// 搜: legacy 历史表 Conversation User 会话
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
