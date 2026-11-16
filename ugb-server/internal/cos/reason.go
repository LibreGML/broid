package cos

import "strings"

// 文件 ugb-server/internal/cos/reason.go — 本文件职责：reason（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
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
