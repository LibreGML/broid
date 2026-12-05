package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// TestRejectContentAvatarBlocksMediaAndAudits：驳回头像 = 删关联 + 封媒体 + 审计，同一事务。
func TestRejectContentAvatarBlocksMediaAndAudits(t *testing.T) {
	db := openAdminFixture(t, "content_avatar")
	media := ugb.Media{OwnerUserID: 9, Kind: "avatar", Path: "avatar/2026/12/05/a.png",
		Mime: "image/png", Size: 1, Status: "AUDITING", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&ugb.UserAvatar{UserID: 9, MediaID: media.ID, UpdatedAt: time.Now().UTC()}).Error; err != nil {
		t.Fatal(err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/content/avatars/9/reject", nil)
	c.Params = gin.Params{{Key: "id", Value: "9"}}
	c.Set(adminCtxKey, Identity{ID: 1, DisplayName: "ops"})
	h.rejectContentAvatar(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var updated ugb.Media
	if err := db.First(&updated, media.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Status != "BLOCKED" {
		t.Fatalf("status=%s", updated.Status)
	}
	var avatars int64
	if err := db.Model(&ugb.UserAvatar{}).Where("user_id = ?", 9).Count(&avatars).Error; err != nil || avatars != 0 {
		t.Fatalf("avatar still linked: n=%d err=%v", avatars, err)
	}
	var audits int64
	if err := db.Model(&AdminAudit{}).Where("action = ?", "AVATAR_REJECT").Count(&audits).Error; err != nil || audits != 1 {
		t.Fatalf("audit n=%d err=%v", audits, err)
	}
}

// TestRejectContentAvatarRollsBackWhenMediaMissing：媒体行缺失时整笔回滚，头像关联不能先被删。
func TestRejectContentAvatarRollsBackWhenMediaMissing(t *testing.T) {
	db := openAdminFixture(t, "content_avatar_rollback")
	if err := db.Create(&ugb.UserAvatar{UserID: 9, MediaID: 404, UpdatedAt: time.Now().UTC()}).Error; err != nil {
		t.Fatal(err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/content/avatars/9/reject", nil)
	c.Params = gin.Params{{Key: "id", Value: "9"}}
	h.rejectContentAvatar(c)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var avatars int64
	if err := db.Model(&ugb.UserAvatar{}).Where("user_id = ?", 9).Count(&avatars).Error; err != nil || avatars != 1 {
		t.Fatalf("avatar lost: n=%d err=%v", avatars, err)
	}
}

// TestQuarantineContentMediaCreatesPendingAudit：隔离与建待审记录同一事务。
func TestQuarantineContentMediaCreatesPendingAudit(t *testing.T) {
	db := openAdminFixture(t, "content_quarantine")
	media := ugb.Media{OwnerUserID: 9, Kind: "trend", Path: "trend/2026/12/05/a.png",
		Mime: "image/png", Size: 1, Status: "NORMAL", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/content/media/1/quarantine", nil)
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	h.quarantineContentMedia(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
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
	if audit.Status != "PENDING" {
		t.Fatalf("audit=%+v", audit)
	}
}

// TestContentAuditCallbackEnumAndIdempotency：status 只收 PASS/REVIEW/BLOCK；
// 同一结论重复回调只生效一次，不同结论 409。
func TestContentAuditCallbackEnumAndIdempotency(t *testing.T) {
	db := openAdminFixture(t, "content_callback")
	h := handler{svc: NewService(db), opts: RegisterOptions{
		Enabled: true, ImageAuditCallbackSecret: "secret",
		Metrics: noopMediaAuditMetrics{},
	}}
	mediaID := int64(0)
	row := MediaAudit{MediaID: &mediaID, UserID: 9, Biz: "trend", Status: "PENDING",
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	call := func(status string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		body, _ := json.Marshal(map[string]any{"auditId": row.ID, "status": status})
		c.Request = httptest.NewRequest(http.MethodPost, "/content/audits/callback", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Request.Header.Set("X-Image-Audit-Secret", "secret")
		h.contentAuditCallback(c)
		return w
	}
	if w := call("MAYBE"); w.Code != http.StatusBadRequest {
		t.Fatalf("bogus status=%d", w.Code)
	}
	if w := call("PASS"); w.Code != http.StatusOK {
		t.Fatalf("pass status=%d body=%s", w.Code, w.Body.String())
	}
	if w := call("PASS"); w.Code != http.StatusOK {
		t.Fatalf("repeat pass status=%d", w.Code)
	}
	if w := call("BLOCK"); w.Code != http.StatusConflict {
		t.Fatalf("conflicting verdict=%d", w.Code)
	}
	var got MediaAudit
	if err := db.First(&got, row.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != "PASS" {
		t.Fatalf("status changed: %s", got.Status)
	}
}

// TestQuarantineContentMediaMissingReturns404：媒体不存在时 404，不建孤立的待审记录。
func TestQuarantineContentMediaMissingReturns404(t *testing.T) {
	db := openAdminFixture(t, "content_quarantine_missing")
	h := handler{svc: NewService(db), opts: RegisterOptions{Enabled: true}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/content/media/99/quarantine", nil)
	c.Params = gin.Params{{Key: "id", Value: "99"}}
	h.quarantineContentMedia(c)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var n int64
	if err := db.WithContext(context.Background()).Model(&MediaAudit{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("audit rows=%d err=%v", n, err)
	}
}
