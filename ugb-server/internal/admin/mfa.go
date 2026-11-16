package admin

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// 文件 ugb-server/internal/admin/mfa.go — 本文件职责：mfa（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// generateTOTPSecret：generateTOTPSecret（见实现）。
func generateTOTPSecret(issuer, account string) (secret, otpauthURL string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: account,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", "", err
	}
	return key.Secret(), key.URL(), nil
}

// validateTOTP：校验TOTP。
func validateTOTP(secret, code string) bool {
	secret = strings.TrimSpace(secret)
	code = strings.TrimSpace(code)
	if secret == "" || code == "" {
		return false
	}
	return totp.Validate(code, secret)
}

// storeMFASecret：storeMFASecret（见实现）。
func storeMFASecret(plain, encKey string) string {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return ""
	}
	if encKey == "" {
		// Non-prod fallback: store plaintext (see setup handler warning).
		return plain
	}
	out, err := encryptAESGCM([]byte(encKey), []byte(plain))
	if err != nil {
		return plain
	}
	return "enc:" + base64.StdEncoding.EncodeToString(out)
}

// loadMFASecret：加载MFASecret。
func loadMFASecret(stored, encKey string) string {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return ""
	}
	if strings.HasPrefix(stored, "enc:") && encKey != "" {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, "enc:"))
		if err != nil {
			return ""
		}
		plain, err := decryptAESGCM([]byte(encKey), raw)
		if err != nil {
			return ""
		}
		return string(plain)
	}
	return stored
}

// encryptAESGCM：encryptAESGCM（见实现）。
func encryptAESGCM(key, plaintext []byte) ([]byte, error) {
	k := normalizeAESKey(key)
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// decryptAESGCM：decryptAESGCM（见实现）。
func decryptAESGCM(key, ciphertext []byte) ([]byte, error) {
	k := normalizeAESKey(key)
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	nonce, ct := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}

// normalizeAESKey：normalizeAESKey（见实现）。
func normalizeAESKey(key []byte) []byte {
	if len(key) >= 32 {
		return key[:32]
	}
	out := make([]byte, 32)
	copy(out, key)
	return out
}
