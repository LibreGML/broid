package upload

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStreamProbeCopyCannotBypassMetadataLimit(t *testing.T) {
	var output streamProbeOutput
	_, err := io.Copy(&output, io.LimitReader(strings.NewReader(strings.Repeat("x", 8192)), 8192))
	if err == nil || output.buffer.Len() > 4096 {
		t.Fatal("probe output limit bypassed")
	}
}

func TestMobileEncodingKeepsAlreadyStreamableLongAndHDRSources(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		size         int64
		want         bool
	}{
		{"high bitrate phone capture", `{"streams":[{"codec_name":"hevc","pix_fmt":"yuv420p","color_transfer":"bt709"}],"format":{"duration":"1.67"}}`, 5269719, true},
		{"efficient H264", `{"streams":[{"codec_name":"h264","pix_fmt":"yuv420p"}],"format":{"duration":"20"}}`, 1000000, false},
		{"long video", `{"streams":[{"codec_name":"hevc","pix_fmt":"yuv420p"}],"format":{"duration":"120"}}`, 32000000, false},
		{"HDR", `{"streams":[{"codec_name":"hevc","pix_fmt":"yuv420p10le","color_transfer":"smpte2084"}],"format":{"duration":"2"}}`, 5269719, false},
		{"missing duration", `{"streams":[{"codec_name":"hevc"}]}`, 1000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var meta videoStreamMetadata
			if err := json.Unmarshal([]byte(tc.source), &meta); err != nil {
				t.Fatal(err)
			}
			if needsMobileEncode(meta, tc.size) != tc.want {
				t.Fatal("wrong stream plan")
			}
		})
	}
}

func TestStreamVideoLeaseDoesNotBlockOrChangeOriginal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "source.mp4")
	original := trackMP4("vide")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, _ := f.Stat()
	cache := streamVideoCache{dir: t.TempDir(), busy: make(chan struct{}, 1)}
	cache.busy <- struct{}{}
	if _, err = cache.open(context.Background(), f, "trend/source.mp4", info); err == nil {
		t.Fatal("busy optimizer accepted")
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, original) {
		t.Fatal("original changed")
	}
}

func TestStreamVideoRealRemuxAndRange(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("real FFmpeg required; also run this test in the production runtime image")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "trend"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "trend", "sample.mp4")
	cmd := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=s=96x96:r=12:d=1",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1", "-c:v", "mpeg4", "-c:a", "aac", "-shortest", path)
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fixture failed: %v %s", err, data)
	}
	original, _ := os.ReadFile(path)
	old := publicVideoStreams
	publicVideoStreams = &streamVideoCache{dir: t.TempDir(), busy: make(chan struct{}, 1)}
	defer func() { publicVideoStreams = old }()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := handler{baseDir: dir}
	router.GET("/file/*filepath", h.serve)
	router.HEAD("/file/*filepath", h.serveHead)
	read := func(method, span string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/file/trend/sample.mp4?ugb_stream=1", nil)
		if span != "" {
			req.Header.Set("Range", span)
		}
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		return out
	}
	out := read("GET", "")
	if out.Code != 200 || !hasMP4VideoTrack(out.Body.Bytes()) {
		t.Fatalf("invalid stream: %d", out.Code)
	}
	data := out.Body.Bytes()
	if bytes.Index(data, []byte("moov")) > bytes.Index(data, []byte("mdat")) {
		t.Fatal("moov not moved forward")
	}
	if len(publicVideoStreams.files) != 1 {
		t.Fatal("optimizer did not create one cache")
	}
	part := read("GET", "bytes=0-31")
	if part.Code != 206 || !bytes.Equal(part.Body.Bytes(), data[:32]) {
		t.Fatal("optimized Range broken")
	}
	head := read("HEAD", "")
	if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") != out.Header().Get("Content-Length") {
		t.Fatal("optimized HEAD mismatch")
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, original) {
		t.Fatal("original changed")
	}
	f, _ := os.Open(path)
	defer f.Close()
	info, _ := f.Stat()
	for i := 0; i < 9; i++ {
		copy, err := publicVideoStreams.open(context.Background(), f, string(rune('a'+i)), info)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, copy)
		copy.Close()
	}
	entries, _ := os.ReadDir(publicVideoStreams.dir)
	if len(entries) != 4 || len(publicVideoStreams.files) != 4 {
		t.Fatal("cache is not bounded")
	}
}

func TestStreamVideoUnavailableNeverChangesRangeRepresentation(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "trend"), 0700); err != nil {
		t.Fatal(err)
	}
	original := trackMP4("vide")
	if err := os.WriteFile(filepath.Join(dir, "trend", "sample.mp4"), original, 0600); err != nil {
		t.Fatal(err)
	}
	old := publicVideoStreams
	publicVideoStreams = &streamVideoCache{dir: t.TempDir(), busy: make(chan struct{}, 1)}
	publicVideoStreams.busy <- struct{}{}
	defer func() { publicVideoStreams = old }()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := handler{baseDir: dir}
	router.GET("/file/*filepath", h.serve)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest("GET", "/file/trend/sample.mp4?ugb_stream=1", nil).WithContext(ctx)
	out := httptest.NewRecorder()
	router.ServeHTTP(out, req)
	if out.Code != 503 || out.Header().Get("Cache-Control") != "no-store" || bytes.Equal(out.Body.Bytes(), original) {
		t.Fatal("mixed original into stream URL")
	}
	out = httptest.NewRecorder()
	router.ServeHTTP(out, httptest.NewRequest("GET", "/file/trend/sample.mp4", nil))
	if out.Code != 200 || !bytes.Equal(out.Body.Bytes(), original) {
		t.Fatal("original fallback route changed")
	}
}
