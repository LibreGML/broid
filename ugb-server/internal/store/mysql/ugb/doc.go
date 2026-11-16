// Package ugb — Go 自有表实体（ugb_*）。
//
// 【Java对照】JPA @Entity；改字段必须走迁移。
// 【路由】—
// 【入口】各 *.go 模型；总览 doc.go
// 【表】ugb_* （新能力优先；历史表见 legacy）
// 【排查】字段对不上：看结构体 gorm 标签 + migrations。
package ugb
// LOC: ugb-server/internal/store/mysql/ugb/doc.go
// 搜: 实体 表 ugb_ Entity gorm
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
