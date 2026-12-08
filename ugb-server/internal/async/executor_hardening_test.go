package async

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// 本文件补 internal/async 的工业级缺口：现有 executor_test.go 只覆盖了
// panic 恢复、队列满丢弃、Submit/Close 竞态、超时取消、计数各一条。
// 这里补边界值（0/负数容量）、nil 安全、并发压测、优雅停机 drain、
// 卡死任务宽限返回、指标采集一致性，以及 Close 后的准入控制。
// 用例全部串行执行（不使用 t.Parallel）：执行器指标名是包级常量，
// 并行注册同一个 registry 会互相冲突。

// TestNewNormalizesDegenerateParameters 覆盖 New 的边界入参：
// workers/queueSize/timeout 传 0 或负数时必须归一化成可用值，
// 否则执行器一创建就没人消费（死锁）或容量为零（任务全丢）。
func TestNewNormalizesDegenerateParameters(t *testing.T) {
	for _, tc := range []struct {
		name    string
		workers int
		queue   int
		timeout time.Duration
	}{
		{"all-zero", 0, 0, 0},
		{"negative", -3, -8, -time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := New("test-normalize-"+tc.name, tc.workers, tc.queue, tc.timeout)
			defer e.Close()
			// timeout<=0 归一化为 5s：否则每个任务一入队就立即超时。
			if e.timeout != 5*time.Second {
				t.Fatalf("timeout = %s, want default 5s", e.timeout)
			}
			// queueSize<=0 归一化为 1：0 容量会让所有投递直接落进 default 分支。
			if got := cap(e.queue); got != 1 {
				t.Fatalf("queue cap = %d, want 1", got)
			}
			var ran atomic.Int32
			release := make(chan struct{})
			// 第一个任务占住唯一 worker。
			if !e.Submit(func(context.Context) { <-release; ran.Add(1) }) {
				t.Fatal("first submit rejected")
			}
			waitFor(t, func() bool { return e.Stats().InFlight == 1 }, 2*time.Second)
			// 第二个占住唯一队列槽。
			if !e.Submit(func(context.Context) { ran.Add(1) }) {
				t.Fatal("queued slot rejected")
			}
			// 第三个必须被丢弃，而不是阻塞消息主链路。
			if e.Submit(func(context.Context) { ran.Add(1) }) {
				t.Fatal("third submit accepted into a 1-slot queue")
			}
			close(release)
			waitFor(t, func() bool { return ran.Load() == 2 }, 2*time.Second)
		})
	}
}

// TestNilExecutorAndNilTaskAreSafe 覆盖 nil 入参：
// 调用方拿到 (*Executor)(nil) 或误传 nil task 时不能 panic 带崩进程。
func TestNilExecutorAndNilTaskAreSafe(t *testing.T) {
	var nilExecutor *Executor
	if nilExecutor.Submit(func(context.Context) {}) {
		t.Fatal("nil executor accepted a task")
	}
	nilExecutor.Close() // 必须是无操作，不能 panic
	if nilExecutor.Metrics() != nil {
		t.Fatal("nil executor exposed metrics")
	}
	if got := nilExecutor.Stats(); got != (Stats{}) {
		t.Fatalf("nil executor stats = %+v, want zero value", got)
	}

	e := New("test-nil-task", 1, 4, time.Second)
	defer e.Close()
	if e.Submit(nil) {
		t.Fatal("nil task accepted")
	}
	// nil task 被拒绝时不能污染 submitted 计数，否则指标会虚高。
	if got := e.Stats().Submitted; got != 0 {
		t.Fatalf("nil task counted as submitted: %d", got)
	}
}

// TestConcurrentSubmitDropsInsteadOfBlocking 并发压测「队列满即丢弃」：
// 400 个 goroutine 同时投递，断言投递不阻塞、接受数不超过
// workers+queueSize 的硬上界、且 submitted/dropped 计数自洽。
func TestConcurrentSubmitDropsInsteadOfBlocking(t *testing.T) {
	const (
		workers   = 2
		queueSize = 8
		attempts  = 400
	)
	release := make(chan struct{})
	// 用 Once 关闭：测试中途要放行一次验证 in_flight 归零，defer 里还会再放行一次，
	// 直接 close 两次会 panic。
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	e := New("test-concurrent-drop", workers, queueSize, 5*time.Second)
	defer func() {
		releaseAll()
		e.Close()
	}()

	var accepted, rejected atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e.Submit(func(context.Context) { <-release }) {
				accepted.Add(1)
				return
			}
			rejected.Add(1)
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	// 投递路径只做一次 select，400 次并发必须在毫秒级完成。
	if elapsed > 2*time.Second {
		t.Fatalf("concurrent submits blocked for %s", elapsed)
	}
	got := accepted.Load()
	if got < 1 {
		t.Fatal("no task was accepted at all")
	}
	// 硬上界：2 个 worker 各卡住 1 个任务，队列最多再排 8 个。
	if max := int64(workers + queueSize); got > max {
		t.Fatalf("accepted %d tasks, exceeds capacity bound %d", got, max)
	}
	if rejected.Load() != attempts-got {
		t.Fatalf("accepted+rejected = %d, want %d", got+rejected.Load(), attempts)
	}
	st := e.Stats()
	if st.Submitted != attempts {
		t.Fatalf("submitted = %d, want %d", st.Submitted, attempts)
	}
	// 被丢弃的任务也计入 submitted（Submit 先自增再 select），
	// 所以 dropped 必须等于 submitted 减去成功数。
	if st.Dropped != uint64(attempts-got) {
		t.Fatalf("dropped = %d, want %d", st.Dropped, attempts-got)
	}
	// 释放所有任务后不能有 in_flight 泄漏。
	releaseAll()
	waitFor(t, func() bool { return e.Stats().InFlight == 0 }, 3*time.Second)
}

// TestSubmitCloseRaceStress 是现有 TestSubmitConcurrentWithCloseDoesNotPanic 的加压版：
// 更多轮次、更多 goroutine、更长的投递窗口，并在 -race 下验证
// 「向已关闭 channel 发送」这个 panic 已被 mu 读写锁彻底堵住。
func TestSubmitCloseRaceStress(t *testing.T) {
	const (
		rounds       = 40
		goroutines   = 12
		perGoroutine = 200
	)
	for round := 0; round < rounds; round++ {
		e := New("test-race-stress", 3, 8, 200*time.Millisecond)
		var accepted atomic.Int64
		var wg sync.WaitGroup
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < perGoroutine; j++ {
					if e.Submit(func(context.Context) {}) {
						accepted.Add(1)
					}
				}
			}()
		}
		// 在提交进行到一半时关闭，制造 Submit 与 Close 的交错窗口。
		time.Sleep(time.Millisecond)
		e.Close()
		wg.Wait()
		e.Close() // 幂等：重复 Close 不能 panic 也不能二次 close channel

		if e.Submit(func(context.Context) {}) {
			t.Fatalf("round %d: submit accepted after Close", round)
		}
		st := e.Stats()
		// 不变量：只有进入 select 的投递才计入 submitted；
		// 因此 submitted == 成功数 + dropped，Close 后直接拒绝的投递不计入。
		if st.Submitted != uint64(accepted.Load())+st.Dropped {
			t.Fatalf("round %d: submitted=%d accepted=%d dropped=%d", round, st.Submitted, accepted.Load(), st.Dropped)
		}
	}
}

// TestTaskTimeoutCancelsContextAndKeepsServing 验证超时只作用于单次执行：
// 超时任务的 ctx 必须收到 DeadlineExceeded，且后续任务拿到的是全新未过期的 ctx。
func TestTaskTimeoutCancelsContextAndKeepsServing(t *testing.T) {
	e := New("test-timeout-hardening", 1, 4, 60*time.Millisecond)
	defer e.Close()

	timedOut := make(chan error, 1)
	if !e.Submit(func(ctx context.Context) {
		<-ctx.Done()
		timedOut <- ctx.Err()
	}) {
		t.Fatal("submit rejected")
	}
	select {
	case err := <-timedOut:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("task ctx error = %v, want DeadlineExceeded", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed-out task never observed cancellation")
	}

	// 超时任务退出后执行器必须还能接活，且新任务不能继承已取消的 ctx。
	next := make(chan error, 1)
	if !e.Submit(func(ctx context.Context) { next <- ctx.Err() }) {
		t.Fatal("executor refused work after a timed-out task")
	}
	select {
	case err := <-next:
		if err != nil {
			t.Fatalf("next task inherited a cancelled ctx: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("next task never ran")
	}
	waitFor(t, func() bool { return e.Stats().InFlight == 0 }, 2*time.Second)
}

// TestPanicRecoveryKeepsExecutorServing 连续 panic 压测：
// 每个 panic 都要被计数、不能泄漏 in_flight、更不能让 worker 退出。
func TestPanicRecoveryKeepsExecutorServing(t *testing.T) {
	const panics = 5
	e := New("test-panic-hardening", 1, 8, time.Second)
	defer e.Close()

	for i := 0; i < panics; i++ {
		i := i
		if !e.Submit(func(context.Context) { panic(fmt.Sprintf("boom-%d", i)) }) {
			t.Fatalf("submit %d rejected", i)
		}
	}
	waitFor(t, func() bool { return e.Stats().Panics == panics }, 3*time.Second)

	var served atomic.Int32
	if !e.Submit(func(context.Context) { served.Add(1) }) {
		t.Fatal("executor dead after repeated panics")
	}
	waitFor(t, func() bool { return served.Load() == 1 }, 2*time.Second)
	// panic 路径的 defer 顺序必须保证 in_flight 归零，否则优雅停机会被永久拖住。
	if st := e.Stats(); st.InFlight != 0 {
		t.Fatalf("in_flight leaked after panics: %d", st.InFlight)
	}
}

// TestCloseDrainsQueuedTasks 验证优雅停机语义：
// Close 停止接收新任务，但已经排队的任务要跑完，不能半途丢弃。
func TestCloseDrainsQueuedTasks(t *testing.T) {
	const queued = 20
	e := New("test-drain", 1, 32, 2*time.Second)
	release := make(chan struct{})
	var done atomic.Int32

	if !e.Submit(func(context.Context) { <-release; done.Add(1) }) {
		t.Fatal("blocking task rejected")
	}
	waitFor(t, func() bool { return e.Stats().InFlight == 1 }, 2*time.Second)
	for i := 0; i < queued; i++ {
		if !e.Submit(func(context.Context) { done.Add(1) }) {
			t.Fatalf("queued task %d rejected", i)
		}
	}

	closed := make(chan struct{})
	go func() {
		e.Close()
		close(closed)
	}()
	// 放行阻塞任务后，worker 应把队列里的 20 个任务全部消费完再退出。
	close(release)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not return after the queue drained")
	}
	if got := done.Load(); got != queued+1 {
		t.Fatalf("drained %d tasks, want %d", got, queued+1)
	}
}

// TestCloseReturnsWithinGraceWhenTaskIgnoresCancellation 覆盖最坏停机场景：
// 任务卡在不可中断的原生调用里，Close 必须按 timeout+1s 宽限返回，
// 而不是让进程停机无限挂起。
func TestCloseReturnsWithinGraceWhenTaskIgnoresCancellation(t *testing.T) {
	e := New("test-stuck-task", 1, 4, 80*time.Millisecond)
	stuck := make(chan struct{})
	defer close(stuck) // 测试结束前放行，避免 worker goroutine 泄漏到后续用例
	if !e.Submit(func(context.Context) { <-stuck }) {
		t.Fatal("stuck task rejected")
	}
	waitFor(t, func() bool { return e.Stats().InFlight == 1 }, 2*time.Second)

	start := time.Now()
	e.Close()
	elapsed := time.Since(start)
	if elapsed > 3*time.Second {
		t.Fatalf("Close blocked %s on a stuck task (grace budget exceeded)", elapsed)
	}
	if elapsed < 50*time.Millisecond {
		t.Fatalf("Close returned in %s without honouring the grace window", elapsed)
	}
}

// TestSubmitAfterCloseIsRejectedWithoutCounting 覆盖「准入控制」：
// 已关闭的执行器必须拒绝新任务，且拒绝动作不能污染 submitted 指标。
func TestSubmitAfterCloseIsRejectedWithoutCounting(t *testing.T) {
	e := New("test-closed-submit", 1, 4, time.Second)
	e.Close()
	if e.Submit(func(context.Context) {}) {
		t.Fatal("closed executor accepted a task")
	}
	if got := e.Stats().Submitted; got != 0 {
		t.Fatalf("rejected submit counted as submitted: %d", got)
	}
	e.Close() // 重复 Close 必须幂等
}

// metricValue 从 registry 里按名字取单条 gauge/counter 的值。
// 直接断言指标值而不是「collector 数量非零」，避免指标接线错误时测试仍然通过。
func metricValue(t *testing.T, reg *prometheus.Registry, name string) float64 {
	t.Helper()
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		metrics := family.GetMetric()
		if len(metrics) != 1 {
			t.Fatalf("%s exposed %d series, want 1", name, len(metrics))
		}
		switch {
		case metrics[0].Gauge != nil:
			return metrics[0].Gauge.GetValue()
		case metrics[0].Counter != nil:
			return metrics[0].Counter.GetValue()
		default:
			t.Fatalf("%s is neither a gauge nor a counter", name)
		}
	}
	t.Fatalf("metric %s was not registered", name)
	return 0
}

// TestMetricsReportCountersConsistently 校验自描述指标真的接对了：
// 成功、丢弃、panic 三条路径的计数必须和 Stats() 快照一致。
func TestMetricsReportCountersConsistently(t *testing.T) {
	e := New("test-metrics", 1, 1, 200*time.Millisecond)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseAll := func() { releaseOnce.Do(func() { close(release) }) }
	defer func() {
		releaseAll()
		e.Close()
	}()

	// 一个占住 worker 的任务 + 一个占满队列槽的任务 + 一个必须被丢弃的任务。
	if !e.Submit(func(context.Context) { <-release }) {
		t.Fatal("worker task rejected")
	}
	waitFor(t, func() bool { return e.Stats().InFlight == 1 }, 2*time.Second)
	if !e.Submit(func(context.Context) {}) {
		t.Fatal("queue task rejected")
	}
	if e.Submit(func(context.Context) {}) {
		t.Fatal("expected the third submit to be dropped")
	}

	collectors := e.Metrics()
	if len(collectors) != 6 {
		t.Fatalf("metrics collectors = %d, want 6", len(collectors))
	}
	reg := prometheus.NewRegistry()
	for _, collector := range collectors {
		if err := reg.Register(collector); err != nil {
			t.Fatalf("register collector: %v", err)
		}
	}
	// 三次投递都计入 submitted（丢弃也计数）。
	if got := metricValue(t, reg, "ugb_async_submitted_total"); got != 3 {
		t.Fatalf("submitted_total = %v, want 3", got)
	}
	if got := metricValue(t, reg, "ugb_async_dropped_total"); got != 1 {
		t.Fatalf("dropped_total = %v, want 1", got)
	}
	if got := metricValue(t, reg, "ugb_async_in_flight"); got != 1 {
		t.Fatalf("in_flight = %v, want 1", got)
	}
	if got := metricValue(t, reg, "ugb_async_queue_depth"); got != 1 {
		t.Fatalf("queue_depth = %v, want 1", got)
	}
	if got := metricValue(t, reg, "ugb_async_panics_total"); got != 0 {
		t.Fatalf("panics_total = %v, want 0", got)
	}

	// panic 计数单独验证一次，确认 gauge/counter 接线没有写错名字。
	releaseAll()
	waitFor(t, func() bool { return e.Stats().InFlight == 0 }, 3*time.Second)
	if !e.Submit(func(context.Context) { panic("metrics-panic") }) {
		t.Fatal("panic task rejected")
	}
	waitFor(t, func() bool { return e.Stats().Panics == 1 }, 2*time.Second)
	if got := metricValue(t, reg, "ugb_async_panics_total"); got != 1 {
		t.Fatalf("panics_total = %v, want 1", got)
	}
}

// TestStatsSnapshotReflectsLifecycle 用一次完整生命周期校验快照字段，
// 防止以后给 Stats 加字段却忘了在快照里赋值（静默零值）。
func TestStatsSnapshotReflectsLifecycle(t *testing.T) {
	e := New("test-stats-snapshot", 1, 2, time.Second)
	defer e.Close()
	release := make(chan struct{})
	defer close(release)

	// 1 个任务占住 worker，容量 2 的队列再排满 2 个，第 4 次投递才会被丢弃。
	e.Submit(func(context.Context) { <-release })
	waitFor(t, func() bool { return e.Stats().InFlight == 1 }, 2*time.Second)
	e.Submit(func(context.Context) {})
	e.Submit(func(context.Context) {})
	e.Submit(func(context.Context) {}) // 队列已满，丢弃

	st := e.Stats()
	if st.Submitted != 4 || st.Dropped != 1 || st.InFlight != 1 || st.QueueDepth != 2 || st.Panics != 0 {
		t.Fatalf("unexpected stats snapshot: %+v", st)
	}
}
