package trend

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/trend/comment_media.go — 本文件职责：评论媒体（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/trend/comment_media.go
// 搜: 动态 帖子 评论 点赞 CommentMedia /api/ugb/media/file/
// API: /api/ugb/media/file/
// ERR: MEDIA_AUDIT_PENDING MEDIA_AUDIT_BLOCKED VALIDATION_FAILED（经 errComment* 返回）
const commentMediaPrefix = "\x1eugb-comment-v1:"

// CommentMedia 结构体：评论媒体。
type CommentMedia struct {
	Type            string `json:"type"`
	URL             string `json:"url"`
	DurationSeconds int    `json:"durationSeconds,omitempty"`
}

// commentEnvelope 结构体：评论Envelope。
type commentEnvelope struct {
	Text  string       `json:"text"`
	Media CommentMedia `json:"media"`
}

// commentSummary：评论汇总。
func commentSummary(text string, media *CommentMedia) string {
	if text != "" || media == nil {
		return text
	}
	if media.Type == "IMAGE" {
		return "[图片]"
	}
	return "[语音]"
}

// validateCommentMedia：校验评论媒体。
func validateCommentMedia(media *CommentMedia) bool {
	if media == nil {
		return false
	}
	_, valid := upload.ReferencePath(media.URL)
	if !valid {
		return false
	}
	switch media.Type {
	case "IMAGE":
		return media.DurationSeconds == 0
	case "AUDIO":
		return media.DurationSeconds >= 1 && media.DurationSeconds <= 60
	default:
		return false
	}
}

// encodeComment：编码评论。
func (s *Service) encodeComment(ctx context.Context, actor int64, text string, media *CommentMedia) (string, error) {
	if media == nil {
		return text, nil
	}
	if !validateCommentMedia(media) {
		return "", errCommentMedia
	}
	gs, ok := s.store.(gormStore)
	if !ok {
		return "", errCommentMedia
	} // Never bypass ownership validation.
	kind := upload.KindTrend
	if media.Type == "AUDIO" {
		kind = upload.KindTrendVoice
	}
	asset, err := upload.Reference(ctx, gs.db, actor, media.URL, []string{kind}, false)
	switch {
	case errors.Is(err, upload.ErrMediaAuditPending):
		return "", errCommentMediaPending
	case errors.Is(err, upload.ErrMediaAuditBlocked):
		return "", errCommentMediaBlocked
	case errors.Is(err, upload.ErrMediaReference):
		return "", errCommentMedia
	case err != nil:
		return "", err
	}
	if (media.Type == "IMAGE" && !strings.HasPrefix(asset.Mime, "image/")) ||
		(media.Type == "AUDIO" && !strings.HasPrefix(asset.Mime, "audio/")) {
		return "", errCommentMedia
	}
	// Canonical short path also bounds storage independently of deployment host.
	media.URL = "/api/ugb/media/file/" + asset.Path
	data, err := json.Marshal(commentEnvelope{Text: text, Media: *media})
	stored := commentMediaPrefix + string(data)
	if err != nil || len([]rune(stored)) > 500 {
		return "", errCommentMedia
	}
	return stored, nil
}

// decodeComment：解码评论。
func decodeComment(stored string) (string, *CommentMedia) {
	if !strings.HasPrefix(stored, commentMediaPrefix) {
		return stored, nil
	}
	var body commentEnvelope
	if json.Unmarshal([]byte(strings.TrimPrefix(stored, commentMediaPrefix)), &body) != nil || !validateCommentMedia(&body.Media) {
		return stored, nil
	}
	return body.Text, &body.Media
}
