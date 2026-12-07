package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/admin/media_reconcile.go — 上传/审核卡死的后台对账。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/media_reconcile.go
// 搜: 上传 审核 卡死 AUDITING 对账 重试 转人工 stuck reconcile 指标
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
//
// 为什么需要它：upload.upload 里 PutObject / SubmitImageAudit 失败只写日志，
// 媒体却已经落库为 AUDITING；没有回调就永远停在 AUDITING，用户看不到图、
// 运营也看不到待审，等于永久丢失。这里定时扫描并按缺失的步骤重试：
//   - object_key 缺失：重新上传本地文件，再提交机器审核；
//   - object_key 有、job_id 缺失：只重新提交审核；
//   - object_key/job_id 都有：回调丢了，查 audit 行是否已有结论（有则补写媒体状态）；
//     仍无结论且超过人工阈值：转 QUARANTINE 并建待审记录，交给运营。
// 超限转人工时同时告警并抬高 ugb_media_auditing_stuck 指标。

// MediaAuditUploader 对账只需要「传对象」和「提交审核」两步，方便测试注入。
type MediaAuditUploader interface {
	PutObject(ctx context.Context, objectKey string, data []byte, contentType string) error
	SubmitImageAudit(ctx context.Context, objectKey string) (string, error)
}

// MediaAuditMetrics 对账/处置要暴露的指标（server.Metrics 满足该接口）。
type MediaAuditMetrics interface {
	SetMediaAuditingStuck(n int)
	ObserveMediaAuditApplyError()
}

// MediaAuditReconciler 配置；零值不可用，必须走 NewMediaAuditReconciler。
type MediaAuditReconciler struct {
	db      *gorm.DB
	cos     MediaAuditUploader
	baseDir string
	metrics MediaAuditMetrics
	// apply 把审核结论写回媒体；默认走 ApplyMediaAuditDecision。
	apply func(ctx context.Context, row MediaAudit, status, label string) error
	// now 可替换时钟：测试固定「当前时间」验证超时阈值。
	now func() time.Time

	// stuckAfter：媒体停在 AUDITING 超过该时长才进入对账，避免与正常回调赛跑。
	stuckAfter time.Duration
	// escalateAfter：从入库起超过该时长仍无结论，转人工。
	escalateAfter time.Duration
	limit         int
}

// ReconcileResult 一轮对账的结果，供日志与测试断言。
type ReconcileResult struct {
	Scanned   int
	Requeued  int // 重新上传/提交审核成功，等待回调
	Resolved  int // 已有结论并成功写回媒体
	Escalated int // 超过人工阈值，转 QUARANTINE
	Failed    int // 本轮重试失败，保持 AUDITING
}

// NewMediaAuditReconciler 构造对账器；cos 可为 nil（测试或未启用 COS 时只做结论补写/转人工）。
func NewMediaAuditReconciler(db *gorm.DB, cos MediaAuditUploader, baseDir string, metrics MediaAuditMetrics, fx AuditSideEffects) *MediaAuditReconciler {
	r := &MediaAuditReconciler{
		db:            db,
		cos:           cos,
		baseDir:       strings.TrimSpace(baseDir),
		metrics:       metrics,
		now:           time.Now,
		stuckAfter:    10 * time.Minute,
		escalateAfter: time.Hour,
		limit:         100,
	}
	r.apply = func(ctx context.Context, row MediaAudit, status, label string) error {
		return ApplyMediaAuditDecision(ctx, db, row, status, label, fx)
	}
	return r
}

// SetNow 注入可控时钟（测试用）。
func (r *MediaAuditReconciler) SetNow(now func() time.Time) {
	if now != nil {
		r.now = now
	}
}

// SetThresholds 注入超时阈值（测试用）。
func (r *MediaAuditReconciler) SetThresholds(stuckAfter, escalateAfter time.Duration) {
	if stuckAfter > 0 {
		r.stuckAfter = stuckAfter
	}
	if escalateAfter > 0 {
		r.escalateAfter = escalateAfter
	}
}

// SetApply 替换结论写回函数（测试用；生产默认 ApplyMediaAuditDecision）。
func (r *MediaAuditReconciler) SetApply(fn func(ctx context.Context, row MediaAudit, status, label string) error) {
	if fn != nil {
		r.apply = fn
	}
}

// Run 每 5 分钟对账一次，直到 ctx 取消。对齐 upload 的 120s 上传窗口，
// 10 分钟未解决说明回调大概率已经丢了。
func (r *MediaAuditReconciler) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reconcileCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			result, err := r.Reconcile(reconcileCtx)
			cancel()
			if err != nil && ctx.Err() == nil {
				slog.Warn("media audit reconcile unavailable", "error", err)
				continue
			}
			if result.Scanned > 0 {
				slog.Info("media audit reconcile", "scanned", result.Scanned, "requeued", result.Requeued,
					"resolved", result.Resolved, "escalated", result.Escalated, "failed", result.Failed)
			}
		}
	}
}

// Reconcile 扫描一轮。查询出错返回 error（调用方记日志），单条失败只计数。
func (r *MediaAuditReconciler) Reconcile(ctx context.Context) (ReconcileResult, error) {
	var result ReconcileResult
	if r.db == nil {
		return result, errors.New("media audit reconcile: nil db")
	}
	now := r.now().UTC()
	cutoff := now.Add(-r.stuckAfter)
	var rows []ugb.Media
	if err := r.db.WithContext(ctx).Where("status = ? AND updated_at < ?", "AUDITING", cutoff).
		Order("id ASC").Limit(r.limit).Find(&rows).Error; err != nil {
		return result, err
	}
	result.Scanned = len(rows)
	stillStuck := 0
	for i := range rows {
		media := &rows[i]
		audit, auditErr := r.latestAudit(ctx, media.ID)
		if auditErr != nil {
			result.Failed++
			stillStuck++
			continue
		}
		if audit != nil && (strings.EqualFold(audit.Status, "PASS") || strings.EqualFold(audit.Status, "BLOCK")) {
			// 结论已经有了，只是媒体状态没写进去（回调或人工裁决中途失败）。
			label := audit.Label
			if strings.TrimSpace(label) == "" {
				label = audit.Suggestion
			}
			if err := r.apply(ctx, *audit, strings.ToUpper(audit.Status), label); err != nil {
				r.observeApplyError()
				result.Failed++
				stillStuck++
				continue
			}
			result.Resolved++
			continue
		}
		objectKey := strings.TrimSpace(media.ObjectKey)
		jobID := ""
		if audit != nil {
			jobID = strings.TrimSpace(audit.JobID)
			if objectKey == "" {
				objectKey = strings.TrimSpace(audit.ObjectKey)
			}
		}
		// 超过人工阈值：不再无限重试，转隔离 + 建待审记录，交运营裁决。
		if now.Sub(media.CreatedAt) > r.escalateAfter {
			ok, err := r.escalate(ctx, media, objectKey, jobID, now)
			if err != nil || !ok {
				result.Failed++
				stillStuck++
				continue
			}
			slog.Error("media audit stuck escalated to manual review", "mediaId", media.ID,
				"kind", media.Kind, "objectKey", objectKey, "jobId", jobID)
			result.Escalated++
			continue
		}
		if r.cos == nil {
			result.Failed++
			stillStuck++
			continue
		}
		if objectKey == "" {
			key, err := r.reupload(ctx, media)
			if err != nil {
				slog.Warn("media audit reconcile reupload failed", "mediaId", media.ID, "error", err)
				result.Failed++
				stillStuck++
				continue
			}
			objectKey = key
		}
		if jobID == "" {
			id, err := r.cos.SubmitImageAudit(ctx, objectKey)
			if err != nil {
				slog.Warn("media audit reconcile submit failed", "mediaId", media.ID, "error", err)
				result.Failed++
				stillStuck++
				continue
			}
			jobID = id
		}
		if err := r.markSubmitted(ctx, media.ID, objectKey, jobID, now); err != nil {
			result.Failed++
			stillStuck++
			continue
		}
		result.Requeued++
	}
	if r.metrics != nil {
		r.metrics.SetMediaAuditingStuck(stillStuck)
	}
	return result, nil
}

// latestAudit：取媒体最新一条审核记录；没有记录返回 nil（不是错误）。
func (r *MediaAuditReconciler) latestAudit(ctx context.Context, mediaID int64) (*MediaAudit, error) {
	var rows []MediaAudit
	if err := r.db.WithContext(ctx).Where("media_id = ?", mediaID).
		Order("id DESC").Limit(1).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

// reupload：object_key 缺失说明第一步 PutObject 没成功（或进程在写库前退出）。
// 从媒体根目录读回文件再上传，随后返回可提交审核的 object_key。
func (r *MediaAuditReconciler) reupload(ctx context.Context, media *ugb.Media) (string, error) {
	if r.baseDir == "" {
		return "", errors.New("media dir not configured")
	}
	rel := filepath.ToSlash(media.Path)
	abs := filepath.Join(r.baseDir, filepath.FromSlash(rel))
	// 与 serve 侧同一条防线：解析后必须仍在媒体根目录内。
	root := filepath.Clean(r.baseDir)
	if !strings.HasPrefix(filepath.Clean(abs), root+string(os.PathSeparator)) {
		return "", errors.New("media path outside root")
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	key := ugbcos.ObjectKey(media.Kind, filepath.Ext(rel))
	if err := r.cos.PutObject(ctx, key, data, media.Mime); err != nil {
		return "", err
	}
	if err := r.db.WithContext(ctx).Model(&ugb.Media{}).Where("id = ?", media.ID).
		Update("object_key", key).Error; err != nil {
		return "", err
	}
	media.ObjectKey = key
	return key, nil
}

// markSubmitted：把提交结果落到 audit 行（新建或更新）。
// 新建行同时带上 media_id，人工裁决与回调都能按 media 找到它。
func (r *MediaAuditReconciler) markSubmitted(ctx context.Context, mediaID int64, objectKey, jobID string, now time.Time) error {
	var rows []MediaAudit
	if err := r.db.WithContext(ctx).Where("media_id = ?", mediaID).
		Order("id DESC").Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return r.db.WithContext(ctx).Create(&MediaAudit{
			MediaID: &mediaID, Biz: "", ObjectKey: objectKey, JobID: jobID,
			Status: "REVIEW", Suggestion: "cos_audit_submitted", CreatedAt: now, UpdatedAt: now,
		}).Error
	}
	return r.db.WithContext(ctx).Model(&MediaAudit{}).Where("id = ?", rows[0].ID).Updates(map[string]any{
		"object_key": objectKey, "job_id": jobID, "status": "REVIEW",
		"suggestion": "cos_audit_submitted", "updated_at": now,
	}).Error
}

// escalate：转人工。只有真正把媒体从 AUDITING 改成 QUARANTINE 的实例才建待审记录，
// 多实例同时扫描时不会重复插入。返回是否由本实例完成转人工。
func (r *MediaAuditReconciler) escalate(ctx context.Context, media *ugb.Media, objectKey, jobID string, now time.Time) (bool, error) {
	done := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&ugb.Media{}).Where("id = ? AND status = ?", media.ID, "AUDITING").
			Update("status", "QUARANTINE")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		// 人工裁决要能在管理台看到原图：URL 用审核口径（未 PASS 走 API 文件地址）。
		audit := MediaAudit{
			MediaID: &media.ID, UserID: media.OwnerUserID, Biz: media.Kind,
			URL: media.Path, ObjectKey: objectKey, JobID: jobID,
			Status: "PENDING", Suggestion: "stuck_escalated", CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.Create(&audit).Error; err != nil {
			return err
		}
		done = true
		return nil
	})
	return done, err
}

// observeApplyError：审核结论没写进媒体表时同时打指标。
func (r *MediaAuditReconciler) observeApplyError() {
	if r.metrics != nil {
		r.metrics.ObserveMediaAuditApplyError()
	}
}

// StuckMediaCount 只读统计：对账窗口内仍 AUDITING 的条数，用于 /metrics 的 gauge 初值。
func (r *MediaAuditReconciler) StuckMediaCount(ctx context.Context) (int64, error) {
	var n int64
	if r.db == nil {
		return 0, errors.New("media audit reconcile: nil db")
	}
	cutoff := r.now().UTC().Add(-r.stuckAfter)
	if err := r.db.WithContext(ctx).Model(&ugb.Media{}).
		Where("status = ? AND updated_at < ?", "AUDITING", cutoff).Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}

// String 便于日志输出。
func (r ReconcileResult) String() string {
	return fmt.Sprintf("scanned=%d requeued=%d resolved=%d escalated=%d failed=%d",
		r.Scanned, r.Requeued, r.Resolved, r.Escalated, r.Failed)
}
