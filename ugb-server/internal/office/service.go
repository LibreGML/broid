package office

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文件 ugb-server/internal/office/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/office/service.go
// 搜: 办公 内部 Counter DownloadIP New NormalizeClientIP RecordUniqueIPClick Service Stats TableName ugb_office_counter ugb_office_download_ip
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 表: ugb_office_counter ugb_office_download_ip
const AndroidAPKDownloadKey = "android_apk_download"

// Counter 结构体：Counter（见实现）。
type Counter struct {
	CounterKey string    `gorm:"column:counter_key;primaryKey"`
	Value      int64     `gorm:"column:value"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Counter) TableName() string { return "ugb_office_counter" }

// DownloadIP 结构体：DownloadIP（见实现）。
type DownloadIP struct {
	CounterKey  string    `gorm:"column:counter_key;primaryKey"`
	IP          string    `gorm:"column:ip;primaryKey"`
	FirstSeenAt time.Time `gorm:"column:first_seen_at"`
}

// TableName GORM 表名（≈ @Table）。
func (DownloadIP) TableName() string { return "ugb_office_download_ip" }

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	db *gorm.DB
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Stats 结构体：Stats（见实现）。
type Stats struct {
	Clicks  int64 `json:"clicks"`
	Counted bool  `json:"counted,omitempty"`
}

// NormalizeClientIP：NormalizeClientIP（见实现）。
func NormalizeClientIP(raw string) string {
	ip := strings.TrimSpace(raw)
	if ip == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	ip = strings.Trim(ip, "[]")
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ""
	}
	return parsed.String()
}

// Stats：Stats（见实现）。
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	var row Counter
	err := s.db.WithContext(ctx).Where("counter_key = ?", AndroidAPKDownloadKey).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Stats{Clicks: 0}, nil
	}
	if err != nil {
		return Stats{}, err
	}
	return Stats{Clicks: row.Value}, nil
}

// RecordUniqueIPClick：RecordUniqueIPClick（见实现）。
func (s *Service) RecordUniqueIPClick(ctx context.Context, rawIP string) (Stats, error) {
	ip := NormalizeClientIP(rawIP)
	if ip == "" {
		stats, err := s.Stats(ctx)
		if err != nil {
			return Stats{}, err
		}
		stats.Counted = false
		return stats, nil
	}

	now := time.Now().UTC()
	var out Stats
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&DownloadIP{
			CounterKey:  AndroidAPKDownloadKey,
			IP:          ip,
			FirstSeenAt: now,
		})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			var row Counter
			if err := tx.Where("counter_key = ?", AndroidAPKDownloadKey).Take(&row).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					out = Stats{Clicks: 0, Counted: false}
					return nil
				}
				return err
			}
			out = Stats{Clicks: row.Value, Counted: false}
			return nil
		}

		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "counter_key"}},
			DoUpdates: clause.Assignments(map[string]any{
				"value":      gorm.Expr("`value` + 1"),
				"updated_at": now,
			}),
		}).Create(&Counter{
			CounterKey: AndroidAPKDownloadKey,
			Value:      1,
			UpdatedAt:  now,
		}).Error; err != nil {
			return err
		}

		var row Counter
		if err := tx.Where("counter_key = ?", AndroidAPKDownloadKey).Take(&row).Error; err != nil {
			return err
		}
		out = Stats{Clicks: row.Value, Counted: true}
		return nil
	})
	if err != nil {
		return Stats{}, err
	}
	return out, nil
}
