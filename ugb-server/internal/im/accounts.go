package im

import (
	"context"
	"gorm.io/gorm"
)

// 文件 ugb-server/internal/im/accounts.go — 本文件职责：accounts（见实现）（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// AccountValidator：AccountValidator（见实现）。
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
