// Package home serves the UGB home page operational config (banner slots).
// Banners are admin-side rows in ugb_home_banner; clients resolve image_key
// to bundled assets so no external media host is involved.
package home

import (
	"context"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// Store is the persistence seam; Transact hands out the same interface bound
// to a transaction.
type Store interface {
	EnabledBanners(ctx context.Context, slot string) ([]ugb.HomeBanner, error)
	RecordVisit(ctx context.Context, userID, roomID int64) error
	LastVisit(ctx context.Context, userID int64) (*ugb.RoomVisit, error)
	RecentVisits(ctx context.Context, userID int64, limit int) ([]ugb.RoomVisit, error)
	RoomByID(ctx context.Context, roomID int64) (*legacy.PartyRoom, error)
	Transact(ctx context.Context, fn func(store Store) error) error
}

type gormStore struct{ db *gorm.DB }

// New builds the home store.
func New(db *gorm.DB) Store { return gormStore{db: db} }

func (s gormStore) Transact(ctx context.Context, fn func(store Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

func (s gormStore) RecordVisit(ctx context.Context, userID, roomID int64) error {
	if err := s.db.WithContext(ctx).Exec(
		"INSERT INTO ugb_room_visit (user_id, room_id, visited_at) VALUES (?, ?, NOW(3)) ON DUPLICATE KEY UPDATE visited_at = NOW(3)",
		userID, roomID,
	).Error; err != nil {
		return err
	}
	var keep []int64
	if err := s.db.WithContext(ctx).
		Raw("SELECT room_id FROM ugb_room_visit WHERE user_id = ? ORDER BY visited_at DESC LIMIT 50", userID).
		Scan(&keep).Error; err != nil {
		return err
	}
	if len(keep) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).
		Where("user_id = ? AND room_id NOT IN ?", userID, keep).
		Delete(&ugb.RoomVisit{}).Error
}

func (s gormStore) LastVisit(ctx context.Context, userID int64) (*ugb.RoomVisit, error) {
	var row ugb.RoomVisit
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("visited_at DESC").Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s gormStore) RecentVisits(ctx context.Context, userID int64, limit int) ([]ugb.RoomVisit, error) {
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	var rows []ugb.RoomVisit
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("visited_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (s gormStore) RoomByID(ctx context.Context, roomID int64) (*legacy.PartyRoom, error) {
	var row legacy.PartyRoom
	err := s.db.WithContext(ctx).Where("id = ?", roomID).Take(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s gormStore) EnabledBanners(ctx context.Context, slot string) ([]ugb.HomeBanner, error) {
	var rows []ugb.HomeBanner
	err := s.db.WithContext(ctx).
		Where("slot = ? AND status = ?", slot, 1).
		Order("sort_order ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

// BannerItem is the wire form of one banner. IDs stay decimal strings.
type BannerItem struct {
	ID          string `json:"id"`
	Slot        string `json:"slot"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	ImageKey    string `json:"imageKey"`
	Action      string `json:"action"`
	ActionValue string `json:"actionValue"`
}

// Service carries the home business logic.
type Service struct{ store Store }

// NewService wires the home service.
func NewService(store Store) *Service { return &Service{store: store} }

// Banners lists enabled banners for one slot. Unknown slots return empty.
func (s *Service) Banners(ctx context.Context, slot string) ([]BannerItem, error) {
	rows, err := s.store.EnabledBanners(ctx, slot)
	if err != nil {
		return nil, err
	}
	items := make([]BannerItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, BannerItem{
			ID:          formatID(row.ID),
			Slot:        row.Slot,
			Title:       row.Title,
			Subtitle:    row.Subtitle,
			ImageKey:    row.ImageKey,
			Action:      row.Action,
			ActionValue: row.ActionValue,
		})
	}
	return items, nil
}

// RoomVisitItem is a visited-room summary for home shortcuts.
type RoomVisitItem struct {
	RoomID   string `json:"roomId"`
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
	Category string `json:"category"`
	Open     bool   `json:"open"`
}

// LastRoom returns the caller's most recent room visit if it is still open.
func (s *Service) LastRoom(ctx context.Context, userID int64) (*RoomVisitItem, error) {
	visit, err := s.store.LastVisit(ctx, userID)
	if err != nil {
		return nil, err
	}
	if visit == nil {
		return nil, nil
	}
	item, err := s.toVisitItem(ctx, visit.RoomID)
	if err != nil || item == nil || !item.Open {
		return nil, err
	}
	return item, nil
}

// RecentRooms returns the caller's recent rooms (open or closed), newest first.
func (s *Service) RecentRooms(ctx context.Context, userID int64, limit int) ([]RoomVisitItem, error) {
	visits, err := s.store.RecentVisits(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	items := make([]RoomVisitItem, 0, len(visits))
	for _, v := range visits {
		item, err := s.toVisitItem(ctx, v.RoomID)
		if err != nil {
			return nil, err
		}
		if item == nil {
			continue
		}
		items = append(items, *item)
	}
	return items, nil
}

func (s *Service) toVisitItem(ctx context.Context, roomID int64) (*RoomVisitItem, error) {
	room, err := s.store.RoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, nil
	}
	return &RoomVisitItem{
		RoomID:   strconv.FormatInt(room.ID, 10),
		Title:    room.Title,
		CoverURL: derefStr(room.CoverURL),
		Category: room.Category,
		Open:     room.Status == "OPEN",
	}, nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// RecordVisit upserts the caller's last-entered room.
func (s *Service) RecordVisit(ctx context.Context, userID, roomID int64) error {
	return s.store.RecordVisit(ctx, userID, roomID)
}

type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register mounts the /api/ugb/home routes behind the shared auth middleware.
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/home")
	group.Use(authMiddleware)
	group.GET("/banners", h.banners)
	group.GET("/room-visit", h.lastRoom)
	group.GET("/room-visits", h.recentRooms)
	group.POST("/room-visit", h.recordVisit)
}

func (h handler) banners(c *gin.Context) {
	if _, ok := h.currentUser(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	slot := c.Query("slot")
	if slot == "" {
		slot = "home_hot"
	}
	items, err := h.service.Banners(c.Request.Context(), slot)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

func (h handler) recordVisit(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body struct {
		RoomID string `json:"roomId"`
	}
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "roomId 不合法")
		return
	}
	roomID, err := strconv.ParseInt(body.RoomID, 10, 64)
	if err != nil || roomID <= 0 {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "roomId 不合法")
		return
	}
	if err := h.service.RecordVisit(c.Request.Context(), userID, roomID); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"recorded": true})
}

func (h handler) lastRoom(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	item, err := h.service.LastRoom(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"room": item})
}

func (h handler) recentRooms(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	items, err := h.service.RecentRooms(c.Request.Context(), userID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

func formatID(value int64) string {
	return strconv.FormatInt(value, 10)
}
