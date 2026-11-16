package cos

import "strings"
// ReasonZH maps Tencent CI labels / suggestion codes to short Chinese reasons.
// ReasonZH 审核标签 → 中文原因文案。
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
// BlockNoticeBody builds inbox copy for a blocked media kind/biz.
// BlockNoticeBody 审核拦截通知的用户文案。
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
