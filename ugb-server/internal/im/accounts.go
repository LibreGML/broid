package im

import (
	"context"
	"gorm.io/gorm"
)

// AccountValidator validates the entire batch before any vendor-side import.
type AccountValidator func(context.Context, int64, []int64) (bool, error)

// NewAccountValidator 构造器（类似构造方法 / Bean 工厂）。
func NewAccountValidator(db *gorm.DB) AccountValidator {
	return func(ctx context.Context, actor int64, ids []int64) (bool, error) {
		for _, id := range ids {
			var count int64
			q := db.WithContext(ctx).Table("User AS u").Where("u.id = ? AND u.status = ?", id, "ACTIVE")
			if id != actor {
				q = q.Where("EXISTS (SELECT 1 FROM ConversationMember a JOIN ConversationMember p ON p.conversationId = a.conversationId JOIN Conversation c ON c.id = a.conversationId AND c.status = ? WHERE a.userId = ? AND p.userId = u.id)", "ACTIVE", actor)
			}
			if err := q.Count(&count).Error; err != nil {
				return false, err
			}
			if count != 1 {
				return false, nil
			}
		}
		return true, nil
	}
}
