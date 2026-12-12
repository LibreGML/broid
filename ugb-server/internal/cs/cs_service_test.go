package cs

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 本文件覆盖 cs.Service 的业务分支：内容边界、分类与自动回复文案、游客/登录身份、
// 并发、上下文取消，以及两次 Insert 之间的失败语义。
//
// 为什么用内存 fake 而不是 sqlmock：Service 只依赖 Store 接口，fake 能精确控制
// 「第几次插入失败」「上下文是否已取消」这类状态，SQL 文本本身由 cs_mysql_test.go
// 用真实 MariaDB 覆盖，两边不重复。

// fakeStore 是可注入故障的 Store 实现，同时记录调用参数用于断言副作用。
type fakeStore struct {
	mu     sync.Mutex
	rows   []ugb.CsMessage
	nextID int64
	// insertErr 配合 failAt：failAt=0 表示每次 Insert 都失败，>0 表示第 N 次失败。
	insertErr error
	failAt    int
	inserts   int
	listErr   error
	recentErr error
	recent    bool
	// 记录最后一次列表调用的入参，用于断言 limit/归属确实被透传。
	listUser  int64
	listGuest string
	listLimit int
	listCalls int
}

func (f *fakeStore) Insert(ctx context.Context, row *ugb.CsMessage) error {
	// 真实 Store 走 GORM，上下文取消会直接让 SQL 失败；fake 必须复现这一点，
	// 否则「取消后不留半成品」的断言会假通过。
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inserts++
	if f.failAt > 0 {
		if f.inserts == f.failAt {
			return f.insertErr
		}
	} else if f.insertErr != nil {
		return f.insertErr
	}
	f.nextID++
	row.ID = f.nextID
	f.rows = append(f.rows, *row)
	return nil
}

func (f *fakeStore) ListByUser(ctx context.Context, userID int64, limit int) ([]ugb.CsMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	f.listUser, f.listGuest, f.listLimit = userID, "", limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]ugb.CsMessage, 0, len(f.rows))
	for _, row := range f.rows {
		if row.UserID != nil && *row.UserID == userID {
			out = append(out, row)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeStore) ListByGuest(ctx context.Context, guestID string, limit int) ([]ugb.CsMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	f.listUser, f.listGuest, f.listLimit = 0, guestID, limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]ugb.CsMessage, 0, len(f.rows))
	for _, row := range f.rows {
		if row.GuestID != nil && *row.GuestID == guestID {
			out = append(out, row)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (f *fakeStore) ListAfterUser(ctx context.Context, userID, afterID int64, limit int) ([]ugb.CsMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	f.listUser, f.listGuest, f.listLimit = userID, "", limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]ugb.CsMessage, 0)
	for _, row := range f.rows {
		if row.UserID != nil && *row.UserID == userID && row.ID > afterID {
			out = append(out, row)
			if limit > 0 && len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func (f *fakeStore) ListAfterGuest(ctx context.Context, guestID string, afterID int64, limit int) ([]ugb.CsMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	f.listUser, f.listGuest, f.listLimit = 0, guestID, limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]ugb.CsMessage, 0)
	for _, row := range f.rows {
		if row.GuestID != nil && *row.GuestID == guestID && row.ID > afterID {
			out = append(out, row)
			if limit > 0 && len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func (f *fakeStore) HasRecentUser(ctx context.Context, userID int64, guestID string, within time.Duration) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.recentErr != nil {
		return false, f.recentErr
	}
	return f.recent, nil
}

func (f *fakeStore) snapshot() []ugb.CsMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]ugb.CsMessage, len(f.rows))
	copy(out, f.rows)
	return out
}

// validGuest 返回一个符合 Android 生成规则的访客标识（g_ + 16 位）。
func validGuest(t *testing.T) string {
	t.Helper()
	return "g_" + strings.Repeat("a1b2c3d4e5f6a7b8", 1)
}

func TestServiceSendContentBoundary(t *testing.T) {
	// 为什么测这个：客服消息是唯一用户可自由输入的文本入口，1800 字上限是
	// VARCHAR(2000) 与客户端截断之间的契约，差一个字就会在落库时被 MySQL 截断
	// 或直接报错，必须在服务层拦住。
	validImage := "[cs:image]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_image/a.png"
	validVoice := "[cs:voice:12]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3"

	cases := []struct {
		name    string
		content string
		wantErr string // 空表示应成功
		want    string // 成功时期望落库的 user 内容
	}{
		{name: "空字符串", content: "", wantErr: "请输入内容"},
		{name: "纯空格", content: "   	\n ", wantErr: "请输入内容"},
		{name: "正好1800字", content: strings.Repeat("a", maxLen), want: strings.Repeat("a", maxLen)},
		{name: "1801字超限", content: strings.Repeat("a", maxLen+1), wantErr: "消息过长，请精简后重试"},
		{name: "1800个中文字", content: strings.Repeat("中", maxLen), want: strings.Repeat("中", maxLen)},
		{name: "1801个中文字", content: strings.Repeat("中", maxLen+1), wantErr: "消息过长，请精简后重试"},
		{name: "10KB内容", content: strings.Repeat("x", 10*1024), wantErr: "消息过长，请精简后重试"},
		{name: "首尾空格被裁剪", content: "  你好  ", want: "你好"},
		{name: "合法图片", content: validImage, want: validImage},
		{name: "非白名单图片域名", content: "[cs:image]\nhttps://evil.example/x.png", wantErr: "图片地址不合法"},
		{name: "http图片", content: "[cs:image]\nhttp://minip.jsxzygb.com/a.png", wantErr: "图片地址不合法"},
		{name: "合法语音", content: validVoice, want: validVoice},
		{name: "语音秒数非数字", content: "[cs:voice:abc]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3", wantErr: "语音地址不合法"},
		{name: "语音0秒被规整为1", content: "[cs:voice:0]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3", want: "[cs:voice:1]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3"},
		{name: "语音9999秒被拒", content: "[cs:voice:9999]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3", wantErr: "语音地址不合法"},
		{name: "语音181秒被截到180", content: "[cs:voice:181]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3", want: "[cs:voice:180]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3"},
		// SQL 注入只是普通文本：参数化查询下必须原样保存，不能被当成语法。
		{name: "SQL注入文本", content: "'; DROP TABLE ugb_cs_message; --", want: "'; DROP TABLE ugb_cs_message; --"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			svc := NewService(store, nil)
			guest := validGuest(t)
			result, err := svc.Send(context.Background(), 0, guest, tc.content, true)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("期望错误 %q，实际成功: %+v", tc.wantErr, result)
				}
				var se *serviceError
				if !errors.As(err, &se) {
					t.Fatalf("期望 serviceError，实际 %T", err)
				}
				if se.Code != "VALIDATION_FAILED" || se.Status != 400 {
					t.Fatalf("错误码=%s status=%d", se.Code, se.Status)
				}
				if se.Message != tc.wantErr {
					t.Fatalf("提示文案=%q 期望 %q", se.Message, tc.wantErr)
				}
				if got := store.snapshot(); len(got) != 0 {
					t.Fatalf("校验失败仍落库 %d 行", len(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("期望成功，实际错误: %v", err)
			}
			rows := store.snapshot()
			if len(rows) != 1 {
				t.Fatalf("skipAgent=true 应只落 user 行，实际 %d 行", len(rows))
			}
			if rows[0].Content != tc.want {
				t.Fatalf("落库内容=%q 期望 %q", rows[0].Content, tc.want)
			}
			if rows[0].Role != roleUser {
				t.Fatalf("role=%q 期望 %q", rows[0].Role, roleUser)
			}
			if rows[0].GuestID == nil || *rows[0].GuestID != guest {
				t.Fatalf("guest_id 未绑定: %+v", rows[0].GuestID)
			}
			if rows[0].UserID != nil {
				t.Fatalf("游客消息不应写 user_id: %v", *rows[0].UserID)
			}
		})
	}
}

func TestServiceSendGuestIdentity(t *testing.T) {
	// 为什么测这个：userID 与 guestID 互斥，游客身份是唯一防止串号的凭据；
	// 空/过短/前缀错的 guest 必须被拒，否则任何人可以读别人会话。
	cases := []struct {
		name    string
		guestID string
		wantErr string
	}{
		{name: "空游客标识", guestID: "", wantErr: "请提供有效的访客标识"},
		{name: "过短", guestID: "g_abc", wantErr: "请提供有效的访客标识"},
		{name: "缺前缀", guestID: "x_" + strings.Repeat("a", 16), wantErr: "请提供有效的访客标识"},
		{name: "含非法字符", guestID: "g_" + strings.Repeat("a", 15) + "/", wantErr: "请提供有效的访客标识"},
		{name: "超长", guestID: "g_" + strings.Repeat("a", 63), wantErr: "请提供有效的访客标识"},
		{name: "恰好18字符", guestID: "g_" + strings.Repeat("a", 16), wantErr: ""},
		{name: "恰好64字符", guestID: "g_" + strings.Repeat("a", 62), wantErr: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			svc := NewService(store, nil)
			_, err := svc.Send(context.Background(), 0, tc.guestID, "你好", true)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("期望成功，实际 %v", err)
				}
				return
			}
			var se *serviceError
			if !errors.As(err, &se) || se.Message != tc.wantErr {
				t.Fatalf("err=%v 期望 %q", err, tc.wantErr)
			}
			if len(store.snapshot()) != 0 {
				t.Fatal("非法游客标识仍落库")
			}
		})
	}
}

func TestServiceSendPersistsUserThenAgent(t *testing.T) {
	// 正常路径：一条用户消息应产生 user + agent 两条记录，agent 时间不早于 user，
	// 且两者指向同一身份；这是客户端时间线排序的前提。
	store := &fakeStore{}
	svc := NewService(store, nil)
	guest := validGuest(t)
	out, err := svc.Send(context.Background(), 0, guest, "我要充值，订单号 123", false)
	if err != nil {
		t.Fatal(err)
	}
	rows := store.snapshot()
	if len(rows) != 2 {
		t.Fatalf("应落 2 行，实际 %d", len(rows))
	}
	if rows[0].Role != roleUser || rows[1].Role != roleAgent {
		t.Fatalf("角色顺序错误: %s,%s", rows[0].Role, rows[1].Role)
	}
	if rows[0].Category != "recharge" || rows[1].Category != "recharge" {
		t.Fatalf("分类错误: %s,%s", rows[0].Category, rows[1].Category)
	}
	if !rows[1].CreatedAt.After(rows[0].CreatedAt) {
		t.Fatalf("agent 时间 %v 应晚于 user %v", rows[1].CreatedAt, rows[0].CreatedAt)
	}
	if !strings.HasPrefix(rows[1].Content, "已收到您的充值反馈") {
		t.Fatalf("自动回复文案=%q", rows[1].Content)
	}
	if out.UserMessage.ID != "1" || out.AgentMessage.ID != "2" {
		t.Fatalf("返回 ID=%s/%s", out.UserMessage.ID, out.AgentMessage.ID)
	}
	if out.UserMessage.Content != "我要充值，订单号 123" {
		t.Fatalf("返回用户内容=%q", out.UserMessage.Content)
	}
	if rows[1].GuestID == nil || *rows[1].GuestID != guest {
		t.Fatal("agent 行未绑定同一游客")
	}
}

func TestServiceSendSkipAgentPersistsOnlyUser(t *testing.T) {
	// skipAgent=true 是客户端 AI 流式路径：用户消息先落库，AI 回复由
	// /ai/stream + persistAgent 补齐。此时绝不能插入自动回复，否则时间线出现重复客服消息。
	store := &fakeStore{}
	svc := NewService(store, nil)
	out, err := svc.Send(context.Background(), 0, validGuest(t), "你好", true)
	if err != nil {
		t.Fatal(err)
	}
	rows := store.snapshot()
	if len(rows) != 1 {
		t.Fatalf("应只落 1 行，实际 %d", len(rows))
	}
	if out.AgentMessage.Role != roleAgent || out.AgentMessage.Content != "" || out.AgentMessage.ID != "" {
		t.Fatalf("skipAgent 的 AgentMessage 应为空占位: %+v", out.AgentMessage)
	}
}

func TestServiceSendFirstInsertFailureWritesNothing(t *testing.T) {
	// 第一段插入就失败时必须原样上抛，且不留任何行。
	store := &fakeStore{failAt: 1, insertErr: errors.New("mysql: connection reset")}
	svc := NewService(store, nil)
	if _, err := svc.Send(context.Background(), 0, validGuest(t), "你好", false); err == nil {
		t.Fatal("期望错误")
	} else if !strings.Contains(err.Error(), "connection reset") {
		t.Fatalf("错误未透传: %v", err)
	}
	if n := len(store.snapshot()); n != 0 {
		t.Fatalf("残留 %d 行", n)
	}
}

func TestServiceSendAgentInsertFailureLeavesUserRow(t *testing.T) {
	// 已知缺陷守护：Send 的两次 Insert 没有包在事务里，第二段（自动回复）失败时
	// 用户消息已经提交，接口返回 500 但库里留下一条无人回应的消息。
	// 这里锁定当前行为，避免有人误以为它已回滚；修复时应改成事务并更新本用例。
	store := &fakeStore{failAt: 2, insertErr: errors.New("mysql: deadlock found")}
	svc := NewService(store, nil)
	if _, err := svc.Send(context.Background(), 0, validGuest(t), "你好", false); err == nil {
		t.Fatal("期望错误")
	}
	rows := store.snapshot()
	if len(rows) != 1 {
		t.Fatalf("当前实现应残留 1 行 user 消息，实际 %d 行", len(rows))
	}
	if rows[0].Role != roleUser {
		t.Fatalf("残留行角色=%q", rows[0].Role)
	}
}

func TestServiceSendContextCanceledAndDeadline(t *testing.T) {
	// 为什么测这个：客户端断连或网关超时后，Service 不应继续写库。
	guest := validGuest(t)

	t.Run("已取消", func(t *testing.T) {
		store := &fakeStore{}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := NewService(store, nil).Send(ctx, 0, guest, "你好", false)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("期望 context.Canceled，实际 %v", err)
		}
		if n := len(store.snapshot()); n != 0 {
			t.Fatalf("取消后仍落库 %d 行", n)
		}
	})

	t.Run("已超时", func(t *testing.T) {
		store := &fakeStore{}
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		_, err := NewService(store, nil).Send(ctx, 0, guest, "你好", false)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("期望 context.DeadlineExceeded，实际 %v", err)
		}
		if n := len(store.snapshot()); n != 0 {
			t.Fatalf("超时后仍落库 %d 行", n)
		}
	})
}

func TestServiceSendConcurrentSameGuest(t *testing.T) {
	// 并发：同一游客同时发 N 条，必须每条各落 user+agent 共 2N 行，ID 不重复。
	// 这是 -race 下的核心用例（fake 内部用互斥保护）。
	const n = 16
	store := &fakeStore{}
	svc := NewService(store, nil)
	guest := validGuest(t)

	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = svc.Send(context.Background(), 0, guest, "并发消息", false)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("第 %d 个并发请求失败: %v", i, err)
		}
	}
	rows := store.snapshot()
	if len(rows) != 2*n {
		t.Fatalf("行数=%d 期望 %d", len(rows), 2*n)
	}
	seen := make(map[int64]bool, len(rows))
	users, agents := 0, 0
	for _, row := range rows {
		if seen[row.ID] {
			t.Fatalf("ID 重复: %d", row.ID)
		}
		seen[row.ID] = true
		switch row.Role {
		case roleUser:
			users++
		case roleAgent:
			agents++
		}
	}
	if users != n || agents != n {
		t.Fatalf("user=%d agent=%d 期望各 %d", users, agents, n)
	}
}

func TestServiceListScoping(t *testing.T) {
	// 列表必须严格按身份隔离：未登录且无游客时直接返回空，不查库；
	// 有身份时只查自己的行，并把 limit 原样透传给 Store。
	store := &fakeStore{}
	svc := NewService(store, nil)

	items, err := svc.List(context.Background(), 0, "", 80)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("匿名无游客应返回空，实际 %d 条", len(items))
	}
	if store.listCalls != 0 {
		t.Fatalf("匿名无游客不应查库，实际调用 %d 次", store.listCalls)
	}

	guest := validGuest(t)
	if _, err := svc.Send(context.Background(), 0, guest, "你好", true); err != nil {
		t.Fatal(err)
	}
	items, err = svc.List(context.Background(), 0, guest, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("limit=1 应返回 1 条，实际 %d", len(items))
	}
	if store.listLimit != 1 || store.listGuest != guest {
		t.Fatalf("透传参数错误: limit=%d guest=%q", store.listLimit, store.listGuest)
	}

	// 另一个游客看不到第一条。
	other, err := svc.List(context.Background(), 0, "g_"+strings.Repeat("z", 16), 80)
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 0 {
		t.Fatalf("跨游客串号: %d 条", len(other))
	}

	// 登录用户走 user_id 分支，不查游客。
	if _, err := svc.List(context.Background(), 42, "", 80); err != nil {
		t.Fatal(err)
	}
	if store.listUser != 42 || store.listGuest != "" {
		t.Fatalf("登录用户未走 user 分支: user=%d guest=%q", store.listUser, store.listGuest)
	}
}

func TestServiceListAfterUsesIdentityAndCursor(t *testing.T) {
	guest := validGuest(t)
	store := &fakeStore{}
	svc := NewService(store, nil)
	if _, err := svc.Send(context.Background(), 0, guest, "first", true); err != nil {
		t.Fatal(err)
	}
	firstID := store.rows[0].ID
	if _, err := svc.Send(context.Background(), 0, guest, "second", true); err != nil {
		t.Fatal(err)
	}
	items, err := svc.ListAfter(context.Background(), 0, guest, firstID, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Content != "second" || store.listGuest != guest || store.listLimit != 20 {
		t.Fatalf("unexpected after page items=%+v guest=%q limit=%d", items, store.listGuest, store.listLimit)
	}
	if _, err := svc.ListAfter(context.Background(), 0, guest, 0, 20); err == nil {
		t.Fatal("expected invalid cursor error")
	}
}

func TestServiceListStoreError(t *testing.T) {
	store := &fakeStore{listErr: errors.New("mysql: table is gone")}
	if _, err := NewService(store, nil).List(context.Background(), 42, "", 80); err == nil {
		t.Fatal("期望错误")
	}
}

func TestServicePersistAgentRules(t *testing.T) {
	// persistAgent 是 AI 流式回复的落库入口，规则比 send 更严：
	// 必须有 20 分钟内的用户消息、不能夹带图片/语音编码、分类固定为 ai。
	imageContent := "[cs:image]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_image/a.png"
	cases := []struct {
		name    string
		guest   string
		content string
		recent  bool
		wantErr string
	}{
		{name: "游客标识非法", guest: "bad", content: "你好", recent: true, wantErr: "请提供有效的访客标识"},
		{name: "空内容", guest: validGuest(t), content: "  ", recent: true, wantErr: "请输入内容"},
		{name: "夹带图片编码", guest: validGuest(t), content: imageContent, recent: true, wantErr: "回复内容不合法"},
		{name: "夹带语音编码", guest: validGuest(t), content: "[cs:voice:3]\nhttps://minip.jsxzygb.com/a.mp3", recent: true, wantErr: "回复内容不合法"},
		{name: "无前置用户消息", guest: validGuest(t), content: "你好", recent: false, wantErr: "请先发送消息后再同步回复"},
		{name: "正常", guest: validGuest(t), content: "已收到，请稍候", recent: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{recent: tc.recent}
			item, err := NewService(store, nil).PersistAgent(context.Background(), 0, tc.guest, tc.content)
			if tc.wantErr != "" {
				var se *serviceError
				if !errors.As(err, &se) || se.Message != tc.wantErr {
					t.Fatalf("err=%v 期望 %q", err, tc.wantErr)
				}
				if len(store.snapshot()) != 0 {
					t.Fatal("拒绝路径仍落库")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			rows := store.snapshot()
			if len(rows) != 1 {
				t.Fatalf("应落 1 行，实际 %d", len(rows))
			}
			if rows[0].Role != roleAgent || rows[0].Category != "ai" {
				t.Fatalf("role=%q category=%q", rows[0].Role, rows[0].Category)
			}
			if item == nil || item.Content != tc.content {
				t.Fatalf("返回项=%+v", item)
			}
		})
	}
}

func TestServicePersistAgentRepeatedHasNoIdempotencyKey(t *testing.T) {
	// 现状记录：persistAgent 没有 requestId/bizId 之类的幂等键，
	// 客户端重试同一段 AI 回复会落两行。这里锁定现状，便于后续引入幂等键时同步修改。
	store := &fakeStore{recent: true}
	svc := NewService(store, nil)
	guest := validGuest(t)
	for i := 0; i < 2; i++ {
		if _, err := svc.PersistAgent(context.Background(), 0, guest, "同一段回复"); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(store.snapshot()); n != 2 {
		t.Fatalf("当前实现应落 2 行，实际 %d", n)
	}
}

func TestServicePersistAgentErrorsAndCancel(t *testing.T) {
	store := &fakeStore{recentErr: errors.New("mysql: read timeout")}
	if _, err := NewService(store, nil).PersistAgent(context.Background(), 0, validGuest(t), "你好"); err == nil {
		t.Fatal("HasRecentUser 错误未透传")
	}

	store = &fakeStore{recent: true}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewService(store, nil).PersistAgent(ctx, 0, validGuest(t), "你好"); !errors.Is(err, context.Canceled) {
		t.Fatalf("期望 context.Canceled，实际 %v", err)
	}
	if n := len(store.snapshot()); n != 0 {
		t.Fatalf("取消后仍落库 %d 行", n)
	}
}

func TestServicePersistAgentInsertError(t *testing.T) {
	store := &fakeStore{recent: true, failAt: 1, insertErr: errors.New("mysql: duplicate entry")}
	if _, err := NewService(store, nil).PersistAgent(context.Background(), 0, validGuest(t), "你好"); err == nil {
		t.Fatal("Insert 错误未透传")
	}
}

func TestClassifyAndAutoReply(t *testing.T) {
	// 分类决定自动回复模板，文案是客户端直接展示给用户的契约，必须逐字断言。
	online := time.Date(2026, 12, 8, 10, 0, 0, 0, time.Local)
	offline := time.Date(2026, 12, 8, 5, 0, 0, 0, time.Local)

	classifyCases := map[string]string{
		"[cs:image]\nhttps://minip.jsxzygb.com/a.png":   "image",
		"[cs:voice:3]\nhttps://minip.jsxzygb.com/a.mp3": "voice",
		"充值没到账":    "recharge",
		"我的钻石被扣了":  "recharge",
		"账号登录不上":   "account",
		"手机号换绑":    "account",
		"我要举报一个用户": "report",
		"投诉客服态度":   "report",
		"今天天气不错":   "general",
		"":         "general",
	}
	for text, want := range classifyCases {
		if got := classify(text); got != want {
			t.Fatalf("classify(%q)=%q 期望 %q", text, got, want)
		}
	}

	replyCases := []struct {
		text, category string
		at             time.Time
		want           string
	}{
		{"x", "image", online, "已收到您发送的图片，我们会尽快查看。人工客服当前在线，将尽快为您处理。"},
		{"x", "voice", offline, "已收到您的语音留言，我们会尽快收听并回复。人工客服将在在线时段优先跟进。"},
		{"x", "recharge", online, "已收到您的充值反馈，请补充支付渠道、大致时间与订单号（如有）。人工客服当前在线，将尽快为您处理。"},
		{"x", "account", online, "账号问题已登记。请说明当前登录方式、问题现象，以及是否需要换绑手机号。我们核实身份后会协助处理。"},
		{"x", "report", offline, "举报信息已提交。请补充被举报用户 ID / 昵称、发生时间与简要经过，我们会对违规行为核实并处理。"},
		{"", "general", online, "已收到您的消息，人工客服当前在线，将尽快为您处理。"},
		{"你好", "general", offline, "已收到您的消息，工单已建档。人工客服将在在线时段优先跟进。"},
	}
	for _, tc := range replyCases {
		if got := autoReply(tc.text, tc.category, tc.at); got != tc.want {
			t.Fatalf("autoReply(%q,%q)=%q 期望 %q", tc.text, tc.category, got, tc.want)
		}
	}
}

func TestIsOnlineNowBoundaries(t *testing.T) {
	// 在线时段是 8:30–次日 3:00，边界分钟必须精确：8:29 不在线、8:30 在线、
	// 3:00 不在线、2:59 在线。差一分钟就会让用户收到错误的「客服在线」承诺。
	cases := []struct {
		hour, minute int
		want         bool
	}{
		{8, 29, false},
		{8, 30, true},
		{3, 0, false},
		{2, 59, true},
		{0, 0, true},
		{12, 0, true},
		{23, 59, true},
	}
	for _, tc := range cases {
		at := time.Date(2026, 12, 8, tc.hour, tc.minute, 0, 0, time.Local)
		if got := isOnlineNow(at); got != tc.want {
			t.Fatalf("%02d:%02d got=%v want=%v", tc.hour, tc.minute, got, tc.want)
		}
	}
}

func TestValidGuestIDBoundaries(t *testing.T) {
	cases := map[string]bool{
		"":                                   false,
		"g_":                                 false,
		"g_" + strings.Repeat("a", 15):       false, // 17 字符
		"g_" + strings.Repeat("a", 16):       true,  // 18 字符下限
		"g_" + strings.Repeat("a", 62):       true,  // 64 字符上限
		"g_" + strings.Repeat("a", 63):       false, // 65 字符
		"g_ABC-123_xyz":                      false, // 前缀合法但太短
		"G_" + strings.Repeat("a", 16):       false, // 前缀大小写敏感
		"g_" + strings.Repeat("a", 15) + "!": false,
	}
	for id, want := range cases {
		if got := validGuestID(id); got != want {
			t.Fatalf("validGuestID(%q)=%v want=%v", id, got, want)
		}
	}
}

func TestSanitizeInboundContentEdges(t *testing.T) {
	// 补充 content_test.go 未覆盖的边界：URL 长度 2048/2049、语音秒数 0/180/181/1000。
	// 两层长度限制的实际先后关系：sanitizeInboundContent 先按 1800 字总长拦截，
	// 所以从业务入口进来的超长 URL 一定先命中「消息过长」，safeMediaURL 的 2048
	// 上限只有在直接调用它时才可达。两层分别锁定，避免以后调换顺序后无人发现。
	base := "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_image/"
	exact2048 := base + strings.Repeat("a", 2048-len(base))
	if len(exact2048) != 2048 {
		t.Fatalf("构造长度=%d", len(exact2048))
	}
	if !safeMediaURL(exact2048) {
		t.Fatal("恰好 2048 字符应通过 safeMediaURL")
	}
	if safeMediaURL(exact2048 + "a") {
		t.Fatal("2049 字符应被 safeMediaURL 拒绝")
	}
	if _, err := sanitizeInboundContent("[cs:image]\n" + exact2048); err == nil || !strings.Contains(err.Message, "消息过长") {
		t.Fatalf("业务入口超长图片应由总长规则拒绝: %v", err)
	}
	if got, err := sanitizeInboundContent("[cs:image]\n" + base + "a.png"); err != nil || !strings.HasPrefix(got, imagePrefix) {
		t.Fatalf("正常长度图片应通过: %v %q", err, got)
	}
	if _, err := sanitizeInboundContent("[cs:image]\nhttps://127.0.0.1/a.png"); err == nil {
		t.Fatal("IP 直连应被拒")
	}
	if _, err := sanitizeInboundContent("[cs:image]\nhttps://localhost/a.png"); err == nil {
		t.Fatal("localhost 应被拒")
	}
	// 语音秒数上界 180，超界截断而不是报错。
	voice := func(sec string) string {
		return "[cs:voice:" + sec + "]\nhttps://minip.jsxzygb.com/ugb-api/api/ugb/media/file/chat_voice/a.mp3"
	}
	for sec, want := range map[string]string{"0": "[cs:voice:1]", "180": "[cs:voice:180]", "181": "[cs:voice:180]", "1000": ""} {
		got, err := sanitizeInboundContent(voice(sec))
		if want == "" {
			if err == nil {
				t.Fatalf("语音 %s 秒应被拒", sec)
			}
			continue
		}
		if err != nil {
			t.Fatalf("语音 %s 秒意外报错: %v", sec, err)
		}
		if !strings.HasPrefix(got, want) {
			t.Fatalf("语音 %s 秒规整为 %q 期望前缀 %q", sec, got, want)
		}
	}
}
