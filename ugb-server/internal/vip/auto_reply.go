package vip

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/sensitive"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/vip/auto_reply.go — 本文件职责：auto_reply（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/vip/auto_reply.go
// 搜: 会员 紫钻 到期 MemberActive ActiveTier 权益 IDEMPOTENCY_CONFLICT 会员购买 重复开通 grantVip AutoReplyConfig AutoReplyUpdate EffectiveAutoReplyText LoadAutoReply SaveAutoReply SENSITIVE_WORD VALIDATION_FAILED VIP_REQUIRED
// API: （本文件无直接路由字符串）
// ERR: SENSITIVE_WORD VALIDATION_FAILED VIP_REQUIRED
const (
	AutoReplyScopeStrangers = "STRANGERS"
	AutoReplyScopeAll       = "ALL"
	AutoReplyMaxRunes       = 100
	AutoReplyPrefix         = "［自动回复］"
)

// AutoReplyConfig 结构体：AutoReply配置。
type AutoReplyConfig struct {
	Enabled bool   `json:"enabled"`
	Text    string `json:"text"`
	Scope   string `json:"scope"`
	Active  bool   `json:"active"`
}

// AutoReplyUpdate 结构体：AutoReply更新。
type AutoReplyUpdate struct {
	Enabled *bool   `json:"enabled"`
	Text    *string `json:"text"`
	Scope   *string `json:"scope"`
}

// normalizeAutoReplyScope：normalizeAutoReplyScope（见实现）。
func normalizeAutoReplyScope(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case AutoReplyScopeAll:
		return AutoReplyScopeAll
	default:
		return AutoReplyScopeStrangers
	}
}

// LoadAutoReply：加载AutoReply。
func LoadAutoReply(ctx context.Context, db *gorm.DB, userID int64) (AutoReplyConfig, error) {
	active, err := MemberActive(ctx, db, userID)
	if err != nil {
		return AutoReplyConfig{}, err
	}
	out := AutoReplyConfig{Active: active, Scope: AutoReplyScopeStrangers}
	if db == nil || userID <= 0 {
		return out, nil
	}
	var row ugb.VipAutoReply
	err = db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return out, nil
	}
	if err != nil {
		return AutoReplyConfig{}, err
	}
	out.Text = strings.TrimSpace(row.Text)
	out.Scope = normalizeAutoReplyScope(row.Scope)
	out.Enabled = active && row.Enabled && out.Text != ""
	return out, nil
}

// SaveAutoReply：保存AutoReply。
func SaveAutoReply(ctx context.Context, db *gorm.DB, userID int64, body AutoReplyUpdate) (AutoReplyConfig, error) {
	if db == nil || userID <= 0 {
		return AutoReplyConfig{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "参数不正确"}
	}
	if body.Enabled == nil && body.Text == nil && body.Scope == nil {
		return AutoReplyConfig{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "参数不正确"}
	}
	active, err := MemberActive(ctx, db, userID)
	if err != nil {
		return AutoReplyConfig{}, err
	}

	current, err := LoadAutoReply(ctx, db, userID)
	if err != nil {
		return AutoReplyConfig{}, err
	}
	enabled := current.Enabled
	text := current.Text
	scope := current.Scope
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	if body.Text != nil {
		text = strings.TrimSpace(*body.Text)
	}
	if body.Scope != nil {
		scope = normalizeAutoReplyScope(*body.Scope)
	}
	if utf8.RuneCountInString(text) > AutoReplyMaxRunes {
		return AutoReplyConfig{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "自动回复不超过 100 字"}
	}
	if text != "" && sensitive.ContainsDefault(text) {
		return AutoReplyConfig{}, &Error{Status: 400, Code: "SENSITIVE_WORD", Message: sensitive.TipBlocked}
	}
	if enabled {
		if !active {
			return AutoReplyConfig{}, &Error{Status: 402, Code: "VIP_REQUIRED", Message: "开通会员后可使用离线自动回复"}
		}
		if text == "" {
			return AutoReplyConfig{}, &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "请先填写自动回复内容"}
		}
	}

	now := time.Now().UTC()
	row := ugb.VipAutoReply{
		UserID:    userID,
		Enabled:   enabled,
		Text:      text,
		Scope:     scope,
		UpdatedAt: now,
	}
	err = db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"enabled":    enabled,
			"text":       text,
			"scope":      scope,
			"updated_at": now,
		}),
	}).Create(&row).Error
	if err != nil {
		return AutoReplyConfig{}, err
	}
	return LoadAutoReply(ctx, db, userID)
}

// EffectiveAutoReplyText：EffectiveAutoReplyText（见实现）。
func EffectiveAutoReplyText(cfg AutoReplyConfig) string {
	if !cfg.Active || !cfg.Enabled {
		return ""
	}
	text := strings.TrimSpace(cfg.Text)
	if text == "" {
		return ""
	}
	if strings.HasPrefix(text, AutoReplyPrefix) {
		return text
	}
	return AutoReplyPrefix + "\n" + text
}
