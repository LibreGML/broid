package sticker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// Store persists per-user sticker favorites.
type Store interface {
	List(ctx context.Context, userID int64, limit int) ([]ugb.ChatSticker, error)
	Add(ctx context.Context, userID int64, mediaURL, urlHash string) (ugb.ChatSticker, error)
	Delete(ctx context.Context, userID, stickerID int64) (bool, error)
}

type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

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

func (s gormStore) Delete(ctx context.Context, userID, stickerID int64) (bool, error) {
	res := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", stickerID, userID).
		Delete(&ugb.ChatSticker{})
	return res.RowsAffected > 0, res.Error
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ store Store }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// Item 虚拟道具目录。
type Item struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// List returns the caller's collected stickers, newest first.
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

// Add collects a chat image URL into the caller's sticker pack.
func (s *Service) Add(ctx context.Context, userID int64, rawURL string) (Item, error) {
	mediaURL, err := normalizeStickerURL(rawURL)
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

// Delete removes one sticker from the caller's pack.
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

func normalizeStickerURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址缺失"}
	}
	if strings.HasPrefix(raw, "/api/") {
		return raw, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址不合法"}
	}
	if len(raw) > 512 {
		return "", &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "图片地址过长"}
	}
	return raw, nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
