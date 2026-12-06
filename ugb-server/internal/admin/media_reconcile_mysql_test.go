package admin

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// fakeMediaUploader 记录对账走的「补传/补提交」两条路径。
type fakeMediaUploader struct {
	puts      []string
	submits   []string
	putErr    error
	submitErr error
}

func (f *fakeMediaUploader) PutObject(ctx context.Context, objectKey string, data []byte, contentType string) error {
	if f.putErr != nil {
		return f.putErr
	}
	f.puts = append(f.puts, objectKey)
	return nil
}

func (f *fakeMediaUploader) SubmitImageAudit(ctx context.Context, objectKey string) (string, error) {
	if f.submitErr != nil {
		return "", f.submitErr
	}
	f.submits = append(f.submits, objectKey)
	return "job-1", nil
}

// fakeMediaMetrics 记录对账回的指标，断言告警口径。
type fakeMediaMetrics struct {
	stuck     []int
	applyErrs int
}

func (f *fakeMediaMetrics) SetMediaAuditingStuck(n int)  { f.stuck = append(f.stuck, n) }
func (f *fakeMediaMetrics) ObserveMediaAuditApplyError() { f.applyErrs++ }

// TestReconcileReuploadsMissingObjectKey：object_key 缺失（PutObject 失败只写日志）
// 时从媒体根目录补传 + 补提交审核。
func TestReconcileReuploadsMissingObjectKey(t *testing.T) {
	db := openAdminFixture(t, "reconcile_reupload")
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	media := ugb.Media{OwnerUserID: 7, Kind: "avatar", Path: "avatar/2026/12/05/a.png",
		Mime: "image/png", Size: 1, Status: "AUDITING",
		CreatedAt: now.Add(-20 * time.Minute), UpdatedAt: now.Add(-20 * time.Minute)}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	full := filepath.Join(dir, filepath.FromSlash(media.Path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	up := &fakeMediaUploader{}
	metrics := &fakeMediaMetrics{}
	r := NewMediaAuditReconciler(db, up, dir, metrics, AuditSideEffects{})
	r.SetNow(func() time.Time { return now })
	res, err := r.Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Scanned != 1 || res.Requeued != 1 || res.Failed != 0 || res.Escalated != 0 {
		t.Fatalf("result=%+v", res)
	}
	if len(up.puts) != 1 || !strings.HasPrefix(up.puts[0], "users/platform-avatars/") {
		t.Fatalf("puts=%v", up.puts)
	}
	if len(up.submits) != 1 || up.submits[0] != up.puts[0] {
		t.Fatalf("submits=%v puts=%v", up.submits, up.puts)
	}
	var updated ugb.Media
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.ObjectKey != up.puts[0] || updated.Status != "AUDITING" {
		t.Fatalf("media=%+v", updated)
	}
	var audit MediaAudit
	if err := db.Where("media_id = ?", media.ID).Take(&audit).Error; err != nil {
		t.Fatal(err)
	}
	if audit.JobID != "job-1" || audit.Status != "REVIEW" || audit.ObjectKey != up.puts[0] {
		t.Fatalf("audit=%+v", audit)
	}
	if len(metrics.stuck) == 0 || metrics.stuck[len(metrics.stuck)-1] != 0 {
		t.Fatalf("stuck=%v", metrics.stuck)
	}
}

// TestReconcileAppliesDecidedAudit：回调丢了但 audit 行已有结论时补写媒体状态。
func TestReconcileAppliesDecidedAudit(t *testing.T) {
	db := openAdminFixture(t, "reconcile_decided")
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	media := ugb.Media{OwnerUserID: 7, Kind: "avatar", Path: "avatar/2026/12/05/b.png",
		Mime: "image/png", Size: 1, Status: "AUDITING",
		CreatedAt: now.Add(-20 * time.Minute), UpdatedAt: now.Add(-20 * time.Minute)}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	mid := media.ID
	if err := db.Create(&MediaAudit{MediaID: &mid, UserID: 7, Biz: "avatar", Status: "PASS",
		CreatedAt: now.Add(-30 * time.Minute), UpdatedAt: now.Add(-30 * time.Minute)}).Error; err != nil {
		t.Fatal(err)
	}
	metrics := &fakeMediaMetrics{}
	r := NewMediaAuditReconciler(db, nil, "", metrics, AuditSideEffects{})
	r.SetNow(func() time.Time { return now })
	res, err := r.Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Scanned != 1 || res.Resolved != 1 {
		t.Fatalf("result=%+v", res)
	}
	var updated ugb.Media
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Status != "NORMAL" {
		t.Fatalf("status=%s", updated.Status)
	}
}

// TestReconcileEscalatesStuckMedia：超过人工阈值（默认 1h）转 QUARANTINE + 待审记录。
// 无限重试只会让媒体永远不可见，运营也无从处理。
func TestReconcileEscalatesStuckMedia(t *testing.T) {
	db := openAdminFixture(t, "reconcile_escalate")
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	media := ugb.Media{OwnerUserID: 7, Kind: "trend", Path: "trend/2026/12/05/c.png",
		Mime: "image/png", Size: 1, Status: "AUDITING", ObjectKey: "posts/images/c.png",
		CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-20 * time.Minute)}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	metrics := &fakeMediaMetrics{}
	r := NewMediaAuditReconciler(db, &fakeMediaUploader{}, t.TempDir(), metrics, AuditSideEffects{})
	r.SetNow(func() time.Time { return now })
	res, err := r.Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Escalated != 1 || res.Failed != 0 {
		t.Fatalf("result=%+v", res)
	}
	var updated ugb.Media
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Status != "QUARANTINE" {
		t.Fatalf("status=%s", updated.Status)
	}
	var audit MediaAudit
	if err := db.Where("media_id = ?", media.ID).Take(&audit).Error; err != nil {
		t.Fatal(err)
	}
	if audit.Status != "PENDING" || audit.Suggestion != "stuck_escalated" || audit.Biz != "trend" {
		t.Fatalf("audit=%+v", audit)
	}
}

// TestReconcileUploadFailureKeepsAuditing：重试失败要留在 AUDITING 并抬高 stuck 指标，
// 不能静默丢弃，也不能误标成已处理。
func TestReconcileUploadFailureKeepsAuditing(t *testing.T) {
	db := openAdminFixture(t, "reconcile_fail")
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	media := ugb.Media{OwnerUserID: 7, Kind: "avatar", Path: "avatar/2026/12/05/d.png",
		Mime: "image/png", Size: 1, Status: "AUDITING",
		CreatedAt: now.Add(-20 * time.Minute), UpdatedAt: now.Add(-20 * time.Minute)}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	full := filepath.Join(dir, filepath.FromSlash(media.Path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	up := &fakeMediaUploader{putErr: errors.New("cos down")}
	metrics := &fakeMediaMetrics{}
	r := NewMediaAuditReconciler(db, up, dir, metrics, AuditSideEffects{})
	r.SetNow(func() time.Time { return now })
	res, err := r.Reconcile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed != 1 || res.Requeued != 0 {
		t.Fatalf("result=%+v", res)
	}
	var updated ugb.Media
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Status != "AUDITING" {
		t.Fatalf("status=%s", updated.Status)
	}
	if len(metrics.stuck) == 0 || metrics.stuck[len(metrics.stuck)-1] != 1 {
		t.Fatalf("stuck=%v", metrics.stuck)
	}
}
