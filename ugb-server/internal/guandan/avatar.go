package guandan

import (
	"net/url"
	"os"
	"strings"

	"github.com/yougeban/ugb-server/internal/upload"
)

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
