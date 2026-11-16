package cos

import "strings"

// 文件 ugb-server/internal/cos/reason.go — 本文件职责：reason（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/cos/reason.go
// 搜: COS CI 图片审核 回调 ParseReviewImageCallback 桶 地域 不一致 IMAGE_AUDIT_CALLBACK_SECRET COS_IMAGE_AUDIT_CALLBACK_URL BlockNoticeBody ReasonZH
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// ReasonZH：ReasonZH（见实现）。
func ReasonZH(label string) string {
	s := strings.TrimSpace(strings.ToLower(label))
	switch {
	case s == "" || s == "normal":
		return "内容"
	case strings.Contains(s, "porn") || strings.Contains(s, "sexy") || label == "色情":
		return "色情"
	case strings.Contains(s, "ads") || strings.Contains(s, "ad") || label == "广告":
		return "广告"
	case strings.Contains(s, "terror") || label == "暴恐":
		return "暴恐"
	case strings.Contains(s, "politic") || label == "敏感时政":
		return "敏感时政"
	case strings.Contains(s, "illegal") || strings.Contains(s, "abuse"):
		return "违法违规"
	default:
		if label != "" && !strings.Contains(s, "_") && len([]rune(label)) <= 8 {
			return label
		}
		return "内容"
	}
}

// BlockNoticeBody：拉黑通知Body。
func BlockNoticeBody(biz, label string) string {
	reason := ReasonZH(label)
	switch strings.TrimSpace(biz) {
	case "avatar":
		return "审核失败，头像不合规（" + reason + "）"
	case "photo":
		return "审核失败，相册照片不合规（" + reason + "）"
	case "background":
		return "审核失败，主页背景不合规（" + reason + "）"
	case "trend", "POST", "post":
		return "审核失败，动态图片不合规（" + reason + "）"
	case "chat_image":
		return "审核失败，聊天图片不合规（" + reason + "）"
	default:
		return "审核失败，图片不合规（" + reason + "）"
	}
}
