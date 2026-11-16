package notice

import (
	"context"
	"log/slog"
	"strconv"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/notice/publisher.go — 本文件职责：publisher（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/notice/publisher.go
// 搜: 通知 站内信 Event NewPublisher Nickname Notify Publisher TrendIDString Truncate
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// Event 结构体：Event（见实现）。
type Event struct {
	UserID      int64  // receiver
	Category    string
	EventType   string
	Title       string
	Content     string
	ActorUserID int64 // 0 = none
	RefType     string
	RefID       string
	DedupeSec   int // >0: skip if same user+event+actor+ref within window (LIKE)
}

// Publisher 结构体：Publisher（见实现）。
type Publisher struct{ db *gorm.DB }

// NewPublisher 构造器（类似构造方法 / Bean 工厂）。
func NewPublisher(db *gorm.DB) *Publisher { return &Publisher{db: db} }

// Notify：回调/通知。
func (p *Publisher) Notify(ctx context.Context, e Event) {
	if p == nil || p.db == nil || e.UserID <= 0 || e.EventType == "" {
		return
	}
	if e.ActorUserID > 0 && e.ActorUserID == e.UserID {
		return
	}
	if e.Category == "" {
		e.Category = ugb.CategorySocial
	}
	if e.Title == "" {
		e.Title = "系统消息"
	}
	if e.DedupeSec > 0 {
		since := time.Now().Add(-time.Duration(e.DedupeSec) * time.Second)
		q := p.db.WithContext(ctx).Model(&ugb.UserNotice{}).
			Where("user_id = ? AND event_type = ? AND created_at >= ?", e.UserID, e.EventType, since)
		if e.ActorUserID > 0 {
			q = q.Where("actor_user_id = ?", e.ActorUserID)
		}
		if e.RefID != "" {
			q = q.Where("ref_id = ?", e.RefID)
		}
		var n int64
		if err := q.Count(&n).Error; err == nil && n > 0 {
			return
		}
	}
	row := &ugb.UserNotice{
		UserID: e.UserID, Category: e.Category, EventType: e.EventType,
		Title: e.Title, Content: e.Content, CreatedAt: time.Now(),
	}
	if e.ActorUserID > 0 {
		aid := e.ActorUserID
		row.ActorUserID = &aid
	}
	if e.RefType != "" {
		rt := e.RefType
		row.RefType = &rt
	}
	if e.RefID != "" {
		rid := e.RefID
		row.RefID = &rid
	}
	if err := p.db.WithContext(ctx).Create(row).Error; err != nil {
		slog.Warn("user notice insert failed", "event", e.EventType, "user", e.UserID, "error", err)
	}
}

// Nickname returns a display name for actor copy; falls back to 「有人」.
// Nickname：Nickname（见实现）。
func (p *Publisher) Nickname(ctx context.Context, userID int64) string {
	if p == nil || p.db == nil || userID <= 0 {
		return "有人"
	}
	var nick string
	_ = p.db.WithContext(ctx).Raw("SELECT nickname FROM `User` WHERE id = ? LIMIT 1", userID).Scan(&nick).Error
	if nick == "" {
		return "有人"
	}
	return nick
}

// Truncate：Truncate（见实现）。
func Truncate(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "…"
}

// TrendIDString：动态IDString。
func TrendIDString(id int64) string { return strconv.FormatInt(id, 10) }
