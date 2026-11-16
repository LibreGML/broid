package cos

import (
	"crypto/rand"
	"encoding/hex"
)
// RandHex returns n random bytes as hex.
// RandHex n 字节随机数的十六进制串（对象键防碰撞）。
func RandHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
