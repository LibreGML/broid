package cos

import (
	"crypto/rand"
	"encoding/hex"
)

// RandHex returns n random bytes as hex.
func RandHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
