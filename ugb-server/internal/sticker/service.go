package sticker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
)

// 文件 ugb-server/internal/sticker/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/sticker/service.go
// 搜: 表情 收藏 Add Delete Error Item List New NewService Service Store NOT_FOUND VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: NOT_FOUND VALIDATION_FAILED
// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	List(ctx context.Context, userID int64, limit int) ([]ugb.ChatSticker, error)
	Add(ctx context.Context, userID int64, mediaURL, urlHash string) (ugb.ChatSticker, error)
	Delete(ctx context.Context, userID, stickerID int64) (bool, error)
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// List：列出。
func (s gormStore) List(ctx context.Context, userID int64, limit int) ([]ugb.ChatSticker, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var rows []ugb.ChatSticker
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// Add：添加。
func (s gormStore) Add(ctx context.Context, userID int64, mediaURL, urlHash string) (ugb.ChatSticker, error) {
	var existing ugb.ChatSticker
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND url_hash = ?", userID, urlHash).
		Take(&existing).Error
	if err == nil {
		return existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return ugb.ChatSticker{}, err
	}
	row := ugb.ChatSticker{
		UserID:    userID,
		URL:       mediaURL,
		URLHash:   urlHash,
		CreatedAt: time.Now().UTC(),
	}
	if createErr := s.db.WithContext(ctx).Create(&row).Error; createErr != nil {
		// Race: another insert won — return the row that now exists.
		if findErr := s.db.WithContext(ctx).
			Where("user_id = ? AND url_hash = ?", userID, urlHash).
			Take(&existing).Error; findErr == nil {
			return existing, nil
		}
		return ugb.ChatSticker{}, createErr
	}
	return row, nil
}

// Delete：删除。
func (s gormStore) Delete(ctx context.Context, userID, stickerID int64) (bool, error) {
	res := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", stickerID, userID).
		Delete(&ugb.ChatSticker{})
	return res.RowsAffected > 0, res.Error
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store Store
	// db 用于收藏时校验「本站媒体 + 审核通过」；nil 只出现在单测里。
	db *gorm.DB
	// builtinDir 平台预置表情目录；空值时用 assets/stickers。
	builtinDir string
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
// db 用于收藏时校验「本站媒体 + 审核通过」；nil 只出现在单测里。
func NewService(store Store, db *gorm.DB) *Service { return &Service{store: store, db: db} }

// Item 虚拟道具目录。
type Item struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// List：列出。
func (s *Service) List(ctx context.Context, userID int64) ([]Item, error) {
	rows, err := s.store.List(ctx, userID, 100)
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(rows))
	for _, row := range rows {
		out = append(out, Item{
			ID:        strconv.FormatInt(row.ID, 10),
			URL:       row.URL,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return out, nil
}

// Add：添加。
func (s *Service) Add(ctx context.Context, userID int64, rawURL string) (Item, error) {
	mediaURL, err := normalizeStickerURL(ctx, s.db, userID, rawURL)
	if err != nil {
		return Item{}, err
	}
	hash := sha256Hex(mediaURL)
	row, err := s.store.Add(ctx, userID, mediaURL, hash)
	if err != nil {
		return Item{}, err
	}
	return Item{
		ID:        strconv.FormatInt(row.ID, 10),
		URL:       row.URL,
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
	}, nil
}

// Delete：删除。
func (s *Service) Delete(ctx context.Context, userID, stickerID int64) error {
	ok, err := s.store.Delete(ctx, userID, stickerID)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "表情不存在"}
	}
	return nil
}

// normalizeStickerURL：收藏表情只接受本站媒体，并且必须审核通过。
// 之前只校验 http(s) 格式，任意外部地址（含内网探测）都能存成表情，
// 也没有归属校验，别人的图片也能被收藏。
func normalizeStickerURL(ctx context.Context, db *gorm.DB, userID int64, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址缺失"}
	}
	if len(raw) > 512 {
		return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址过长"}
	}
	if _, ok := upload.ReferencePath(raw); !ok {
		return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "表情只能收藏本站图片，外部地址不可用"}
	}
	// db 为 nil 只出现在单测里：生产必须校验归属与审核状态。
	if db == nil {
		return raw, nil
	}
	if _, err := upload.Reference(ctx, db, userID, raw, []string{upload.KindChatImage}, false); err != nil {
		switch {
		case errors.Is(err, upload.ErrMediaAuditPending):
			return "", &Error{Status: http.StatusBadRequest, Code: "MEDIA_AUDIT_PENDING", Message: "图片仍在审核中，请稍后再收藏"}
		case errors.Is(err, upload.ErrMediaAuditBlocked):
			return "", &Error{Status: http.StatusBadRequest, Code: "MEDIA_AUDIT_BLOCKED", Message: "图片未通过审核，不能收藏"}
		default:
			return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址不可用，请重新上传"}
		}
	}
	return raw, nil
}

// sha256Hex：sha256Hex（见实现）。
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
