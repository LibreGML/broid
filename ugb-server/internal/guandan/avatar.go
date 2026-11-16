package guandan

import (
	"net/url"
	"os"
	"strings"

	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/guandan/avatar.go — 本文件职责：头像（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/guandan/avatar.go
// 搜: 掼蛋 出牌 练习场 机器人 BotAct Practice guandan tick failed live hosting 托管 /api/users/media/platform-avatars/
// API: /api/users/media/platform-avatars/
// ERR: （本文件无直接 response.Error/Failure 码）
// resolveSeatAvatarURL mirrors /me 与语聊房：上传头像覆盖平台预设。
func resolveSeatAvatarURL(platformPath, uploadPath *string) string {
	if uploadPath != nil {
		if p := strings.TrimSpace(*uploadPath); p != "" {
			u := upload.PublicURL(p)
			return safeAvatarURL(u)
		}
	}
	return platformAvatarURL(platformPath)
}

// platformAvatarURL：平台头像URL。
func platformAvatarURL(path *string) string {
	if path == nil {
		return ""
	}
	raw := strings.TrimSpace(*path)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return safeAvatarURL(raw)
	}
	value := "/api/users/media/platform-avatars/" + raw
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
	if base != "" {
		value = base + value
	}
	return safeAvatarURL(value)
}

// safeAvatarURL：safe头像URL。
func safeAvatarURL(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	parsed, err := url.Parse(value)
	if err == nil {
		host := strings.ToLower(parsed.Hostname())
		if host == "wemogu.net" || strings.HasSuffix(host, ".wemogu.net") {
			return ""
		}
	}
	return value
}
