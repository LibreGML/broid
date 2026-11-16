package im

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// 文件 ugb-server/internal/im/envelope.go — 本文件职责：envelope（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/im/envelope.go
// 搜: IM 腾讯云 回调 账号导入 im rest error TIM destroy_group TENCENT_IM_SDK_APP_ID TENCENT_IM_SECRET_KEY TENCENT_IM_CALLBACK_TOKEN envelope Envelope EnvelopeJSON ParseAndVerifyEnvelope ParseWireUserID SignEnvelope VerifyCallbackSig...
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Envelope 结构体：Envelope（见实现）。
type Envelope struct {
	V               int    `json:"v"`
	Source          string `json:"source"`
	Generation      string `json:"generation"`
	ConversationID  string `json:"conversationId"`
	MessageID       string `json:"messageId"`
	ClientMessageID string `json:"clientMessageId"`
	SenderID        string `json:"senderId"`
	Target          string `json:"target"`
	ContentHash     string `json:"contentHash"`
	IssuedAt        int64  `json:"issuedAt"`
	Sig             string `json:"sig"`
}

// contentHash：内容哈希。
func contentHash(contentJSON string) string {
	sum := sha256.Sum256([]byte(contentJSON))
	return hex.EncodeToString(sum[:])
}

// canonicalEnvelope：canonicalEnvelope（见实现）。
func canonicalEnvelope(p Envelope) string {
	return strings.Join([]string{
		strconv.Itoa(p.V),
		p.Source,
		p.Generation,
		p.ConversationID,
		p.MessageID,
		p.ClientMessageID,
		p.SenderID,
		p.Target,
		p.ContentHash,
		strconv.FormatInt(p.IssuedAt, 10),
	}, "\n")
}

// SignEnvelope：签名Envelope。
func (s *Service) SignEnvelope(
	conversationID, messageID, clientMessageID, senderID, target, contentJSON string,
) (Envelope, error) {
	secret := strings.TrimSpace(s.cfg.EnvelopeSecret)
	if len(secret) < 32 {
		return Envelope{}, errors.New("Tencent IM message envelope secret is missing")
	}
	now := s.now().UTC().Unix()
	payload := Envelope{
		V:               2,
		Source:          "ugb-server",
		Generation:      s.cfg.DataGeneration,
		ConversationID:  conversationID,
		MessageID:       messageID,
		ClientMessageID: clientMessageID,
		SenderID:        senderID,
		Target:          target,
		ContentHash:     contentHash(contentJSON),
		IssuedAt:        now,
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonicalEnvelope(payload)))
	payload.Sig = base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return payload, nil
}

// ParseAndVerifyEnvelope：解析And验签Envelope。
func (s *Service) ParseAndVerifyEnvelope(raw any) (*Envelope, error) {
	var value any = raw
	switch typed := raw.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil, errors.New("empty envelope")
		}
		if err := json.Unmarshal([]byte(typed), &value); err != nil {
			return nil, err
		}
	case []byte:
		if err := json.Unmarshal(typed, &value); err != nil {
			return nil, err
		}
	case map[string]any:
		value = typed
	case nil:
		return nil, errors.New("nil envelope")
	}
	buf, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var env Envelope
	if err := json.Unmarshal(buf, &env); err != nil {
		return nil, err
	}
	if env.V != 2 {
		return nil, errors.New("unsupported envelope version")
	}
	if env.Source != "ugb-server" && env.Source != "yougeban-api" {
		return nil, errors.New("unsupported envelope source")
	}
	if env.Generation != s.cfg.DataGeneration {
		return nil, errors.New("envelope generation mismatch")
	}
	if env.ConversationID == "" || env.MessageID == "" || env.ClientMessageID == "" ||
		env.SenderID == "" || env.Target == "" || len(env.ContentHash) != 64 || env.Sig == "" {
		return nil, errors.New("envelope fields incomplete")
	}
	now := s.now().UTC().Unix()
	if abs64(now-env.IssuedAt) > 300 {
		return nil, errors.New("envelope expired")
	}
	secret := strings.TrimSpace(s.cfg.EnvelopeSecret)
	if len(secret) < 32 {
		return nil, errors.New("envelope secret missing")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonicalEnvelope(env)))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(env.Sig)) {
		return nil, errors.New("envelope signature invalid")
	}
	return &env, nil
}

// WireUserID：Wire用户ID。
func (s *Service) WireUserID(businessUserID int64) string {
	return s.cfg.DataGeneration + "_u_" + strconv.FormatInt(businessUserID, 10)
}

// ParseWireUserID：解析Wire用户ID。
func (s *Service) ParseWireUserID(wire string) (int64, error) {
	prefix := s.cfg.DataGeneration + "_u_"
	if !strings.HasPrefix(wire, prefix) {
		return 0, fmt.Errorf("unexpected im user id %q", wire)
	}
	return strconv.ParseInt(strings.TrimPrefix(wire, prefix), 10, 64)
}

// abs64：abs64（见实现）。
func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// EnvelopeJSON：EnvelopeJSON（见实现）。
func EnvelopeJSON(env Envelope) string {
	b, _ := json.Marshal(env)
	return string(b)
}

// VerifyCallbackSign：验签回调签名。
func VerifyCallbackSign(token string, requestTime int64, signHex string) bool {
	if len(token) < 16 || requestTime <= 0 {
		return false
	}
	now := time.Now().Unix()
	if abs64(now-requestTime) > 60 {
		return false
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s%d", token, requestTime)))
	provided, err := hex.DecodeString(strings.TrimSpace(signHex))
	return err == nil && hmac.Equal(sum[:], provided)
}
