// 文件 ugb-server/internal/async/executor.go — IM 后台任务的有界执行器。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/async/executor.go
// 搜: async 自动回复 goroutine panic 有界队列 超时 丢弃 Submit AutoReplyMetrics
// API: （包内 API，无 HTTP 端点）
// ERR: （本文件无 response.Error/Failure 码）
package async

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Executor 结构体：有界后台执行器。
type Executor struct {
	name    string
	timeout time.Duration

	ctx    context.Context
	cancel context.CancelFunc
	queue  chan func(context.Context)
	wg     sync.WaitGroup
	// mu 保护 queue 的关闭：Submit 持读锁投递，Close 持写锁关闭，
	// 否则停机时并发 Submit 会向已关闭的 channel 发送而 panic（带崩消息主链路）。
	mu     sync.RWMutex
	closed bool

	submitted atomic.Uint64
	dropped   atomic.Uint64
	panics    atomic.Uint64
	inflight  atomic.Int64

	duration prometheus.Histogram
}

// New：创建执行器并拉起固定数量的 worker。
func New(name string, workers, queueSize int, timeout time.Duration) *Executor {
	if workers <= 0 {
		workers = 1
	}
	if queueSize <= 0 {
		queueSize = 1
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithCancel(context.Background())
	e := &Executor{
		name:    name,
		timeout: timeout,
		ctx:     ctx,
		cancel:  cancel,
		queue:   make(chan func(context.Context), queueSize),
		duration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:        "ugb_async_duration_seconds",
			Help:        "Background task duration in seconds per executor.",
			ConstLabels: prometheus.Labels{"executor": name},
			Buckets:     []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		}),
	}
	e.wg.Add(workers)
	for i := 0; i < workers; i++ {
		go e.worker()
	}
	return e
}

// Submit：非阻塞投递；队列已满直接丢弃并计数，绝不阻塞消息主链路。
func (e *Executor) Submit(task func(context.Context)) bool {
	if e == nil || task == nil {
		return false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.closed {
		return false
	}
	e.submitted.Add(1)
	select {
	case e.queue <- task:
		return true
	default:
		e.dropped.Add(1)
		slog.Warn("async task dropped", "executor", e.name, "reason", "queue_full", "submitted", e.submitted.Load(), "dropped", e.dropped.Load())
		return false
	}
}

// Close：停止接收新任务并等待在途任务结束；任务卡在不可中断的原生调用时按宽限超时返回，
// 否则优雅停机会被一个卡住的自动回复无限拖住。
func (e *Executor) Close() {
	if e == nil {
		return
	}
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	close(e.queue)
	e.mu.Unlock()
	e.cancel()
	done := make(chan struct{})
	go func() {
		e.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(e.timeout + time.Second):
		slog.Warn("async executor close timed out", "executor", e.name, "inFlight", e.inflight.Load())
	}
}

// Metrics：注册用的自描述指标（队列深度、丢弃、panic、在途）。
func (e *Executor) Metrics() []prometheus.Collector {
	if e == nil {
		return nil
	}
	name := e.name
	labels := prometheus.Labels{"executor": name}
	return []prometheus.Collector{
		e.duration,
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_async_queue_depth", Help: "Pending background tasks per executor.",
			ConstLabels: labels,
		}, func() float64 { return float64(len(e.queue)) }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "ugb_async_in_flight", Help: "Background tasks currently running per executor.",
			ConstLabels: labels,
		}, func() float64 { return float64(e.inflight.Load()) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_async_submitted_total", Help: "Background tasks submitted per executor.",
			ConstLabels: labels,
		}, func() float64 { return float64(e.submitted.Load()) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_async_dropped_total", Help: "Background tasks dropped because the queue was full.",
			ConstLabels: labels,
		}, func() float64 { return float64(e.dropped.Load()) }),
		prometheus.NewCounterFunc(prometheus.CounterOpts{
			Name: "ugb_async_panics_total", Help: "Background task panics recovered per executor.",
			ConstLabels: labels,
		}, func() float64 { return float64(e.panics.Load()) }),
	}
}

// Stats：测试与排障用的快照。
type Stats struct {
	Submitted  uint64
	Dropped    uint64
	Panics     uint64
	InFlight   int64
	QueueDepth int
}

// Stats：Stats 快照。
func (e *Executor) Stats() Stats {
	if e == nil {
		return Stats{}
	}
	return Stats{
		Submitted:  e.submitted.Load(),
		Dropped:    e.dropped.Load(),
		Panics:     e.panics.Load(),
		InFlight:   e.inflight.Load(),
		QueueDepth: len(e.queue),
	}
}

func (e *Executor) worker() {
	defer e.wg.Done()
	for task := range e.queue {
		e.run(task)
	}
}

// run：单任务兜底 panic，并给每次执行套上超时。
func (e *Executor) run(task func(context.Context)) {
	e.inflight.Add(1)
	defer e.inflight.Add(-1)
	defer func() {
		if recovered := recover(); recovered != nil {
			e.panics.Add(1)
			slog.Error("async task panicked", "executor", e.name, "panic", recovered, "stack", string(debug.Stack()))
		}
	}()
	started := time.Now()
	defer func() { e.duration.Observe(time.Since(started).Seconds()) }()
	ctx, cancel := context.WithTimeout(e.ctx, e.timeout)
	defer cancel()
	task(ctx)
}
