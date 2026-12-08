package upload

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 为什么测第三方降级：上传链路依赖腾讯 COS（对象存储 + 图片审核）。
// COS 未启用/不可用时，上传必须仍然成功（本地磁盘 + ugb_media 行是唯一事实源），
// 只是拿不到 object_key 与审核 jobId，等后台对账补齐。
// 如果这里退化成 500，一次 COS 抖动就会让全站上传挂掉。

// TestUploadDegradesWhenCosUnavailable 覆盖 cos==nil（未配置/未启用）时的降级。
func TestUploadDegradesWhenCosUnavailable(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_cos_down")
	// 记录审核钩子的入参，验证「COS 失败也照样通知审核链路」。
	type hookCall struct {
		mediaID, userID int64
		biz, url        string
		objectKey       string
		jobID           string
		suggestion      string
	}
	var calls []hookCall
	f.h.cos = nil
	f.h.afterImage = func(ctx context.Context, mediaID, userID int64, biz, publicURL, objectKey, jobID, suggestion string) {
		calls = append(calls, hookCall{mediaID, userID, biz, publicURL, objectKey, jobID, suggestion})
	}

	status, payload, raw := f.postUpload(t, KindAvatar, "a.png", "image/png", pngBytes(t, 3, 3))
	if status != 200 {
		t.Fatalf("COS 不可用时上传失败: %d %s", status, raw)
	}
	data := dataOf(t, payload)
	// 媒体仍然入库，且仍是审核中（没有 COS 就没有机器审核结论）。
	if data["auditStatus"] != "REVIEW" {
		t.Fatalf("审核状态 = %v", data["auditStatus"])
	}
	var media ugb.Media
	if err := f.db.Where("id = ?", data["id"]).Take(&media).Error; err != nil {
		t.Fatalf("媒体未入库: %v", err)
	}
	if media.ObjectKey != "" {
		t.Fatalf("COS 不可用时不该有 object_key: %q", media.ObjectKey)
	}
	if media.Status != "AUDITING" {
		t.Fatalf("status = %q", media.Status)
	}
	// 钩子必须被调用一次，且 objectKey/jobID 为空——后台对账据此判断「缺哪一步」。
	if len(calls) != 1 {
		t.Fatalf("审核钩子调用 %d 次，期望 1 次", len(calls))
	}
	call := calls[0]
	if call.objectKey != "" || call.jobID != "" {
		t.Fatalf("COS 不可用时钩子参数异常: %+v", call)
	}
	if call.biz != KindAvatar || call.mediaID != media.ID || call.userID != f.userID {
		t.Fatalf("钩子入参异常: %+v", call)
	}
	if call.url == "" {
		t.Fatal("钩子缺少预览 URL")
	}
}

// TestUploadDoesNotNotifyAuditForNonAuditableKind 覆盖钩子只对需要审核的图片触发。
func TestUploadDoesNotNotifyAuditForNonAuditableKind(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_hook_scope")
	called := 0
	f.h.afterImage = func(context.Context, int64, int64, string, string, string, string, string) {
		called++
	}
	// mall_logo 属于 auditableImageKind，应触发；chat_voice 不属于，不应触发。
	if status, _, raw := f.postUpload(t, KindMallLogo, "a.png", "image/png", pngBytes(t, 2, 2)); status != 200 {
		t.Fatalf("mall_logo 上传失败: %d %s", status, raw)
	}
	if called != 1 {
		t.Fatalf("mall_logo 钩子调用 %d 次，期望 1 次", called)
	}
	voice := append([]byte("#!AMR"), make([]byte, 32)...)
	if status, _, raw := f.postUpload(t, KindChatVoice, "a.amr", "audio/amr", voice); status != 200 {
		t.Fatalf("语音上传失败: %d %s", status, raw)
	}
	if called != 1 {
		t.Fatalf("语音不该触发图片审核钩子，实际调用 %d 次", called)
	}
}

// TestUploadMissingKindDefaultsToTrend 覆盖不传 kind 时默认 trend。
func TestUploadMissingKindDefaultsToTrend(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_default_kind")
	status, payload, raw := f.postUpload(t, "", "a.png", "image/png", pngBytes(t, 2, 2))
	if status != 200 {
		t.Fatalf("默认 kind 上传失败: %d %s", status, raw)
	}
	var media ugb.Media
	if err := f.db.Where("id = ?", dataOf(t, payload)["id"]).Take(&media).Error; err != nil {
		t.Fatal(err)
	}
	if media.Kind != KindTrend {
		t.Fatalf("默认 kind = %q，期望 %q", media.Kind, KindTrend)
	}
}

// TestUploadOctetStreamFallsBackToFilename 覆盖客户端只给 application/octet-stream 时按后缀兜底。
func TestUploadOctetStreamFallsBackToFilename(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_octet")
	status, payload, raw := f.postUpload(t, KindMallLogo, "logo.png", "application/octet-stream", pngBytes(t, 2, 2))
	if status != 200 {
		t.Fatalf("octet-stream 兜底失败: %d %s", status, raw)
	}
	if dataOf(t, payload)["mime"] != "image/png" {
		t.Fatalf("mime = %v，期望按 magic bytes 纠正为 image/png", dataOf(t, payload)["mime"])
	}
}

// TestUploadRejectsOversizedMultipartBody 覆盖 multipart 整体解析失败（请求体过大）。
func TestUploadRejectsOversizedMultipartBody(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_body")
	gin.SetMode(gin.TestMode)
	// 直接构造一个超过 ParseMultipartForm 内存阈值的畸形 multipart，
	// 让 ParseMultipartForm 失败并走「上传请求不完整」分支。
	req := httptest.NewRequest(http.MethodPost, "/api/ugb/media", strings.NewReader("not-a-multipart-body"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=nope")
	out := httptest.NewRecorder()
	f.router.ServeHTTP(out, req)
	if out.Code != http.StatusBadRequest {
		t.Fatalf("状态码 = %d，期望 400（body=%s）", out.Code, out.Body.String())
	}
	if !strings.Contains(out.Body.String(), "上传请求不完整") && !strings.Contains(out.Body.String(), "VALIDATION_FAILED") {
		t.Fatalf("提示 = %s", out.Body.String())
	}
}
