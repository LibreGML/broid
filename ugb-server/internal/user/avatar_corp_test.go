package user

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicPlatformAvatarCORPIsScopedToExistingImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	directory := t.TempDir()
	t.Setenv("UGB_PLATFORM_AVATAR_DIR", directory)
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "avatar-corp-test.png"), data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(server.SecurityHeaders())
	Register(router, nil, func(c *gin.Context) { c.AbortWithStatus(http.StatusUnauthorized) })
	host := httptest.NewServer(router)
	defer host.Close()
	for _, tc := range []struct {
		name, path, corp string
		status           int
	}{
		{"public preset", "/api/users/media/platform-avatars/avatar-corp-test.png", "cross-origin", 200},
		{"missing preset", "/api/users/media/platform-avatars/avatar-corp-no-such-file-58134.png", "same-site", 404},
		{"invalid filename", "/api/users/media/platform-avatars/not-avatar.png", "same-site", 404},
		{"authenticated API", "/api/users/me", "same-site", 401},
		{"unknown API", "/api/unknown", "same-site", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response, err := host.Client().Get(host.URL + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tc.status {
				t.Fatalf("status=%d want=%d", response.StatusCode, tc.status)
			}
			if got := response.Header.Get("Cross-Origin-Resource-Policy"); got != tc.corp {
				t.Fatalf("CORP=%q want=%q", got, tc.corp)
			}
			if response.Header.Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("image embedding must not grant API CORS access")
			}
			if response.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatal("global security headers lost")
			}
			if tc.status == 200 && (!strings.HasPrefix(response.Header.Get("Content-Type"), "image/png") || !bytes.Equal(body, data.Bytes())) {
				t.Fatal("expected original PNG response")
			}
		})
	}
}
