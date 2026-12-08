package im

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 本文件补齐 outbound_http.go 里 burnFlash / read / deleteMessage / deleteMessages /
// clearMessages 五个端点的「权限不足 + 非法输入」分支。
//
// 为什么值得单独测：这五个端点都直接改消息状态（销毁闪照、标已读、软删、清空历史），
// 鉴权写漏一处就是越权改他人数据；而现有测试只覆盖了 outbound 与 delivered 两条路径。
// 断言一律落在 HTTP 状态码 + error.code 原文 + 「数据未被修改」上。

// permChatStore 是为权限测试服务的 chat.Store 桩。
// 它显式记录写入次数：任何被拒绝的请求都必须留下 0 次写入。
// 未实现的方法由内嵌的 chat.Store 接口提供（调用会 panic），
// 因此每个用例只会走它真正需要的那几条路径——这本身就是一种「只碰该碰的东西」的断言。
type permChatStore struct {
	chat.Store
	membership bool
	peerID     int64
	convType   string
	msg        *legacy.MessageRecord
	fault      error

	contentWrites int
	readWrites    int
	unreadClears  int
	deleteWrites  int
	clearWrites   int
}

func (s *permChatStore) Transact(ctx context.Context, fn func(chat.Store) error) error { return fn(s) }

func (s *permChatStore) ConversationMembership(context.Context, int64, int64) (bool, int64, string, error) {
	return s.membership, s.peerID, s.convType, s.fault
}

func (s *permChatStore) FindMessage(_ context.Context, id int64) (*legacy.MessageRecord, error) {
	if s.fault != nil {
		return nil, s.fault
	}
	if s.msg == nil || s.msg.ID != id {
		return nil, nil
	}
	copied := *s.msg
	return &copied, nil
}

func (s *permChatStore) FindMessageForUpdate(ctx context.Context, id int64) (*legacy.MessageRecord, error) {
	return s.FindMessage(ctx, id)
}

func (s *permChatStore) ConversationMemberRole(context.Context, int64, int64) (string, error) {
	return "MEMBER", s.fault
}

func (s *permChatStore) ConversationGroupID(context.Context, int64) (string, error) {
	return "", nil
}

func (s *permChatStore) UpdateMessageContentJSON(context.Context, int64, string) error {
	s.contentWrites++
	return nil
}

func (s *permChatStore) MarkMessagesRead(context.Context, int64, int64, int64, time.Time) error {
	s.readWrites++
	return nil
}

func (s *permChatStore) ClearUnread(context.Context, int64, int64) (int64, error) {
	s.unreadClears++
	return 0, nil
}

func (s *permChatStore) UpsertClearedAt(context.Context, int64, int64, time.Time) error {
	s.clearWrites++
	return nil
}

func (s *permChatStore) SoftDeleteMessages(context.Context, int64, []int64) ([]legacy.MessageRecord, error) {
	s.deleteWrites++
	if s.msg == nil {
		return nil, nil
	}
	return []legacy.MessageRecord{*s.msg}, nil
}

// flashMessage 构造一条闪照消息。
func flashMessage(typ, status string) *legacy.MessageRecord {
	return &legacy.MessageRecord{
		ID: 2, ConversationID: 1, SenderID: 10, ClientMessageID: "c",
		Type: typ, ContentJSON: `{"flashStatus":"` + status + `"}`,
		Status: "NORMAL", AuditStatus: "APPROVED", DeliveryStatus: "SENT",
	}
}

// newOutboundRouter 装配被测路由。
func newOutboundRouter(store *permChatStore, actor int64) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterOutbound(r, nil, chat.NewService(store), func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) {
		return actor, actor > 0
	})
	return r
}

// errorCode 从统一错误信封里取出 error.code，并顺带断言 message 非空。
func errorCode(t *testing.T, body []byte) string {
	t.Helper()
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode error envelope: %v (%s)", err, string(body))
	}
	if envelope.Error.Message == "" {
		t.Fatal("error message is empty")
	}
	return envelope.Error.Code
}

// assertNoWrites 断言桩上没有任何写操作。
func assertNoWrites(t *testing.T, store *permChatStore) {
	t.Helper()
	if store.contentWrites != 0 || store.readWrites != 0 || store.unreadClears != 0 ||
		store.deleteWrites != 0 || store.clearWrites != 0 {
		t.Fatalf("rejected request mutated data: %+v", store)
	}
}

// TestOutboundEndpointsRequireAuth 未登录必须 401，且不能触达 store。
func TestOutboundEndpointsRequireAuth(t *testing.T) {
	paths := []struct{ method, path, body string }{
		{http.MethodPost, "/api/conversations/1/messages/outbound", `{"type":"TEXT","text":"hi"}`},
		{http.MethodPost, "/api/conversations/1/messages/2/delivered", `{"clientMsgId":"c"}`},
		{http.MethodPost, "/api/conversations/1/messages/2/flash/burn", `{}`},
		{http.MethodDelete, "/api/conversations/1/messages/2", ""},
		{http.MethodPost, "/api/conversations/1/messages/delete", `{"messageIds":["2"]}`},
		{http.MethodPost, "/api/conversations/1/messages/clear", ""},
		{http.MethodPost, "/api/conversations/1/read", ""},
	}
	for _, tc := range paths {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT", msg: flashMessage("FLASH_IMAGE", "PENDING")}
			r := newOutboundRouter(store, 0) // actor=0 → 未登录
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401: %s", w.Code, w.Body.String())
			}
			if got := errorCode(t, w.Body.Bytes()); got != "AUTH_UNAUTHORIZED" {
				t.Fatalf("error code = %q", got)
			}
			assertNoWrites(t, store)
		})
	}
}

// TestOutboundEndpointsRejectInvalidIDs 非法路径参数必须 400 且不触达 store：
// 0、负数、非数字、溢出、小数都是攻击面。
func TestOutboundEndpointsRejectInvalidIDs(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, body string
	}{
		{"conv-zero", http.MethodPost, "/api/conversations/0/read", ""},
		{"conv-negative", http.MethodPost, "/api/conversations/-1/read", ""},
		{"conv-text", http.MethodPost, "/api/conversations/abc/read", ""},
		{"conv-overflow", http.MethodPost, "/api/conversations/99999999999999999999/read", ""},
		{"conv-float", http.MethodPost, "/api/conversations/1.5/read", ""},
		{"burn-msg-zero", http.MethodPost, "/api/conversations/1/messages/0/flash/burn", "{}"},
		{"burn-msg-text", http.MethodPost, "/api/conversations/1/messages/abc/flash/burn", "{}"},
		{"burn-msg-negative", http.MethodPost, "/api/conversations/1/messages/-2/flash/burn", "{}"},
		{"delete-msg-zero", http.MethodDelete, "/api/conversations/1/messages/0", ""},
		{"delete-msg-text", http.MethodDelete, "/api/conversations/1/messages/x", ""},
		{"delivered-msg-zero", http.MethodPost, "/api/conversations/1/messages/0/delivered", `{"clientMsgId":"c"}`},
		{"outbound-bad-json", http.MethodPost, "/api/conversations/1/messages/outbound", `{broken`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT", msg: flashMessage("FLASH_IMAGE", "PENDING")}
			r := newOutboundRouter(store, 10)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", w.Code, w.Body.String())
			}
			if got := errorCode(t, w.Body.Bytes()); got != "VALIDATION_FAILED" {
				t.Fatalf("error code = %q", got)
			}
			assertNoWrites(t, store)
		})
	}
}

// TestDeleteMessagesBatchLimits 批量删除的边界值：
// 空数组、超过 200 条、含 0/负数/非数字/注入串/溢出都必须 400，且一条都不能删。
func TestDeleteMessagesBatchLimits(t *testing.T) {
	oversized := make([]string, 201)
	for i := range oversized {
		oversized[i] = "2"
	}
	payload := func(ids []string) string {
		raw, _ := json.Marshal(map[string]any{"messageIds": ids})
		return string(raw)
	}
	for _, tc := range []struct {
		name string
		body string
	}{
		{"empty-array", payload(nil)},
		{"missing-field", `{}`},
		{"201-ids", payload(oversized)},
		{"zero-id", payload([]string{"0"})},
		{"negative-id", payload([]string{"-2"})},
		{"non-numeric", payload([]string{"abc"})},
		{"sql-injection", payload([]string{"2 OR 1=1"})},
		{"overflow", payload([]string{"9223372036854775808"})},
		{"trailing-json", `{"messageIds":["2"]}{}`},
		{"null-ids", `{"messageIds":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT", msg: flashMessage("FLASH_IMAGE", "PENDING")}
			r := newOutboundRouter(store, 10)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/delete", strings.NewReader(tc.body)))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", w.Code, w.Body.String())
			}
			assertNoWrites(t, store)
		})
	}
}

// TestBurnFlashPermissionMatrix 闪照销毁的权限矩阵：
// 非成员 404、消息不存在 404、消息属于别的会话 404、已删除 404、非闪照 400、
// 发送方本人 403、已销毁 200（幂等）。越权路径一律不得写内容。
func TestBurnFlashPermissionMatrix(t *testing.T) {
	for _, tc := range []struct {
		name    string
		actor   int64
		store   *permChatStore
		want    int
		wantErr string
	}{
		{
			name: "not-a-member", actor: 30,
			store: &permChatStore{membership: false, peerID: 20, convType: "DIRECT", msg: flashMessage("FLASH_IMAGE", "PENDING")},
			want:  http.StatusNotFound, wantErr: "NOT_FOUND",
		},
		{
			name: "message-missing", actor: 20,
			store: &permChatStore{membership: true, peerID: 10, convType: "DIRECT", msg: nil},
			want:  http.StatusNotFound, wantErr: "NOT_FOUND",
		},
		{
			name: "message-in-other-conversation", actor: 20,
			store: func() *permChatStore {
				msg := flashMessage("FLASH_IMAGE", "PENDING")
				msg.ConversationID = 99
				return &permChatStore{membership: true, peerID: 10, convType: "DIRECT", msg: msg}
			}(),
			want: http.StatusNotFound, wantErr: "NOT_FOUND",
		},
		{
			name: "deleted-message", actor: 20,
			store: func() *permChatStore {
				msg := flashMessage("FLASH_IMAGE", "PENDING")
				msg.Status = "DELETED"
				return &permChatStore{membership: true, peerID: 10, convType: "DIRECT", msg: msg}
			}(),
			want: http.StatusNotFound, wantErr: "NOT_FOUND",
		},
		{
			name: "not-a-flash-message", actor: 20,
			store: &permChatStore{membership: true, peerID: 10, convType: "DIRECT", msg: flashMessage("TEXT", "PENDING")},
			want:  http.StatusBadRequest, wantErr: "VALIDATION_FAILED",
		},
		{
			name: "sender-cannot-burn", actor: 10,
			store: &permChatStore{membership: true, peerID: 20, convType: "DIRECT", msg: flashMessage("FLASH_IMAGE", "PENDING")},
			want:  http.StatusForbidden, wantErr: "FORBIDDEN",
		},
		{
			name: "already-destroyed-is-idempotent", actor: 20,
			store: &permChatStore{membership: true, peerID: 10, convType: "DIRECT", msg: flashMessage("FLASH_IMAGE", "DESTROYED")},
			want:  http.StatusOK,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newOutboundRouter(tc.store, tc.actor)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/2/flash/burn", strings.NewReader("{}")))
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", w.Code, tc.want, w.Body.String())
			}
			if tc.wantErr != "" {
				if got := errorCode(t, w.Body.Bytes()); got != tc.wantErr {
					t.Fatalf("error code = %q, want %q", got, tc.wantErr)
				}
				if tc.store.contentWrites != 0 {
					t.Fatalf("rejected burn wrote message content: %d", tc.store.contentWrites)
				}
			}
		})
	}
}

// TestReadEndpointPermissionAndQuietRead 「标已读」的权限与悄悄看语义：
// 非成员 404 且不清未读；成员成功时必须清自己的未读，
// 而 store 拿不到会员态时按 fail-closed 不写对方已读。
func TestReadEndpointPermissionAndQuietRead(t *testing.T) {
	t.Run("not-a-member", func(t *testing.T) {
		store := &permChatStore{membership: false, peerID: 20, convType: "DIRECT"}
		r := newOutboundRouter(store, 10)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/read", nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404: %s", w.Code, w.Body.String())
		}
		assertNoWrites(t, store)
	})

	t.Run("member-succeeds-with-quiet-read", func(t *testing.T) {
		store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT"}
		r := newOutboundRouter(store, 10)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/read", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", w.Code, w.Body.String())
		}
		var body struct {
			Data struct {
				OK               bool `json:"ok"`
				QuietReadApplied bool `json:"quietReadApplied"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if !body.Data.OK {
			t.Fatal("ok flag missing")
		}
		// 桩不是 gormStore，会员态查不到 → fail-closed 视为「悄悄看」。
		if !body.Data.QuietReadApplied {
			t.Fatal("quietReadApplied = false, want fail-closed true")
		}
		if store.readWrites != 0 {
			t.Fatalf("quiet read still wrote peer read receipts: %d", store.readWrites)
		}
		if store.unreadClears != 1 {
			t.Fatalf("own unread was not cleared: %d", store.unreadClears)
		}
	})
}

// TestDeleteAndClearPermission 删除/清空历史的权限：
// 非成员 404 且不落写；成员成功时各写一次。
func TestDeleteAndClearPermission(t *testing.T) {
	t.Run("delete-not-a-member", func(t *testing.T) {
		store := &permChatStore{membership: false, peerID: 20, convType: "DIRECT"}
		r := newOutboundRouter(store, 10)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/conversations/1/messages/2", nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404: %s", w.Code, w.Body.String())
		}
		assertNoWrites(t, store)
	})

	t.Run("clear-not-a-member", func(t *testing.T) {
		store := &permChatStore{membership: false, peerID: 20, convType: "DIRECT"}
		r := newOutboundRouter(store, 10)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/clear", nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404: %s", w.Code, w.Body.String())
		}
		assertNoWrites(t, store)
	})

	t.Run("clear-member", func(t *testing.T) {
		store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT"}
		r := newOutboundRouter(store, 10)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/clear", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", w.Code, w.Body.String())
		}
		if store.clearWrites != 1 {
			t.Fatalf("clear writes = %d, want 1", store.clearWrites)
		}
	})

	t.Run("delete-member", func(t *testing.T) {
		store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT", msg: flashMessage("TEXT", "PENDING")}
		r := newOutboundRouter(store, 10)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/api/conversations/1/messages/2", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", w.Code, w.Body.String())
		}
		if store.deleteWrites != 1 {
			t.Fatalf("delete writes = %d, want 1", store.deleteWrites)
		}
	})
}

// TestOutboundStoreFailureIsNotReportedAsAuth 内部错误必须 500，不能伪装成 404/403：
// 否则线上会把「库挂了」误判成「用户越权」，排查方向直接跑偏。
func TestOutboundStoreFailureIsNotReportedAsAuth(t *testing.T) {
	store := &permChatStore{membership: true, peerID: 20, convType: "DIRECT", fault: context.DeadlineExceeded}
	r := newOutboundRouter(store, 10)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/clear", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", w.Code, w.Body.String())
	}
	if got := errorCode(t, w.Body.Bytes()); got != "INTERNAL_ERROR" {
		t.Fatalf("error code = %q, want INTERNAL_ERROR", got)
	}
}
