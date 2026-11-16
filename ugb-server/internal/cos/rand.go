package cos

import (
	"crypto/rand"
	"encoding/hex"
)

// 文件 ugb-server/internal/cos/rand.go — 本文件职责：rand（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// RandHex：RandHex（见实现）。
func RandHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
