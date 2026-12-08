package upload

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"gorm.io/gorm"
)

// 为什么用真实 MySQL：上传的副作用是「磁盘文件 + ugb_media 行」两处。
// 只有真实库才能证明：审核中图片落 AUDITING、非图片落 NORMAL、
// 入库失败时磁盘文件被清掉（不留孤儿）、并发同名路径唯一键冲突不产生脏数据。

// uploadFixture 提供隔离库 + 临时媒体目录 + 可注入身份的 handler。
type uploadFixture struct {
	db     *gorm.DB
	dir    string
	router *gin.Engine
	h      *handler
	userID int64
}

func newUploadFixture(t *testing.T, database string) *uploadFixture {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, adminSQL := mysqltest.OpenGorm(t, cfg)
	t.Cleanup(func() { _ = adminSQL.Close() })
	if err := admin.Exec("CREATE DATABASE " + database).Error; err != nil {
		t.Fatalf("建库 %s 失败: %v", database, err)
	}
	t.Cleanup(func() {
		if err := admin.Exec("DROP DATABASE " + database).Error; err != nil {
			t.Errorf("清理库 %s 失败: %v", database, err)
		}
	})
	cfg.DBName = database
	db, sqlDB := mysqltest.OpenGorm(t, cfg)
	t.Cleanup(func() { _ = sqlDB.Close() })

	mysqltest.CreateTable(t, db, "000022_create_ugb_media.up.sql", "ugb_media")
	if err := db.Exec("ALTER TABLE ugb_media ADD COLUMN object_key VARCHAR(512) NOT NULL DEFAULT '', ADD COLUMN public_url VARCHAR(1024) NOT NULL DEFAULT ''").Error; err != nil {
		t.Fatalf("补 ugb_media 列失败: %v", err)
	}
	mysqltest.CreateTable(t, db, "000091_admin_console.up.sql", "ugb_media_audit")
	// 000101 给审核表补了 object_key/job_id/label/score/callback_raw：
	// audit.go 会 Select("status, label")，缺 label 列会让查询整体报错、
	// 状态被误判成 REVIEW，所以夹具必须与生产 schema 对齐。
	if err := db.Exec("ALTER TABLE ugb_media_audit ADD COLUMN object_key VARCHAR(512) NOT NULL DEFAULT '', ADD COLUMN job_id VARCHAR(128) NOT NULL DEFAULT '', ADD COLUMN label VARCHAR(64) NOT NULL DEFAULT '', ADD COLUMN score INT NULL, ADD COLUMN callback_raw MEDIUMTEXT NULL").Error; err != nil {
		t.Fatalf("补 ugb_media_audit 列失败: %v", err)
	}

	dir := t.TempDir()
	t.Setenv("UGB_MEDIA_DIR", dir)
	t.Setenv("UGB_MEDIA_PUBLIC_BASE_URL", "")
	gin.SetMode(gin.TestMode)
	router := gin.New()
	f := &uploadFixture{db: db, dir: dir, router: router, userID: 501}
	f.h = &handler{
		db:          db,
		baseDir:     dir,
		currentUser: func(*gin.Context) (int64, bool) { return f.userID, true },
	}
	router.POST("/api/ugb/media", f.h.upload)
	router.GET("/api/ugb/media/:id/audit", f.h.mediaAuditStatus)
	router.GET("/api/ugb/media/file/*filepath", f.h.serve)
	router.HEAD("/api/ugb/media/file/*filepath", f.h.serveHead)
	router.GET("/api/ugb/media/private/*filepath", f.h.privateRead(false))
	return f
}

// pngBytes 生成一张真实的 PNG（嗅探按 magic bytes 判定，必须是真图）。
func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatalf("生成 PNG 失败: %v", err)
	}
	return buf.Bytes()
}

// postUpload 构造 multipart 请求并返回状态码与响应体。
func (f *uploadFixture) postUpload(t *testing.T, kind, filename, contentType string, data []byte) (int, map[string]any, string) {
	t.Helper()
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	if kind != "" {
		if err := writer.WriteField("kind", kind); err != nil {
			t.Fatal(err)
		}
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/ugb/media", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	out := httptest.NewRecorder()
	f.router.ServeHTTP(out, req)
	raw := out.Body.String()
	var payload map[string]any
	_ = json.Unmarshal([]byte(raw), &payload)
	return out.Code, payload, raw
}

// dataOf 取出 envelope 里的 data（upload 成功走 response.Data）。
func dataOf(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少 data: %v", payload)
	}
	return data
}

// countMedia 统计某用户某 kind 的媒体行数。
func (f *uploadFixture) countMedia(t *testing.T, userID int64, kind string) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(&ugb.Media{}).Where("owner_user_id = ? AND kind = ?", userID, kind).Count(&n).Error; err != nil {
		t.Fatalf("统计媒体行失败: %v", err)
	}
	return n
}

// walkFiles 统计媒体目录下的文件数（用来验证「失败不留孤儿文件」）。
func walkFiles(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			out = append(out, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历媒体目录失败: %v", err)
	}
	return out
}

// TestMySQLUploadPersistsFileAndRow 覆盖正常路径：磁盘落盘 + ugb_media 行字段正确。
func TestMySQLUploadPersistsFileAndRow(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_persist")
	image := pngBytes(t, 4, 4)

	status, payload, raw := f.postUpload(t, KindAvatar, "a.png", "image/png", image)
	if status != http.StatusOK {
		t.Fatalf("状态码 = %d（body=%s）", status, raw)
	}
	data := dataOf(t, payload)
	if data["mime"] != "image/png" {
		t.Fatalf("mime = %v", data["mime"])
	}
	// 头像属于必须过审的 kind，未审前只能 REVIEW。
	if data["auditStatus"] != "REVIEW" {
		t.Fatalf("审核状态 = %v，期望 REVIEW", data["auditStatus"])
	}
	if !strings.HasPrefix(data["url"].(string), "/api/ugb/media/file/avatar/") {
		t.Fatalf("URL 不在 avatar 命名空间: %v", data["url"])
	}

	var media ugb.Media
	if err := f.db.Where("id = ?", data["id"]).Take(&media).Error; err != nil {
		t.Fatalf("媒体行未落库: %v", err)
	}
	if media.OwnerUserID != f.userID || media.Kind != KindAvatar || media.Mime != "image/png" {
		t.Fatalf("媒体行字段异常: %#v", media)
	}
	if media.Size != len(image) {
		t.Fatalf("size = %d，期望 %d", media.Size, len(image))
	}
	if media.Status != "AUDITING" {
		t.Fatalf("status = %q，期望 AUDITING", media.Status)
	}
	if !strings.HasPrefix(media.Path, "avatar/") || !strings.HasSuffix(media.Path, ".png") {
		t.Fatalf("path 形态异常: %q", media.Path)
	}
	// 磁盘上必须真有这个文件，且内容一致。
	abs := filepath.Join(f.dir, filepath.FromSlash(media.Path))
	onDisk, err := os.ReadFile(abs)
	if err != nil {
		t.Fatalf("磁盘文件缺失: %v", err)
	}
	if !bytes.Equal(onDisk, image) {
		t.Fatalf("磁盘内容与上传不一致: %d vs %d 字节", len(onDisk), len(image))
	}

	t.Run("非审核类kind直接PASS", func(t *testing.T) {
		// 私聊语音不属于 GatedImageKind，也不该走图片审核。
		voice := []byte("#!AMR")
		voice = append(voice, bytes.Repeat([]byte{0x00}, 32)...)
		status, payload, raw := f.postUpload(t, KindChatVoice, "v.amr", "audio/amr", voice)
		if status != http.StatusOK {
			t.Fatalf("语音上传失败: %d %s", status, raw)
		}
		data := dataOf(t, payload)
		if data["auditStatus"] != "PASS" {
			t.Fatalf("语音审核状态 = %v", data["auditStatus"])
		}
		var media ugb.Media
		if err := f.db.Where("id = ?", data["id"]).Take(&media).Error; err != nil {
			t.Fatal(err)
		}
		if media.Status != "NORMAL" || media.Kind != KindChatVoice {
			t.Fatalf("语音行 = %#v", media)
		}
	})
}

// TestMySQLUploadRejectsTypeMismatchAndHeic 覆盖类型嗅探拒绝分支，且不留任何副作用。
func TestMySQLUploadRejectsTypeMismatchAndHeic(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_reject")
	before := len(walkFiles(t, f.dir))
	beforeRows := f.countMedia(t, f.userID, KindAvatar)

	cases := []struct {
		name        string
		kind        string
		filename    string
		contentType string
		data        []byte
		wantStatus  int
		wantCode    string
		wantMessage string
	}{
		{
			// 客户端把 HEIC 声明成 image/jpeg（或 octet-stream + .jpg 后缀）时，
			// 声明类型能通过白名单，才会走到按 magic bytes 嗅探并给出 HEIC 专属引导。
			name: "HEIC原图伪装成JPEG", kind: KindAvatar, filename: "a.jpg", contentType: "image/jpeg",
			data: ftypBytes("heic"), wantStatus: http.StatusUnsupportedMediaType,
			wantCode: "MEDIA_HEIC_UNSUPPORTED", wantMessage: "暂不支持 HEIC/HEIF 原图，请更新 App 或改用 JPG/PNG 格式",
		},
		{
			// 反过来：直接声明 image/heic 时白名单里没有这个 MIME，后缀 .heic 也不在白名单，
			// 于是先拿到泛化文案。这条用例把当前真实行为钉住（见报告里的体验问题）。
			name: "HEIC原图直接声明heic", kind: KindAvatar, filename: "a.heic", contentType: "image/heic",
			data: ftypBytes("heic"), wantStatus: http.StatusUnsupportedMediaType,
			wantCode:    "MEDIA_TYPE_UNSUPPORTED",
			wantMessage: "支持 jpg/png/webp 图片或 MP4 视频；HEIC 请先在相册里另存为 JPG；语音请使用音频文件",
		},
		{
			name: "声明PNG实为MP4", kind: KindAvatar, filename: "a.png", contentType: "image/png",
			data: trackMP4("vide"), wantStatus: http.StatusUnsupportedMediaType,
			wantCode: "MEDIA_TYPE_UNSUPPORTED",
		},
		{
			name: "声明PNG实为音频", kind: KindPhoto, filename: "a.png", contentType: "image/png",
			data: append([]byte("#!AMR"), bytes.Repeat([]byte{0}, 16)...), wantStatus: http.StatusUnsupportedMediaType,
			wantCode: "MEDIA_TYPE_UNSUPPORTED",
		},
		{
			name: "语音kind传图片", kind: KindChatVoice, filename: "a.amr", contentType: "audio/amr",
			data: pngBytes(t, 2, 2), wantStatus: http.StatusUnsupportedMediaType,
			wantCode: "MEDIA_TYPE_UNSUPPORTED",
		},
		{
			name: "视频kind传无视频轨MP4", kind: KindTrend, filename: "a.mp4", contentType: "video/mp4",
			data: trackMP4("soun"), wantStatus: http.StatusUnsupportedMediaType,
			wantCode: "MEDIA_TYPE_UNSUPPORTED",
		},
		{
			name: "无法识别的图片内容", kind: KindAvatar, filename: "a.jpg", contentType: "image/jpeg",
			data: []byte("<html>not an image</html>"), wantStatus: http.StatusUnsupportedMediaType,
			wantCode: "MEDIA_TYPE_UNSUPPORTED",
		},
		{
			name: "不支持的MIME且后缀不认识", kind: KindAvatar, filename: "a.gif", contentType: "image/gif",
			data: []byte("GIF89a"), wantStatus: http.StatusUnsupportedMediaType,
			wantCode:    "MEDIA_TYPE_UNSUPPORTED",
			wantMessage: "支持 jpg/png/webp 图片或 MP4 视频；HEIC 请先在相册里另存为 JPG；语音请使用音频文件",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, payload, raw := f.postUpload(t, tc.kind, tc.filename, tc.contentType, tc.data)
			if status != tc.wantStatus {
				t.Fatalf("状态码 = %d，期望 %d（body=%s）", status, tc.wantStatus, raw)
			}
			errBody, ok := payload["error"].(map[string]any)
			if !ok {
				t.Fatalf("缺少 error 结构: %s", raw)
			}
			if errBody["code"] != tc.wantCode {
				t.Fatalf("错误码 = %v，期望 %s", errBody["code"], tc.wantCode)
			}
			if tc.wantMessage != "" && errBody["message"] != tc.wantMessage {
				t.Fatalf("提示 = %v，期望 %q", errBody["message"], tc.wantMessage)
			}
		})
	}

	// 所有被拒请求都不能留下文件或行。
	if after := len(walkFiles(t, f.dir)); after != before {
		t.Fatalf("被拒请求留下 %d 个文件", after-before)
	}
	if after := f.countMedia(t, f.userID, KindAvatar); after != beforeRows {
		t.Fatalf("被拒请求留下 %d 条媒体行", after-beforeRows)
	}
}

// TestMySQLUploadSizeLimits 覆盖 8MB / 64MB 上限与「上限+1」被拒。
func TestMySQLUploadSizeLimits(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_size")
	// 恰好等于上限：合法（这里用 8MB 的 PNG 头 + 填充，嗅探只看前 12 字节）。
	exact := append(pngBytes(t, 2, 2), bytes.Repeat([]byte{0x00}, maxUploadBytes-len(pngBytes(t, 2, 2)))...)
	if len(exact) != maxUploadBytes {
		t.Fatalf("构造长度 = %d", len(exact))
	}

	t.Run("正好8MB", func(t *testing.T) {
		status, _, raw := f.postUpload(t, KindAvatar, "a.png", "image/png", exact)
		if status != http.StatusOK {
			t.Fatalf("正好 8MB 被拒: %d %s", status, raw)
		}
	})

	t.Run("8MB加1字节", func(t *testing.T) {
		over := append(exact, 0x00)
		status, payload, raw := f.postUpload(t, KindAvatar, "a.png", "image/png", over)
		if status != http.StatusRequestEntityTooLarge {
			t.Fatalf("上限+1 未被拒: %d %s", status, raw)
		}
		errBody := payload["error"].(map[string]any)
		if errBody["code"] != "MEDIA_TOO_LARGE" || errBody["message"] != "图片或语音不能超过 8MB" {
			t.Fatalf("错误体 = %v", errBody)
		}
	})

	t.Run("动态视频8MB以上允许", func(t *testing.T) {
		// 视频上限 64MB；用 8MB+1 的视频验证「同一体积在视频 kind 下合法」。
		video := trackMP4("vide")
		video = append(video, bytes.Repeat([]byte{0x00}, maxUploadBytes+1-len(video))...)
		status, _, raw := f.postUpload(t, KindTrend, "a.mp4", "video/mp4", video)
		if status != http.StatusOK {
			t.Fatalf("8MB+1 视频被拒: %d %s", status, raw)
		}
	})

	t.Run("动态视频64MB加1字节", func(t *testing.T) {
		video := trackMP4("vide")
		video = append(video, bytes.Repeat([]byte{0x00}, maxTrendVideoBytes+1-len(video))...)
		status, payload, raw := f.postUpload(t, KindTrend, "a.mp4", "video/mp4", video)
		if status != http.StatusRequestEntityTooLarge {
			t.Fatalf("64MB+1 未被拒: %d %s", status, raw)
		}
		errBody := payload["error"].(map[string]any)
		if errBody["message"] != "视频不能超过 64MB" {
			t.Fatalf("视频上限文案 = %v", errBody["message"])
		}
	})
}

// TestMySQLUploadMissingAndInvalidFields 覆盖缺文件、缺 kind、非法 kind、未登录。
func TestMySQLUploadMissingAndInvalidFields(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_fields")

	t.Run("非法kind", func(t *testing.T) {
		status, payload, raw := f.postUpload(t, "hacker_kind", "a.png", "image/png", pngBytes(t, 2, 2))
		if status != http.StatusBadRequest {
			t.Fatalf("状态码 = %d（body=%s）", status, raw)
		}
		errBody := payload["error"].(map[string]any)
		if errBody["code"] != "VALIDATION_FAILED" || errBody["message"] != "媒体类型不合法" {
			t.Fatalf("错误体 = %v", errBody)
		}
	})

	t.Run("缺少文件", func(t *testing.T) {
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		_ = writer.WriteField("kind", KindAvatar)
		_ = writer.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/ugb/media", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		out := httptest.NewRecorder()
		f.router.ServeHTTP(out, req)
		if out.Code != http.StatusBadRequest {
			t.Fatalf("状态码 = %d", out.Code)
		}
		if !strings.Contains(out.Body.String(), "缺少文件") {
			t.Fatalf("提示 = %s", out.Body.String())
		}
	})

	t.Run("未登录", func(t *testing.T) {
		f.h.currentUser = func(*gin.Context) (int64, bool) { return 0, false }
		defer func() { f.h.currentUser = func(*gin.Context) (int64, bool) { return f.userID, true } }()
		status, payload, _ := f.postUpload(t, KindAvatar, "a.png", "image/png", pngBytes(t, 2, 2))
		if status != http.StatusUnauthorized {
			t.Fatalf("状态码 = %d", status)
		}
		errBody := payload["error"].(map[string]any)
		if errBody["code"] != "AUTH_UNAUTHORIZED" || errBody["message"] != "请先登录" {
			t.Fatalf("错误体 = %v", errBody)
		}
	})
}

// TestMySQLUploadConcurrentSameFile 覆盖并发上传同一份内容：
// 每个请求必须各自落一条行 + 一个文件，路径互不冲突（随机 32hex），无死锁。
func TestMySQLUploadConcurrentSameFile(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_concurrent")
	image := pngBytes(t, 8, 8)

	const uploads = 10
	var wg sync.WaitGroup
	ids := make([]string, uploads)
	errs := make([]error, uploads)
	for i := 0; i < uploads; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			body := new(bytes.Buffer)
			writer := multipart.NewWriter(body)
			_ = writer.WriteField("kind", KindPhoto)
			header := make(textproto.MIMEHeader)
			header.Set("Content-Disposition", `form-data; name="file"; filename="same.png"`)
			header.Set("Content-Type", "image/png")
			part, err := writer.CreatePart(header)
			if err != nil {
				errs[index] = err
				return
			}
			if _, err := part.Write(image); err != nil {
				errs[index] = err
				return
			}
			if err := writer.Close(); err != nil {
				errs[index] = err
				return
			}
			req := httptest.NewRequest(http.MethodPost, "/api/ugb/media", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			out := httptest.NewRecorder()
			f.router.ServeHTTP(out, req)
			if out.Code != http.StatusOK {
				errs[index] = fmt.Errorf("status=%d body=%s", out.Code, out.Body.String())
				return
			}
			var payload map[string]any
			_ = json.Unmarshal(out.Body.Bytes(), &payload)
			data, ok := payload["data"].(map[string]any)
			if !ok {
				errs[index] = fmt.Errorf("缺少 data: %s", out.Body.String())
				return
			}
			ids[index] = data["id"].(string)
		}(i)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("并发上传超时，疑似死锁")
	}
	for index, err := range errs {
		if err != nil {
			t.Fatalf("并发上传 #%d 失败: %v", index, err)
		}
	}
	// 每个请求一条行，路径互不相同（唯一键不允许重复）。
	if got := f.countMedia(t, f.userID, KindPhoto); got != uploads {
		t.Fatalf("媒体行数 = %d，期望 %d", got, uploads)
	}
	var paths []string
	if err := f.db.Model(&ugb.Media{}).Where("owner_user_id = ?", f.userID).Pluck("path", &paths).Error; err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, path := range paths {
		if seen[path] {
			t.Fatalf("路径重复: %s", path)
		}
		seen[path] = true
	}
	// 磁盘文件数也必须等于上传数。
	if files := walkFiles(t, f.dir); len(files) != uploads {
		t.Fatalf("磁盘文件数 = %d，期望 %d", len(files), uploads)
	}
}

// TestMySQLUploadIdempotentRepeat 覆盖「同一份内容重复上传」的幂等语义：
// 不合并、不复用，每次都是独立媒体（客户端重试安全，不会丢引用）。
func TestMySQLUploadIdempotentRepeat(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_idempotent")
	image := pngBytes(t, 3, 3)
	var first string
	for i := 0; i < 3; i++ {
		status, payload, raw := f.postUpload(t, KindPhoto, "same.png", "image/png", image)
		if status != http.StatusOK {
			t.Fatalf("第 %d 次上传失败: %d %s", i+1, status, raw)
		}
		id := dataOf(t, payload)["id"].(string)
		if i == 0 {
			first = id
			continue
		}
		// 语义是「每次一个新媒体」，不是返回同一个 id。
		if id == first {
			t.Fatalf("第 %d 次复用了同一媒体 id %s", i+1, id)
		}
	}
	if got := f.countMedia(t, f.userID, KindPhoto); got != 3 {
		t.Fatalf("媒体行数 = %d，期望 3", got)
	}
}

// TestMySQLUploadRollbackRemovesOrphanFile 覆盖事务/落库失败回滚：
// 入库失败时磁盘文件必须被删掉，不能留孤儿文件。
func TestMySQLUploadRollbackRemovesOrphanFile(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_orphan")
	// 制造入库失败：把 ugb_media 改名，让 Create 直接报错。
	if err := f.db.Exec("RENAME TABLE ugb_media TO ugb_media_broken").Error; err != nil {
		t.Fatalf("重命名失败: %v", err)
	}
	status, payload, raw := f.postUpload(t, KindPhoto, "a.png", "image/png", pngBytes(t, 4, 4))
	if status != http.StatusInternalServerError {
		t.Fatalf("状态码 = %d，期望 500（body=%s）", status, raw)
	}
	errBody, ok := payload["error"].(map[string]any)
	if !ok || errBody["code"] != "INTERNAL_ERROR" || errBody["message"] != "服务器内部错误" {
		t.Fatalf("错误体 = %s", raw)
	}
	// 关键断言：失败路径不能留下写了一半的文件。
	if files := walkFiles(t, f.dir); len(files) != 0 {
		t.Fatalf("入库失败后残留 %d 个孤儿文件: %v", len(files), files)
	}
	// 恢复表名，确认恢复后仍能正常上传（证明不是把库搞坏了）。
	if err := f.db.Exec("RENAME TABLE ugb_media_broken TO ugb_media").Error; err != nil {
		t.Fatal(err)
	}
	if status, _, raw := f.postUpload(t, KindPhoto, "b.png", "image/png", pngBytes(t, 4, 4)); status != http.StatusOK {
		t.Fatalf("恢复后上传失败: %d %s", status, raw)
	}
}

// TestMySQLUploadContextCancel 覆盖取消：请求取消时不得留下媒体行。
func TestMySQLUploadContextCancel(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_ctx")
	before := f.countMedia(t, f.userID, KindPhoto)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("kind", KindPhoto)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="a.png"`)
	header.Set("Content-Type", "image/png")
	part, _ := writer.CreatePart(header)
	_, _ = part.Write(pngBytes(t, 4, 4))
	_ = writer.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/ugb/media", body).WithContext(ctx)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	out := httptest.NewRecorder()
	f.router.ServeHTTP(out, req)

	// 已取消的 context：要么被拒（4xx/5xx），要么根本没写入库；绝不能留下行。
	if after := f.countMedia(t, f.userID, KindPhoto); after != before {
		t.Fatalf("取消的请求写入了 %d 条媒体行", after-before)
	}
}

// TestMySQLMediaAuditStatusPermissionAndStates 覆盖 /media/:id/audit 的权限与状态映射。
func TestMySQLMediaAuditStatusPermissionAndStates(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_audit")
	now := time.Now().UTC()
	// seq 保证每次调用 path 唯一（ugb_media 上有 path 唯一键）。
	seq := 0
	makeMedia := func(status string) ugb.Media {
		seq++
		media := ugb.Media{
			OwnerUserID: f.userID, Kind: KindAvatar,
			Path: "avatar/2026/12/08/" + strings.ToLower(status) + "-" + strconv.Itoa(seq) + ".jpg",
			Mime: "image/jpeg", Size: 1, Status: status, CreatedAt: now, UpdatedAt: now,
		}
		if err := f.db.Create(&media).Error; err != nil {
			t.Fatal(err)
		}
		return media
	}

	read := func(id int64, userID int64) (int, map[string]any) {
		f.userID = userID
		defer func() { f.userID = 501 }()
		req := httptest.NewRequest(http.MethodGet, "/api/ugb/media/"+strconv.FormatInt(id, 10)+"/audit", nil)
		out := httptest.NewRecorder()
		f.router.ServeHTTP(out, req)
		var payload map[string]any
		_ = json.Unmarshal(out.Body.Bytes(), &payload)
		return out.Code, payload
	}

	t.Run("正常状态映射", func(t *testing.T) {
		normal := makeMedia("NORMAL")
		status, payload := read(normal.ID, f.userID)
		if status != 200 {
			t.Fatalf("状态码 = %d", status)
		}
		data := dataOf(t, payload)
		if data["status"] != "PASS" || data["kind"] != KindAvatar {
			t.Fatalf("data = %v", data)
		}
		if data["mediaId"] != strconv.FormatInt(normal.ID, 10) {
			t.Fatalf("mediaId = %v", data["mediaId"])
		}
	})

	t.Run("审核中映射REVIEW", func(t *testing.T) {
		auditing := makeMedia("AUDITING")
		_, payload := read(auditing.ID, f.userID)
		if dataOf(t, payload)["status"] != "REVIEW" {
			t.Fatalf("data = %v", payload)
		}
	})

	t.Run("审核表PASS先于媒体行翻转", func(t *testing.T) {
		// 审核回调先写 ugb_media_audit，再改 ugb_media；中间态必须报 PASS。
		auditing := makeMedia("AUDITING")
		if err := f.db.Exec("INSERT INTO ugb_media_audit (media_id, user_id, biz, url, status, suggestion) VALUES (?, ?, 'avatar', 'x', 'PASS', '')", auditing.ID, f.userID).Error; err != nil {
			t.Fatal(err)
		}
		_, payload := read(auditing.ID, f.userID)
		if dataOf(t, payload)["status"] != "PASS" {
			t.Fatalf("data = %v", payload)
		}
	})

	t.Run("审核表BLOCK先于媒体行翻转", func(t *testing.T) {
		auditing := makeMedia("AUDITING")
		if err := f.db.Exec("INSERT INTO ugb_media_audit (media_id, user_id, biz, url, status, suggestion, label) VALUES (?, ?, 'avatar', 'x', 'BLOCK', 'porn', 'porn')", auditing.ID, f.userID).Error; err != nil {
			t.Fatal(err)
		}
		_, payload := read(auditing.ID, f.userID)
		data := dataOf(t, payload)
		if data["status"] != "BLOCK" {
			t.Fatalf("data = %v", data)
		}
		if data["reason"] == "" || data["reason"] == nil {
			t.Fatalf("BLOCK 必须带原因: %v", data)
		}
	})

	t.Run("已封禁映射BLOCK", func(t *testing.T) {
		blocked := makeMedia("BLOCKED")
		_, payload := read(blocked.ID, f.userID)
		if dataOf(t, payload)["status"] != "BLOCK" {
			t.Fatalf("data = %v", payload)
		}
	})

	t.Run("越权读他人媒体返回404", func(t *testing.T) {
		other := makeMedia("NORMAL")
		status, payload := read(other.ID, f.userID+1)
		if status != http.StatusNotFound {
			t.Fatalf("越权状态码 = %d", status)
		}
		errBody := payload["error"].(map[string]any)
		if errBody["code"] != "NOT_FOUND" || errBody["message"] != "媒体不存在" {
			t.Fatalf("错误体 = %v", errBody)
		}
	})

	t.Run("非法id", func(t *testing.T) {
		for _, raw := range []string{"0", "-1", "abc"} {
			f.userID = 501
			req := httptest.NewRequest(http.MethodGet, "/api/ugb/media/"+raw+"/audit", nil)
			out := httptest.NewRecorder()
			f.router.ServeHTTP(out, req)
			if out.Code != http.StatusBadRequest {
				t.Fatalf("id=%s 状态码 = %d", raw, out.Code)
			}
			if !strings.Contains(out.Body.String(), "媒体 id 无效") {
				t.Fatalf("id=%s 提示 = %s", raw, out.Body.String())
			}
		}
	})
}

// TestMySQLServeRequiresMediaRow 覆盖公开静态路由的「必须入库且 NORMAL」闸门。
func TestMySQLServeRequiresMediaRow(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_serve")
	// 磁盘上放一个文件，但库里没有对应行 → 必须 404（防任意文件枚举）。
	rel := "avatar/2026/12/08/unregistered.png"
	abs := filepath.Join(f.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, pngBytes(t, 2, 2), 0o644); err != nil {
		t.Fatal(err)
	}

	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		out := httptest.NewRecorder()
		f.router.ServeHTTP(out, req)
		return out
	}

	if out := get("/api/ugb/media/file/" + rel); out.Code != http.StatusNotFound {
		t.Fatalf("未登记文件被公开: %d", out.Code)
	}

	// 登记成 AUDITING 仍不可公开（审核中不能出现在公开静态路由）。
	now := time.Now().UTC()
	media := ugb.Media{OwnerUserID: f.userID, Kind: KindAvatar, Path: rel, Mime: "image/png", Size: 1, Status: "AUDITING", CreatedAt: now, UpdatedAt: now}
	if err := f.db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}
	if out := get("/api/ugb/media/file/" + rel); out.Code != http.StatusNotFound {
		t.Fatalf("审核中文件被公开: %d", out.Code)
	}

	// 放行后必须能读到，且头像带 cross-origin（H5 需要）。
	if err := f.db.Model(&media).Update("status", "NORMAL").Error; err != nil {
		t.Fatal(err)
	}
	out := get("/api/ugb/media/file/" + rel)
	if out.Code != http.StatusOK {
		t.Fatalf("放行后仍不可读: %d", out.Code)
	}
	if out.Header().Get("Cross-Origin-Resource-Policy") != "cross-origin" {
		t.Fatalf("头像缺少 CORP: %v", out.Header())
	}
	if out.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("Content-Type = %q", out.Header().Get("Content-Type"))
	}
}

// TestMySQLPrivateMediaPermission 覆盖私聊媒体的鉴权读取：
// 非本人且无聊天引用时必须 404，本人可读。
func TestMySQLPrivateMediaPermission(t *testing.T) {
	f := newUploadFixture(t, "ugb_auth_test_upload_private")
	now := time.Now().UTC()
	rel := "chat_image/2026/12/08/secret.jpg"
	abs := filepath.Join(f.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte{0xFF, 0xD8, 0xFF, 0xE0}, 0o644); err != nil {
		t.Fatal(err)
	}
	media := ugb.Media{OwnerUserID: f.userID, Kind: KindChatImage, Path: rel, Mime: "image/jpeg", Size: 4, Status: "NORMAL", CreatedAt: now, UpdatedAt: now}
	if err := f.db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}

	readPrivate := func(userID int64) int {
		f.userID = userID
		defer func() { f.userID = 501 }()
		req := httptest.NewRequest(http.MethodGet, "/api/ugb/media/private/"+rel, nil)
		out := httptest.NewRecorder()
		f.router.ServeHTTP(out, req)
		return out.Code
	}

	if code := readPrivate(f.userID); code != http.StatusOK {
		t.Fatalf("本人读私聊图 = %d，期望 200", code)
	}
	// 非本人：没有聊天引用 → 必须 404（隐藏存在性，不能 403 泄露）。
	if code := readPrivate(f.userID + 1); code != http.StatusNotFound {
		t.Fatalf("他人读私聊图 = %d，期望 404", code)
	}

	// CanReadPrivateMedia 直调：actor<=0 与非法路径都必须 false。
	allowed, err := CanReadPrivateMedia(context.Background(), f.db, 0, rel)
	if err != nil || allowed {
		t.Fatalf("actor=0 应拒绝: %v %v", allowed, err)
	}
	allowed, err = CanReadPrivateMedia(context.Background(), f.db, f.userID, "avatar/a.jpg")
	if err != nil || allowed {
		t.Fatalf("非私聊路径应拒绝: %v %v", allowed, err)
	}
	allowed, err = CanReadPrivateMedia(context.Background(), f.db, f.userID, "chat_image/missing.jpg")
	if err != nil || allowed {
		t.Fatalf("未登记路径应拒绝: %v %v", allowed, err)
	}
}
