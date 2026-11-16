// Package home — 首页聚合。
//
// 【Java对照】HomeFacade。
// 【路由】/api/ugb/home
// 【入口】home.go
// 【表】ugb_home_banner 等
// 【排查】Banner 不展示查 HomeBanner 配置。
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

// 文件 ugb-server/internal/home/home.go — 本文件职责：home（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/home/home.go
// 搜: 首页 Banner BannerItem Banners EnabledBanners LastRoom LastVisit New NewService RecentRooms RecentVisits RecordVisit Register RoomByID /api/ugb/home AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// API: /api/ugb/home
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR VALIDATION_FAILED
// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	EnabledBanners(ctx context.Context, slot string) ([]ugb.HomeBanner, error)
	RecordVisit(ctx context.Context, userID, roomID int64) error
	LastVisit(ctx context.Context, userID int64) (*ugb.RoomVisit, error)
	RecentVisits(ctx context.Context, userID int64, limit int) ([]ugb.RoomVisit, error)
	RoomByID(ctx context.Context, roomID int64) (*legacy.PartyRoom, error)
	Transact(ctx context.Context, fn func(store Store) error) error
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(store Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// RecordVisit：Record访问。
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

// LastVisit：Last访问。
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

// RecentVisits：Recent访问。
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

// RoomByID：房间ByID。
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

// EnabledBanners：EnabledBanners（见实现）。
func (s gormStore) EnabledBanners(ctx context.Context, slot string) ([]ugb.HomeBanner, error) {
	var rows []ugb.HomeBanner
	err := s.db.WithContext(ctx).
		Where("slot = ? AND status = ?", slot, 1).
		Order("sort_order ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

// BannerItem 结构体：Banner道具。
type BannerItem struct {
	ID          string `json:"id"`
	Slot        string `json:"slot"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	ImageKey    string `json:"imageKey"`
	Action      string `json:"action"`
	ActionValue string `json:"actionValue"`
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct{ store Store }

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service { return &Service{store: store} }

// Banners：Banners（见实现）。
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

// RoomVisitItem 结构体：房间访问道具。
type RoomVisitItem struct {
	RoomID   string `json:"roomId"`
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
	Category string `json:"category"`
	Open     bool   `json:"open"`
}

// LastRoom：Last房间。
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

// RecentRooms：RecentRooms（见实现）。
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

// toVisitItem：to访问道具。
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

// derefStr：derefStr（见实现）。
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// RecordVisit：Record访问。
func (s *Service) RecordVisit(ctx context.Context, userID, roomID int64) error {
	return s.store.RecordVisit(ctx, userID, roomID)
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/home。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/home")
	group.Use(authMiddleware)
	group.GET("/banners", h.banners)
	group.GET("/room-visit", h.lastRoom)
	group.GET("/room-visits", h.recentRooms)
	group.POST("/room-visit", h.recordVisit)
}

// banners：banners（见实现）。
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

// recordVisit：record访问。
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

// lastRoom：last房间。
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

// recentRooms：recentRooms（见实现）。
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

// formatID：formatID（见实现）。
func formatID(value int64) string {
	return strconv.FormatInt(value, 10)
}
