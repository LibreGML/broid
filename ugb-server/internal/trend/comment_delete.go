package trend

import (
	"context"
	"errors"
	"net/http"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文件 ugb-server/internal/trend/comment_delete.go — 本文件职责：评论删除（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/trend/comment_delete.go
// 搜: 动态 帖子 评论 点赞 DeleteComment COMMENT_NOT_FOUND
// API: （本文件无直接路由字符串）
// ERR: COMMENT_NOT_FOUND
var errCommentAbsent = &serviceError{status: http.StatusNotFound, errorCode: "COMMENT_NOT_FOUND", message: "评论不存在或已删除"}

// DeleteComment：删除评论。
func (s *Service) DeleteComment(ctx context.Context, actor, trendID, commentID int64) error {
	return s.store.DeleteComment(ctx, actor, trendID, commentID)
}

// DeleteComment：删除评论。
func (s gormStore) DeleteComment(ctx context.Context, actor, trendID, commentID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var post ugb.Trend
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND status=?", trendID, "NORMAL").Take(&post).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errCommentAbsent
			}
			return err
		}
		var comment ugb.TrendComment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND trend_id=? AND user_id=?", commentID, trendID, actor).Take(&comment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errCommentAbsent
			}
			return err
		}
		// Repeated deletes by the owner succeed without decrementing twice.
		if comment.Status == "DELETED" {
			return nil
		}
		if comment.Status != "NORMAL" {
			return errCommentAbsent
		}
		if err := tx.Model(&ugb.TrendComment{}).Where("id=?", commentID).Update("status", "DELETED").Error; err != nil {
			return err
		}
		// Keep other people's replies; a deleted root is a tombstone while replies exist.
		return tx.Model(&ugb.Trend{}).Where("id=?", trendID).Update("comments_count", gorm.Expr("GREATEST(comments_count - 1, 0)")).Error
	})
}
