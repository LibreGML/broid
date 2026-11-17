package upload

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func previewFixture(t *testing.T) (string, []byte) {
	t.Helper()
	dir := t.TempDir()
	source := image.NewRGBA(image.Rect(0, 0, 192, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 192; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 30, G: 170, B: 120, A: 255})
		}
	}
	var original bytes.Buffer
	if err := png.Encode(&original, source); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{KindTrend, KindAvatar, KindPhoto, KindBackground, KindRoomCover, KindChatImage, KindChatVoice, KindMallCover, "platform-avatars", "trend_extra"} {
		if err := os.MkdirAll(filepath.Join(dir, kind), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, kind, "picture.png"), original.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, original.Bytes()
}

func previewRouter(directory string, private bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler{baseDir: directory}
	if private {
		r.Use(func(c *gin.Context) { c.Set("ugb.privateMedia", true); c.Header("Cache-Control", "private, no-store") })
	}
	r.GET("/file/*filepath", h.serve)
	r.HEAD("/file/*filepath", h.serveHead)
	return r
}

func TestPublicPreviewFixedSizeAspectAndHead(t *testing.T) {
	directory, original := previewFixture(t)
	r := previewRouter(directory, false)
	var preview []byte
	for _, kind := range []string{KindTrend, KindAvatar, KindPhoto, KindBackground, KindRoomCover} {
		request := httptest.NewRequest("GET", "/file/"+kind+"/picture.png?ugb_preview=48", nil)
		out := httptest.NewRecorder()
		r.ServeHTTP(out, request)
		if out.Code != 200 || out.Header().Get("Content-Type") != "image/jpeg" {
			t.Fatalf("%s status=%d type=%s", kind, out.Code, out.Header().Get("Content-Type"))
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(out.Body.Bytes()))
		if err != nil || cfg.Width != 48 || cfg.Height != 24 || bytes.Equal(original, out.Body.Bytes()) {
			t.Fatalf("not a real 48px aspect-preserving JPEG: %v %+v", err, cfg)
		}
		preview = out.Body.Bytes()
	}
	head := httptest.NewRecorder()
	r.ServeHTTP(head, httptest.NewRequest("HEAD", "/file/trend/picture.png?ugb_preview=48", nil))
	if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") != strconv.Itoa(len(preview)) || head.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("HEAD does not describe preview: %d %v", head.Code, head.Header())
	}
	plain := httptest.NewRecorder()
	r.ServeHTTP(plain, httptest.NewRequest("GET", "/file/trend/picture.png", nil))
	if plain.Code != 200 || !bytes.Equal(plain.Body.Bytes(), original) || plain.Header().Get("Content-Type") != "image/png" {
		t.Fatal("ordinary URL changed")
	}
}

func TestPrivateAndUnknownNamespacesNeverGetDerivedPreview(t *testing.T) {
	directory, original := previewFixture(t)
	t.Setenv("UGB_MEDIA_LEGACY_CHAT_READS", "")
	r := previewRouter(directory, false)
	for _, kind := range []string{KindChatImage, KindChatVoice, KindMallCover, "platform-avatars", "trend_extra"} {
		out := httptest.NewRecorder()
		r.ServeHTTP(out, httptest.NewRequest("GET", "/file/"+kind+"/picture.png?ugb_preview=48", nil))
		if out.Code != 200 || !bytes.Equal(out.Body.Bytes(), original) || out.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("namespace %s entered preview path", kind)
		}
	}
	t.Setenv("UGB_MEDIA_LEGACY_CHAT_READS", "off")
	denied := httptest.NewRecorder()
	r.ServeHTTP(denied, httptest.NewRequest("GET", "/file/chat_image/picture.png?ugb_preview=48", nil))
	if denied.Code != 404 {
		t.Fatal("preview bypassed private legacy read restriction")
	}
	privateTrend := httptest.NewRecorder()
	previewRouter(directory, true).ServeHTTP(privateTrend, httptest.NewRequest("GET", "/file/trend/picture.png?ugb_preview=48", nil))
	if !bytes.Equal(privateTrend.Body.Bytes(), original) || privateTrend.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("private route generated preview for public namespace")
	}
	// 已鉴权私聊图允许 360 预览（列表加速）；trend 等公开命名空间仍不可走 private 旗标。
	privateChat := httptest.NewRecorder()
	previewRouter(directory, true).ServeHTTP(privateChat, httptest.NewRequest("GET", "/file/chat_image/picture.png?ugb_preview=360", nil))
	if privateChat.Code != 200 || privateChat.Header().Get("Content-Type") != "image/jpeg" || bytes.Equal(privateChat.Body.Bytes(), original) {
		t.Fatal("authenticated chat_image should get derived 360 preview")
	}
}

func TestPreviewUnknownSizesAndSaturationFallBack(t *testing.T) {
	directory, original := previewFixture(t)
	r := previewRouter(directory, false)
	for _, query := range []string{"ugb_preview=96", "ugb_preview=48&ugb_preview=96", "ugb_preview=048"} {
		out := httptest.NewRecorder()
		r.ServeHTTP(out, httptest.NewRequest("GET", "/file/trend/picture.png?"+query, nil))
		if out.Code != 200 || !bytes.Equal(out.Body.Bytes(), original) {
			t.Fatal("arbitrary size accepted or broke original")
		}
	}
	for i := 0; i < 4; i++ {
		publicPreviews.slots <- struct{}{}
	}
	defer func() {
		for i := 0; i < 4; i++ {
			<-publicPreviews.slots
		}
	}()
	out := httptest.NewRecorder()
	r.ServeHTTP(out, httptest.NewRequest("GET", "/file/trend/picture.png?ugb_preview=48", nil))
	if out.Code != 200 || !bytes.Equal(out.Body.Bytes(), original) {
		t.Fatal("decoder saturation must immediately preserve original response")
	}
}

func TestPreviewBoundsAndLRU(t *testing.T) {
	for _, size := range [][2]int{{0, 100}, {100, 0}, {4097, 1}, {4096, 4096}} {
		if previewDimensions(size[0], size[1]) {
			t.Fatalf("unsafe decode bounds accepted %v", size)
		}
	}
	cache := newPreviewCache()
	for i := 0; i < 200; i++ {
		cache.put(strconv.Itoa(i), []byte{byte(i)})
	}
	if cache.lru.Len() != 128 || len(cache.items) != 128 || cache.get("0") != nil || cache.get("199") == nil {
		t.Fatal("cache is unbounded or eviction broken")
	}
	cache.put("oversized", make([]byte, 32<<10+1))
	if cache.get("oversized") != nil {
		t.Fatal("encoded cache entry exceeded byte bound")
	}
}

func TestOversizedSourceFallsBackWithoutDecoding(t *testing.T) {
	directory, _ := previewFixture(t)
	file, err := os.OpenFile(filepath.Join(directory, KindTrend, "picture.png"), os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxUploadBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	file.Close()
	out := httptest.NewRecorder()
	previewRouter(directory, false).ServeHTTP(out, httptest.NewRequest("HEAD", "/file/trend/picture.png?ugb_preview=48", nil))
	if out.Code != 200 || out.Header().Get("Content-Type") != "image/png" ||
		out.Header().Get("Content-Length") != strconv.Itoa(maxUploadBytes+1) || out.Body.Len() != 0 {
		t.Fatal("source over 8MiB was decoded or original HEAD changed")
	}
}

func TestPreviewCannotReadOutsideMediaRoot(t *testing.T) {
	directory, original := previewFixture(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "outside.png"), original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "outside.png"), filepath.Join(directory, KindTrend, "link.png")); err != nil {
		t.Skip("platform disallows creating symlinks")
	}
	out := httptest.NewRecorder()
	previewRouter(directory, false).ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/file/trend/link.png?ugb_preview=48", nil))
	if out.Code == 200 || out.Body.Len() != 0 {
		t.Fatal("preview escaped os.Root")
	}
}

func TestPreviewRequiresNormalMediaRegistrationBeforeCacheRead(t *testing.T) {
	directory, _ := previewFixture(t)
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db, err := gorm.Open(gormmysql.New(gormmysql.Config{Conn: raw, SkipInitializeWithVersion: true}),
		&gorm.Config{DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	h := handler{baseDir: directory, db: db}
	r := gin.New()
	r.GET("/file/*filepath", h.serve)
	for _, active := range []int64{1, 0} {
		mock.ExpectQuery("SELECT count\\(\\*\\) FROM `ugb_media`").
			WithArgs("trend/picture.png", "NORMAL", 1).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(active))
		out := httptest.NewRecorder()
		r.ServeHTTP(out, httptest.NewRequest("GET", "/file/trend/picture.png?ugb_preview=48", nil))
		want := 200
		if active == 0 {
			want = 404
		}
		if out.Code != want {
			t.Fatalf("status=%d want=%d after registration active=%d", out.Code, want, active)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
