package trend

import (
	"context"
	"database/sql"
	"encoding/json"
	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCommentMediaValidationAndLegacyText(t *testing.T) {
	url := "/api/ugb/media/file/trend/2026/10/20/test.png"
	for _, media := range []*CommentMedia{
		{Type: "VIDEO", URL: url}, {Type: "IMAGE", URL: "https://evil.example/x.png"},
		{Type: "IMAGE", URL: url, DurationSeconds: 2}, {Type: "AUDIO", URL: url, DurationSeconds: 0},
		{Type: "AUDIO", URL: url, DurationSeconds: 61}, {Type: "IMAGE", URL: "/api/ugb/media/file/../secret.png"},
	} {
		if validateCommentMedia(media) {
			t.Fatalf("accepted invalid media: %+v", media)
		}
	}
	legacy := `{"text":"ordinary user text"}`
	text, media := decodeComment(legacy)
	if text != legacy || media != nil {
		t.Fatal("legacy text changed")
	}
	body, _ := json.Marshal(commentEnvelope{Text: "caption", Media: CommentMedia{Type: "IMAGE", URL: url}})
	text, media = decodeComment(commentMediaPrefix + string(body))
	if text != "caption" || media == nil || media.Type != "IMAGE" {
		t.Fatal("media roundtrip")
	}
}

func TestMySQLCommentMedia(t *testing.T) {
	raw := os.Getenv("UGB_AUTH_TEST_MYSQL_DSN")
	if raw == "" {
		t.Skip("isolated MySQL not configured")
	}
	cfg, err := driver.ParseDSN(raw)
	if err != nil || !strings.HasPrefix(cfg.DBName, "ugb_auth_test_") {
		t.Fatal("refusing non-isolated DSN")
	}
	cfg.ParseTime = true
	cfg.Timeout = 5 * time.Second
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("isolated connection")
	}
	defer admin.Close()
	fixture := "ugb_auth_test_trend_media_" + time.Now().Format("150405")
	if _, err = admin.Exec("CREATE DATABASE `" + fixture + "`"); err != nil {
		t.Fatal("isolated fixture creation")
	}
	defer admin.Exec("DROP DATABASE `" + fixture + "`")
	cfg.DBName = fixture
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("fixture open")
	}
	conn, _ := db.DB()
	defer conn.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(db.AutoMigrate(&ugb.Trend{}, &ugb.TrendComment{}, &ugb.Media{}, &ugb.UserAvatar{}))
	// Match the deployed column capacity; no production schema changes.
	must(db.Exec("ALTER TABLE ugb_trend_comment MODIFY content VARCHAR(500) NOT NULL").Error)
	must(db.Exec("CREATE TABLE `User` (id BIGINT PRIMARY KEY,nickname VARCHAR(100),avatarId BIGINT NULL)").Error)
	must(db.Exec("CREATE TABLE PlatformAvatar (id BIGINT PRIMARY KEY,path VARCHAR(500),enabled BOOLEAN,deletedAt DATETIME NULL)").Error)
	must(db.Exec("INSERT INTO PlatformAvatar VALUES (1,'https://example.com/actor.png',true,NULL),(2,'https://example.com/peer.png',true,NULL),(3,'https://example.com/new.png',true,NULL)").Error)
	must(db.Exec("INSERT INTO `User` VALUES (10,'actor',1),(20,'peer',2)").Error)
	must(db.Create(&ugb.Trend{ID: 1, UserID: 10, Content: "fixture", Status: "NORMAL", CreatedAt: time.Now()}).Error)
	for _, m := range []ugb.Media{
		{ID: 1, OwnerUserID: 10, Kind: upload.KindTrend, Path: "trend/2026/10/20/image.png", Mime: "image/png", Status: "NORMAL"},
		{ID: 2, OwnerUserID: 20, Kind: upload.KindTrendVoice, Path: "trend_voice/2026/10/20/voice.m4a", Mime: "audio/mp4", Status: "NORMAL"},
		{ID: 3, OwnerUserID: 20, Kind: upload.KindTrend, Path: "trend/2026/10/20/peer.png", Mime: "image/png", Status: "NORMAL"},
		{ID: 4, OwnerUserID: 10, Kind: upload.KindChatVoice, Path: "chat_voice/2026/10/20/private.m4a", Mime: "audio/mp4", Status: "NORMAL"},
		{ID: 5, OwnerUserID: 10, Kind: upload.KindTrend, Path: "trend/2026/10/20/video.mp4", Mime: "video/mp4", Status: "NORMAL"},
		{ID: 6, OwnerUserID: 10, Kind: upload.KindTrend, Path: "trend/2026/10/20/auditing.png", Mime: "image/png", Status: "AUDITING"},
		{ID: 7, OwnerUserID: 10, Kind: upload.KindTrend, Path: "trend/2026/10/20/blocked.png", Mime: "image/png", Status: "QUARANTINE"},
		{ID: 8, OwnerUserID: 10, Kind: upload.KindTrend, Path: "trend/2026/10/20/decided.png", Mime: "image/png", Status: "AUDITING"},
	} {
		must(db.Create(&m).Error)
	}
	svc := NewService(New(db))
	ctx := context.Background()
	root, err := svc.CommentWithMedia(ctx, 10, 1, "图文同发", 0, &CommentMedia{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/image.png"})
	must(err)
	if root.Content != "图文同发" || root.Media == nil || root.Text == nil || *root.Text != "图文同发" {
		t.Fatal("image response")
	}
	reply, err := svc.CommentWithMedia(ctx, 20, 1, "voice caption", 1, &CommentMedia{Type: "AUDIO", URL: "/api/ugb/media/file/trend_voice/2026/10/20/voice.m4a", DurationSeconds: 2})
	must(err)
	if reply.ParentID != root.ID || reply.ReplyToUserID != "10" || reply.Media == nil {
		t.Fatal("reply binding")
	}
	rows, err := svc.Comments(ctx, 1)
	must(err)
	if len(rows) != 2 || rows[0].Media == nil || rows[1].Media.DurationSeconds != 2 || rows[1].Text == nil || *rows[1].Text != "voice caption" {
		t.Fatal("persisted media roundtrip")
	}
	if rows[0].AvatarURL != "https://example.com/actor.png" || rows[1].AvatarURL != "https://example.com/peer.png" || root.AvatarURL != rows[0].AvatarURL {
		t.Fatal("comment author avatar binding")
	}
	must(db.Exec("UPDATE `User` SET avatarId=3 WHERE id=10").Error)
	rows, err = svc.Comments(ctx, 1)
	must(err)
	if rows[0].AvatarURL != "https://example.com/new.png" {
		t.Fatal("comment avatar did not follow profile")
	}
	must(db.Exec("UPDATE PlatformAvatar SET enabled=false WHERE id=2").Error)
	rows, err = svc.Comments(ctx, 1)
	must(err)
	if len(rows) != 2 || rows[1].AvatarURL != "" {
		t.Fatal("disabled avatar must not remove comment or leak image")
	}
	must(db.Exec("UPDATE PlatformAvatar SET enabled=true,deletedAt=NOW() WHERE id=2").Error)
	rows, err = svc.Comments(ctx, 1)
	must(err)
	if len(rows) != 2 || rows[1].AvatarURL != "" {
		t.Fatal("deleted avatar exposed")
	}
	must(db.Exec("UPDATE PlatformAvatar SET deletedAt=NULL WHERE id=2").Error)
	// Audit outcomes must surface as audit errors, never as the "不超过 200 字" text validation.
	if _, err = svc.CommentWithMedia(ctx, 10, 1, "", 0, &CommentMedia{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/auditing.png"}); err != errCommentMediaPending {
		t.Fatalf("auditing image: %v", err)
	}
	if _, err = svc.CommentWithMedia(ctx, 10, 1, "带图", 0, &CommentMedia{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/blocked.png"}); err != errCommentMediaBlocked {
		t.Fatalf("blocked image: %v", err)
	}
	if _, err = svc.CommentWithMedia(ctx, 10, 1, "", 0, &CommentMedia{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/missing.png"}); err != errCommentMedia {
		t.Fatalf("missing image: %v", err)
	}
	// A decided audit row wins over the not-yet-flipped media status (matches /media/:id/audit).
	must(db.Exec("CREATE TABLE ugb_media_audit (id BIGINT AUTO_INCREMENT PRIMARY KEY, media_id BIGINT NULL, status VARCHAR(16) NOT NULL)").Error)
	must(db.Exec("INSERT INTO ugb_media_audit (media_id,status) VALUES (8,'PASS')").Error)
	decided, err := svc.CommentWithMedia(ctx, 10, 1, "", 0, &CommentMedia{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/decided.png"})
	must(err)
	must(db.Exec("DELETE FROM ugb_trend_comment WHERE id = ?", mustID(t, decided.ID)).Error)
	must(db.Exec("UPDATE ugb_trend SET comments_count = 2 WHERE id = 1").Error)
	for _, m := range []*CommentMedia{
		{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/peer.png"},
		{Type: "AUDIO", URL: "/api/ugb/media/file/chat_voice/2026/10/20/private.m4a", DurationSeconds: 2},
		{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/video.mp4"},
		{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/missing.png"},
	} {
		if _, err = svc.CommentWithMedia(ctx, 10, 1, "", 0, m); err == nil {
			t.Fatal("unauthorized media accepted")
		}
	}
	var count int64
	must(db.Model(&ugb.TrendComment{}).Count(&count).Error)
	if count != 2 {
		t.Fatal("rejected write changed rows")
	}
	// Failed counter write must roll back the media comment as well.
	must(db.Exec("CREATE TRIGGER reject_counter BEFORE UPDATE ON ugb_trend FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='isolated failure'").Error)
	if _, err = svc.CommentWithMedia(ctx, 10, 1, "", 0, &CommentMedia{Type: "IMAGE", URL: "/api/ugb/media/file/trend/2026/10/20/image.png"}); err == nil {
		t.Fatal("counter failure accepted")
	}
	must(db.Model(&ugb.TrendComment{}).Count(&count).Error)
	if count != 2 {
		t.Fatal("media write not rolled back")
	}
	if err = svc.DeleteComment(ctx, 10, 1, 1); err == nil {
		t.Fatal("counter failure must roll back deletion")
	}
	var kept ugb.TrendComment
	must(db.First(&kept, 1).Error)
	if kept.Status != "NORMAL" {
		t.Fatal("delete rollback lost comment")
	}
	must(db.Exec("DROP TRIGGER reject_counter").Error)
	for _, bad := range [][3]int64{{20, 1, 1}, {10, 2, 1}, {10, 1, 999}} {
		if err = svc.DeleteComment(ctx, bad[0], bad[1], bad[2]); err != errCommentAbsent {
			t.Fatal("delete ownership/resource boundary")
		}
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	outcomes := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; outcomes <- svc.DeleteComment(ctx, 10, 1, 1) }()
	}
	close(start)
	wg.Wait()
	close(outcomes)
	for outcome := range outcomes {
		must(outcome)
	}
	must(svc.DeleteComment(ctx, 10, 1, 1))
	rows, err = svc.Comments(ctx, 1)
	must(err)
	if len(rows) != 2 || !rows[0].Deleted || rows[0].Media != nil || rows[1].Deleted {
		t.Fatal("deleting root lost reply or exposed deleted media")
	}
	if rows[0].AvatarURL != "https://example.com/new.png" {
		t.Fatal("tombstone lost current avatar")
	}
	var post ugb.Trend
	must(db.First(&post, 1).Error)
	if post.CommentsCount != 1 {
		t.Fatal("repeat delete decremented twice")
	}
	if err = svc.DeleteComment(ctx, 10, 1, 2); err != errCommentAbsent {
		t.Fatal("root author may not delete peer reply")
	}
	must(svc.DeleteComment(ctx, 20, 1, 2))
	rows, err = svc.Comments(ctx, 1)
	must(err)
	if len(rows) != 0 {
		t.Fatal("empty tombstone should disappear")
	}
	must(db.First(&post, 1).Error)
	if post.CommentsCount != 0 {
		t.Fatal("delete counter")
	}

}

func mustID(t *testing.T, raw string) int64 {
	t.Helper()
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
