package upload

import (
	"bytes"
	"encoding/binary"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
)

func mp4Box(kind string, payload []byte) []byte {
	out := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(out[:4], uint32(len(out)))
	copy(out[4:8], kind)
	copy(out[8:], payload)
	return out
}

func trackMP4(handler string) []byte {
	hdlr := make([]byte, 24)
	copy(hdlr[8:12], handler)
	track := mp4Box("moov", mp4Box("trak", mp4Box("mdia", mp4Box("hdlr", hdlr))))
	return append(mp4Box("ftyp", []byte("isom\x00\x00\x00\x00isommp42")), track...)
}

func TestVideoSniffRequiresActualVideoHandler(t *testing.T) {
	cases := []struct {
		name  string
		data  []byte
		video bool
		mime  string
	}{
		{"video", trackMP4("vide"), true, "video/mp4"},
		{"audio recording", trackMP4("soun"), false, "audio/mp4"},
		{"payload marker is not a video track", append(mp4Box("ftyp", []byte("isom0000")), mp4Box("mdat", []byte("moovtrakmdiahdlr00000000vide"))...), false, "audio/mp4"},
		{"truncated box", []byte{0, 0, 0, 32, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, false, "audio/mp4"},
		{"not BMFF", bytes.Repeat([]byte{'x'}, 32), false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasMP4VideoTrack(tc.data); got != tc.video {
				t.Fatalf("video=%v want %v", got, tc.video)
			}
			if got := sniffMedia(tc.data); got != tc.mime {
				t.Fatalf("mime=%q want %q", got, tc.mime)
			}
		})
	}
	bad := trackMP4("vide")
	binary.BigEndian.PutUint32(bad[:4], ^uint32(0))
	if hasMP4VideoTrack(bad) {
		t.Fatal("oversized ftyp accepted")
	}
}

func TestVideoLimitScopedToTrend(t *testing.T) {
	if uploadLimit(KindTrend, "video/mp4", "capture.mp4") != 64<<20 {
		t.Fatal("video cap")
	}
	if uploadLimit(KindTrend, "application/octet-stream", "capture.MP4") != 64<<20 {
		t.Fatal("octet MP4 cap")
	}
	for _, kind := range []string{KindAvatar, KindPhoto, KindRoomCover, KindChatImage, KindChatVoice, KindMallCover} {
		if uploadLimit(kind, "video/mp4", "capture.mp4") != 8<<20 {
			t.Fatalf("%s cap changed", kind)
		}
	}
	if uploadLimit(KindTrend, "image/jpeg", "image.jpg") != 8<<20 {
		t.Fatal("image cap changed")
	}
}

func TestVideoUploadRejectsOtherKindsBeforeStore(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, kind := range []string{KindAvatar, KindPhoto, KindChatImage, KindChatVoice, KindMallCover} {
		t.Run(kind, func(t *testing.T) {
			body := new(bytes.Buffer)
			writer := multipart.NewWriter(body)
			_ = writer.WriteField("kind", kind)
			header := make(textproto.MIMEHeader)
			header.Set("Content-Disposition", `form-data; name="file"; filename="video.mp4"`)
			header.Set("Content-Type", "video/mp4")
			part, err := writer.CreatePart(header)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write(trackMP4("vide"))
			_ = writer.Close()
			router := gin.New()
			h := handler{currentUser: func(*gin.Context) (int64, bool) { return 3, true }}
			router.POST("/media", h.upload)
			req := httptest.NewRequest(http.MethodPost, "/media", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			out := httptest.NewRecorder()
			router.ServeHTTP(out, req)
			if out.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("status=%d body=%s", out.Code, out.Body)
			}
		})
	}
}

func TestVideoRangeServing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "trend"), 0700); err != nil {
		t.Fatal(err)
	}
	content := trackMP4("vide")
	if err := os.WriteFile(filepath.Join(dir, "trend", "sample.mp4"), content, 0600); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	h := handler{baseDir: dir}
	router.GET("/file/*filepath", h.serve)
	router.HEAD("/file/*filepath", h.serveHead)
	for _, tc := range []struct {
		method, span   string
		status, length int
		contentRange   string
	}{
		{http.MethodGet, "", 200, len(content), ""},
		{http.MethodGet, "bytes=0-7", 206, 8, "bytes 0-7/" + strconv.Itoa(len(content))},
		{http.MethodGet, "bytes=-4", 206, 4, "bytes " + strconv.Itoa(len(content)-4) + "-" + strconv.Itoa(len(content)-1) + "/" + strconv.Itoa(len(content))},
		{http.MethodGet, "bytes=99999-", 416, -1, "bytes */" + strconv.Itoa(len(content))},
		{http.MethodHead, "", 200, 0, ""},
	} {
		req := httptest.NewRequest(tc.method, "/file/trend/sample.mp4", nil)
		if tc.span != "" {
			req.Header.Set("Range", tc.span)
		}
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		if out.Code != tc.status {
			t.Fatalf("%s %s status=%d", tc.method, tc.span, out.Code)
		}
		if tc.length >= 0 && out.Body.Len() != tc.length {
			t.Fatalf("%s body length=%d want=%d", tc.span, out.Body.Len(), tc.length)
		}
		if out.Header().Get("Content-Range") != tc.contentRange {
			t.Fatalf("Content-Range=%q", out.Header().Get("Content-Range"))
		}
		if tc.method == http.MethodGet && tc.status != 416 && out.Header().Get("Accept-Ranges") != "bytes" {
			t.Fatal("missing Accept-Ranges")
		}
		if tc.status != 416 && out.Header().Get("Content-Type") != "video/mp4" {
			t.Fatal("wrong video MIME")
		}
	}
}
