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
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/mfa.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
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

// mfaPendingPrefix 标记「已生成但尚未用动态码确认」的密钥。
//
// 为什么需要它：setup 一调用就写库，而登录是「有密钥就要动态码」。
// 用户在界面上点了绑定、没扫码就把页面关了，下次登录要码却拿不到码，
// 账号就被自己锁在门外。加前缀后，未确认的密钥不参与任何「已绑定」判断，
// 登录仍走密码；只有 enable 用动态码验过一遍才算真正绑定。
const mfaPendingPrefix = "pending:"

// isMFAConfirmed 判断库里存的密钥是否已确认绑定。
// 空值、只有前缀、裸密钥（历史数据）都按「已确认」处理后者以兼容旧行为。
func isMFAConfirmed(stored *string) bool {
	if stored == nil {
		return false
	}
	v := strings.TrimSpace(*stored)
	if v == "" || v == strings.TrimSuffix(mfaPendingPrefix, ":") {
		return false
	}
	return !strings.HasPrefix(v, mfaPendingPrefix)
}

// storePendingMFASecret 存一个待确认的密钥（带 pending 前缀）。
func storePendingMFASecret(plain, encKey string) string {
	stored := storeMFASecret(plain, encKey)
	if stored == "" {
		return ""
	}
	return mfaPendingPrefix + stored
}

// loadPendingMFASecret 从待确认值里取出明文：先剥前缀再解密。
func loadPendingMFASecret(stored, encKey string) string {
	return loadMFASecret(strings.TrimPrefix(strings.TrimSpace(stored), mfaPendingPrefix), encKey)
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
