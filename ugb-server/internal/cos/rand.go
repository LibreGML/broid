package cos

import (
	"crypto/rand"
	"encoding/hex"
)

// 文件 ugb-server/internal/cos/rand.go — 本文件职责：rand（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cos/rand.go
// 搜: COS CI 图片审核 回调 ParseReviewImageCallback 桶 地域 不一致 IMAGE_AUDIT_CALLBACK_SECRET COS_IMAGE_AUDIT_CALLBACK_URL RandHex
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// RandHex：RandHex（见实现）。
func RandHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
