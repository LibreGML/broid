package im

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type boundChatStore struct {
	chat.Store
	msg        legacy.MessageRecord
	typ, group string
	writes     int
	fault      error
}

func (s *boundChatStore) Transact(ctx context.Context, fn func(chat.Store) error) error { return fn(s) }
func (s *boundChatStore) FindMessage(ctx context.Context, id int64) (*legacy.MessageRecord, error) {
	if s.fault != nil {
		return nil, s.fault
	}
	if id != s.msg.ID {
		return nil, nil
	}
	m := s.msg
	return &m, nil
}
func (s *boundChatStore) FindMessageForUpdate(ctx context.Context, id int64) (*legacy.MessageRecord, error) {
	return s.FindMessage(ctx, id)
}
func (s *boundChatStore) ConversationMembership(ctx context.Context, conv, user int64) (bool, int64, string, error) {
	return conv == 1 && (user == 10 || user == 20), 20, s.typ, s.fault
}
func (s *boundChatStore) ConversationGroupID(context.Context, int64) (string, error) {
	return s.group, nil
}
func (s *boundChatStore) MarkMessageDelivered(ctx context.Context, id, conv, actor int64, client, external string, at time.Time) error {
	s.writes++
	s.msg.DeliveryStatus = "SENT"
	if external != "" {
		s.msg.ExternalMessageID = &external
	}
	return nil
}
func (s *boundChatStore) LockOutboundConversation(context.Context, int64) error { return s.fault }
func (s *boundChatStore) FindOutboundMessage(ctx context.Context, conv, actor int64, client string) (*legacy.MessageRecord, error) {
	if conv != s.msg.ConversationID || actor != s.msg.SenderID || client != s.msg.ClientMessageID {
		return nil, nil
	}
	return s.FindMessage(ctx, s.msg.ID)
}

func TestConfirmedOutboundRetryNeedsNoProviderAndPreservesReceipt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := chatFixture()
	request := chat.OutboundRequest{Type: "TEXT", Text: "hi", ClientMsgID: "client", TargetUserID: "20"}
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	content, err := json.Marshal(map[string]string{"text": "hi", "_ugbOutboundRequestHash": hex.EncodeToString(digest[:])})
	if err != nil {
		t.Fatal(err)
	}
	store.msg.ContentJSON = string(content)
	store.msg.DeliveryStatus = "SENT"
	external := "sdk-already-sent"
	store.msg.ExternalMessageID = &external
	r := gin.New()
	// Nil provider proves this completed replay has no SDK/account/signing dependency.
	RegisterOutbound(r, nil, chat.NewService(store), func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 10, true })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/outbound", strings.NewReader(`{"type":"TEXT","text":"hi","clientMsgId":"client"}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	var body struct {
		Data struct {
			Message      chat.MessageItem `json:"message"`
			EnvelopeJSON string           `json:"envelopeJson"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.Message.ID != "2" || body.Data.Message.DeliveryStatus != "SENT" || body.Data.Message.ExternalMsgID != external || body.Data.EnvelopeJSON != "" {
		t.Fatal("confirmed replay did not preserve receipt without a new envelope")
	}
	if store.writes != 0 {
		t.Fatal("completed replay changed delivery state")
	}
}

func chatFixture() *boundChatStore {
	return &boundChatStore{typ: "DIRECT", msg: legacy.MessageRecord{ID: 2, ConversationID: 1, SenderID: 10, ClientMessageID: "client", ContentJSON: `{"text":"hi"}`, Status: "NORMAL", AuditStatus: "APPROVED", DeliveryStatus: "PENDING"}}
}

func TestDeliveredHTTPBindingAndInvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, path, body string
		actor            int64
		want             int
	}{
		{"legal empty SDK id", "/api/conversations/1/messages/2/delivered", `{"clientMsgId":"client","externalMessageId":""}`, 10, 200},
		{"other member", "/api/conversations/1/messages/2/delivered", `{"clientMsgId":"client"}`, 20, 404},
		{"wrong conversation", "/api/conversations/9/messages/2/delivered", `{"clientMsgId":"client"}`, 10, 404},
		{"missing client", "/api/conversations/1/messages/2/delivered", `{}`, 10, 400},
		{"invalid JSON", "/api/conversations/1/messages/2/delivered", `{`, 10, 400},
		{"wrong field type", "/api/conversations/1/messages/2/delivered", `{"clientMsgId":7}`, 10, 400},
		{"trailing JSON", "/api/conversations/1/messages/2/delivered", `{"clientMsgId":"client"}{}`, 10, 400},
		{"wrong client", "/api/conversations/1/messages/2/delivered", `{"clientMsgId":"other"}`, 10, 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := chatFixture()
			r := gin.New()
			RegisterOutbound(r, nil, chat.NewService(store), func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return tc.actor, true })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
			if w.Code != tc.want {
				t.Fatalf("status %d want %d: %s", w.Code, tc.want, w.Body.String())
			}
			if tc.want != 200 && store.writes != 0 {
				t.Fatal("rejected body changed message")
			}
		})
	}
}

func TestCallbackBindsActualReceiverBeforeAndAfter(t *testing.T) {
	im, e := New(Config{Environment: "test", DataGeneration: "local1", EnvelopeSecret: testSecret})
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name, typ, to, group, target, from string
		valid                              bool
	}{
		{"direct", "DIRECT", "local1_u_20", "", "20", "local1_u_10", true},
		{"wrong direct receiver", "DIRECT", "local1_u_30", "", "20", "local1_u_10", false},
		{"wrong generation", "DIRECT", "old_u_20", "", "20", "local1_u_10", false},
		{"missing receiver", "DIRECT", "", "", "20", "local1_u_10", false},
		{"wrong sender", "DIRECT", "local1_u_20", "", "20", "local1_u_20", false},
		{"group", "GROUP", "", "group1", "group1", "local1_u_10", true},
		{"family retired", "FAMILY", "", "group1", "group1", "local1_u_10", false},
		{"wrong group", "GROUP", "", "group2", "group1", "local1_u_10", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := chatFixture()
			store.typ = tc.typ
			store.group = "group1"
			h := callbackHandler{im: im, chat: chat.NewService(store)}
			env, e := im.SignEnvelope("1", "2", "client", "10", tc.target, store.msg.ContentJSON)
			if e != nil {
				t.Fatal(e)
			}
			raw, _ := json.Marshal(env)
			body := map[string]any{"CloudCustomData": string(raw), "From_Account": tc.from, "To_Account": tc.to, "GroupId": tc.group, "MsgKey": "provider"}
			prefix := "C2C."
			if tc.typ != "DIRECT" {
				prefix = "Group."
			}
			ok, _, _ := h.allowBeforeSend(context.Background(), prefix+"CallbackBeforeSendMsg", body)
			if ok != tc.valid {
				t.Fatal("incorrect BeforeSend verdict")
			}
			e = h.afterSend(context.Background(), prefix+"CallbackAfterSendMsg", body)
			if (e == nil) != tc.valid {
				t.Fatal("incorrect AfterSend verdict")
			}
			if !tc.valid && store.writes != 0 {
				t.Fatal("invalid callback changed message")
			}
		})
	}
	store := chatFixture()
	store.fault = errors.New("database unavailable")
	err := chat.NewService(store).ConfirmClientDelivery(context.Background(), 10, 1, 2, "client", "", time.Now())
	var domain *chat.Error
	if err == nil || errors.As(err, &domain) {
		t.Fatal("database failure hidden as authorization error")
	}
}

func TestDeliveredRejectsIllegalTransitions(t *testing.T) {
	for _, state := range []string{"FAILED", "DELIVERED", "READ", ""} {
		t.Run(state, func(t *testing.T) {
			store := chatFixture()
			store.msg.DeliveryStatus = state
			err := chat.NewService(store).ConfirmClientDelivery(context.Background(), 10, 1, 2, "client", "", time.Now())
			var domain *chat.Error
			if !errors.As(err, &domain) || domain.Status != 409 || store.writes != 0 {
				t.Fatal("illegal transition accepted")
			}
		})
	}
	for _, field := range []string{"status", "audit"} {
		store := chatFixture()
		if field == "status" {
			store.msg.Status = "DELETED"
		} else {
			store.msg.AuditStatus = "REJECTED"
		}
		if chat.NewService(store).ConfirmClientDelivery(context.Background(), 10, 1, 2, "client", "", time.Now()) == nil || store.writes != 0 {
			t.Fatal("deleted or unapproved message changed")
		}
	}
}
func TestDeleteBatchRejectsMalformedIDsBeforeStore(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oversized := make([]string, 201)
	for i := range oversized {
		oversized[i] = "2"
	}
	large, _ := json.Marshal(map[string]any{"messageIds": oversized})
	for _, body := range []string{`{"messageIds":["2","bad"]}`, `{"messageIds":["2","0"]}`, `{"messageIds":[]}`, `{"messageIds":["2"]}{}`, string(large)} {
		r := gin.New()
		RegisterOutbound(r, nil, chat.NewService(chatFixture()), func(c *gin.Context) { c.Next() }, func(*gin.Context) (int64, bool) { return 10, true })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/conversations/1/messages/delete", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("invalid batch accepted: status %d", w.Code)
		}
	}
}
