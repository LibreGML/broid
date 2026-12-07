// Package upload owns UGB media uploads: authenticated multipart image
// uploads stored on a mounted volume, served back through a public file
// route. Objects are recorded in the Go-owned ugb_media table.
package upload

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/upload/upload.go — 本文件职责：upload（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/upload/upload.go
// 搜: 上传 媒体 审核 看图 403 转码 Media GatedImageKind 转码超时 ffprobe HDR needsMobileEncode 草稿预览 已焚毁 ImageAuditHook MediaItem Options PublicURL Register /api/ugb/media /api/ugb/media/file/ /api/ugb/media/file/*filepath AUTH_UNAUTHORIZ...
// API: /api/ugb/media /api/ugb/media/file/ /api/ugb/media/file/*filepath
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR MEDIA_STREAM_UNAVAILABLE MEDIA_TOO_LARGE MEDIA_TYPE_UNSUPPORTED VALIDATION_FAILED
const (
	maxUploadBytes     = 8 << 20  // 8MB
	maxTrendVideoBytes = 64 << 20 // MP4 videos only; image/audio limits stay unchanged.

	KindTrend      = "trend"
	KindTrendVoice = "trend_voice"
	KindAvatar     = "avatar"
	KindPhoto      = "photo"
	KindBackground = "background"
	KindRoomCover  = "room_cover"
	KindChatImage  = "chat_image"
	KindChatVoice  = "chat_voice"
	KindChatVideo  = "chat_video"
	KindMallCover  = "mall_cover"
	KindMallLogo   = "mall_logo"
)

var (
	allowedMime = map[string]string{
		"image/jpeg":  ".jpg",
		"image/png":   ".png",
		"image/webp":  ".webp",
		"audio/mp4":   ".m4a",
		"audio/mpeg":  ".mp3",
		"audio/aac":   ".aac",
		"audio/amr":   ".amr",
		"audio/3gpp":  ".3gp",
		"audio/wav":   ".wav",
		"audio/x-wav": ".wav",
		"video/mp4":   ".mp4",
	}
	allowedKinds = map[string]bool{
		KindTrend: true, KindTrendVoice: true, KindAvatar: true, KindPhoto: true,
		KindBackground: true, KindRoomCover: true, KindChatImage: true, KindChatVoice: true,
		KindChatVideo: true, KindMallCover: true, KindMallLogo: true,
	}
)

// MediaItem 结构体：媒体道具。
type MediaItem struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	Mime        string `json:"mime"`
	AuditStatus string `json:"auditStatus,omitempty"` // PASS | REVIEW (gated images)
	AuditReason string `json:"auditReason,omitempty"`
}

// ImageAuditHook：Image审核Hook。
type ImageAuditHook func(ctx context.Context, mediaID, userID int64, biz, publicURL, objectKey, jobID, suggestion string)

// Options 结构体：Options（见实现）。
type Options struct {
	Cos        *ugbcos.Client
	AfterImage ImageAuditHook
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	db          *gorm.DB
	currentUser func(*gin.Context) (int64, bool)
	baseDir     string
	publicBase  string
	cos         *ugbcos.Client
	afterImage  ImageAuditHook
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/media、/api/ugb/media/file/、/api/ugb/media/file/*filepath。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, db *gorm.DB, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool), opts ...Options) {
	h := &handler{
		db:          db,
		currentUser: currentUser,
		baseDir:     strings.TrimSpace(os.Getenv("UGB_MEDIA_DIR")),
		publicBase:  strings.TrimRight(strings.TrimSpace(os.Getenv("UGB_MEDIA_PUBLIC_BASE_URL")), "/"),
	}
	if len(opts) > 0 {
		h.cos = opts[0].Cos
		h.afterImage = opts[0].AfterImage
	}
	if h.baseDir == "" {
		h.baseDir = "/data/ugb-media"
	}
	group := router.Group("/api/ugb/media")
	group.Use(authMiddleware)
	group.POST("", h.upload)
	group.GET("/:id/audit", h.mediaAuditStatus)
	group.GET("/private/*filepath", h.privateRead(false))
	group.HEAD("/private/*filepath", h.privateRead(true))

	// Public file serving (no auth: media URLs must render anywhere).
	// HEAD 与 GET 同路径：MediaPlayer / 部分 CDN 探测会先发 HEAD。
	router.GET("/api/ugb/media/file/*filepath", h.serve)
	router.HEAD("/api/ugb/media/file/*filepath", h.serveHead)
}

// upload：upload（见实现）。
func (h *handler) upload(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	// Only uploads get a longer deadline; other API requests retain the server's 15s cap.
	controller := http.NewResponseController(c.Writer)
	_ = controller.SetReadDeadline(time.Now().Add(120 * time.Second))
	_ = controller.SetWriteDeadline(time.Now().Add(120 * time.Second))
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			response.Error(c, http.StatusRequestEntityTooLarge, "MEDIA_TOO_LARGE", "上传请求过大，视频不能超过64MB")
		} else {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "上传请求不完整，请重试")
		}
		return
	}
	kind := c.PostForm("kind")
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	if kind == "" {
		kind = KindTrend
	}
	if !allowedKinds[kind] {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "媒体类型不合法")
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "缺少文件")
		return
	}
	limit := uploadLimit(kind, fileHeader.Header.Get("Content-Type"), fileHeader.Filename)
	if fileHeader.Size > limit {
		response.Error(c, http.StatusRequestEntityTooLarge, "MEDIA_TOO_LARGE", uploadLimitMessage(limit))
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "文件不可读")
		return
	}
	defer file.Close()

	mime := fileHeader.Header.Get("Content-Type")
	ext, ok := allowedMime[mime]
	if !ok {
		// 客户端常给 application/octet-stream：按文件名后缀兜底识别。
		ext, ok = extByFilename(fileHeader.Filename)
		if ok {
			mime = mimeByExt(ext)
		}
	}
	if !ok {
		response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "支持 jpg/png/webp 图片或 MP4 视频；HEIC 请先在相册里另存为 JPG；语音请使用音频文件")
		return
	}

	// 读取内容并落盘：路径 = kind/YYYY/MM/DD/<32hex><ext>。
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(data)) > limit {
		response.Error(c, http.StatusRequestEntityTooLarge, "MEDIA_TOO_LARGE", uploadLimitMessage(limit))
		return
	}
	if sniffed := sniffMedia(data); sniffed != "" {
		if sniffed == "image/heic" {
			// 明确告知而不是「文件内容与声明类型不符」：客户端转码后就不会再出现。
			response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_HEIC_UNSUPPORTED", "暂不支持 HEIC/HEIF 原图，请更新 App 或改用 JPG/PNG 格式")
			return
		}
		mapped, ok := allowedMime[sniffed]
		if !ok {
			response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "文件内容与声明类型不符")
			return
		}
		if (kind == KindChatVoice || kind == KindTrendVoice) && !strings.HasPrefix(sniffed, "audio/") {
			response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "语音文件格式不正确")
			return
		}
		if strings.HasPrefix(sniffed, "video/") && ((kind != KindTrend && kind != KindChatVideo) || !hasMP4VideoTrack(data)) {
			response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "仅动态与私聊视频支持包含视频轨道的 MP4 文件")
			return
		}
		if kind != KindChatVoice && kind != KindTrendVoice && !strings.HasPrefix(sniffed, "image/") &&
			!((kind == KindTrend || kind == KindChatVideo) && sniffed == "video/mp4") {
			response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "图片文件格式不正确")
			return
		}
		ext = mapped
		mime = sniffed
		if mime != "video/mp4" && len(data) > maxUploadBytes {
			response.Error(c, http.StatusRequestEntityTooLarge, "MEDIA_TOO_LARGE", uploadLimitMessage(maxUploadBytes))
			return
		}
	} else if kind == KindChatVoice || kind == KindTrendVoice {
		if !looksLikeAudio(ext, data) {
			response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "无法识别的语音内容")
			return
		}
	} else {
		response.Error(c, http.StatusUnsupportedMediaType, "MEDIA_TYPE_UNSUPPORTED", "无法识别的图片内容")
		return
	}
	now := time.Now().UTC()
	rel := filepath.Join(kind, now.Format("2006/01/02"), randHex(16)+ext)
	if err := os.MkdirAll(h.baseDir, 0o755); err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	root, err := os.OpenRoot(h.baseDir)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	defer root.Close()
	if err := root.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	if err := root.WriteFile(rel, data, 0o644); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}

	gated := strings.HasPrefix(mime, "image/") && GatedImageKind(kind)
	status := "NORMAL"
	if gated {
		status = "AUDITING"
	}
	media := &ugb.Media{
		OwnerUserID: userID,
		Kind:        kind,
		Path:        filepath.ToSlash(rel),
		Mime:        mime,
		Size:        len(data),
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := h.db.WithContext(c.Request.Context()).Create(media).Error; err != nil {
		_ = root.Remove(rel)
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}

	// Preview/contract URL stays on API file path until PASS (CDN only after audit).
	previewURL := h.publicURL(media.Path)
	objectKey := ""
	jobID := ""
	suggestion := ""
	if strings.HasPrefix(mime, "image/") && h.cos != nil && h.cos.Ready() && auditableImageKind(kind) {
		objectKey = ugbcos.ObjectKey(kind, ext)
		if putErr := h.cos.PutObject(c.Request.Context(), objectKey, data, mime); putErr != nil {
			slog.Error("cos put object failed", "kind", kind, "error", putErr)
			suggestion = "cos_put_failed"
			objectKey = ""
		} else {
			suggestion = "cos_uploaded"
			_ = h.db.WithContext(c.Request.Context()).Model(media).Updates(map[string]any{
				"object_key": objectKey, "updated_at": now,
			}).Error
			media.ObjectKey = objectKey
			if id, submitErr := h.cos.SubmitImageAudit(c.Request.Context(), objectKey); submitErr != nil {
				slog.Warn("cos submit image audit failed", "objectKey", objectKey, "error", submitErr)
				suggestion = "cos_submit_failed"
			} else {
				jobID = id
				if suggestion == "cos_uploaded" {
					suggestion = "cos_audit_submitted"
				}
			}
		}
	}
	if h.afterImage != nil && strings.HasPrefix(mime, "image/") && auditableImageKind(kind) {
		h.afterImage(c.Request.Context(), media.ID, userID, kind, previewURL, objectKey, jobID, suggestion)
	}

	item := MediaItem{
		ID:   strconv.FormatInt(media.ID, 10),
		URL:  previewURL,
		Mime: media.Mime,
	}
	if gated {
		item.AuditStatus = "REVIEW"
	} else {
		item.AuditStatus = "PASS"
	}
	response.Data(c, http.StatusOK, item)
}

// auditableImageKind：auditableImageKind（见实现）。
func auditableImageKind(kind string) bool {
	switch kind {
	case KindTrend, KindAvatar, KindPhoto, KindBackground, KindRoomCover, KindChatImage, KindMallCover, KindMallLogo:
		return true
	default:
		return false
	}
}

// serve：serve（见实现）。
func (h *handler) serve(c *gin.Context) {
	rel, abs, mimeType, ok := h.resolveFile(c)
	if !ok {
		return
	}
	if mimeType == "video/mp4" {
		// Keep the larger video response from inheriting the API's 15-second write cap.
		_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(120 * time.Second))
	}
	root, err := os.OpenRoot(h.baseDir)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer root.Close()
	file, err := root.Open(rel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.Status(http.StatusNotFound)
			return
		}
		c.Status(http.StatusInternalServerError)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	if h.servePreview(c, rel, file, info) {
		return
	}
	relSlash := filepath.ToSlash(rel)
	streamableVideo := mimeType == "video/mp4" && c.Query("ugb_stream") == "1" &&
		(strings.HasPrefix(relSlash, KindTrend+"/") || strings.HasPrefix(relSlash, KindChatVideo+"/"))
	if streamableVideo {
		if optimized, optimizeErr := publicVideoStreams.open(c.Request.Context(), file, rel, info); optimizeErr == nil {
			defer optimized.Close()
			c.Header("Content-Type", mimeType)
			http.ServeContent(c.Writer, c.Request, filepath.Base(abs), info.ModTime(), optimized)
			return
		}
		// Never serve two different representations under one ranged URL: a later
		// request could otherwise seek with offsets obtained from the other file.
		// The client can restart using the unchanged original URL.
		c.Header("Retry-After", "1")
		c.Header("Cache-Control", "no-store")
		response.Error(c, http.StatusServiceUnavailable, "MEDIA_STREAM_UNAVAILABLE", "流畅视频暂不可用，请播放原画")
		return
	}
	// Only validated, existing public avatar images may embed in opaque-origin H5.
	// Other kinds (including chat media) retain the global same-site policy.
	if strings.HasPrefix(filepath.ToSlash(rel), KindAvatar+"/") && strings.HasPrefix(mimeType, "image/") {
		c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	}
	c.Header("Content-Type", mimeType)
	if !c.GetBool("ugb.privateMedia") && strings.HasPrefix(mimeType, "image/") {
		c.Header("Cache-Control", "public, max-age=604800")
	}
	http.ServeContent(c.Writer, c.Request, filepath.Base(abs), info.ModTime(), file)
}

// serveHead：serveHead（见实现）。
func (h *handler) serveHead(c *gin.Context) {
	if _, ok := parsePreviewEdge(c.Query("ugb_preview")); ok || c.Query("ugb_stream") == "1" {
		h.serve(c)
		return
	}
	rel, _, mimeType, ok := h.resolveFile(c)
	if !ok {
		return
	}
	root, err := os.OpenRoot(h.baseDir)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer root.Close()
	info, err := root.Stat(rel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.Status(http.StatusNotFound)
			return
		}
		c.Status(http.StatusInternalServerError)
		return
	}
	// Only validated, existing public avatar images may embed in opaque-origin H5.
	// Other kinds (including chat media) retain the global same-site policy.
	if strings.HasPrefix(filepath.ToSlash(rel), KindAvatar+"/") && strings.HasPrefix(mimeType, "image/") {
		c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	}
	c.Header("Content-Type", mimeType)
	c.Header("Content-Length", strconv.FormatInt(info.Size(), 10))
	c.Status(http.StatusOK)
}

// resolveFile：resolveFile（见实现）。
func (h *handler) resolveFile(c *gin.Context) (rel, abs, mimeType string, ok bool) {
	rel = c.Param("filepath")
	rel = strings.TrimPrefix(rel, "/")
	// Compatibility is explicit. New Android consumers use the authenticated
	// route; legacy URLs remain readable until older clients have migrated.
	if privateKind(rel) && strings.EqualFold(os.Getenv("UGB_MEDIA_LEGACY_CHAT_READS"), "off") && !c.GetBool("ugb.privateMedia") {
		c.Status(http.StatusNotFound)
		return "", "", "", false
	}
	if rel == "" || strings.Contains(rel, "..") {
		c.Status(http.StatusNotFound)
		return "", "", "", false
	}
	abs = filepath.Join(h.baseDir, filepath.FromSlash(rel))
	// 双保险：解析后必须仍在媒体根目录内。
	if !strings.HasPrefix(filepath.Clean(abs), filepath.Clean(h.baseDir)+string(os.PathSeparator)) {
		c.Status(http.StatusNotFound)
		return "", "", "", false
	}
	ext := strings.ToLower(path.Ext(rel))
	mimeType, found := mimeByExtMap[ext]
	if !found {
		c.Status(http.StatusNotFound)
		return "", "", "", false
	}
	// 用户上传类路径必须在 ugb_media 登记且 NORMAL，防止任意文件枚举。
	// 平台预制资源（platform-avatars 等）不强制入库。
	if requiresMediaRow(rel) && h.db != nil {
		var n int64
		slash := filepath.ToSlash(rel)
		if err := h.db.WithContext(c.Request.Context()).Model(&ugb.Media{}).
			Where("path = ? AND status = ?", slash, "NORMAL").
			Limit(1).Count(&n).Error; err != nil || n == 0 {
			c.Status(http.StatusNotFound)
			return "", "", "", false
		}
	}
	return rel, abs, mimeType, true
}

// requiresMediaRow：requires媒体Row。
func requiresMediaRow(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, p := range []string{
		"chat_image/", "chat_voice/", "chat_video/", "avatar/", "photo/", "background/", "trend/",
		"mall_cover/", "mall_logo/", "room_cover/",
	} {
		if strings.HasPrefix(rel, p) {
			return true
		}
	}
	return false
}

// sniffMedia：sniff媒体。
func sniffMedia(data []byte) string {
	if len(data) < 12 {
		return ""
	}
	switch {
	case data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg"
	case data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47:
		return "image/png"
	case data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 &&
		data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50:
		return "image/webp"
	case data[0] == 0x49 && data[1] == 0x44 && data[2] == 0x33:
		return "audio/mpeg" // ID3 MP3
	case data[0] == 0xFF && (data[1]&0xF6) == 0xF0:
		return "audio/aac" // ADTS, including Android AAC recordings.
	case data[0] == 0xFF && (data[1]&0xE0) == 0xE0:
		return "audio/mpeg"
	case len(data) > 8 && string(data[4:8]) == "ftyp":
		if heifBrand(data) {
			// HEIC/HEIF 先于 MP4 判断：不然手机照片会被当成 audio/mp4，
			// 最终报「图片文件格式不正确」，用户完全不知道要怎么办。
			return "image/heic"
		}
		if hasMP4VideoTrack(data) {
			return "video/mp4"
		}
		// ISO BMFF audio retains the existing M4A recording path.
		return "audio/mp4"
	case data[0] == 0x23 && data[1] == 0x21 && data[2] == 0x41 && data[3] == 0x4D: // #!AMR
		return "audio/amr"
	case data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 &&
		len(data) > 11 && data[8] == 0x57 && data[9] == 0x41 && data[10] == 0x56 && data[11] == 0x45:
		return "audio/wav"
	default:
		return ""
	}
}

// heifBrand 识别 HEIC/HEIF：ftyp 的 major brand 或 compatible brands。
// 三星/小米的「高效格式」、iPhone 传来的照片都是这套品牌，客户端没转码时会走到这里。
func heifBrand(data []byte) bool {
	if len(data) < 12 || string(data[4:8]) != "ftyp" {
		return false
	}
	if isHeifBrand(string(data[8:12])) {
		return true
	}
	for box := data[12:]; len(box) >= 4; box = box[4:] {
		if isHeifBrand(string(box[:4])) {
			return true
		}
	}
	return false
}

// isHeifBrand：HEIC/HEIF 常见 major/compatible brand。
func isHeifBrand(brand string) bool {
	switch strings.ToLower(brand) {
	case "heic", "heix", "hevc", "hevx", "heim", "heis", "mif1", "msf1":
		return true
	default:
		return false
	}
}

// looksLikeAudio：looks点赞Audio。
func looksLikeAudio(ext string, data []byte) bool {
	return strings.HasPrefix(sniffMedia(data), "audio/")
}

// publicURL：publicURL（见实现）。
func (h *handler) publicURL(rel string) string {
	return PublicURL(rel)
}

// PublicURL：PublicURL（见实现）。
func PublicURL(rel string) string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("UGB_MEDIA_PUBLIC_BASE_URL")), "/")
	if base != "" {
		return base + "/" + rel
	}
	return "/api/ugb/media/file/" + rel
}

// randHex：randHex（见实现）。
func randHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// extByFilename：扩展ByFilename。
func extByFilename(name string) (string, bool) {
	ext := strings.ToLower(path.Ext(name))
	_, ok := mimeByExtMap[ext]
	return ext, ok
}

// mimeByExt：mimeBy扩展。
func mimeByExt(ext string) string { return mimeByExtMap[ext] }

var mimeByExtMap = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
	".m4a":  "audio/mp4",
	".mp3":  "audio/mpeg",
	".aac":  "audio/aac",
	".amr":  "audio/amr",
	".3gp":  "audio/3gpp",
	".wav":  "audio/wav",
	".mp4":  "video/mp4",
}

// uploadLimit：uploadLimit（见实现）。
func uploadLimit(kind, mime, filename string) int64 {
	if (kind == KindTrend || kind == KindChatVideo) &&
		(mime == "video/mp4" || strings.EqualFold(path.Ext(filename), ".mp4")) {
		return maxTrendVideoBytes
	}
	return maxUploadBytes
}

// uploadLimitMessage：uploadLimit消息。
func uploadLimitMessage(limit int64) string {
	if limit == maxTrendVideoBytes {
		return "视频不能超过 64MB"
	}
	return "图片或语音不能超过 8MB"
}

// hasMP4VideoTrack：hasMP4VideoTrack（见实现）。
func hasMP4VideoTrack(data []byte) bool {
	if len(data) < 16 || string(data[4:8]) != "ftyp" {
		return false
	}
	var walk func([]byte, int) bool
	walk = func(boxes []byte, depth int) bool {
		if depth > 4 {
			return false
		}
		for len(boxes) >= 8 {
			size := uint64(binary.BigEndian.Uint32(boxes[:4]))
			header := uint64(8)
			if size == 1 {
				if len(boxes) < 16 {
					return false
				}
				size = binary.BigEndian.Uint64(boxes[8:16])
				header = 16
			} else if size == 0 {
				size = uint64(len(boxes))
			}
			if size < header || size > uint64(len(boxes)) {
				return false
			}
			typ := string(boxes[4:8])
			payload := boxes[header:size]
			if depth == 3 && typ == "hdlr" && len(payload) >= 12 && string(payload[8:12]) == "vide" {
				return true
			}
			if (depth == 0 && typ == "moov") || (depth == 1 && typ == "trak") || (depth == 2 && typ == "mdia") {
				if walk(payload, depth+1) {
					return true
				}
			}
			boxes = boxes[size:]
		}
		return false
	}
	return walk(data, 0)
}
