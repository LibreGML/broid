package chat

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/yougeban/ugb-server/migrations"
	"image"
	"image/png"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"github.com/yougeban/ugb-server/internal/upload"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMySQLChatAuthorization(t *testing.T) {
	cfg := mysqltest.Config(t)
	cfg.ParseTime = true
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 20 * time.Second
	cfg.WriteTimeout = 10 * time.Second
	admin, e := sql.Open("mysql", cfg.FormatDSN())
	if e != nil {
		t.Fatal("cannot open isolated MySQL")
	}
	defer admin.Close()
	const fixture = "ugb_auth_test_chat_a2"
	if _, e = admin.Exec("CREATE DATABASE `" + fixture + "`"); e != nil {
		var me *driver.MySQLError
		var ne *net.OpError
		if errors.As(e, &me) {
			t.Fatalf("cannot create isolated fixture: MySQL error %d", me.Number)
		}
		if errors.As(e, &ne) {
			t.Fatalf("cannot create isolated fixture: network operation %s", ne.Op)
		}
		t.Fatalf("cannot create isolated fixture: %T", e)
	}
	defer func() {
		if _, e := admin.Exec("DROP DATABASE `" + fixture + "`"); e != nil {
			t.Error("cannot clean isolated fixture")
		}
	}()
	cfg.DBName = fixture
	db, e := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if e != nil {
		t.Fatal("cannot open fixture")
	}
	conn, _ := db.DB()
	defer conn.Close()
	if e = db.AutoMigrate(&legacy.Conversation{}, &legacy.ConversationMember{}, &legacy.MessageRecord{}); e != nil {
		t.Fatal(e)
	}
	// 发消息前会检查管理台禁言（mutedUntil），所以夹具里补最小 User 表。
	if e = db.Exec("CREATE TABLE IF NOT EXISTS `User` (id BIGINT PRIMARY KEY, mutedUntil DATETIME NULL)").Error; e != nil {
		t.Fatal(e)
	}
	// 出站与静读会读会员档位；按 migrations 建表，避免手写 DDL 与生产 schema 漂移（#39）。
	if data, err := migrations.Embedded.ReadFile("000055_create_ugb_vip_membership.up.sql"); err != nil {
		t.Fatal(err)
	} else if err := db.Exec(string(data)).Error; err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	db = db.WithContext(ctx)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// 闪照是会员能力：给发送者 10 开通 VIP，夹具自洽（#39 暴露该用例从未真正跑过）。
	must(db.Exec("INSERT INTO ugb_vip_membership (user_id, tier, expire_at) VALUES (?, 'VIP', ?)", 10, time.Now().Add(time.Hour)).Error)
	must(db.Create(&[]legacy.Conversation{{ID: 1, Type: "DIRECT", Status: "ACTIVE"}, {ID: 2, Type: "GROUP", Status: "ACTIVE"}}).Error)
	must(db.Create(&[]legacy.ConversationMember{{ID: 1, ConversationID: 1, UserID: 10, JoinedAt: time.Now()}, {ID: 2, ConversationID: 1, UserID: 20, JoinedAt: time.Now()}, {ID: 3, ConversationID: 2, UserID: 10, Role: "MEMBER", JoinedAt: time.Now()}, {ID: 4, ConversationID: 2, UserID: 20, Role: "OWNER", JoinedAt: time.Now()}}).Error)
	seed := func(id, conv, sender int64, status string) {
		t.Helper()
		must(db.Create(&legacy.MessageRecord{ID: id, ConversationID: conv, SenderID: sender, ClientMessageID: "client", ContentJSON: `{"text":"hi"}`, Status: status, DeliveryStatus: "PENDING", AuditStatus: "APPROVED"}).Error)
	}
	seed(1, 1, 10, "NORMAL")
	seed(2, 1, 20, "NORMAL")
	seed(3, 2, 10, "NORMAL")
	seed(4, 2, 20, "NORMAL")
	seed(5, 1, 10, "DELETED")
	svc := NewService(New(db))
	testOutboundRetryMySQL(t, ctx, db, svc)
	testEditTextMySQL(t, ctx, db, svc)
	at := time.Now().UTC()
	t.Run("delivery binding and state", func(t *testing.T) {
		for _, v := range []struct {
			actor, conv, id int64
			client          string
		}{{20, 1, 1, "client"}, {30, 1, 1, "client"}, {10, 2, 1, "client"}, {10, 1, 1, "wrong"}, {10, 1, 1, ""}, {10, 1, 5, "client"}} {
			if e := svc.ConfirmClientDelivery(ctx, v.actor, v.conv, v.id, v.client, "", at); e == nil {
				t.Fatal("invalid confirmation accepted")
			}
		}
		var msg legacy.MessageRecord
		must(db.First(&msg, 1).Error)
		if msg.DeliveryStatus != "PENDING" {
			t.Fatal("rejected confirmation mutated row")
		}
		must(svc.ConfirmClientDelivery(ctx, 10, 1, 1, "client", "sdk-id", at))
		must(svc.ConfirmClientDelivery(ctx, 10, 1, 1, "client", "sdk-id", at))
		must(svc.ConfirmClientDelivery(ctx, 10, 1, 1, "client", "", at))
		must(svc.ConfirmClientDelivery(ctx, 10, 1, 1, "client", "other-sdk-id", at))
		hash := hashContentJSON(`{"text":"hi"}`)
		if svc.ConfirmProviderDelivery(ctx, 10, 1, 1, "client", hash, "20", false, "30", "", "callback-id", at) == nil {
			t.Fatal("receiver mismatch accepted")
		}
		must(svc.ConfirmProviderDelivery(ctx, 10, 1, 1, "client", hash, "20", false, "20", "", "callback-id", at))
		must(db.First(&msg, 1).Error)
		if msg.ExternalMessageID == nil || *msg.ExternalMessageID != "sdk-id" {
			t.Fatal("provider replaced SDK identifier")
		}
	})
	t.Run("callback before client receipt", func(t *testing.T) {
		seed(90, 1, 10, "NORMAL")
		must(svc.ConfirmProviderDelivery(ctx, 10, 1, 90, "client", hashContentJSON(`{"text":"hi"}`), "20", false, "20", "", "provider-first", at))
		must(svc.ConfirmClientDelivery(ctx, 10, 1, 90, "client", "sdk-later", at))
		var msg legacy.MessageRecord
		must(db.First(&msg, 90).Error)
		if msg.ExternalMessageID == nil || *msg.ExternalMessageID != "provider-first" {
			t.Fatal("later SDK receipt replaced provider identifier")
		}
	})
	t.Run("direct target derived", func(t *testing.T) {
		for _, target := range []string{"30", "bad", "0"} {
			if _, e := svc.PrepareOutbound(ctx, 1, 10, OutboundRequest{Text: "hi", TargetUserID: target}); e == nil {
				t.Fatal("conflicting target accepted")
			}
		}
		for _, target := range []string{"", "20"} {
			p, e := svc.PrepareOutbound(ctx, 1, 10, OutboundRequest{Text: "hi", TargetUserID: target})
			must(e)
			if p.Target != "20" || p.PeerUserID != 20 {
				t.Fatal("wrong derived target")
			}
		}
	})
	t.Run("atomic deletion authorization", func(t *testing.T) {
		for _, ids := range [][]int64{{3, 4}, {3, 1}, {3, 999}, {3, -1}, make([]int64, 201)} {
			if _, _, _, _, e := svc.SoftDeleteMessages(ctx, 2, 10, ids); e == nil {
				t.Fatal("invalid batch accepted")
			}
		}
		var msg legacy.MessageRecord
		must(db.First(&msg, 3).Error)
		if msg.Status != "NORMAL" {
			t.Fatal("partial batch deletion")
		}
		rows, _, _, _, e := svc.SoftDeleteMessages(ctx, 2, 10, []int64{3, 3})
		must(e)
		if len(rows) != 1 {
			t.Fatal("batch not deduplicated")
		}
		_, _, _, _, e = svc.SoftDeleteMessages(ctx, 2, 20, []int64{3, 4})
		must(e)
		// DIRECT either member may delete the received message.
		_, _, _, _, e = svc.SoftDeleteMessages(ctx, 1, 10, []int64{2})
		must(e)
	})
	t.Run("private object concealment and legacy send", func(t *testing.T) {
		expectMissing := func(e error) {
			t.Helper()
			domain, ok := e.(*Error)
			if !ok || domain.Status != 404 {
				t.Fatalf("expected private 404, got %T", e)
			}
		}
		for _, conv := range []int64{1, 999} {
			_, e := svc.Messages(ctx, conv, 30, 0, 30)
			expectMissing(e)
			_, e = svc.MarkConversationRead(ctx, conv, 30)
			expectMissing(e)
			pin := true
			expectMissing(svc.UpdateSettings(ctx, conv, 30, ConversationSettings{Pinned: &pin}))
			expectMissing(svc.Hide(ctx, conv, 30))
			expectMissing(svc.MarkUnread(ctx, conv, 30))
			_, e = svc.ClearHistory(ctx, conv, 30)
			expectMissing(e)
			_, _, _, _, e = svc.SoftDeleteMessage(ctx, conv, 30, 1)
			expectMissing(e)
			_, e = svc.BurnFlash(ctx, conv, 30, 1)
			expectMissing(e)
			_, e = svc.SendText(ctx, conv, 30, "hello", "")
			expectMissing(e)
		}
		_, e := svc.SendText(ctx, 1, 10, "hello", "")
		must(e)
	})
	t.Run("concurrent confirmation", func(t *testing.T) {
		seed(100, 1, 10, "NORMAL")
		var wg sync.WaitGroup
		errs := make(chan error, 8)
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); errs <- svc.ConfirmClientDelivery(ctx, 10, 1, 100, "client", "same", at) }()
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			must(e)
		}
	})
	t.Run("owned media and authorized normal forwarding", func(t *testing.T) {
		must(db.AutoMigrate(&ugb.Media{}))
		media := ugb.Media{OwnerUserID: 10, Kind: "chat_image", Path: "chat_image/security-normal.png", Mime: "image/png", Status: "NORMAL"}
		must(db.Create(&media).Error)
		mediaURL := upload.PublicURL(media.Path)
		if _, err := upload.Reference(ctx, db, 20, mediaURL, []string{upload.KindChatImage}, true); !errors.Is(err, upload.ErrMediaReference) {
			t.Fatal("unguarded URL reuse", err)
		}
		prepared, err := svc.PrepareOutbound(ctx, 1, 10, OutboundRequest{Type: "IMAGE", URL: mediaURL, ClientMsgID: "owned-source"})
		must(err)
		if prepared.Message.Type != "IMAGE" {
			t.Fatal("normal image failed")
		}
		if _, err := svc.PrepareOutbound(ctx, 2, 20, OutboundRequest{Type: "IMAGE", URL: mediaURL, ClientMsgID: "normal-forward"}); err != nil {
			t.Fatal("authorized normal forward rejected", err)
		}
		if _, err := svc.PrepareOutbound(ctx, 1, 20, OutboundRequest{Type: "FLASH_IMAGE", URL: mediaURL, ClientMsgID: "not-owned-flash"}); err == nil {
			t.Fatal("peer media accepted as flash")
		}
		ownFlash, err := svc.PrepareOutbound(ctx, 1, 10, OutboundRequest{Type: "FLASH_IMAGE", URL: mediaURL, ClientMsgID: "own-flash"})
		must(err)
		id, err := strconv.ParseInt(ownFlash.Message.ID, 10, 64)
		must(err)
		if _, err := svc.BurnFlash(ctx, 1, 20, id); err != nil {
			t.Fatal(err)
		}
		if _, err := upload.Reference(ctx, db, 10, mediaURL, []string{upload.KindChatImage}, false); !errors.Is(err, upload.ErrMediaReference) {
			t.Fatal("burned media still active", err)
		}
		foreign := ugb.Media{OwnerUserID: 20, Kind: "chat_image", Path: "chat_image/legacy-normal.png", Mime: "image/png", Status: "NORMAL"}
		must(db.Create(&foreign).Error)
		payload, _ := json.Marshal(map[string]any{"url": upload.PublicURL(foreign.Path), "flash": true})
		old := legacy.MessageRecord{ConversationID: 1, SenderID: 10, ClientMessageID: "legacy-invalid-flash", Type: "FLASH_IMAGE", ContentJSON: string(payload), Status: "NORMAL", DeliveryStatus: "SENT", AuditStatus: "APPROVED", CreatedAt: time.Now()}
		must(db.Create(&old).Error)
		if _, err := svc.BurnFlash(ctx, 1, 20, old.ID); err != nil {
			t.Fatal(err)
		}
		must(db.Take(&foreign, foreign.ID).Error)
		if foreign.Status != "NORMAL" {
			t.Fatal("burn revoked someone else's media")
		}
	})

	t.Run("private_media_owner_recipient_range_head_and_legacy_switch", func(t *testing.T) {
		must(db.AutoMigrate(&ugb.Media{}))
		dir := t.TempDir()
		t.Setenv("UGB_MEDIA_DIR", dir)
		t.Setenv("UGB_MEDIA_LEGACY_CHAT_READS", "on")
		rel := "chat_image/private-access-normal.png"
		must(os.MkdirAll(filepath.Join(dir, "chat_image"), 0700))
		var pngBytes bytes.Buffer
		must(png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))))
		must(os.WriteFile(filepath.Join(dir, rel), pngBytes.Bytes(), 0600))
		media := ugb.Media{OwnerUserID: 10, Kind: upload.KindChatImage, Path: rel, Mime: "image/png", Status: "NORMAL", CreatedAt: time.Now(), UpdatedAt: time.Now()}
		must(db.Create(&media).Error)
		must(db.Create(&legacy.Conversation{ID: 901, Type: "DIRECT", Status: "ACTIVE"}).Error)
		member := legacy.ConversationMember{ID: 9001, ConversationID: 901, UserID: 20, JoinedAt: time.Now()}
		must(db.Create(&member).Error)
		payload, _ := json.Marshal(map[string]any{"url": upload.PublicURL(rel)})
		msg := legacy.MessageRecord{ConversationID: 901, SenderID: 10, ClientMessageID: "private-read", Type: "IMAGE", ContentJSON: string(payload), Status: "NORMAL", AuditStatus: "APPROVED", CreatedAt: time.Now()}
		must(db.Create(&msg).Error)
		router := gin.New()
		upload.Register(router, db, func(c *gin.Context) {
			if c.GetHeader("X-Test-Actor") == "" {
				c.AbortWithStatus(401)
			}
		}, func(c *gin.Context) (int64, bool) {
			id, _ := strconv.ParseInt(c.GetHeader("X-Test-Actor"), 10, 64)
			return id, id > 0
		})
		call := func(method, path, actor, rng string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(method, path, nil)
			if actor != "" {
				req.Header.Set("X-Test-Actor", actor)
			}
			if rng != "" {
				req.Header.Set("Range", rng)
			}
			out := httptest.NewRecorder()
			router.ServeHTTP(out, req)
			return out
		}
		private := "/api/ugb/media/private/" + rel
		public := "/api/ugb/media/file/" + rel
		if out := call("GET", private, "", ""); out.Code != 401 {
			t.Fatal("anonymous private read", out.Code)
		}
		for _, actor := range []string{"10", "20"} {
			if out := call("GET", private, actor, ""); out.Code != 200 || out.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatal("legal private read", actor, out.Code)
			}
		}
		if out := call("GET", private, "30", ""); out.Code != 404 {
			t.Fatal("unrelated read", out.Code)
		}
		if out := call("GET", "/api/ugb/media/private/chat_image/absent.png", "30", ""); out.Code != 404 {
			t.Fatal("missing differs from unauthorized", out.Code)
		}
		if out := call("HEAD", private, "20", ""); out.Code != 200 || out.Body.Len() != 0 || out.Header().Get("Content-Length") == "" {
			t.Fatal("private HEAD contract", out.Code)
		}
		if out := call("GET", private, "20", "bytes=0-3"); out.Code != 206 || out.Body.Len() != 4 {
			t.Fatal("private range contract", out.Code)
		}
		if out := call("GET", public, "", ""); out.Code != 200 {
			t.Fatal("legacy compatibility", out.Code)
		}
		t.Setenv("UGB_MEDIA_LEGACY_CHAT_READS", "off")
		if out := call("GET", public, "", ""); out.Code != 404 {
			t.Fatal("legacy disable ignored", out.Code)
		}
		if out := call("GET", private, "20", ""); out.Code != 200 {
			t.Fatal("private route depended on legacy", out.Code)
		}
		must(db.Model(&msg).Update("auditStatus", "PENDING").Error)
		if out := call("GET", private, "20", ""); out.Code != 404 {
			t.Fatal("unapproved message readable", out.Code)
		}
		must(db.Model(&msg).Update("auditStatus", "APPROVED").Error)
		must(db.Delete(&member).Error)
		if out := call("GET", private, "20", ""); out.Code != 404 {
			t.Fatal("former member readable", out.Code)
		}
		must(db.Model(&media).Update("status", "DELETED").Error)
		if out := call("GET", private, "10", ""); out.Code != 404 {
			t.Fatal("revoked media owner read", out.Code)
		}
	})

}
