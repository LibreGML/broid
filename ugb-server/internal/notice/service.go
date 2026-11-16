// Package notice owns UGB system notices (官方公告) reads. Publishing stays
// SQL/admin-side until a management surface exists.
package notice

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

var errInvalidPage = &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "分页参数不合法"}

// Store is the persistence seam; Transact hands out the same interface bound
// to a transaction.
type Store interface {
	ListPublished(ctx context.Context, page, limit int, noticeType string) ([]ugb.Notice, int64, error)
	ListUserNotices(ctx context.Context, userID int64, page, limit int) ([]ugb.UserNotice, int64, error)
	UnreadUserNoticeCount(ctx context.Context, userID int64) (int64, error)
	MarkAllUserNoticesRead(ctx context.Context, userID int64) error
	InsertUserNotice(ctx context.Context, row *ugb.UserNotice) error
	SystemFeed(ctx context.Context, userID int64, page, limit int) ([]feedRow, int64, error)
	Transact(ctx context.Context, fn func(store Store) error) error
}

type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

func (s gormStore) Transact(ctx context.Context, fn func(store Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

func (s gormStore) ListPublished(ctx context.Context, page, limit int, noticeType string) ([]ugb.Notice, int64, error) {
	var (
		rows  []ugb.Notice
		total int64
	)
	query := s.db.WithContext(ctx).Model(&ugb.Notice{}).Where("status = ?", 1)
	if noticeType != "" {
		query = query.Where("notice_type = ?", noticeType)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error
	return rows, total, err
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store     Store
	publisher *Publisher
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// SetPublisher attaches the personal-inbox writer (optional until wired).
func (s *Service) SetPublisher(p *Publisher) { s.publisher = p }

// Publisher returns the fan-out helper for other domains.
func (s *Service) Publisher() *Publisher { return s.publisher }

// NoticeItem is one published notice for the client list. Identifiers stay
// decimal strings; times serialize RFC3339 like the rest of the API.
type NoticeItem struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	NoticeType string     `json:"noticeType"`
	PublishAt  *time.Time `json:"publishAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// NoticeList is one page of published notices.
type NoticeList struct {
	Items []NoticeItem `json:"items"`
	Total int64        `json:"total"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
}

// List returns published notices, newest first. noticeType filters by
// ugb_notice.notice_type when non-empty (SYSTEM / OFFICIAL / SAFE …).
func (s *Service) List(ctx context.Context, page, limit int, noticeType string) (NoticeList, error) {
	if page < 1 {
		return NoticeList{}, errInvalidPage
	}
	if limit < 1 || limit > 50 {
		return NoticeList{}, errInvalidPage
	}
	rows, total, err := s.store.ListPublished(ctx, page, limit, noticeType)
	if err != nil {
		return NoticeList{}, err
	}
	items := make([]NoticeItem, 0, len(rows))
	for _, row := range rows {
		publishAt := row.PublishAt
		items = append(items, NoticeItem{
			ID:         strconv.FormatInt(row.ID, 10),
			Title:      row.Title,
			Content:    row.Content,
			NoticeType: row.NoticeType,
			PublishAt:  publishAt,
			CreatedAt:  row.CreatedAt,
		})
	}
	return NoticeList{Items: items, Total: total, Page: page, Limit: limit}, nil
}

// SystemFeed merges broadcast SYSTEM notices with the caller's personal inbox.
func (s *Service) SystemFeed(ctx context.Context, userID int64, page, limit int) (FeedList, error) {
	if page < 1 || limit < 1 || limit > 50 {
		return FeedList{}, errInvalidPage
	}
	rows, total, err := s.store.SystemFeed(ctx, userID, page, limit)
	if err != nil {
		return FeedList{}, err
	}
	return FeedList{Items: toFeedItems(rows), Total: total, Page: page, Limit: limit}, nil
}

// UnreadCount returns personal inbox unread rows.
func (s *Service) UnreadCount(ctx context.Context, userID int64) (UnreadCount, error) {
	n, err := s.store.UnreadUserNoticeCount(ctx, userID)
	if err != nil {
		return UnreadCount{}, err
	}
	return UnreadCount{Count: n}, nil
}

// ReadAll marks all personal notices read for the caller.
func (s *Service) ReadAll(ctx context.Context, userID int64) error {
	return s.store.MarkAllUserNoticesRead(ctx, userID)
}
