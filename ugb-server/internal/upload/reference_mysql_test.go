package upload

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 为什么测 Reference：它是「聊天/动态/评论能不能引用这张图」的唯一裁决点。
// 判错两个方向都出事：放过了别人的未审图 → 内容安全失守；
// 拦住了本人刚上传的图 → 用户发不出消息。这里用真实库把状态机、
// 归属、kind 白名单、转发引用四条路径全部钉死，并覆盖并发调用。

// referenceFixture 在 uploadFixture 基础上补聊天相关表。
// 生产里这些是 Nest 历史表，迁移目录没有 DDL，这里按 store 实际用到的列手写最小结构。
type referenceFixture struct {
	*uploadFixture
}

func newReferenceFixture(t *testing.T, database string) *referenceFixture {
	t.Helper()
	base := newUploadFixture(t, database)
	for _, ddl := range []string{
		"CREATE TABLE IF NOT EXISTS `Conversation` (id BIGINT PRIMARY KEY AUTO_INCREMENT, type VARCHAR(16) NOT NULL, status VARCHAR(16) NOT NULL)",
		"CREATE TABLE IF NOT EXISTS `ConversationMember` (id BIGINT PRIMARY KEY AUTO_INCREMENT, conversationId BIGINT NOT NULL, userId BIGINT NOT NULL, UNIQUE KEY uk_conv_user (conversationId, userId))",
		"CREATE TABLE IF NOT EXISTS `MessageRecord` (id BIGINT PRIMARY KEY AUTO_INCREMENT, conversationId BIGINT NOT NULL, senderId BIGINT NOT NULL, type VARCHAR(16) NOT NULL, status VARCHAR(16) NOT NULL, auditStatus VARCHAR(16) NOT NULL DEFAULT 'APPROVED', contentJson TEXT NOT NULL)",
	} {
		if err := base.db.Exec(ddl).Error; err != nil {
			t.Fatalf("建聊天表失败: %v", err)
		}
	}
	return &referenceFixture{uploadFixture: base}
}

// seedMedia 直接插一条媒体行（不经 HTTP，便于构造各状态）。
func (f *referenceFixture) seedMedia(t *testing.T, owner int64, kind, path, status string) *ugb.Media {
	t.Helper()
	now := time.Now().UTC()
	media := &ugb.Media{OwnerUserID: owner, Kind: kind, Path: path, Mime: "image/jpeg", Size: 10, Status: status, CreatedAt: now, UpdatedAt: now}
	if err := f.db.Create(media).Error; err != nil {
		t.Fatalf("插入媒体失败: %v", err)
	}
	return media
}

// TestMySQLReferenceOwnershipAndStatusMachine 覆盖归属与状态机的全部组合。
func TestMySQLReferenceOwnershipAndStatusMachine(t *testing.T) {
	f := newReferenceFixture(t, "ugb_auth_test_upload_reference")
	ctx := context.Background()
	owner := int64(7001)
	other := int64(7002)

	normal := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/normal.jpg", "NORMAL")
	auditing := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/auditing.jpg", "AUDITING")
	blocked := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/blocked.jpg", "BLOCKED")
	quarantine := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/quarantine.jpg", "QUARANTINE")
	trend := f.seedMedia(t, owner, KindTrend, "trend/2026/12/08/t.jpg", "NORMAL")

	urlOf := func(m *ugb.Media) string { return PublicURL(m.Path) }

	t.Run("本人引用正常媒体", func(t *testing.T) {
		got, err := Reference(ctx, f.db, owner, urlOf(normal), []string{KindChatImage}, false)
		if err != nil {
			t.Fatalf("本人引用失败: %v", err)
		}
		if got.ID != normal.ID {
			t.Fatalf("返回媒体 id = %d", got.ID)
		}
	})

	t.Run("他人引用且不允许转发", func(t *testing.T) {
		_, err := Reference(ctx, f.db, other, urlOf(normal), []string{KindChatImage}, false)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("错误 = %v，期望 ErrMediaReference", err)
		}
	})

	t.Run("审核中拒绝", func(t *testing.T) {
		_, err := Reference(ctx, f.db, owner, urlOf(auditing), []string{KindChatImage}, false)
		if !errors.Is(err, ErrMediaAuditPending) {
			t.Fatalf("错误 = %v，期望 ErrMediaAuditPending", err)
		}
	})

	t.Run("已封禁拒绝", func(t *testing.T) {
		_, err := Reference(ctx, f.db, owner, urlOf(blocked), []string{KindChatImage}, false)
		if !errors.Is(err, ErrMediaAuditBlocked) {
			t.Fatalf("错误 = %v，期望 ErrMediaAuditBlocked", err)
		}
	})

	t.Run("隔离区拒绝", func(t *testing.T) {
		_, err := Reference(ctx, f.db, owner, urlOf(quarantine), []string{KindChatImage}, false)
		if !errors.Is(err, ErrMediaAuditBlocked) {
			t.Fatalf("错误 = %v，期望 ErrMediaAuditBlocked", err)
		}
	})

	t.Run("kind不在白名单", func(t *testing.T) {
		_, err := Reference(ctx, f.db, owner, urlOf(trend), []string{KindChatImage}, false)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("错误 = %v，期望 ErrMediaReference", err)
		}
	})

	t.Run("kind白名单为空表示不限", func(t *testing.T) {
		if _, err := Reference(ctx, f.db, owner, urlOf(trend), nil, false); err != nil {
			t.Fatalf("空白名单应放行: %v", err)
		}
	})

	t.Run("审核表已PASS的审核中媒体放行", func(t *testing.T) {
		// 回调先写 audit 行再翻转媒体；中间态必须按结论放行，否则用户会被卡住。
		pending := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/pending-pass.jpg", "AUDITING")
		if err := f.db.Exec("INSERT INTO ugb_media_audit (media_id, user_id, biz, url, status) VALUES (?, ?, 'chat_image', 'x', 'PASS')", pending.ID, owner).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := Reference(ctx, f.db, owner, urlOf(pending), []string{KindChatImage}, false); err != nil {
			t.Fatalf("audit 已 PASS 仍被拒: %v", err)
		}
	})

	t.Run("审核表已BLOCK的审核中媒体拒绝", func(t *testing.T) {
		pending := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/pending-block.jpg", "AUDITING")
		if err := f.db.Exec("INSERT INTO ugb_media_audit (media_id, user_id, biz, url, status) VALUES (?, ?, 'chat_image', 'x', 'BLOCK')", pending.ID, owner).Error; err != nil {
			t.Fatal(err)
		}
		_, err := Reference(ctx, f.db, owner, urlOf(pending), []string{KindChatImage}, false)
		if !errors.Is(err, ErrMediaAuditBlocked) {
			t.Fatalf("错误 = %v，期望 ErrMediaAuditBlocked", err)
		}
	})

	t.Run("不存在的URL", func(t *testing.T) {
		_, err := Reference(ctx, f.db, owner, PublicURL("chat_image/missing.jpg"), nil, false)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("错误 = %v", err)
		}
	})
}

// TestMySQLReferenceForwardFromMessage 覆盖「他人转发的图」：
// 只有当我确实在会话里收到过引用该 URL 的消息时，才允许我再次引用。
func TestMySQLReferenceForwardFromMessage(t *testing.T) {
	f := newReferenceFixture(t, "ugb_auth_test_upload_reference_forward")
	ctx := context.Background()
	sender := int64(8001)
	receiver := int64(8002)
	outsider := int64(8003)
	media := f.seedMedia(t, sender, KindChatImage, "chat_image/2026/12/08/forward.jpg", "NORMAL")
	url := PublicURL(media.Path)

	// 会话：sender 与 receiver 都在；outsider 不在。
	if err := f.db.Exec("INSERT INTO `Conversation` (id, type, status) VALUES (1, 'DIRECT', 'ACTIVE')").Error; err != nil {
		t.Fatal(err)
	}
	for _, member := range []int64{sender, receiver} {
		if err := f.db.Exec("INSERT INTO `ConversationMember` (conversationId, userId) VALUES (1, ?)", member).Error; err != nil {
			t.Fatal(err)
		}
	}

	t.Run("会话成员转发前被拒", func(t *testing.T) {
		_, err := Reference(ctx, f.db, receiver, url, []string{KindChatImage}, true)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("无消息引用时应拒绝，实际 %v", err)
		}
	})

	// 写入一条引用该 URL 的正常图片消息。
	content := `{"url":"` + url + `","thumbUrl":"` + url + `"}`
	if err := f.db.Exec("INSERT INTO `MessageRecord` (conversationId, senderId, type, status, auditStatus, contentJson) VALUES (1, ?, 'IMAGE', 'NORMAL', 'APPROVED', ?)", sender, content).Error; err != nil {
		t.Fatal(err)
	}

	t.Run("会话成员可转发", func(t *testing.T) {
		if _, err := Reference(ctx, f.db, receiver, url, []string{KindChatImage}, true); err != nil {
			t.Fatalf("会话成员转发被拒: %v", err)
		}
	})

	t.Run("非会话成员仍被拒", func(t *testing.T) {
		_, err := Reference(ctx, f.db, outsider, url, []string{KindChatImage}, true)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("非成员应被拒，实际 %v", err)
		}
	})

	t.Run("已删除消息不再构成引用", func(t *testing.T) {
		if err := f.db.Exec("UPDATE `MessageRecord` SET status='DELETED'").Error; err != nil {
			t.Fatal(err)
		}
		_, err := Reference(ctx, f.db, receiver, url, []string{KindChatImage}, true)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("删除消息后仍可转发: %v", err)
		}
	})

	t.Run("已解散会话不再构成引用", func(t *testing.T) {
		if err := f.db.Exec("UPDATE `MessageRecord` SET status='NORMAL'").Error; err != nil {
			t.Fatal(err)
		}
		if err := f.db.Exec("UPDATE `Conversation` SET status='CLOSED'").Error; err != nil {
			t.Fatal(err)
		}
		_, err := Reference(ctx, f.db, receiver, url, []string{KindChatImage}, true)
		if !errors.Is(err, ErrMediaReference) {
			t.Fatalf("解散会话后仍可转发: %v", err)
		}
	})
}

// TestMySQLReferenceByPublicURLAndObjectKey 覆盖 CDN public_url / object_key 两种回查方式。
func TestMySQLReferenceByPublicURLAndObjectKey(t *testing.T) {
	f := newReferenceFixture(t, "ugb_auth_test_upload_reference_urls")
	ctx := context.Background()
	owner := int64(9001)
	now := time.Now().UTC()
	media := ugb.Media{
		OwnerUserID: owner, Kind: KindTrend, Path: "trend/2026/12/08/cdn.jpg",
		ObjectKey: "trend/2026/12/08/cdn.jpg", PublicURL: "https://pic.jsxzygb.com/trend/2026/12/08/cdn.jpg",
		Mime: "image/jpeg", Size: 10, Status: "NORMAL", CreatedAt: now, UpdatedAt: now,
	}
	if err := f.db.Create(&media).Error; err != nil {
		t.Fatal(err)
	}

	t.Run("按CDN public_url", func(t *testing.T) {
		got, err := Reference(ctx, f.db, owner, media.PublicURL, nil, false)
		if err != nil || got.ID != media.ID {
			t.Fatalf("CDN URL 引用失败: %v id=%v", err, got)
		}
	})

	t.Run("按object_key", func(t *testing.T) {
		got, err := Reference(ctx, f.db, owner, "https://pic.jsxzygb.com/"+media.ObjectKey, nil, false)
		if err != nil || got.ID != media.ID {
			t.Fatalf("object_key 引用失败: %v id=%v", err, got)
		}
	})

	t.Run("按本地file路径", func(t *testing.T) {
		got, err := Reference(ctx, f.db, owner, PublicURL(media.Path), nil, false)
		if err != nil || got.ID != media.ID {
			t.Fatalf("本地路径引用失败: %v id=%v", err, got)
		}
	})

	t.Run("空URL", func(t *testing.T) {
		if _, err := Reference(ctx, f.db, owner, "", nil, false); !errors.Is(err, ErrMediaReference) {
			t.Fatalf("空 URL 应拒绝: %v", err)
		}
	})
}

// TestMySQLReferenceConcurrent 覆盖并发引用同一媒体：无死锁、结果一致。
func TestMySQLReferenceConcurrent(t *testing.T) {
	f := newReferenceFixture(t, "ugb_auth_test_upload_reference_concurrent")
	ctx := context.Background()
	owner := int64(10001)
	media := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/conc.jpg", "NORMAL")
	url := PublicURL(media.Path)

	const readers = 16
	var wg sync.WaitGroup
	errs := make([]error, readers)
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			got, err := Reference(ctx, f.db, owner, url, []string{KindChatImage}, false)
			if err == nil && got.ID != media.ID {
				errs[index] = errors.New("返回了错误的媒体 id " + strconv.FormatInt(got.ID, 10))
				return
			}
			errs[index] = err
		}(i)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("并发引用超时，疑似死锁")
	}
	for index, err := range errs {
		if err != nil {
			t.Fatalf("并发引用 #%d 失败: %v", index, err)
		}
	}
}

// TestMySQLReferenceContextCancel 覆盖取消：必须返回 context 错误，不能悄悄放行。
func TestMySQLReferenceContextCancel(t *testing.T) {
	f := newReferenceFixture(t, "ugb_auth_test_upload_reference_ctx")
	owner := int64(11001)
	media := f.seedMedia(t, owner, KindChatImage, "chat_image/2026/12/08/ctx.jpg", "NORMAL")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Reference(ctx, f.db, owner, PublicURL(media.Path), nil, false); err == nil {
		t.Fatal("已取消的 context 应返回错误")
	}
}
