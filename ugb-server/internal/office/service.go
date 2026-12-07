package office

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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

// ContactInput 官网联系表单入参（来自公开页面，服务端必须自己再校验一遍）。
type ContactInput struct {
	Name     string
	Email    string
	Subject  string
	Message  string
	ClientIP string
}

// ContactResult 提交结果：Duplicate=true 表示 10 分钟窗口内同一份内容已经落过表。
type ContactResult struct {
	ID        uint64 `json:"id"`
	Duplicate bool   `json:"duplicate"`
}

// Contact 表实体：官网联系表单提交（ugb_office_contact）。
//
// 为什么落表而不是只发信：邮件发出去就查不到，运营要能在库里核对提交时间、来源 IP，
// 并在误报时定位「谁在什么时候提交了什么」。
type Contact struct {
	ID          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name        string    `gorm:"column:name"`
	Email       string    `gorm:"column:email"`
	Subject     string    `gorm:"column:subject"`
	Message     string    `gorm:"column:message"`
	ClientIP    string    `gorm:"column:client_ip"`
	Fingerprint string    `gorm:"column:fingerprint"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

// TableName GORM 表名（≈ @Table）。
func (Contact) TableName() string { return "ugb_office_contact" }

// contactDedupeWindow 重复提交去重窗口：表单重试/连点只落一行。
const contactDedupeWindow = 10 * time.Minute

// ErrInvalidContact 表单内容不合法；Handler 转成 400，日志里带具体字段。
var ErrInvalidContact = errors.New("联系表单内容不合法")

// ContactFingerprint 计算去重指纹：窗口按 10 分钟取整，同一窗口内同一份内容指纹相同。
// 用窗口而不是永久指纹，是因为同一句话在不同时间确实可能是两次真实提交。
func ContactFingerprint(in ContactInput, at time.Time) string {
	bucket := strconv.FormatInt(at.Unix()/int64(contactDedupeWindow/time.Second), 10)
	h := sha256.New()
	for _, part := range []string{bucket, in.ClientIP, strings.ToLower(strings.TrimSpace(in.Email)), in.Subject, in.Message} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// normalizeContactInput 校验并规整表单：长度按字符计（中文按 1 个字），和 MySQL VARCHAR 语义一致。
func normalizeContactInput(in ContactInput) (ContactInput, error) {
	out := ContactInput{
		Name:     strings.TrimSpace(in.Name),
		Email:    strings.ToLower(strings.TrimSpace(in.Email)),
		Subject:  strings.TrimSpace(in.Subject),
		Message:  strings.TrimSpace(in.Message),
		ClientIP: NormalizeClientIP(in.ClientIP),
	}
	if out.Name == "" || utf8.RuneCountInString(out.Name) > 64 {
		return ContactInput{}, fmt.Errorf("%w: 称呼需为 1-64 个字", ErrInvalidContact)
	}
	if addr, err := mail.ParseAddress(out.Email); err != nil || addr.Address != out.Email || len(out.Email) > 190 {
		return ContactInput{}, fmt.Errorf("%w: 邮箱格式不正确", ErrInvalidContact)
	}
	if utf8.RuneCountInString(out.Subject) > 190 {
		return ContactInput{}, fmt.Errorf("%w: 主题不能超过 190 个字", ErrInvalidContact)
	}
	if out.Message == "" || utf8.RuneCountInString(out.Message) > 2000 {
		return ContactInput{}, fmt.Errorf("%w: 留言需为 1-2000 个字", ErrInvalidContact)
	}
	return out, nil
}

// SubmitContact 落表一条官网联系表单。
//
// 去重分两层：先按指纹查窗口内是否已有同一份内容（正常重试直接返回原 ID，
// 不浪费自增也不写日志）；并发重试时两个请求可能同时查不到，第二层靠
// fingerprint 唯一索引兜底——插入报 Duplicate entry 就转成「重复提交」。
// 不用 ON CONFLICT DO NOTHING 判断：MySQL 的 INSERT IGNORE 在这里
// RowsAffected 不可靠，会把重复误判成新写入。
func (s *Service) SubmitContact(ctx context.Context, in ContactInput) (ContactResult, error) {
	norm, err := normalizeContactInput(in)
	if err != nil {
		return ContactResult{}, err
	}
	now := time.Now().UTC()
	row := Contact{
		Name:        norm.Name,
		Email:       norm.Email,
		Subject:     norm.Subject,
		Message:     norm.Message,
		ClientIP:    norm.ClientIP,
		Fingerprint: ContactFingerprint(norm, now),
		CreatedAt:   now,
	}
	var existing Contact
	err = s.db.WithContext(ctx).Where("fingerprint = ?", row.Fingerprint).Take(&existing).Error
	if err == nil {
		return ContactResult{ID: existing.ID, Duplicate: true}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return ContactResult{}, err
	}
	res := s.db.WithContext(ctx).Create(&row)
	if res.Error != nil {
		// 并发下的唯一索引冲突：按重复提交处理，不把 1062 暴露成 500。
		if !strings.Contains(res.Error.Error(), "Duplicate entry") {
			return ContactResult{}, res.Error
		}
		if err := s.db.WithContext(ctx).Where("fingerprint = ?", row.Fingerprint).Take(&existing).Error; err != nil {
			return ContactResult{}, err
		}
		return ContactResult{ID: existing.ID, Duplicate: true}, nil
	}
	return ContactResult{ID: row.ID}, nil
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
