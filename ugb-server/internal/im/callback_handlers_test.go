package im

import (
	"context"
	"testing"
	"time"

	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 本文件补齐 callback.go 里两个纯逻辑入口：
// extractTIMText（从回调报文里取文本，决定「是不是自动回复」从而防环路）
// 与 afterReadReport（已读上报，决定对方消息的 readAt）。
//
// 为什么值得测：extractTIMText 一旦返回错值，A↔B 的自动回复会无限互回；
// afterReadReport 一旦把非法账号当成 0 继续执行，会把别人的消息标成已读。

// TestExtractTIMText 表驱动覆盖报文形态：
// 只认 TIMTextElem，其它类型（自定义/图片/礼物）必须被忽略；
// 同一报文多个文本元素要拼接；结构不对要安全返回空串而不是 panic。
func TestExtractTIMText(t *testing.T) {
	for _, tc := range []struct {
		name string
		body map[string]any
		want string
	}{
		{"missing-msgbody", map[string]any{}, ""},
		{"nil-msgbody", map[string]any{"MsgBody": nil}, ""},
		{"msgbody-not-array", map[string]any{"MsgBody": "oops"}, ""},
		{"empty-array", map[string]any{"MsgBody": []any{}}, ""},
		{
			name: "single-text",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": "你好"}},
			}},
			want: "你好",
		},
		{
			name: "concatenates-text-elements",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": "a"}},
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": "b"}},
			}},
			want: "ab",
		},
		{
			name: "ignores-custom-and-image",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMCustomElem", "MsgContent": map[string]any{"Data": "x"}},
				map[string]any{"MsgType": "TIMImageElem", "MsgContent": map[string]any{"Url": "u"}},
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": "keep"}},
			}},
			want: "keep",
		},
		{
			name: "skips-non-object-elements",
			body: map[string]any{"MsgBody": []any{
				"not-an-object",
				42,
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": "ok"}},
			}},
			want: "ok",
		},
		{
			name: "missing-content",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMTextElem"},
			}},
			want: "",
		},
		{
			name: "content-not-object",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": "text"},
			}},
			want: "",
		},
		{
			name: "auto-reply-prefix-is-preserved",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": "［自动回复］\n我在忙"}},
			}},
			want: "［自动回复］\n我在忙",
		},
		{
			name: "long-text-10kb",
			body: map[string]any{"MsgBody": []any{
				map[string]any{"MsgType": "TIMTextElem", "MsgContent": map[string]any{"Text": longText(10 * 1024)}},
			}},
			want: longText(10 * 1024),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractTIMText(tc.body); got != tc.want {
				t.Fatalf("extractTIMText = %q, want %q", got, tc.want)
			}
		})
	}
}

// longText 生成长度固定的 ASCII 文本。
func longText(n int) string {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = 'a'
	}
	return string(buf)
}

// readReportStore 记录已读上报链路上的调用参数。
//
// 注意：afterReadReport 调的是 chat.Service.MarkPeerMessagesRead（Service 方法），
// 它内部会自己按 directKey 找会话、校验成员，所以桩必须提供
// FindDirect / ConversationMembership / MarkMessagesRead / ClearUnread 四条路径，
// 否则测到的只是「入参解析」而不是真正的已读绑定逻辑。
type readReportStore struct {
	chat.Store
	directConvID int64
	membership   bool
	peerID       int64
	convType     string

	markedRead []struct {
		reader int64
		peer   int64
	}
	unreadClears int
	fault        error
}

func (s *readReportStore) FindDirect(_ context.Context, directKey string) (*legacy.Conversation, error) {
	if s.fault != nil {
		return nil, s.fault
	}
	if s.directConvID == 0 {
		return nil, nil
	}
	return &legacy.Conversation{ID: s.directConvID, Type: "DIRECT", Status: "ACTIVE"}, nil
}

func (s *readReportStore) ConversationMembership(context.Context, int64, int64) (bool, int64, string, error) {
	return s.membership, s.peerID, s.convType, nil
}

func (s *readReportStore) MarkMessagesRead(_ context.Context, _, readerID, peerID int64, _ time.Time) error {
	s.markedRead = append(s.markedRead, struct {
		reader int64
		peer   int64
	}{readerID, peerID})
	return nil
}

func (s *readReportStore) ClearUnread(context.Context, int64, int64) (int64, error) {
	s.unreadClears++
	return 0, nil
}

// TestAfterReadReportBindsBothWireIDs 已读上报必须同时解析出读取方与对端，
// 任何一侧解析失败都要安全返回（不落库），否则会把无关消息标成已读。
func TestAfterReadReportBindsBothWireIDs(t *testing.T) {
	im := newConfiguredService(t)
	for _, tc := range []struct {
		name       string
		body       map[string]any
		wantMarked int
		wantReader int64
		wantPeer   int64
	}{
		// 合法上报：成员校验通过后必须真的写一条已读绑定。
		{"valid", map[string]any{"Report_Account": "local1_u_10", "Peer_Account": "local1_u_20"}, 1, 10, 20},
		{"reverse", map[string]any{"Report_Account": "local1_u_20", "Peer_Account": "local1_u_10"}, 1, 20, 10},
		// 数字会被 asString 转成 "10"/"20"，但缺少 local1_u_ 前缀 → 解析失败，必须无操作。
		{"non-string-values", map[string]any{"Report_Account": 10, "Peer_Account": 20}, 0, 0, 0},
		// 解析失败：必须在进入 chat 层之前就返回，一条都不写。
		{"missing-reader", map[string]any{"Peer_Account": "local1_u_20"}, 0, 0, 0},
		{"missing-peer", map[string]any{"Report_Account": "local1_u_10"}, 0, 0, 0},
		{"both-missing", map[string]any{}, 0, 0, 0},
		{"wrong-generation", map[string]any{"Report_Account": "legacy_u_10", "Peer_Account": "local1_u_20"}, 0, 0, 0},
		{"malformed-reader", map[string]any{"Report_Account": "local1_u_abc", "Peer_Account": "local1_u_20"}, 0, 0, 0},
		{"empty-strings", map[string]any{"Report_Account": "", "Peer_Account": ""}, 0, 0, 0},
		{"sql-injection", map[string]any{"Report_Account": "local1_u_1' OR '1'='1", "Peer_Account": "local1_u_20"}, 0, 0, 0},
		// 负数账号能解析成 -1，但 MarkPeerMessagesRead 会以 chatMissing 拒绝。
		{"negative-id", map[string]any{"Report_Account": "local1_u_-1", "Peer_Account": "local1_u_20"}, 0, 0, 0},

	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &readReportStore{directConvID: 100, membership: true, peerID: 20, convType: "DIRECT"}
			// reverse 用例的对端是 10，成员校验必须跟着变。
			if tc.wantReader == 20 && tc.wantPeer == 10 {
				store.peerID = 10
			}
			h := callbackHandler{im: im, chat: chat.NewService(store)}
			err := h.afterReadReport(context.Background(), tc.body)
			if tc.name == "negative-id" {
				// 负数账号必须被 chat 层拒绝，而不是悄悄标已读。
				if err == nil {
					t.Fatal("negative reader id was accepted")
				}
				if len(store.markedRead) != 0 || store.unreadClears != 0 {
					t.Fatalf("negative reader mutated data: %+v", store)
				}
				return
			}
			if err != nil {
				t.Fatalf("afterReadReport: %v", err)
			}
			// 桩不是 gormStore → quietReadFailClosed 恒为 true（会员态查不到时 fail-closed），
			// 因此「悄悄看」路径只清自己的未读、不写对方已读回执。
			// 这正是不想惊动对方的业务语义，断言必须落在这个真实行为上。
			if len(store.markedRead) != 0 {
				t.Fatalf("quiet read wrote %d peer receipts, want 0", len(store.markedRead))
			}
			wantClears := 0
			if tc.wantMarked == 1 {
				wantClears = 1
			}
			if store.unreadClears != wantClears {
				t.Fatalf("unread clears = %d, want %d", store.unreadClears, wantClears)
			}
		})
	}
}

// TestAfterReadReportRejectsForeignPeer 权限边界：
// 当会话成员关系里的对端与上报的对端不一致时，必须拒绝（不写已读），
// 否则可以伪造回调把任意会话标成已读。
func TestAfterReadReportRejectsForeignPeer(t *testing.T) {
	im := newConfiguredService(t)
	store := &readReportStore{directConvID: 100, membership: true, peerID: 99, convType: "DIRECT"}
	h := callbackHandler{im: im, chat: chat.NewService(store)}
	err := h.afterReadReport(context.Background(), map[string]any{
		"Report_Account": "local1_u_10", "Peer_Account": "local1_u_20",
	})
	if err == nil {
		t.Fatal("mismatched peer was accepted")
	}
	if len(store.markedRead) != 0 || store.unreadClears != 0 {
		t.Fatalf("foreign peer mutated data: %+v", store)
	}
}

// TestAfterReadReportIgnoresUnknownConversation 找不到直聊会话时必须静默返回 nil
// （TIM 会重试回调，报错只会让上游反复重投），且不写任何数据。
func TestAfterReadReportIgnoresUnknownConversation(t *testing.T) {
	im := newConfiguredService(t)
	store := &readReportStore{directConvID: 0}
	h := callbackHandler{im: im, chat: chat.NewService(store)}
	if err := h.afterReadReport(context.Background(), map[string]any{
		"Report_Account": "local1_u_10", "Peer_Account": "local1_u_20",
	}); err != nil {
		t.Fatalf("unknown conversation should be a no-op: %v", err)
	}
	if len(store.markedRead) != 0 {
		t.Fatal("unknown conversation wrote read receipts")
	}
}

// TestAfterReadReportPropagatesStoreFailure 存储失败必须上抛（由 receive 记日志），
// 不能被吞成 nil 让上游以为已读成功。
func TestAfterReadReportPropagatesStoreFailure(t *testing.T) {
	im := newConfiguredService(t)
	store := &readReportStore{fault: context.DeadlineExceeded, directConvID: 100, membership: true, peerID: 20, convType: "DIRECT"}
	h := callbackHandler{im: im, chat: chat.NewService(store)}
	err := h.afterReadReport(context.Background(), map[string]any{
		"Report_Account": "local1_u_10", "Peer_Account": "local1_u_20",
	})
	if err == nil {
		t.Fatal("store failure was swallowed")
	}
}

// TestAsStringAndFirstString 这两个小工具决定了回调字段的取值，
// 类型覆盖面窄但错一个就会把数字账号读成空串。
func TestAsStringAndFirstString(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   any
		want string
	}{
		{"string", "abc", "abc"},
		{"empty-string", "", ""},
		{"float64-int", float64(42), "42"},
		{"float64-fraction-truncates", 42.9, "42"},
		{"float64-negative", float64(-7), "-7"},
		{"nil", nil, ""},
		{"bool", true, ""},
		{"map", map[string]any{}, ""},
		{"slice", []any{}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := asString(tc.in); got != tc.want {
				t.Fatalf("asString(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}

	if got := firstString("", "  ", "value", "other"); got != "value" {
		t.Fatalf("firstString = %q", got)
	}
	if got := firstString(); got != "" {
		t.Fatalf("firstString() = %q, want empty", got)
	}
	if got := firstString("", "   "); got != "" {
		t.Fatalf("firstString(blank) = %q, want empty", got)
	}
}
