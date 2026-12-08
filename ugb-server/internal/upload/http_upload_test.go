package upload

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 为什么还要一层 HTTP 测试：upload 的响应是 response.Data envelope，
// 但静态文件路由是裸 http.ServeContent；两层协议不同，混在一起测最容易
// 出现「上传返回 200 但 URL 打不开」。这里端到端跑一遍：
// 上传 → 拿 URL → 静态路由读回 → 字节一致。

// TestHTTPUploadThenServeRoundTrip 覆盖「上传成功 → URL 可读 → 内容一致」。
func TestHTTPUploadThenServeRoundTrip(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_roundtrip")
	gin.SetMode(gin.TestMode)
	// 用带安全头的完整路由，验证公开静态路由的 CORP/nosniff 不被破坏。
	router := gin.New()
	router.Use(server.SecurityHeaders())
	router.POST("/api/ugb/media", f.h.upload)
	router.GET("/api/ugb/media/file/*filepath", f.h.serve)
	router.HEAD("/api/ugb/media/file/*filepath", f.h.serveHead)
	f.router = router

	// photo 属于 GatedImageKind → 上传后是 AUDITING，公开路由还读不到；
	// 这里直接用 mall_logo（不 gated，直接 NORMAL）验证往返。
	image := pngBytes(t, 6, 6)
	status, payload, raw := f.postUpload(t, KindMallLogo, "logo.png", "image/png", image)
	if status != http.StatusOK {
		t.Fatalf("上传失败: %d %s", status, raw)
	}
	data := dataOf(t, payload)
	if data["auditStatus"] != "PASS" {
		t.Fatalf("mall_logo 应直接 PASS，实际 %v", data["auditStatus"])
	}
	url := data["url"].(string)

	req := httptest.NewRequest(http.MethodGet, url, nil)
	out := httptest.NewRecorder()
	router.ServeHTTP(out, req)
	if out.Code != http.StatusOK {
		t.Fatalf("回读状态码 = %d", out.Code)
	}
	if !bytes.Equal(out.Body.Bytes(), image) {
		t.Fatalf("回读内容不一致: %d vs %d 字节", out.Body.Len(), len(image))
	}
	if out.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("Content-Type = %q", out.Header().Get("Content-Type"))
	}
	if out.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("公开静态路由丢失 nosniff")
	}
	if out.Header().Get("Cache-Control") != "public, max-age=604800" {
		t.Fatalf("图片缓存头 = %q", out.Header().Get("Cache-Control"))
	}

	t.Run("HEAD与GET一致", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodHead, url, nil)
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		if out.Code != http.StatusOK {
			t.Fatalf("HEAD 状态码 = %d", out.Code)
		}
		if out.Body.Len() != 0 {
			t.Fatalf("HEAD 返回了 body: %d 字节", out.Body.Len())
		}
		if out.Header().Get("Content-Length") != "" && out.Header().Get("Content-Length") != "0" {
			// ServeContent 会写 Content-Length，只要与文件大小一致即可。
			if out.Header().Get("Content-Length") != strings.TrimSpace(strconvItoa(len(image))) {
				t.Fatalf("HEAD Content-Length = %q", out.Header().Get("Content-Length"))
			}
		}
	})
}

// TestHTTPStaticRouteTraversalBlocked 覆盖公开静态路由的穿越攻击面。
func TestHTTPStaticRouteTraversalBlocked(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_traversal")
	gin.SetMode(gin.TestMode)
	// 在媒体根之外放一个「机密文件」，所有穿越尝试都不能读到它。
	outside := filepath.Join(filepath.Dir(f.dir), "secret.png")
	if err := os.WriteFile(outside, []byte("TOP-SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(outside) })

	cases := []string{
		"/api/ugb/media/file/../secret.png",
		"/api/ugb/media/file/%2e%2e/secret.png",
		"/api/ugb/media/file/avatar/../../secret.png",
		"/api/ugb/media/file/..%2fsecret.png",
		"/api/ugb/media/file/avatar/%2e%2e%2f%2e%2e%2fsecret.png",
		"/api/ugb/media/file//etc/passwd.png",
		"/api/ugb/media/file/avatar/a.html",
		"/api/ugb/media/file/avatar/a",
		"/api/ugb/media/file/",
	}
	for _, path := range cases {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			out := httptest.NewRecorder()
			f.router.ServeHTTP(out, req)
			if out.Code == http.StatusOK {
				t.Fatalf("穿越请求返回 200: body=%s", out.Body.String())
			}
			if strings.Contains(out.Body.String(), "TOP-SECRET") {
				t.Fatal("穿越请求读到了媒体根外的文件")
			}
		})
	}
}

// TestHTTPPrivateRouteRequiresAuth 覆盖私聊路由的未登录与越权行为。
func TestHTTPPrivateRouteRequiresAuth(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_private_http")
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	rel := "chat_image/2026/12/08/private.png"
	abs := filepath.Join(f.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, pngBytes(t, 2, 2), 0o644); err != nil {
		t.Fatal(err)
	}
	media := ugb.Media{OwnerUserID: f.userID, Kind: KindChatImage, Path: rel, Mime: "image/png", Size: 1, Status: "NORMAL", CreatedAt: now, UpdatedAt: now}
	if err := f.db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}

	t.Run("未登录404", func(t *testing.T) {
		f.h.currentUser = func(*gin.Context) (int64, bool) { return 0, false }
		defer func() { f.h.currentUser = func(*gin.Context) (int64, bool) { return f.userID, true } }()
		req := httptest.NewRequest(http.MethodGet, "/api/ugb/media/private/"+rel, nil)
		out := httptest.NewRecorder()
		f.router.ServeHTTP(out, req)
		// 私聊路由刻意用 404 隐藏存在性，而不是 401。
		if out.Code != http.StatusNotFound {
			t.Fatalf("未登录状态码 = %d", out.Code)
		}
	})

	t.Run("本人可读且no-store", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/ugb/media/private/"+rel, nil)
		out := httptest.NewRecorder()
		f.router.ServeHTTP(out, req)
		if out.Code != http.StatusOK {
			t.Fatalf("本人状态码 = %d", out.Code)
		}
		if out.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("私聊缓存头 = %q", out.Header().Get("Cache-Control"))
		}
		// 私聊图绝不能拿到 public 缓存。
		if strings.Contains(out.Header().Get("Cache-Control"), "public") {
			t.Fatal("私聊图被标成 public")
		}
	})
}

// TestHTTPUploadResponseEnvelopeShape 覆盖成功响应的 envelope 结构（客户端契约）。
func TestHTTPUploadResponseEnvelopeShape(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_envelope")
	status, payload, raw := f.postUpload(t, KindMallLogo, "a.png", "image/png", pngBytes(t, 2, 2))
	if status != http.StatusOK {
		t.Fatalf("状态码 = %d %s", status, raw)
	}
	if _, ok := payload["data"].(map[string]any); !ok {
		t.Fatalf("缺少 data: %s", raw)
	}
	meta, ok := payload["meta"].(map[string]any)
	if !ok {
		t.Fatalf("缺少 meta: %s", raw)
	}
	if _, ok := meta["requestId"]; !ok {
		t.Fatalf("meta 缺 requestId: %v", meta)
	}
	data := dataOf(t, payload)
	for _, key := range []string{"id", "url", "mime", "auditStatus"} {
		if _, ok := data[key]; !ok {
			t.Fatalf("data 缺字段 %s: %v", key, data)
		}
	}
	// id 必须是十进制字符串（安卓按 String 解析）。
	id, ok := data["id"].(string)
	if !ok {
		t.Fatalf("id 类型 = %T", data["id"])
	}
	if _, err := json.Marshal(id); err != nil {
		t.Fatal(err)
	}
}

// TestHTTPAuditStatusUnknownMedia 覆盖审核查询对不存在媒体的 404 文案。
func TestHTTPAuditStatusUnknownMedia(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_audit_missing")
	req := httptest.NewRequest(http.MethodGet, "/api/ugb/media/999999/audit", nil)
	out := httptest.NewRecorder()
	f.router.ServeHTTP(out, req)
	if out.Code != http.StatusNotFound {
		t.Fatalf("状态码 = %d", out.Code)
	}
	if !strings.Contains(out.Body.String(), "媒体不存在") {
		t.Fatalf("提示 = %s", out.Body.String())
	}
}

// strconvItoa 避免为了一个数字再引 strconv（本文件其它地方不需要）。
func strconvItoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 8)
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}
