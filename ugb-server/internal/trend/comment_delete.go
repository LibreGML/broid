package trend

import (
	"context"
	"errors"
	"net/http"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)
// 评论不存在/已删除的共享错误。
var errCommentAbsent = &serviceError{status: http.StatusNotFound, errorCode: "COMMENT_NOT_FOUND", message: "评论不存在或已删除"}
// DeleteComment 删除自己的评论（服务层入口）。
func (s *Service) DeleteComment(ctx context.Context, actor, trendID, commentID int64) error {
	return s.store.DeleteComment(ctx, actor, trendID, commentID)
}
// DeleteComment 删除实现：行锁校验动态与评论归属后软删并递减计数。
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
