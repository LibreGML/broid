package admin

import (
	"context"
	"testing"
	"time"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// TestCosAuditCallbackIdempotent：同一个审核任务重复回调只生效一次。
// 重复回调若每次新建 audit 行，运营队列会被同一张图刷屏，媒体也会被反复改状态。
func TestCosAuditCallbackIdempotent(t *testing.T) {
	db := openAdminFixture(t, "cos_callback_idempotent")
	now := time.Now().UTC()
	media := ugb.Media{OwnerUserID: 9, Kind: "trend", Path: "trend/2026/12/05/a.png",
		Mime: "image/png", Size: 1, Status: "AUDITING", ObjectKey: "posts/images/a.png",
		CreatedAt: now, UpdatedAt: now}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	notice := ugbcos.AuditNotice{
		ObjectKey: "posts/images/a.png", State: "Success", Result: 0,
		JobID: "job-9", Label: "porn",
	}
	ctx := context.Background()
	if err := applyCosAuditNotice(ctx, db, notice, AuditSideEffects{}); err != nil {
		t.Fatal(err)
	}
	var updated ugb.Media
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Status != "NORMAL" {
		t.Fatalf("status=%s", updated.Status)
	}
	// 同一结论重复回调：不再改行、不再新建。
	if err := applyCosAuditNotice(ctx, db, notice, AuditSideEffects{}); err != nil {
		t.Fatal(err)
	}
	var audits int64
	if err := db.Model(&MediaAudit{}).Where("object_key = ?", notice.ObjectKey).Count(&audits).Error; err != nil || audits != 1 {
		t.Fatalf("audit rows=%d err=%v", audits, err)
	}
	// 相反结论（BLOCK）也必须保留首个结论，不能翻转已放行的媒体。
	if err := applyCosAuditNotice(ctx, db, ugbcos.AuditNotice{
		ObjectKey: "posts/images/a.png", State: "Success", Result: 1, JobID: "job-9", Label: "porn",
	}, AuditSideEffects{}); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Status != "NORMAL" {
		t.Fatalf("flipped to %s", updated.Status)
	}
	if err := db.Model(&MediaAudit{}).Where("object_key = ?", notice.ObjectKey).Count(&audits).Error; err != nil || audits != 1 {
		t.Fatalf("conflicting callback inserted rows=%d err=%v", audits, err)
	}
}

// TestReconcileStuckCount：对账窗口内的卡死条数要能被 gauge 读到。
func TestReconcileStuckCount(t *testing.T) {
	db := openAdminFixture(t, "stuck_count")
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 2; i++ {
		media := ugb.Media{OwnerUserID: 9, Kind: "avatar", Path: "avatar/2026/12/05/" + string(rune('a'+i)) + ".png",
			Mime: "image/png", Size: 1, Status: "AUDITING",
			CreatedAt: now.Add(-20 * time.Minute), UpdatedAt: now.Add(-20 * time.Minute)}
		if err := db.Create(&media).Error; err != nil {
			t.Fatal(err)
		}
	}
	r := NewMediaAuditReconciler(db, nil, "", &fakeMediaMetrics{}, AuditSideEffects{})
	r.SetNow(func() time.Time { return now })
	n, err := r.StuckMediaCount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("stuck=%d want=2", n)
	}
}
