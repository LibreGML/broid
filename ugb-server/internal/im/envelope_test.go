package im

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// 本文件补齐 envelope.go 的验签分支。
//
// 为什么这是最高优先级：信封是「这条消息确实由 ugb-server 签发」的唯一凭证，
// 回调里的 allowBeforeSend 完全依赖它。任何一个分支放过伪造信封，
// 攻击者就能绕过业务服务直接向 TIM 发消息并触发自动回复/送礼逻辑。
// 现有测试只通过 callback_security_test 间接覆盖了少数路径，
// ParseAndVerifyEnvelope 本身的版本/source/世代/过期/篡改分支几乎没被触碰。

// newEnvelopeService 构造一个可签发的服务，时钟固定在 t0。
func newEnvelopeService(t *testing.T, now int64) *Service {
	t.Helper()
	s := newConfiguredService(t)
	s.cfg.EnvelopeSecret = testSecret
	s.now = func() time.Time { return time.Unix(now, 0) }
	return s
}

// signFixture 签发一个合法信封。
func signFixture(t *testing.T, s *Service) Envelope {
	t.Helper()
	env, err := s.SignEnvelope("1", "2", "client", "10", "20", `{"text":"hi"}`)
	if err != nil {
		t.Fatalf("sign envelope: %v", err)
	}
	return env
}

// TestSignEnvelopeContract 签发结果必须字段齐全且内容哈希正确：
// contentHash 是「消息内容未被篡改」的凭据，算错会让所有回调被判为伪造。
func TestSignEnvelopeContract(t *testing.T) {
	s := newEnvelopeService(t, 1700000000)
	env := signFixture(t, s)

	if env.V != 2 || env.Source != "ugb-server" || env.Generation != "local1" {
		t.Fatalf("unexpected envelope header: %#v", env)
	}
	if env.ConversationID != "1" || env.MessageID != "2" || env.ClientMessageID != "client" ||
		env.SenderID != "10" || env.Target != "20" {
		t.Fatalf("unexpected envelope fields: %#v", env)
	}
	if env.IssuedAt != 1700000000 {
		t.Fatalf("issuedAt = %d", env.IssuedAt)
	}
	sum := sha256.Sum256([]byte(`{"text":"hi"}`))
	if env.ContentHash != hex.EncodeToString(sum[:]) {
		t.Fatalf("contentHash = %q, want sha256 of the content json", env.ContentHash)
	}
	// 签名是 32 字节 HMAC-SHA256 的 RawURL 编码（43 字符，无填充）。
	if len(env.Sig) != 43 || strings.ContainsAny(env.Sig, "+/=") {
		t.Fatalf("sig = %q, want raw-url base64", env.Sig)
	}
	if _, err := base64.RawURLEncoding.DecodeString(env.Sig); err != nil {
		t.Fatalf("sig is not valid raw-url base64: %v", err)
	}
}

// TestSignEnvelopeRequiresSecret 密钥不足 32 字节必须拒绝签发。
// 短密钥会让签名可被离线爆破，属于必须失败的配置错误。
func TestSignEnvelopeRequiresSecret(t *testing.T) {
	for _, secret := range []string{"", "   ", strings.Repeat("a", 31)} {
		s := newConfiguredService(t)
		s.cfg.EnvelopeSecret = secret
		if _, err := s.SignEnvelope("1", "2", "c", "10", "20", "{}"); err == nil {
			t.Fatalf("secret %q accepted", secret)
		}
	}
	// 恰好 32 字节必须通过（边界值）。
	s := newConfiguredService(t)
	s.cfg.EnvelopeSecret = strings.Repeat("a", 32)
	if _, err := s.SignEnvelope("1", "2", "c", "10", "20", "{}"); err != nil {
		t.Fatalf("32-byte secret rejected: %v", err)
	}
}

// TestParseAndVerifyEnvelopeAcceptsAllInputForms 上游回调可能把 CloudCustomData
// 传成 string / []byte / map 三种形态，三种都必须验签成功。
func TestParseAndVerifyEnvelopeAcceptsAllInputForms(t *testing.T) {
	s := newEnvelopeService(t, 1700000000)
	env := signFixture(t, s)
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		input any
	}{
		{"string", string(raw)},
		{"bytes", raw},
		{"map", asMap},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.ParseAndVerifyEnvelope(tc.input)
			if err != nil {
				t.Fatalf("verify: %v", err)
			}
			if got == nil || got.MessageID != "2" || got.Sig != env.Sig {
				t.Fatalf("unexpected parsed envelope: %#v", got)
			}
		})
	}
}

// TestParseAndVerifyEnvelopeRejectsNilAndEmpty 空值边界：
// nil、空串、纯空白、空 JSON 对象都必须被拒绝，且错误文案要可区分。
func TestParseAndVerifyEnvelopeRejectsNilAndEmpty(t *testing.T) {
	s := newEnvelopeService(t, 1700000000)
	for _, tc := range []struct {
		name  string
		input any
		want  string
	}{
		{"nil", nil, "nil envelope"},
		{"empty-string", "", "empty envelope"},
		{"blank-string", "   \n\t", "empty envelope"},
		{"invalid-json", "{not json", ""},
		{"invalid-bytes", []byte("{not json"), ""},
		{"empty-object", "{}", "unsupported envelope version"},
		{"null-json", "null", "unsupported envelope version"},
		{"array-json", "[]", ""}, // 数组无法解成结构体，错误来自 json.Unmarshal

	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.ParseAndVerifyEnvelope(tc.input)
			if err == nil {
				t.Fatalf("invalid envelope accepted: %#v", got)
			}
			if got != nil {
				t.Fatal("rejected envelope returned a value")
			}
			if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

// TestParseAndVerifyEnvelopeRejectsFieldTampering 逐字段篡改：
// 每个参与签名的字段被改动后都必须验签失败。
// 这是「信封不可伪造」的核心断言——漏掉任一字段就等于允许攻击者改收件人/会话/内容。
func TestParseAndVerifyEnvelopeRejectsFieldTampering(t *testing.T) {
	s := newEnvelopeService(t, 1700000000)
	base := signFixture(t, s)

	for _, tc := range []struct {
		name   string
		mutate func(*Envelope)
	}{
		{"version", func(e *Envelope) { e.V = 3 }},
		{"source", func(e *Envelope) { e.Source = "attacker" }},
		{"generation", func(e *Envelope) { e.Generation = "legacy" }},
		{"conversation", func(e *Envelope) { e.ConversationID = "999" }},
		{"message", func(e *Envelope) { e.MessageID = "999" }},
		{"client-message", func(e *Envelope) { e.ClientMessageID = "other" }},
		{"sender", func(e *Envelope) { e.SenderID = "11" }},
		{"target", func(e *Envelope) { e.Target = "21" }},
		{"content-hash", func(e *Envelope) { e.ContentHash = strings.Repeat("0", 64) }},
		{"issued-at", func(e *Envelope) { e.IssuedAt = e.IssuedAt - 1 }},
		{"sig", func(e *Envelope) { e.Sig = strings.Repeat("A", 43) }},
		{"empty-sig", func(e *Envelope) { e.Sig = "" }},
		{"short-hash", func(e *Envelope) { e.ContentHash = "abc" }},
		{"empty-target", func(e *Envelope) { e.Target = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := base
			tc.mutate(&env)
			raw, err := json.Marshal(env)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := s.ParseAndVerifyEnvelope(string(raw)); err == nil {
				t.Fatalf("tampered envelope accepted: %#v", got)
			}
		})
	}
}

// TestParseAndVerifyEnvelopeRejectsStaleAndFuture 时间窗口是 300 秒：
// 过期信封必须拒绝（防重放），未来时间同样拒绝（防预签）。
// 边界值 ±300 通过、±301 拒绝。
func TestParseAndVerifyEnvelopeRejectsStaleAndFuture(t *testing.T) {
	const issued = 1700000000
	for _, tc := range []struct {
		name    string
		now     int64
		wantErr bool
	}{
		{"fresh", issued, false},
		{"exactly-300-late", issued + 300, false},
		{"301-late", issued + 301, true},
		{"exactly-300-early", issued - 300, false},
		{"301-early", issued - 301, true},
		{"one-hour-late", issued + 3600, true},
		{"one-day-early", issued - 86400, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 用签发时刻的时钟签发，再用 now 的时钟验签。
			signer := newEnvelopeService(t, issued)
			env := signFixture(t, signer)
			raw, err := json.Marshal(env)
			if err != nil {
				t.Fatal(err)
			}
			verifier := newEnvelopeService(t, tc.now)
			_, err = verifier.ParseAndVerifyEnvelope(string(raw))
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "expired") {
					t.Fatalf("error = %v, want expired", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestParseAndVerifyEnvelopeRejectsWrongSecretOrGeneration 密钥或世代不同必须拒绝：
// 多环境共库时，世代不匹配是最容易被忽略的越权通道。
func TestParseAndVerifyEnvelopeRejectsWrongSecretOrGeneration(t *testing.T) {
	signer := newEnvelopeService(t, 1700000000)
	env := signFixture(t, signer)
	raw, _ := json.Marshal(env)

	t.Run("different-secret", func(t *testing.T) {
		other := newEnvelopeService(t, 1700000000)
		other.cfg.EnvelopeSecret = strings.Repeat("b", 40)
		if _, err := other.ParseAndVerifyEnvelope(string(raw)); err == nil ||
			!strings.Contains(err.Error(), "signature invalid") {
			t.Fatalf("error = %v, want signature invalid", err)
		}
	})

	t.Run("different-generation", func(t *testing.T) {
		other := newEnvelopeService(t, 1700000000)
		other.cfg.DataGeneration = "local2"
		if _, err := other.ParseAndVerifyEnvelope(string(raw)); err == nil ||
			!strings.Contains(err.Error(), "generation mismatch") {
			t.Fatalf("error = %v, want generation mismatch", err)
		}
	})

	t.Run("verifier-without-secret", func(t *testing.T) {
		other := newEnvelopeService(t, 1700000000)
		other.cfg.EnvelopeSecret = ""
		if _, err := other.ParseAndVerifyEnvelope(string(raw)); err == nil ||
			!strings.Contains(err.Error(), "secret missing") {
			t.Fatalf("error = %v, want secret missing", err)
		}
	})
}

// TestParseAndVerifyEnvelopeAcceptsLegacySource yougeban-api 是历史来源，
// 必须继续接受（客户端灰度期间两种 source 并存）。
func TestParseAndVerifyEnvelopeAcceptsLegacySource(t *testing.T) {
	s := newEnvelopeService(t, 1700000000)
	env := signFixture(t, s)
	env.Source = "yougeban-api"
	// 改字段后必须重新签名，否则验签失败（证明 source 参与签名）。
	resigned, err := s.resignForTest(env)
	if err != nil {
		t.Fatalf("resign: %v", err)
	}
	if _, err := s.ParseAndVerifyEnvelope(resigned); err != nil {
		t.Fatalf("legacy source rejected: %v", err)
	}
}

// resignForTest 按服务密钥重新计算签名（仅测试用，模拟历史签发方）。
func (s *Service) resignForTest(env Envelope) (string, error) {
	secret := strings.TrimSpace(s.cfg.EnvelopeSecret)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonicalEnvelope(env)))
	env.Sig = base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	raw, err := json.Marshal(env)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// TestEnvelopeJSONRoundTrip EnvelopeJSON 必须产出可被 ParseAndVerifyEnvelope 接受的串。
func TestEnvelopeJSONRoundTrip(t *testing.T) {
	s := newEnvelopeService(t, 1700000000)
	env := signFixture(t, s)
	raw := EnvelopeJSON(env)
	if raw == "" || raw[0] != '{' {
		t.Fatalf("EnvelopeJSON = %q", raw)
	}
	got, err := s.ParseAndVerifyEnvelope(raw)
	if err != nil {
		t.Fatalf("round trip: %v", err)
	}
	if got.Sig != env.Sig || got.MessageID != env.MessageID {
		t.Fatalf("round trip mismatch: %#v", got)
	}
	// 空信封也要能序列化（不能 panic），只是验签必然失败。
	if out := EnvelopeJSON(Envelope{}); out == "" {
		t.Fatal("empty envelope produced no json")
	}
}

// TestEnvelopeContentHashBindsContent 内容哈希必须真的绑定内容：
// 换一段内容后哈希必须变化，否则「内容篡改检测」形同虚设。
func TestEnvelopeContentHashBindsContent(t *testing.T) {
	seen := map[string]string{}
	for _, content := range []string{`{}`, `{"text":"a"}`, `{"text":"b"}`, `{"text":"a"}`, `{"text":"a "}`, strings.Repeat("x", 10000)} {
		hash := contentHash(content)
		if len(hash) != 64 {
			t.Fatalf("hash length = %d", len(hash))
		}
		if prev, dup := seen[hash]; dup && prev != content {
			t.Fatalf("hash collision between %q and %q", prev, content)
		}
		seen[hash] = content
	}
}
