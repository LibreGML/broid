package upload

import (
	"bytes"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUploadedAvatarCORPDoesNotRelaxOtherMediaOrValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	directory := t.TempDir()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	for _, relative := range []string{"avatar/sample.png", "avatar/inactive.png", "avatar/sample.mp3", "photo/sample.png", "trend/sample.png", "chat_image/sample.png", "avatar_extra/sample.png"} {
		file := filepath.Join(directory, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, data.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db, err := gorm.Open(gormmysql.New(gormmysql.Config{Conn: raw, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	h := handler{db: db, baseDir: directory}
	router := gin.New()
	router.Use(server.SecurityHeaders())
	router.GET("/file/*filepath", h.serve)
	router.HEAD("/file/*filepath", h.serveHead)
	router.GET("/api/check", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })
	host := httptest.NewServer(router)
	defer host.Close()
	for _, tc := range []struct {
		name, method, relative, corp string
		status                       int
		mediaRow                     bool
		count                        int64
	}{
		{"avatar GET", "GET", "avatar/sample.png", "cross-origin", 200, true, 1},
		{"avatar HEAD", "HEAD", "avatar/sample.png", "cross-origin", 200, true, 1},
		{"photo GET", "GET", "photo/sample.png", "same-site", 200, true, 1},
		{"photo HEAD", "HEAD", "photo/sample.png", "same-site", 200, true, 1},
		{"trend image", "GET", "trend/sample.png", "same-site", 200, true, 1},
		{"chat image", "GET", "chat_image/sample.png", "same-site", 200, true, 1},
		{"avatar audio", "GET", "avatar/sample.mp3", "same-site", 200, true, 1},
		{"similar directory", "GET", "avatar_extra/sample.png", "same-site", 200, false, 0},
		{"missing avatar GET", "GET", "avatar/missing.png", "same-site", 404, true, 1},
		{"missing avatar HEAD", "HEAD", "avatar/missing.png", "same-site", 404, true, 1},
		{"inactive avatar GET", "GET", "avatar/inactive.png", "same-site", 404, true, 0},
		{"inactive avatar HEAD", "HEAD", "avatar/inactive.png", "same-site", 404, true, 0},
		{"unknown file type", "GET", "avatar/sample.html", "same-site", 404, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mediaRow {
				mock.ExpectQuery("SELECT count\\(\\*\\) FROM `ugb_media`").WithArgs(tc.relative, "NORMAL", 1).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tc.count))
			}
			request, err := http.NewRequest(tc.method, host.URL+"/file/"+tc.relative, nil)
			if err != nil {
				t.Fatal(err)
			}
			response, err := host.Client().Do(request)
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
				t.Fatal("embedding must not grant API CORS access")
			}
			if response.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatal("global security headers lost")
			}
			if tc.corp == "cross-origin" {
				if response.Header.Get("Content-Type") != "image/png" {
					t.Fatal("wrong avatar MIME")
				}
				if tc.method == "GET" && !bytes.Equal(body, data.Bytes()) {
					t.Fatal("expected original PNG")
				}
				if tc.method == "HEAD" && len(body) != 0 {
					t.Fatal("HEAD returned body")
				}
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
	response, err := host.Client().Get(host.URL + "/api/check")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 || response.Header.Get("Cross-Origin-Resource-Policy") != "same-site" || response.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("ordinary API policy changed")
	}
}
