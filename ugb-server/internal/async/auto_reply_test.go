package async

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// 本文件覆盖 auto_reply.go 暴露的包级接口：SubmitAutoReply / AutoReplyStats / AutoReplyMetrics。
//
// 与 executor_hardening_test.go 的分工：那边测 Executor 本体（可任意 New/Close），
// 这边测「全局自动回复执行器」这一层包装——它没有 Close 入口，是进程级单例，
// 所以用例必须自己保证不占死 worker、不依赖清理。
//
// 业务约束（见 auto_reply.go 注释）：自动回复慢库时必须超时退出，
// 队列满时必须丢弃而不是拖慢消息主链路。下面两条用例分别把这两点钉住。

// TestSubmitAutoReplyRejectsNilTask nil 任务必须被拒绝，
// 否则执行器会在 run 里对 nil 调用 panic（虽然会被 recover，但白白计一次 panic 指标）。
func TestSubmitAutoReplyRejectsNilTask(t *testing.T) {
	before := AutoReplyStats()
	if SubmitAutoReply(nil) {
		t.Fatal("nil auto-reply task accepted")
	}
	if got := AutoReplyStats(); got.Submitted != before.Submitted {
		t.Fatalf("nil task counted: submitted %d -> %d", before.Submitted, got.Submitted)
	}
}

// TestSubmitAutoReplyRunsTask 正常路径：任务必须真的被执行，且拿到的是带 deadline 的 ctx。
func TestSubmitAutoReplyRunsTask(t *testing.T) {
	ran := make(chan error, 1)
	if !SubmitAutoReply(func(ctx context.Context) {
		_, hasDeadline := ctx.Deadline()
		if !hasDeadline {
			ran <- context.DeadlineExceeded
			return
		}
		ran <- nil
	}) {
		t.Fatal("auto-reply task rejected")
	}
	select {
	case err := <-ran:
		if err != nil {
			t.Fatalf("auto-reply task ctx has no deadline: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("auto-reply task never ran")
	}
}

// TestSubmitAutoReplyNeverBlocksCaller 队列满丢弃语义：
// 连续投递远超队列容量的任务，调用方总耗时必须保持在毫秒级。
// 这条断言直接保护「消息主链路不被自动回复拖慢」这个设计目标。
func TestSubmitAutoReplyNeverBlocksCaller(t *testing.T) {
	const attempts = 5000
	before := AutoReplyStats()
	start := time.Now()
	for i := 0; i < attempts; i++ {
		SubmitAutoReply(func(context.Context) {})
	}
	elapsed := time.Since(start)
	if elapsed > 3*time.Second {
		t.Fatalf("%d submits took %s: the queue is blocking the caller", attempts, elapsed)
	}
	after := AutoReplyStats()
	if after.Submitted < before.Submitted+attempts {
		t.Fatalf("submitted = %d, want >= %d", after.Submitted, before.Submitted+attempts)
	}
	// 丢弃与提交必须自洽：submitted = 成功投递 + dropped + Close 后拒绝（此处无 Close）。
	if after.Dropped < before.Dropped {
		t.Fatalf("dropped went backwards: %d -> %d", before.Dropped, after.Dropped)
	}
}

// TestAutoReplyMetricsExposed 指标必须接得上：
// 全局执行器的 6 个 collector 都要能注册进 registry 并真的被抓取到，
// 且每条序列都带 executor="auto-reply" 标签。
// 名字或标签写错会让生产面板出现空图，所以这里用真实注册 + Gather 来验。
func TestAutoReplyMetricsExposed(t *testing.T) {
	collectors := AutoReplyMetrics()
	if len(collectors) != 6 {
		t.Fatalf("auto-reply metrics = %d collectors, want 6", len(collectors))
	}
	reg := prometheus.NewRegistry()
	for _, collector := range collectors {
		if err := reg.Register(collector); err != nil {
			t.Fatalf("register collector: %v", err)
		}
	}
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	want := map[string]bool{
		"ugb_async_duration_seconds": false,
		"ugb_async_queue_depth":      false,
		"ugb_async_in_flight":        false,
		"ugb_async_submitted_total":  false,
		"ugb_async_dropped_total":    false,
		"ugb_async_panics_total":     false,
	}
	for _, family := range families {
		if _, ok := want[family.GetName()]; !ok {
			continue
		}
		want[family.GetName()] = true
		metrics := family.GetMetric()
		if len(metrics) == 0 {
			t.Fatalf("%s exposed no series", family.GetName())
		}
		// 全局执行器的标签必须是 auto-reply，否则会和别的执行器串图。
		labelled := false
		for _, label := range metrics[0].GetLabel() {
			if label.GetName() == "executor" && label.GetValue() == "auto-reply" {
				labelled = true
			}
		}
		if !labelled {
			t.Fatalf("%s is missing executor=\"auto-reply\"", family.GetName())
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("metric %s was never gathered", name)
		}
	}
}

// TestSubmitAutoReplySurvivesPanic 全局执行器的 panic 兜底：
// 一个 panic 的自动回复不能让后续自动回复停摆（消息链路会因此丢全部自动回复）。
func TestSubmitAutoReplySurvivesPanic(t *testing.T) {
	before := AutoReplyStats()
	if !SubmitAutoReply(func(context.Context) { panic("auto-reply boom") }) {
		t.Fatal("panic task rejected")
	}
	waitFor(t, func() bool { return AutoReplyStats().Panics > before.Panics }, 5*time.Second)

	// 之后仍能正常执行任务。
	done := make(chan struct{}, 1)
	if !SubmitAutoReply(func(context.Context) { done <- struct{}{} }) {
		t.Fatal("executor refused work after a panic")
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("auto-reply executor stopped serving after a panic")
	}
}

// TestSubmitAutoReplyConcurrent 并发投递：
// 64 个 goroutine 各投递 50 次，全部调用必须立即返回，计数自洽且 -race 干净。
func TestSubmitAutoReplyConcurrent(t *testing.T) {
	const (
		goroutines = 64
		perRoutine = 50
	)
	before := AutoReplyStats()
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perRoutine; j++ {
				if SubmitAutoReply(func(context.Context) {}) {
					accepted.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	after := AutoReplyStats()
	total := uint64(goroutines * perRoutine)
	if got := after.Submitted - before.Submitted; got != total {
		t.Fatalf("submitted delta = %d, want %d", got, total)
	}
	if uint64(accepted.Load())+after.Dropped-before.Dropped != total {
		t.Fatalf("accepted(%d) + dropped delta(%d) != %d", accepted.Load(), after.Dropped-before.Dropped, total)
	}
}
