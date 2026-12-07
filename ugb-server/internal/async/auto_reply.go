// 文件 ugb-server/internal/async/auto_reply.go — 自动回复专用执行器。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/async/auto_reply.go
// 搜: auto-reply 自动回复 goroutine 有界 超时 SubmitAutoReply AutoReplyMetrics
// API: （包内 API，无 HTTP 端点）
// ERR: （本文件无 response.Error/Failure 码）
package async

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// 自动回复会读写会员配置、Redis 冷却键和消息表，慢库时必须让它超时退出，
// 而不是无限占着连接池；队列满时丢弃而不是拖慢消息主链路。
const (
	autoReplyWorkers   = 4
	autoReplyQueueSize = 512
	autoReplyTimeout   = 5 * time.Second
)

var autoReplyExecutor = New("auto-reply", autoReplyWorkers, autoReplyQueueSize, autoReplyTimeout)

// SubmitAutoReply：把一次自动回复交给有界执行器。
func SubmitAutoReply(task func(context.Context)) bool {
	return autoReplyExecutor.Submit(task)
}

// AutoReplyMetrics：自动回复执行器指标，供 server 注册。
func AutoReplyMetrics() []prometheus.Collector {
	return autoReplyExecutor.Metrics()
}

// AutoReplyStats：自动回复执行器快照（测试与排障）。
func AutoReplyStats() Stats {
	return autoReplyExecutor.Stats()
}
