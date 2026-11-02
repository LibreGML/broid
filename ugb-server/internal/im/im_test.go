package im

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

const testSecret = "test-only-secret-key-32-bytes-long!!"

func TestCreateTencentUserSigNestVector(t *testing.T) {
	// Produced locally by the unmodified Nest createTencentUserSig function.
	// DEFLATE streams can differ by implementation, so compare their decoded
	// canonical JSON documents rather than requiring identical compressed bytes.
	const nestVector = "eJyrVgrxCdYrSy1SslIy0jNQ0gHzM1NS80oy0zLBwjn5yYk5hvGl8SZGUOnilOzEgoLMFCUrQxMDCDCEyKRWFGQWpSpZmRkYQARKMnNTlawMzaHKoKLFmelKVkol4b6RVcGGgeVVJvqJybnZPr5mUWXl2cWlFsn*SUnOFs4mBiGFwZYWHoYGtkq1AISEMbs_"
	sig, err := createTencentUserSig(1400000001, testSecret, "local1_u_42", 600, 1700000000)
	if err != nil {
		t.Fatal(err)
	}
	got := decodeDocument(t, sig)
	fromNest := decodeDocument(t, nestVector)
	if got != fromNest {
		t.Fatalf("Nest vector mismatch: %#v != %#v", got, fromNest)
	}
	assertDocument(t, sig, userSigDocument{
		Version: "2.0", Identifier: "local1_u_42", SDKAppID: 1400000001,
		Expire: 600, Time: 1700000000, Signature: "tWMYzS1Qwz4/acmkLM6Zvwksu8cObbC8C40TqS98H10=",
	})
}

func TestServiceCredentialContract(t *testing.T) {
	s, err := New(Config{Environment: "test", SDKAppID: 1400000001, SecretKey: testSecret, UserSigTTL: 10 * time.Minute, DataGeneration: "local1"})
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Unix(1700000000, 0) }
	got, err := s.GenUserSig(42)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Configured || got.Provider != "tencent" || got.SDKAppID != "1400000001" || got.UserID != "local1_u_42" || got.ExpiresAt != "2023-11-14T22:23:20.000Z" || got.UserSig == "" {
		t.Fatalf("unexpected credential: %#v", got)
	}
}

func TestProductionCanStartUnconfigured(t *testing.T) {
	service, err := New(Config{Environment: "production"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.GenUserSig(42); err == nil {
		t.Fatal("expected issuance to remain disabled")
	}
}

func assertDocument(t *testing.T, sig string, want userSigDocument) {
	t.Helper()
	got := decodeDocument(t, sig)
	if got != want {
		t.Fatalf("document mismatch: %#v != %#v", got, want)
	}
}

func decodeDocument(t *testing.T, sig string) userSigDocument {
	t.Helper()
	raw := strings.NewReplacer("*", "+", "-", "/", "_", "=").Replace(sig)
	compressed, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = reader.Close()
	var got userSigDocument
	if err = json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	return got
}
