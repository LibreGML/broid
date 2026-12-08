package cs

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"github.com/yougeban/ugb-server/migrations"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 本文件用真实 MariaDB 覆盖 cs 包「假 Store 测不出来」的部分：
// 迁移建出的表结构是否与代码一致、媒体审核结论是否真的挡住发送、
// 越权引用他人媒体、并发落库条数、上下文取消后是否残留半成品、注入文本是否被参数化。
//
// 为什么必须用真实库：checkInboundMedia 依赖 upload.Reference 里的 SQL（按 path/
// public_url 查 ugb_media、按 media_id 查 ugb_media_audit），sqlmock 只能验证 SQL
// 文本，验证不了「审核中的图真的发不出去」这类业务结论。

const csTestMediaBase = "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/"

// openCSFixture 建隔离库、按迁移建表，返回连到该库的 gorm 句柄。
// 库名带随机后缀，保证并行跑多个测试文件时互不干扰，并在结束时 DROP。
func openCSFixture(t *testing.T, tag string) *gorm.DB {
	t.Helper()
	cfg := mysqltest.Config(t)
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatalf("隔离连接失败: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	name := fmt.Sprintf("ugb_auth_test_cs_%s_%d", tag, time.Now().UnixNano()%1_000_000)
	if _, err := admin.Exec("CREATE DATABASE `" + name + "`"); err != nil {
		t.Fatalf("建隔离库失败: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE `" + name + "`"); err != nil {
			t.Errorf("清理隔离库失败: %v", err)
		}
	})
	cfg.DBName = name
	db, err := gorm.Open(gmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("打开隔离库失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("取底层连接失败: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	mysqltest.CreateTable(t, db, "000045_create_ugb_cs_message.up.sql", "ugb_cs_message")
	mysqltest.CreateTable(t, db, "000022_create_ugb_media.up.sql", "ugb_media")
	mysqltest.CreateTable(t, db, "000091_admin_console.up.sql", "ugb_media_audit")
	// 000102 给 ugb_media 补 object_key/public_url；Reference 会 SELECT 全列，缺列直接报 1054。
	extra, err := migrations.Embedded.ReadFile("000102_media_audit_gate.up.sql")
	if err != nil {
		t.Fatalf("读取迁移 000102 失败: %v", err)
	}
	for _, stmt := range strings.Split(string(extra), ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatalf("执行 000102 失败: %v", err)
		}
	}
	return db
}

func seedMedia(t *testing.T, db *gorm.DB, owner int64, rel, kind, status string) string {
	t.Helper()
	if err := db.Exec(
		"INSERT INTO ugb_media (owner_user_id, kind, path, mime, size, status) VALUES (?, ?, ?, 'image/png', 100, ?)",
		owner, kind, rel, status).Error; err != nil {
		t.Fatalf("插入媒体失败: %v", err)
	}
	return csTestMediaBase + rel
}

func countCSRows(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	if err := db.Table("ugb_cs_message").Count(&n).Error; err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	return n
}

func TestMySQLCSSendPersistsUserAndAgent(t *testing.T) {
	// 正常路径的真实副作用：两行落库、身份互斥、分类与时间顺序正确、
	// content 原样（含 emoji 与中文）不被截断。
	db := openCSFixture(t, "send")
	svc := NewService(New(db), db)
	guest := "g_" + strings.Repeat("f", 16)

	out, err := svc.Send(context.Background(), 0, guest, "充值没到账😭 订单号 A123", false)
	if err != nil {
		t.Fatal(err)
	}
	if countCSRows(t, db) != 2 {
		t.Fatalf("行数=%d 期望 2", countCSRows(t, db))
	}

	type row struct {
		ID       int64
		UserID   sql.NullInt64
		GuestID  sql.NullString
		Role     string
		Content  string
		Category string
	}
	var rows []row
	if err := db.Raw("SELECT id, user_id, guest_id, role, content, category FROM ugb_cs_message ORDER BY id").Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("扫描行数=%d", len(rows))
	}
	if rows[0].Role != "user" || rows[1].Role != "agent" {
		t.Fatalf("角色=%s/%s", rows[0].Role, rows[1].Role)
	}
	if rows[0].Content != "充值没到账😭 订单号 A123" {
		t.Fatalf("内容被改写: %q", rows[0].Content)
	}
	if rows[0].Category != "recharge" || rows[1].Category != "recharge" {
		t.Fatalf("分类=%s/%s", rows[0].Category, rows[1].Category)
	}
	if !rows[0].GuestID.Valid || rows[0].GuestID.String != guest {
		t.Fatalf("guest_id=%v", rows[0].GuestID)
	}
	if rows[0].UserID.Valid || rows[1].UserID.Valid {
		t.Fatal("游客消息不应写 user_id")
	}
	if !strings.HasPrefix(rows[1].Content, "已收到您的充值反馈") {
		t.Fatalf("自动回复=%q", rows[1].Content)
	}
	if out.UserMessage.ID != "1" || out.AgentMessage.ID != "2" {
		t.Fatalf("返回 ID=%s/%s", out.UserMessage.ID, out.AgentMessage.ID)
	}
}

func TestMySQLCSLoginUserUsesUserID(t *testing.T) {
	// 登录用户必须只写 user_id、不写 guest_id：两者同时写会让 ListByUser 与
	// ListByGuest 都能查到同一条消息，形成串号。
	db := openCSFixture(t, "userid")
	svc := NewService(New(db), db)
	const uid = int64(900001)

	if _, err := svc.Send(context.Background(), uid, "", "账号登录不上", false); err != nil {
		t.Fatal(err)
	}
	var userID sql.NullInt64
	var guestID sql.NullString
	if err := db.Raw("SELECT user_id, guest_id FROM ugb_cs_message ORDER BY id LIMIT 1").Row().Scan(&userID, &guestID); err != nil {
		t.Fatal(err)
	}
	if !userID.Valid || userID.Int64 != uid {
		t.Fatalf("user_id=%v", userID)
	}
	if guestID.Valid {
		t.Fatalf("登录用户不应写 guest_id: %v", guestID)
	}

	items, err := svc.List(context.Background(), uid, "", 80)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("按 user 查回 %d 条", len(items))
	}
	// 时间线必须正序（旧→新），客户端直接顺序渲染。
	if items[0].Role != "user" || items[1].Role != "agent" {
		t.Fatalf("顺序=%s/%s", items[0].Role, items[1].Role)
	}
}

func TestMySQLCSImageAuditGate(t *testing.T) {
	// #35 的核心断言：客服图片必须审核通过才能发送。
	// NORMAL 通过、AUDITING 拒绝（MEDIA_AUDIT_PENDING）、BLOCKED/QUARANTINE 拒绝
	// （MEDIA_AUDIT_BLOCKED）、审核表已判 PASS 的 AUDITING 媒体放行。
	const uid = int64(700001)
	// slug 用 ASCII：upload.ReferencePath 只接受可安全还原为对象键的路径，
	// 生产上 path 是上传时生成的随机 hex 文件名，不会出现中文。
	cases := []struct {
		name     string
		slug     string
		status   string
		audit    string // 写入 ugb_media_audit 的 status，空表示不写
		wantCode string
		wantMsg  string
		wantRows int64
	}{
		{name: "审核通过", slug: "normal", status: "NORMAL", wantRows: 2},
		{name: "审核中", slug: "auditing", status: "AUDITING", wantCode: "MEDIA_AUDIT_PENDING", wantMsg: "图片仍在审核中，请稍后再发送"},
		{name: "已拦截", slug: "blocked", status: "BLOCKED", wantCode: "MEDIA_AUDIT_BLOCKED", wantMsg: "图片未通过审核，发送失败"},
		{name: "隔离", slug: "quarantine", status: "QUARANTINE", wantCode: "MEDIA_AUDIT_BLOCKED", wantMsg: "图片未通过审核，发送失败"},
		{name: "审核中但已判PASS", slug: "audit_pass", status: "AUDITING", audit: "PASS", wantRows: 2},
		{name: "审核中且已判BLOCK", slug: "audit_block", status: "AUDITING", audit: "BLOCK", wantCode: "MEDIA_AUDIT_BLOCKED", wantMsg: "图片未通过审核，发送失败"},
		{name: "媒体不存在", slug: "missing", status: "MISSING", wantCode: "VALIDATION_FAILED", wantMsg: "图片地址不可用，请重新上传"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openCSFixture(t, "audit")
			svc := NewService(New(db), db)
			rel := "chat_image/" + tc.slug + ".png"
			var url string
			if tc.status == "MISSING" {
				url = csTestMediaBase + rel // 不落 ugb_media
			} else {
				url = seedMedia(t, db, uid, rel, "chat_image", tc.status)
			}
			if tc.audit != "" {
				var mediaID int64
				if err := db.Raw("SELECT id FROM ugb_media WHERE path = ?", rel).Scan(&mediaID).Error; err != nil {
					t.Fatal(err)
				}
				if err := db.Exec("INSERT INTO ugb_media_audit (media_id, user_id, biz, url, status) VALUES (?, ?, 'chat', ?, ?)",
					mediaID, uid, url, tc.audit).Error; err != nil {
					t.Fatal(err)
				}
			}

			_, err := svc.Send(context.Background(), uid, "", "[cs:image]\n"+url, false)
			if tc.wantCode == "" {
				if err != nil {
					t.Fatalf("期望成功，实际 %v", err)
				}
				if got := countCSRows(t, db); got != tc.wantRows {
					t.Fatalf("行数=%d 期望 %d", got, tc.wantRows)
				}
				return
			}
			se, ok := err.(*serviceError)
			if !ok {
				t.Fatalf("期望 serviceError，实际 %T %v", err, err)
			}
			if se.Code != tc.wantCode || se.Message != tc.wantMsg || se.Status != 400 {
				t.Fatalf("code=%q message=%q status=%d 期望 %q/%q/400", se.Code, se.Message, se.Status, tc.wantCode, tc.wantMsg)
			}
			if got := countCSRows(t, db); got != 0 {
				t.Fatalf("被拒图片仍落库 %d 行", got)
			}
		})
	}
}

func TestMySQLCSNonASCIIMediaPathNotReferenceable(t *testing.T) {
	// 现状记录：upload.ReferencePath 对含中文等非 ASCII 字符的路径返回 false，
	// 于是 Reference 回退到按 public_url / object_key 查，最终判定为「不可用」。
	// 生产路径是上传生成的 hex 文件名，正常不会命中；这里锁定行为，
	// 避免以后把「中文文件名」当成可用输入。
	db := openCSFixture(t, "nonascii")
	svc := NewService(New(db), db)
	const uid = int64(700003)
	url := seedMedia(t, db, uid, "chat_image/审核通过.png", "chat_image", "NORMAL")

	_, err := svc.Send(context.Background(), uid, "", "[cs:image]\n"+url, false)
	se, ok := err.(*serviceError)
	if !ok || se.Message != "图片地址不可用，请重新上传" {
		t.Fatalf("err=%v", err)
	}
	if got := countCSRows(t, db); got != 0 {
		t.Fatalf("行数=%d", got)
	}
}

func TestMySQLCSVoiceAuditGate(t *testing.T) {
	// 语音与图片走同一条审核链路，但 kind 必须是 chat_voice：
	// 用 chat_image 的媒体冒充语音必须被拒（否则可绕过语音审核）。
	const uid = int64(700002)
	db := openCSFixture(t, "voice")
	svc := NewService(New(db), db)

	t.Run("合法语音", func(t *testing.T) {
		url := seedMedia(t, db, uid, "chat_voice/ok.mp3", "chat_voice", "NORMAL")
		if _, err := svc.Send(context.Background(), uid, "", "[cs:voice:9]\n"+url, false); err != nil {
			t.Fatalf("合法语音被拒: %v", err)
		}
	})
	t.Run("kind不符", func(t *testing.T) {
		url := seedMedia(t, db, uid, "chat_image/fake.mp3", "chat_image", "NORMAL")
		_, err := svc.Send(context.Background(), uid, "", "[cs:voice:9]\n"+url, false)
		se, ok := err.(*serviceError)
		if !ok || se.Message != "图片地址不可用，请重新上传" {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestMySQLCSMediaOwnership(t *testing.T) {
	// 权限：引用别人的媒体必须被拒（allowForward=false），且不落库。
	// 否则任何人只要拿到 URL 就能把他人未公开的图片发进自己的会话。
	db := openCSFixture(t, "ownership")
	svc := NewService(New(db), db)
	const owner, attacker = int64(800001), int64(800002)
	url := seedMedia(t, db, owner, "chat_image/private.png", "chat_image", "NORMAL")

	_, err := svc.Send(context.Background(), attacker, "", "[cs:image]\n"+url, false)
	se, ok := err.(*serviceError)
	if !ok {
		t.Fatalf("期望 serviceError，实际 %T", err)
	}
	if se.Code != "VALIDATION_FAILED" || se.Message != "图片地址不可用，请重新上传" {
		t.Fatalf("code=%q message=%q", se.Code, se.Message)
	}
	if got := countCSRows(t, db); got != 0 {
		t.Fatalf("越权引用仍落库 %d 行", got)
	}
	// 本人引用同一张图必须放行。
	if _, err := svc.Send(context.Background(), owner, "", "[cs:image]\n"+url, false); err != nil {
		t.Fatalf("本人引用被拒: %v", err)
	}
}

func TestMySQLCSGuestMediaSkipsAudit(t *testing.T) {
	// 现状记录：游客（userID=0）发图片不走 checkInboundMedia，因为 upload.Reference
	// 需要一个 actor。这里锁定行为，避免误以为游客图片也经过审核。
	db := openCSFixture(t, "guesta")
	svc := NewService(New(db), db)
	url := seedMedia(t, db, 1, "chat_image/other.png", "chat_image", "BLOCKED")
	guest := "g_" + strings.Repeat("e", 16)

	if _, err := svc.Send(context.Background(), 0, guest, "[cs:image]\n"+url, true); err != nil {
		t.Fatalf("游客图片当前不校验审核，应成功: %v", err)
	}
	if got := countCSRows(t, db); got != 1 {
		t.Fatalf("行数=%d", got)
	}
}

func TestMySQLCSConcurrentSend(t *testing.T) {
	// 并发：同一游客 20 个请求同时发送，必须落 40 行且 ID 唯一，无死锁。
	// 这条用例在 -race 下跑，覆盖 Store 与 GORM 连接的并发安全。
	db := openCSFixture(t, "race")
	svc := NewService(New(db), db)
	guest := "g_" + strings.Repeat("d", 16)

	const n = 20
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = svc.Send(context.Background(), 0, guest, fmt.Sprintf("并发消息 %d", i), false)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 个并发请求失败: %v", i, err)
		}
	}
	if got := countCSRows(t, db); got != 2*n {
		t.Fatalf("行数=%d 期望 %d", got, 2*n)
	}
	var distinct int64
	if err := db.Raw("SELECT COUNT(DISTINCT id) FROM ugb_cs_message").Scan(&distinct).Error; err != nil {
		t.Fatal(err)
	}
	if distinct != int64(2*n) {
		t.Fatalf("唯一 ID 数=%d", distinct)
	}
	// 读回时间线：40 条，user/agent 各 20。
	items, err := svc.List(context.Background(), 0, guest, 80)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2*n {
		t.Fatalf("列表条数=%d", len(items))
	}
}

func TestMySQLCSContextCancelLeavesNoRows(t *testing.T) {
	// 取消/超时：上下文已失效时 Send 必须直接失败，库里不能留半成品。
	db := openCSFixture(t, "cancel")
	svc := NewService(New(db), db)
	guest := "g_" + strings.Repeat("c", 16)

	t.Run("已取消", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := svc.Send(ctx, 0, guest, "你好", false); err == nil {
			t.Fatal("取消后仍成功")
		}
		if got := countCSRows(t, db); got != 0 {
			t.Fatalf("取消后残留 %d 行", got)
		}
	})
	t.Run("已超时", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Millisecond))
		defer cancel()
		if _, err := svc.Send(ctx, 0, guest, "你好", false); err == nil {
			t.Fatal("超时后仍成功")
		}
		if got := countCSRows(t, db); got != 0 {
			t.Fatalf("超时后残留 %d 行", got)
		}
	})
}

func TestMySQLCSListLimitAndOrder(t *testing.T) {
	// 列表边界：limit 生效且返回最新 limit 条、按时间正序；limit 非法值由 handler 兜底，
	// 这里验证 Store 层对 1 / 100 的行为一致。
	db := openCSFixture(t, "list")
	svc := NewService(New(db), db)
	guest := "g_" + strings.Repeat("b", 16)
	for i := 0; i < 5; i++ {
		if _, err := svc.Send(context.Background(), 0, guest, fmt.Sprintf("第%d条", i), true); err != nil {
			t.Fatal(err)
		}
	}
	all, err := svc.List(context.Background(), 0, guest, 80)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 5 {
		t.Fatalf("全量条数=%d", len(all))
	}
	// 正序：最后一条是「第4条」。
	if all[len(all)-1].Content != "第4条" {
		t.Fatalf("顺序错误，末条=%q", all[len(all)-1].Content)
	}

	two, err := svc.List(context.Background(), 0, guest, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(two) != 2 {
		t.Fatalf("limit=2 返回 %d 条", len(two))
	}
	// 取的是最新 2 条，再翻回正序 → 第3条、第4条。
	if two[0].Content != "第3条" || two[1].Content != "第4条" {
		t.Fatalf("limit 截取错误: %q,%q", two[0].Content, two[1].Content)
	}

	one, err := svc.List(context.Background(), 0, guest, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0].Content != "第4条" {
		t.Fatalf("limit=1 错误: %+v", one)
	}
}

func TestMySQLCSSQLInjectionIsInert(t *testing.T) {
	// 注入文本落库后表必须完好，且内容原样保存（参数化查询的证据）。
	db := openCSFixture(t, "inject")
	svc := NewService(New(db), db)
	guest := "g_" + strings.Repeat("a", 16)
	payload := `'; DROP TABLE ugb_cs_message; -- \\" OR 1=1 --`

	if _, err := svc.Send(context.Background(), 0, guest, payload, true); err != nil {
		t.Fatal(err)
	}
	var content string
	if err := db.Raw("SELECT content FROM ugb_cs_message LIMIT 1").Scan(&content).Error; err != nil {
		t.Fatalf("表可能已被破坏: %v", err)
	}
	if content != payload {
		t.Fatalf("注入文本被改写: %q 期望 %q", content, payload)
	}
	if got := countCSRows(t, db); got != 1 {
		t.Fatalf("行数=%d", got)
	}
}

func TestMySQLCSHasRecentUserWindow(t *testing.T) {
	// persistAgent 的前置条件是「20 分钟内有用户消息」。
	// 窗口必须真的按 created_at 过滤：21 分钟前的不算，1 分钟前的算。
	db := openCSFixture(t, "recent")
	store := New(db)
	guest := "g_" + strings.Repeat("9", 16)
	now := time.Now()

	if err := db.Exec("INSERT INTO ugb_cs_message (guest_id, role, content, category, created_at) VALUES (?, 'user', '旧消息', 'general', ?)",
		guest, now.Add(-21*time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	ok, err := store.HasRecentUser(context.Background(), 0, guest, 20*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("21 分钟前的消息不应算作近期")
	}

	if err := db.Exec("INSERT INTO ugb_cs_message (guest_id, role, content, category, created_at) VALUES (?, 'user', '新消息', 'general', ?)",
		guest, now.Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	ok, err = store.HasRecentUser(context.Background(), 0, guest, 20*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("1 分钟前的消息应算作近期")
	}

	// 只有 agent 消息不算「用户发过言」。
	other := "g_" + strings.Repeat("8", 16)
	if err := db.Exec("INSERT INTO ugb_cs_message (guest_id, role, content, category, created_at) VALUES (?, 'agent', '客服回复', 'ai', ?)",
		other, now).Error; err != nil {
		t.Fatal(err)
	}
	ok, err = store.HasRecentUser(context.Background(), 0, other, 20*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("只有 agent 消息时不应算作用户发过言")
	}

	// within<=0 走默认 15 分钟分支，不能变成「查全部」。
	ok, err = store.HasRecentUser(context.Background(), 0, other, 0)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("within=0 时默认 15 分钟内无用户消息，应为 false")
	}
}

func TestMySQLCSPersistAgentFlow(t *testing.T) {
	// AI 流式落库的端到端：先 Send(skipAgent=true) 落用户消息，
	// 再 PersistAgent 落 AI 回复；没有前置用户消息时必须拒绝。
	db := openCSFixture(t, "persist")
	svc := NewService(New(db), db)
	guest := "g_" + strings.Repeat("7", 16)

	if _, err := svc.PersistAgent(context.Background(), 0, guest, "无前置回复"); err == nil {
		t.Fatal("无前置用户消息时应拒绝")
	}
	if got := countCSRows(t, db); got != 0 {
		t.Fatalf("拒绝路径落库 %d 行", got)
	}

	if _, err := svc.Send(context.Background(), 0, guest, "你好", true); err != nil {
		t.Fatal(err)
	}
	item, err := svc.PersistAgent(context.Background(), 0, guest, "这是 AI 的回复")
	if err != nil {
		t.Fatal(err)
	}
	if item.Category != "ai" || item.Role != "agent" {
		t.Fatalf("item=%+v", item)
	}
	if got := countCSRows(t, db); got != 2 {
		t.Fatalf("行数=%d 期望 2", got)
	}

	// 夹带图片编码的「客服回复」必须被拒。
	if _, err := svc.PersistAgent(context.Background(), 0, guest, "[cs:image]\n"+csTestMediaBase+"chat_image/x.png"); err == nil {
		t.Fatal("客服回复不应允许媒体编码")
	}
}
