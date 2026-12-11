// Package vip owns membership plans, dual-pool U币 purchase, and privilege gates.
package vip

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/vip/vip.go — 本文件职责：会员（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/vip/vip.go
// 搜: 会员 紫钻 到期 MemberActive ActiveTier 权益 IDEMPOTENCY_CONFLICT 会员购买 重复开通 grantVip EnsureWallet Error Find FindPlan FulfillCashPaid HasPrivilege IsActive ListVisitors New NewService Plan Plans /api/ugb/vip /api/users/media/p...
// API: /api/ugb/vip /api/users/media/platform-avatars/
// ERR: ALREADY_PURPLE DOWNGRADE_FORBIDDEN GIFT_SPENT IDEMPOTENCY_CONFLICT INTERNAL_ERROR ORDER_NOT_FOUND ORDER_NOT_PAID PLAN_NOT_FOUND REFUND_NOT_LATEST REFUND_WINDOW UNAUTHORIZED VALIDATION_FAILED VIP_CASH_ONLY
var (
	presetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	managedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

const (
	tierNone   = "NONE"
	tierBlue   = "BLUE"
	tierRed    = "RED"
	tierGold   = "GOLD"
	tierPurple = "PURPLE"

	sourcePaid  = "PAID"
	sourceTrial = "TRIAL"
	sourceOps   = "OPS"

	refundWindow = 7 * 24 * time.Hour
)

// Plan 结构体：Plan（见实现）。
type Plan struct {
	ID           string `json:"id"`
	Tier         string `json:"tier"`
	Name         string `json:"name"`
	Subtitle     string `json:"subtitle,omitempty"`
	Days         int    `json:"days"` // 0 = permanent (purple)
	PriceFen     int    `json:"priceFen"`
	PriceYuan    int    `json:"priceYuan"`
	PriceDiamond int64  `json:"priceDiamond"` // legacy: giftU mirror for old H5
	PriceU       int64  `json:"priceU"`       // legacy alias of giftU (not checkout currency)
	GiftU        int64  `json:"giftU"`
	Tag          string `json:"tag,omitempty"`
	Recommend    bool   `json:"recommend"`
	WillGift     bool   `json:"willGift"`
	GiftHint     string `json:"giftHint,omitempty"`
}

// Privilege 结构体：Privilege（见实现）。
type Privilege struct {
	Code     string `json:"code"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	Desc     string `json:"desc,omitempty"`
	Group    string `json:"group,omitempty"`
	MinTier  string `json:"minTier"`
	Unlocked bool   `json:"unlocked"`
}

// Status 结构体：状态。
type Status struct {
	Active           bool        `json:"active"`
	Tier             string      `json:"tier"`
	TierLabel        string      `json:"tierLabel"`
	ExpireAt         *string     `json:"expireAt,omitempty"`
	DaysLeft         int         `json:"daysLeft"`
	Permanent        bool        `json:"permanent"`
	Source           string      `json:"source,omitempty"`
	GiftClaimedTiers []string    `json:"giftClaimedTiers"`
	Privileges       []Privilege `json:"privileges"`
}

// PlansResult 结构体：PlansResult（见实现）。
type PlansResult struct {
	Plans []Plan `json:"plans"`
	// Legacy fields kept so old H5 does not NPE before update.
	Vip  []Plan `json:"vip"`
	Svip []Plan `json:"svip"`
}

// PurchaseRequest 结构体：PurchaseRequest（见实现）。
type PurchaseRequest struct {
	RequestID string `json:"requestId,omitempty"`
	PlanID    string `json:"planId"`
}

// PurchaseResult 结构体：PurchaseResult（见实现）。
type PurchaseResult struct {
	Status         Status `json:"status"`
	BalanceDiamond int64  `json:"balanceDiamond"`
	BalanceU       int64  `json:"balanceU"`
	BalanceWelfare int64  `json:"balanceWelfare"`
	BalancePaid    int64  `json:"balancePaid"`
	WelfareDebit   int64  `json:"welfareDebit"`
	PaidDebit      int64  `json:"paidDebit"`
	PlanID         string `json:"planId"`
	DaysAdded      int    `json:"daysAdded"`
	GiftGranted    bool   `json:"giftGranted"`
	GiftAmount     int64  `json:"giftAmount"`
	Action         string `json:"action"` // open|renew|upgrade|switch
}

// RefundRequest 结构体：退款Request。
type RefundRequest struct {
	RequestID      string `json:"requestId"`
	OrderRequestID string `json:"orderRequestId"`
}

// VisitorItem 结构体：Visitor道具。
type VisitorItem struct {
	UserID        string  `json:"userId"`
	Nickname      string  `json:"nickname"`
	AvatarURL     *string `json:"avatarUrl"`
	VisitCount    int     `json:"visitCount"`
	LastVisitedAt string  `json:"lastVisitedAt"`
}

// VisitorList 结构体：Visitor列出。
type VisitorList struct {
	Items      []VisitorItem `json:"items"`
	HiddenMore int           `json:"hiddenMore"`
	FullAccess bool          `json:"fullAccess"`
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// isDupKey：isDupKey（见实现）。
func isDupKey(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Duplicate") || strings.Contains(msg, "1062")
}

// defaultPlans 是内置价：只给单测与迁移种子，运行路径禁用（#73）。
// 运行路径一律走 PlanCatalog 读库，读不到就回 503；
// 回落内置价会让 APP 继续展示旧价、支付继续按旧价下单。
// 管理端改价后 APP 立刻看到新价，不需要发版。
func defaultPlans() []Plan {
	return []Plan{
		{ID: "blue_7", Tier: tierBlue, Name: "蓝钻", Subtitle: "7天会员", Days: 7, PriceFen: 5800, PriceYuan: 58, PriceDiamond: 580, PriceU: 580, GiftU: 580, Tag: "尝鲜", Recommend: true},
		{ID: "red_30", Tier: tierRed, Name: "红钻", Subtitle: "30天会员", Days: 30, PriceFen: 9800, PriceYuan: 98, PriceDiamond: 980, PriceU: 980, GiftU: 980},
		{ID: "gold_365", Tier: tierGold, Name: "金钻", Subtitle: "365天会员", Days: 365, PriceFen: 29800, PriceYuan: 298, PriceDiamond: 2980, PriceU: 2980, GiftU: 2980},
		{ID: "purple_life", Tier: tierPurple, Name: "紫钻", Subtitle: "终身会员", Days: 0, PriceFen: 69800, PriceYuan: 698, PriceDiamond: 6980, PriceU: 6980, GiftU: 6980, Tag: "永久"},
	}
}

// defaultPlan 在库不可用时按 id 取内置兜底套餐（仅降级路径）。
func defaultPlan(id string) (Plan, bool) {
	for _, p := range defaultPlans() {
		if p.ID == id {
			return p, true
		}
	}
	return Plan{}, false
}

// FindPlanForCheckout 是支付链路（下单/回调履约）取套餐的唯一入口：读库中在售行。
// 保留在包级是为了让 pay 服务与回调履约共用同一份配置读取逻辑。
// FindPlanForCheckout：读取在售套餐。
func (s *Service) FindPlanForCheckout(ctx context.Context, planID string) (Plan, bool, error) {
	return FindPlanForCheckout(ctx, s.db, planID)
}

// tierRank：tierRank（见实现）。
func tierRank(t string) int {
	switch strings.ToUpper(t) {
	case tierPurple, "SVIP":
		return 4
	case tierGold:
		return 3
	case tierRed, "VIP":
		return 2
	case tierBlue:
		return 1
	default:
		return 0
	}
}

// tierLabel：tierLabel（见实现）。
func tierLabel(t string) string {
	switch strings.ToUpper(t) {
	case tierBlue:
		return "蓝钻"
	case tierRed, "VIP":
		return "红钻"
	case tierGold, "SVIP":
		return "金钻"
	case tierPurple:
		return "紫钻"
	default:
		return "未开通"
	}
}

// normalizeTier：normalizeTier（见实现）。
func normalizeTier(t string) string {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case "VIP":
		return tierRed
	case "SVIP":
		return tierGold
	case tierBlue, tierRed, tierGold, tierPurple:
		return strings.ToUpper(t)
	default:
		return tierNone
	}
}

// privilegeCatalog：privilege目录。
func privilegeCatalog(active bool, tier string) []Privilege {
	// Keep in sync with real product gates (privacy / chat / trend / profile).
	all := []Privilege{
		{Code: "badge", Label: "尊贵标识", Icon: "♛", Group: "身份形象", Desc: "资料与昵称旁点亮钻级皇冠，彰显会员身份", MinTier: tierBlue},
		{Code: "view_visitors", Label: "谁看过我", Icon: "👤", Group: "身份形象", Desc: "查看全部访客记录（非会员仅可见少量）", MinTier: tierBlue},
		{Code: "vip_templates", Label: "会员文案模板", Icon: "✍", Group: "身份形象", Desc: "发布动态时可使用会员专属文案模板", MinTier: tierBlue},
		{Code: "anonymous_visit", Label: "匿名访问", Icon: "🕵", Group: "隐私安全", Desc: "浏览他人主页不留下访客痕迹、不通知对方", MinTier: tierBlue},
		{Code: "online_hide", Label: "在线隐身", Icon: "👻", Group: "隐私安全", Desc: "人在 App 前台时，对外仍显示为离线", MinTier: tierBlue},
		{Code: "whisper_peek", Label: "悄悄看消息", Icon: "👁", Group: "隐私安全", Desc: "阅读私聊不触发对方已读回执", MinTier: tierBlue},
		{Code: "block_share", Label: "禁止对方分享聊天", Icon: "🛡", Group: "隐私安全", Desc: "禁止对方转发聊天内容，并加强防截屏保护", MinTier: tierBlue},
		{Code: "hide_popularity", Label: "隐藏人气等级", Icon: "🌡", Group: "隐私安全", Desc: "他人主页上看不到你的人气等级", MinTier: tierBlue},
		{Code: "allow_view_fans", Label: "关注粉丝可见控制", Icon: "🔒", Group: "隐私安全", Desc: "自主决定他人是否可查看你的关注与粉丝列表", MinTier: tierBlue},
		{Code: "flash_photo", Label: "发送闪照", Icon: "📷", Group: "聊天互动", Desc: "发送阅后即焚闪照，看完即焚", MinTier: tierBlue},
		{Code: "video_call", Label: "视频通话", Icon: "📹", Group: "聊天互动", Desc: "发起视频通话（双方任一开通会员即可）", MinTier: tierBlue},
		{Code: "chat_bg", Label: "设置当前聊天背景", Icon: "🖼", Group: "聊天互动", Desc: "为指定会话自定义聊天背景图", MinTier: tierBlue},
		{Code: "auto_reply", Label: "离线自动回复", Icon: "💬", Group: "聊天互动", Desc: "不在前台时，陌生人来信可自动回复你设定的内容", MinTier: tierBlue},
		{Code: "trend_unlimited", Label: "无限动态", Icon: "✨", Group: "内容成长", Desc: "动态发布不受免费额度限制", MinTier: tierBlue},
		{Code: "trend_boost", Label: "动态优先显示", Icon: "⬆", Group: "内容成长", Desc: "公域广场中会员动态获得智能优先曝光", MinTier: tierBlue},
	}
	cur := 0
	if active {
		cur = tierRank(tier)
	}
	for i := range all {
		all[i].Unlocked = cur >= tierRank(all[i].MinTier)
	}
	return all
}

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	Find(ctx context.Context, userID int64) (*ugb.VipMembership, error)
	Upsert(ctx context.Context, row *ugb.VipMembership) error
	EnsureWallet(ctx context.Context, userID int64) error
	ListVisitors(ctx context.Context, hostID int64, limit int) ([]VisitorItem, error)
	Transact(ctx context.Context, fn func(Store) error) error
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// Find：Find（见实现）。
func (s gormStore) Find(ctx context.Context, userID int64) (*ugb.VipMembership, error) {
	var row ugb.VipMembership
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Upsert：Upsert（见实现）。
func (s gormStore) Upsert(ctx context.Context, row *ugb.VipMembership) error {
	now := time.Now().UTC()
	row.UpdatedAt = now
	if row.CreatedAt.IsZero() {
		row.CreatedAt = now
	}
	if row.Source == "" {
		row.Source = sourcePaid
	}
	return s.db.WithContext(ctx).Save(row).Error
}

// EnsureWallet：确保钱包。
func (s gormStore) EnsureWallet(ctx context.Context, userID int64) error {
	return ugb.EnsureWallet(ctx, s.db, userID)
}

// ListVisitors：列出Visitors。
func (s gormStore) ListVisitors(ctx context.Context, hostID int64, limit int) ([]VisitorItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	// row 结构体：row（见实现）。
	type row struct {
		UserID        int64     `gorm:"column:visitor_id"`
		Nickname      string    `gorm:"column:nickname"`
		AvatarPath    *string   `gorm:"column:avatarPath"`
		UploadPath    *string   `gorm:"column:uploadPath"`
		VisitCount    int       `gorm:"column:visit_count"`
		LastVisitedAt time.Time `gorm:"column:last_visited_at"`
	}
	var rows []row
	err := s.db.WithContext(ctx).Raw(`
		SELECT v.visitor_id, COALESCE(u.nickname, '') AS nickname,
		       avatar.path AS avatarPath, media.path AS uploadPath,
		       v.visit_count, v.last_visited_at
		FROM ugb_profile_visit v
		JOIN User u ON u.id = v.visitor_id
		LEFT JOIN PlatformAvatar avatar ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
		WHERE v.host_id = ?
		ORDER BY v.last_visited_at DESC
		LIMIT ?`, hostID, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]VisitorItem, 0, len(rows))
	for _, r := range rows {
		var av *string
		resolved := ""
		if path := strings.TrimSpace(derefStr(r.UploadPath)); path != "" {
			resolved = upload.PublicURL(path)
		} else if r.AvatarPath != nil {
			resolved = resolveAvatarURL(*r.AvatarPath)
		}
		if resolved != "" {
			av = &resolved
		}
		out = append(out, VisitorItem{
			UserID:        strconv.FormatInt(r.UserID, 10),
			Nickname:      r.Nickname,
			AvatarURL:     av,
			VisitCount:    r.VisitCount,
			LastVisitedAt: r.LastVisitedAt.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

// derefStr：derefStr（见实现）。
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// resolveAvatarURL：resolve头像URL。
func resolveAvatarURL(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "/api/") {
		return path
	}
	if presetFilename.MatchString(path) {
		value := "/api/users/media/platform-avatars/" + path
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			value = base + value
		}
		return value
	}
	if managedFilename.MatchString(path) || strings.Contains(path, "/") {
		return upload.PublicURL(path)
	}
	return path
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store           Store
	db              *gorm.DB
	now             func() time.Time
	notices         *notice.Publisher
	presenceChanged func(context.Context, int64)
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store) *Service {
	s := &Service{store: store, now: func() time.Time { return time.Now().UTC() }}
	if gs, ok := store.(gormStore); ok {
		s.db = gs.db
	}
	return s
}

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

func (s *Service) SetPresenceChanged(fn func(context.Context, int64)) { s.presenceChanged = fn }

// PresenceChanged must be called after committing a membership or privacy change.
func (s *Service) PresenceChanged(ctx context.Context, userID int64) {
	if s.presenceChanged != nil {
		s.presenceChanged(ctx, userID)
	}
}

// claimedTiers：claimedTiers（见实现）。
func (s *Service) claimedTiers(ctx context.Context, userID int64) ([]string, map[string]bool, error) {
	out := []string{}
	set := map[string]bool{}
	if s.db == nil {
		return out, set, nil
	}
	var rows []ugb.VipTierGiftClaim
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	for _, r := range rows {
		t := normalizeTier(r.Tier)
		out = append(out, t)
		set[t] = true
	}
	return out, set, nil
}

// Plans：Plans（见实现）。
func (s *Service) Plans(ctx context.Context, userID int64) (PlansResult, error) {
	_, claimed, err := s.claimedTiers(ctx, userID)
	if err != nil {
		return PlansResult{}, err
	}
	row, err := s.store.Find(ctx, userID)
	if err != nil {
		return PlansResult{}, err
	}
	st := s.toStatus(row, nil)
	plans, pErr := PlanCatalog(ctx, s.db)
	if pErr != nil {
		// 读库失败不再回落写死的旧价（#73）：
		// 运营已改过的价格可能和旧价差很多，展示旧价会让用户按一个
		// 根本买不到的价格下单。这里直接把错误交给上层，
		// 由 handler 回「稍后重试」，绝不再展示写死的价格。
		slog.Error("vip plan catalog read failed", "error", pErr, "userId", userID)
		return PlansResult{}, pErr
	}
	for i := range plans {
		p := &plans[i]
		if claimed[p.Tier] {
			p.WillGift = false
			p.GiftHint = "本档赠币已领过 · 本次不再赠送"
		} else {
			p.WillGift = true
			if st.Active && tierRank(p.Tier) > tierRank(st.Tier) {
				p.GiftHint = fmt.Sprintf("升级再送 %d 充值 U币", p.GiftU)
			} else if !st.Active && st.Tier != tierNone && st.Tier != "" && normalizeTier(st.Tier) != p.Tier {
				p.GiftHint = fmt.Sprintf("换挡再送 %d 充值 U币", p.GiftU)
			} else {
				p.GiftHint = fmt.Sprintf("开通送 %d 充值 U币", p.GiftU)
			}
		}
		if st.Active && st.Permanent {
			p.GiftHint = "终身权益已生效"
			p.WillGift = false
		} else if st.Active && tierRank(p.Tier) < tierRank(st.Tier) {
			p.GiftHint = "更高钻级生效中，权益已覆盖"
			p.WillGift = false
		}
	}
	return PlansResult{Plans: plans, Vip: plans, Svip: []Plan{}}, nil
}

// Status：状态。
func (s *Service) Status(ctx context.Context, userID int64) (Status, error) {
	row, err := s.store.Find(ctx, userID)
	if err != nil {
		return Status{}, err
	}
	claimed, _, err := s.claimedTiers(ctx, userID)
	if err != nil {
		return Status{}, err
	}
	st := s.toStatus(row, claimed)
	slog.Info("vip status lookup", "userId", userID, "tier", st.Tier, "active", st.Active, "daysLeft", st.DaysLeft)
	return st, nil
}

// toStatus：to状态。
func (s *Service) toStatus(row *ugb.VipMembership, claimed []string) Status {
	now := s.now().UTC()
	st := Status{
		Active: false, Tier: tierNone, TierLabel: "未开通",
		GiftClaimedTiers: claimed, Privileges: privilegeCatalog(false, tierNone),
	}
	if claimed == nil {
		st.GiftClaimedTiers = []string{}
	}
	if row == nil {
		return st
	}
	tier := normalizeTier(row.Tier)
	if tier == tierNone {
		return st
	}
	st.Source = row.Source
	if tier == tierPurple && row.ExpireAt == nil {
		st.Active = true
		st.Tier = tierPurple
		st.TierLabel = tierLabel(tierPurple)
		st.Permanent = true
		st.DaysLeft = 0
		st.Privileges = privilegeCatalog(true, tierPurple)
		return st
	}
	if row.ExpireAt == nil {
		return st
	}
	expAt := row.ExpireAt.UTC()
	st.Tier = tier
	st.TierLabel = tierLabel(tier)
	exp := expAt.Format(time.RFC3339)
	st.ExpireAt = &exp
	if !expAt.After(now) {
		return st
	}
	days := int(expAt.Sub(now).Hours()/24) + 1
	if days < 0 {
		days = 0
	}
	st.Active = true
	st.DaysLeft = days
	st.Privileges = privilegeCatalog(true, tier)
	return st
}

// IsActive：IsActive（见实现）。
func (s *Service) IsActive(ctx context.Context, userID int64) (bool, string, error) {
	st, err := s.Status(ctx, userID)
	if err != nil {
		return false, tierNone, err
	}
	return st.Active, st.Tier, nil
}

// HasPrivilege：HasPrivilege（见实现）。
func (s *Service) HasPrivilege(ctx context.Context, userID int64, _ string) (bool, error) {
	active, _, err := s.IsActive(ctx, userID)
	return active, err
}

// Purchase：Purchase（见实现）。
func (s *Service) Purchase(ctx context.Context, userID int64, planID string, requestIDs ...string) (PurchaseResult, error) {
	return PurchaseResult{}, &Error{
		Status:  http.StatusGone,
		Code:    "VIP_CASH_ONLY",
		Message: "会员需使用微信支付购买，请在付款页完成支付",
	}
}

// ValidateCashCheckout：校验CashCheckout。
func (s *Service) ValidateCashCheckout(ctx context.Context, tx *gorm.DB, userID int64, plan Plan) error {
	if tx == nil {
		return &Error{Status: 500, Code: "INTERNAL_ERROR", Message: "服务暂时不可用"}
	}
	var mem ugb.VipMembership
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).Take(&mem).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	missing := errors.Is(err, gorm.ErrRecordNotFound)
	now := s.now().UTC()
	curTier := tierNone
	active := false
	if !missing {
		curTier = normalizeTier(mem.Tier)
		if curTier == tierPurple && mem.ExpireAt == nil {
			active = true
		} else if mem.ExpireAt != nil && mem.ExpireAt.After(now) {
			active = true
		}
	}
	if active && curTier == tierPurple {
		return &Error{Status: 400, Code: "ALREADY_PURPLE", Message: "终身权益已生效"}
	}
	if active && tierRank(plan.Tier) < tierRank(curTier) {
		return &Error{Status: 400, Code: "DOWNGRADE_FORBIDDEN", Message: "更高钻级生效中，权益已覆盖"}
	}
	return nil
}

// CashSnapshot 是现金会员单「下单当时」的履约条件。
//
// 为什么单独一个结构：履约不能再读实时套餐行（#72）。
// 下单到回调之间套餐可能被下架、改天数或改赠币，
// 读实时行会让用户「付了旧价、拿到新权益」，或被直接拒单。
// 这里只认订单里已经固化的快照。
type CashSnapshot struct {
	PlanID string
	Tier   string
	Name   string
	Days   int
	GiftU  int64
	PaidU  int64
	PriceU int64
}

// CashCoveredError 表示钱已收到，但权益被更高钻级覆盖、必须退款补偿。
//
// 为什么用错误类型而不是直接 return nil：调用方（MarkPaid）要能把订单
// 落成「已付 + 待退款」，并给回调返回 SUCCESS 让微信停止重发。
// 如果只是打日志，财务永远不知道这笔钱该退。
type CashCoveredError struct {
	OrderNo string
	UserID  int64
	PlanID  string
}

func (e *CashCoveredError) Error() string {
	return "cash vip covered by higher tier: " + e.OrderNo
}

// resolveCashPlan 用订单快照还原履约条件，套餐行只作为兜底。
//
// 优先级：订单快照 > 在售套餐行 > 内置档位。
// 只靠套餐行会出错（下架就没了、改天数就串了），
// 只靠内置档位会在管理端改价后给错权益，因此三者按这个顺序取。
func resolveCashPlan(ctx context.Context, tx *gorm.DB, snap CashSnapshot, orderNo string) (Plan, error) {
	if live, ok, err := FindPlanForCheckout(ctx, tx, snap.PlanID); err != nil {
		return Plan{}, err
	} else if ok {
		return live, nil
	}
	// 下架/缺失：按下单快照履约，钱已经收了，不能拒单（#72）。
	slog.Warn("cash vip plan unavailable, fulfilling by order snapshot",
		"orderNo", orderNo, "planId", snap.PlanID, "tier", snap.Tier)
	tier := normalizeTier(snap.Tier)
	if tier == "" || tier == tierNone {
		return Plan{}, &Error{Status: http.StatusBadRequest, Code: "PLAN_NOT_FOUND", Message: "套餐不存在或已下架"}
	}
	name := snap.Name
	if name == "" {
		name = "会员"
	}
	return Plan{
		ID: snap.PlanID, Tier: tier, Name: name, Days: snap.Days,
		PriceU: snap.PaidU, GiftU: snap.GiftU,
	}, nil
}

// FulfillCashPaid activates membership after successful cash payment (no U币 debit).
// FulfillCashPaid：按「下单快照」履约（#72）。
//
// 契约：钱已经收到，履约只能按订单自己的快照执行；
// 任何「付款后拒单」都必须变成可对账的明确状态，不能静默回滚。
func (s *Service) FulfillCashPaid(ctx context.Context, tx *gorm.DB, userID int64, snap CashSnapshot, orderNo string) error {
	plan, planErr := resolveCashPlan(ctx, tx, snap, orderNo)
	if planErr != nil {
		return planErr
	}
	// 只有快照有效时才覆盖实时值（#72）。
	//
	// 为什么用 Tier 非空作为「快照有效」的判据：展开阶段的库还没有快照列，
	// 订单里的 Tier/Days/GiftU 全是零值。此时若无条件覆盖，
	// 会把实时钻级清空、把赠币清零——用户付了钱反而拿不到赠币，
	// 比不下快照还糟。空快照时保持实时读取，等价于改造前的行为。
	if strings.TrimSpace(snap.Tier) != "" {
		plan.Tier = normalizeTier(snap.Tier)
		if snap.Days > 0 || plan.Tier == tierPurple {
			plan.Days = snap.Days
		}
		// 赠币以快照为准：之后改 gift_u 既不能多给也不能少给。
		plan.GiftU = snap.GiftU
	}
	if err := ugb.EnsureWallet(ctx, tx, userID); err != nil {
		return err
	}
	var mem ugb.VipMembership
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).Take(&mem).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	missing := errors.Is(err, gorm.ErrRecordNotFound)
	now := s.now().UTC()
	curTier := tierNone
	var curExp *time.Time
	active := false
	if !missing {
		curTier = normalizeTier(mem.Tier)
		curExp = mem.ExpireAt
		if curTier == tierPurple && mem.ExpireAt == nil {
			active = true
		} else if mem.ExpireAt != nil && mem.ExpireAt.After(now) {
			active = true
		}
	}
	if active && (curTier == tierPurple || tierRank(plan.Tier) < tierRank(curTier)) {
		// 钱已经收了，但权益被更高钻级完全覆盖（#72）。
		// 这里绝不能再「返回 400 拒单」：那会让 MarkPaid 整体回滚、
		// 回调返回 FAIL，用户付了钱却没有会员、也没有退款记录，
		// 只会停在一个需要人工去挖的日志里。
		// 正确处理是「落账为已付 + 待退款」，让财务能按队列处理。
		slog.Warn("cash vip paid but covered by higher tier, refund required",
			"userId", userID, "orderNo", orderNo, "planId", plan.ID,
			"currentTier", curTier, "paidTier", plan.Tier)
		return &CashCoveredError{OrderNo: orderNo, UserID: userID, PlanID: plan.ID}
	}
	tierBefore := curTier
	var expBefore *time.Time
	if curExp != nil {
		t := curExp.UTC()
		expBefore = &t
	}
	var newExp *time.Time
	remain := time.Duration(0)
	if active && curExp != nil && curExp.After(now) {
		remain = curExp.Sub(now)
	}
	if plan.Tier == tierPurple {
		newExp = nil
	} else {
		dur := time.Duration(plan.Days) * 24 * time.Hour
		exp := now.Add(dur).Add(remain)
		newExp = &exp
	}
	row := &ugb.VipMembership{
		UserID: userID, Tier: plan.Tier, ExpireAt: newExp,
		Source: sourcePaid, CreatedAt: now, UpdatedAt: now,
	}
	if !missing {
		row.CreatedAt = mem.CreatedAt
	}
	if err := tx.Save(row).Error; err != nil {
		return err
	}
	giftGranted := false
	giftAmount := int64(0)
	claim := ugb.VipTierGiftClaim{
		UserID: userID, Tier: plan.Tier, Amount: plan.GiftU,
		OrderRequestID: orderNo, ClaimedAt: now,
	}
	cerr := tx.Create(&claim).Error
	if cerr != nil {
		if !isDupKey(cerr) {
			return cerr
		}
	} else if plan.GiftU > 0 {
		if _, err := walletpkg.CreditPaid(ctx, tx, userID, plan.GiftU, "VIP_GIFT", orderNo, nil); err != nil {
			return err
		}
		giftGranted = true
		giftAmount = plan.GiftU
	} else {
		giftGranted = true
	}
	order := ugb.VipOrder{
		UserID: userID, RequestID: orderNo, PlanID: plan.ID, Tier: plan.Tier,
		PriceU: 0, GiftAmount: giftAmount, GiftGranted: giftGranted,
		GiftRemaining: giftAmount, WelfareDebit: 0, PaidDebit: 0,
		TierBefore: tierBefore, TierAfter: plan.Tier,
		ExpireBefore: expBefore, ExpireAfter: newExp, Status: "PAID",
		CreatedAt: now, UpdatedAt: now,
	}
	return tx.Create(&order).Error
}

// claimedTiersTx：claimedTiersTx（见实现）。
func (s *Service) claimedTiersTx(ctx context.Context, tx *gorm.DB, userID int64) ([]string, map[string]bool, error) {
	var rows []ugb.VipTierGiftClaim
	if err := tx.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	out := []string{}
	set := map[string]bool{}
	for _, r := range rows {
		t := normalizeTier(r.Tier)
		out = append(out, t)
		set[t] = true
	}
	return out, set, nil
}

// RefundOrder：退款订单。
func (s *Service) RefundOrder(ctx context.Context, userID int64, orderRequestID, requestID string) error {
	rid, err := securityops.RequireRequestID(requestID)
	if err != nil {
		return &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "请求标识不能为空"}
	}
	oid := strings.TrimSpace(orderRequestID)
	if oid == "" {
		return &Error{Status: 400, Code: "VALIDATION_FAILED", Message: "缺少原订单标识"}
	}
	if s.db == nil {
		return &Error{Status: 500, Code: "INTERNAL_ERROR", Message: "服务暂时不可用"}
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_, opErr := securityops.Execute(tx, userID, "VIP_REFUND", rid, map[string]string{"orderRequestId": oid}, func(operationID int64) (bool, error) {
			var order ugb.VipOrder
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("user_id = ? AND request_id = ?", userID, oid).Take(&order).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// 现金会员单不在 ugb_vip_order（它在 ugb_recharge_order）：
					// 不能笼统回 404 让用户以为是「订单没了」，
					// 而要明确「现金单不支持自助退款、走客服/财务」这条产品契约（#72 F7）。
					var cash int64
					if qErr := tx.Model(&ugb.RechargeOrder{}).
						Where("user_id = ? AND (order_no = ? OR package_code = ?)", userID, oid, oid).
						Count(&cash).Error; qErr == nil && cash > 0 {
						return false, &Error{Status: 409, Code: "CASH_REFUND_MANUAL", Message: "现金购买的会员不支持自助退款，请联系客服处理"}
					}
					return false, &Error{Status: 404, Code: "ORDER_NOT_FOUND", Message: "订单不存在"}
				}
				return false, err
			}
			if order.Status == "REFUNDED" {
				return true, nil
			}
			if order.Status != "PAID" {
				return false, &Error{Status: 400, Code: "ORDER_NOT_PAID", Message: "订单未支付，无法退款"}
			}
			// Only the latest PAID order may be refunded (avoids wiping later renew/upgrade).
			var latest ugb.VipOrder
			if err := tx.Where("user_id = ? AND status = ?", userID, "PAID").
				Order("id DESC").Take(&latest).Error; err != nil {
				return false, err
			}
			if latest.ID != order.ID {
				return false, &Error{Status: 400, Code: "REFUND_NOT_LATEST", Message: "仅可退最新一笔会员订单"}
			}
			if s.now().UTC().Sub(order.CreatedAt) > refundWindow {
				return false, &Error{Status: 400, Code: "REFUND_WINDOW", Message: "已超过退款时限"}
			}
			if order.GiftGranted && order.GiftRemaining < order.GiftAmount {
				return false, &Error{Status: 400, Code: "GIFT_SPENT", Message: "开通赠币已使用，无法按原价全额退款"}
			}
			if order.GiftGranted && order.GiftRemaining > 0 {
				if _, err := walletpkg.DebitPaidOnly(ctx, tx, userID, order.GiftRemaining, "VIP_GIFT_CLAWBACK", rid, &operationID); errors.Is(err, walletpkg.ErrInsufficient) {
					return false, &Error{Status: 400, Code: "GIFT_SPENT", Message: "开通赠币已使用，无法按原价全额退款"}
				} else if err != nil {
					return false, err
				}
			}
			if order.GiftGranted {
				// Restore per-tier gift eligibility after a full refund of this order's grant.
				_ = tx.Exec(`DELETE FROM ugb_vip_tier_gift_claim WHERE user_id = ? AND tier = ? AND order_request_id = ?`,
					userID, order.Tier, order.RequestID).Error
			}
			// Refund purchase price into paid pool.
			if _, err := walletpkg.CreditPaid(ctx, tx, userID, order.PriceU, "VIP_REFUND", rid, &operationID); err != nil {
				return false, err
			}
			mem := ugb.VipMembership{
				UserID: userID, Tier: order.TierBefore, ExpireAt: order.ExpireBefore,
				Source: sourcePaid, UpdatedAt: s.now().UTC(),
			}
			if mem.Tier == "" || mem.Tier == tierNone {
				mem.Tier = tierNone
				mem.ExpireAt = nil
			}
			if err := tx.Save(&mem).Error; err != nil {
				return false, err
			}
			order.Status = "REFUNDED"
			order.UpdatedAt = s.now().UTC()
			order.GiftRemaining = 0
			if err := tx.Save(&order).Error; err != nil {
				return false, err
			}
			return true, nil
		})
		if errors.Is(opErr, securityops.ErrConflict) {
			return &Error{Status: 409, Code: "IDEMPOTENCY_CONFLICT", Message: "请求标识已用于其它操作"}
		}
		return opErr
	})
}

// Visitors：Visitors（见实现）。
func (s *Service) Visitors(ctx context.Context, userID int64) (VisitorList, error) {
	active, _, err := s.IsActive(ctx, userID)
	if err != nil {
		return VisitorList{}, err
	}
	items, err := s.store.ListVisitors(ctx, userID, 50)
	if err != nil {
		return VisitorList{}, err
	}
	if active {
		return VisitorList{Items: items, FullAccess: true}, nil
	}
	const freeN = 3
	hidden := 0
	if len(items) > freeN {
		hidden = len(items) - freeN
		items = items[:freeN]
	}
	return VisitorList{Items: items, HiddenMore: hidden, FullAccess: false}, nil
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/vip、/api/users/media/platform-avatars/。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb/vip")
	group.Use(authMiddleware)
	group.GET("/status", h.status)
	group.GET("/plans", h.plans)
	group.POST("/purchase", h.purchase)
	group.POST("/refund", h.refund)
	group.GET("/visitors", h.visitors)
	group.GET("/video-allowed", h.videoAllowed)
	group.GET("/privacy", h.privacyGet)
	group.PUT("/privacy", h.privacyPut)
	group.GET("/peer-privacy", h.peerPrivacy)
	group.GET("/auto-reply", h.autoReplyGet)
	group.PUT("/auto-reply", h.autoReplyPut)
}

// uid：uid（见实现）。
func (h handler) uid(c *gin.Context) (int64, bool) {
	id, ok := h.currentUser(c)
	if !ok || id <= 0 {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "请先登录")
		return 0, false
	}
	return id, true
}

// write：写入。
func (h handler) write(c *gin.Context, data any, err error) {
	if err != nil {
		var e *Error
		if errors.As(err, &e) {
			response.Error(c, e.Status, e.Code, e.Message)
			return
		}
		if errors.Is(err, ErrPlanUnavailable) {
			// 套餐配置读不到：回 503 让 APP 提示稍后重试。
			// 报成 500 会让客户端以为「服务故障」，而报旧价又会让
			// 展示价与下单价分叉，两者都不是可接受的降级（#73）。
			response.Error(c, http.StatusServiceUnavailable, "PLAN_UNAVAILABLE", "套餐配置暂时不可用，请稍后重试")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	response.Data(c, http.StatusOK, data)
}

// status：状态。
func (h handler) status(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	st, err := h.service.Status(c.Request.Context(), me)
	h.write(c, st, err)
}

// plans：plans（见实现）。
// 价格是运营参数：禁止 CDN / 代理 / 客户端缓存这份响应，管理端一改价，APP 下一次请求就是新价。
func (h handler) plans(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Header("Pragma", "no-cache")
	res, err := h.service.Plans(c.Request.Context(), me)
	h.write(c, res, err)
}

// purchase：purchase（见实现）。
func (h handler) purchase(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	var req PurchaseRequest
	if err := securejson.Bind(c, &req); err != nil || strings.TrimSpace(req.PlanID) == "" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请选择会员套餐")
		return
	}
	result, err := h.service.Purchase(c.Request.Context(), me, req.PlanID, req.RequestID)
	h.write(c, result, err)
}

// refund：退款。
func (h handler) refund(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	var req RefundRequest
	if err := securejson.Bind(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "参数不正确")
		return
	}
	err := h.service.RefundOrder(c.Request.Context(), me, req.OrderRequestID, req.RequestID)
	h.write(c, map[string]any{"ok": err == nil}, err)
}

// visitors：visitors（见实现）。
func (h handler) visitors(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	list, err := h.service.Visitors(c.Request.Context(), me)
	h.write(c, list, err)
}

// videoAllowed：videoAllowed（见实现）。
func (h handler) videoAllowed(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	peerRaw := strings.TrimSpace(c.Query("peerUserId"))
	peerID, _ := strconv.ParseInt(peerRaw, 10, 64)
	if h.service.db == nil {
		h.write(c, map[string]any{"allowed": false}, nil)
		return
	}
	allowed, err := EitherMemberActive(c.Request.Context(), h.service.db, me, peerID)
	if err != nil {
		h.write(c, nil, err)
		return
	}
	h.write(c, map[string]any{
		"allowed": allowed,
		"hint":    "开通会员后可视频通话（一方开通即可）",
	}, nil)
}

// privacyGet：隐私获取。
func (h handler) privacyGet(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	if h.service.db == nil {
		response.Error(c, http.StatusServiceUnavailable, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	prefs, err := LoadPrivacy(c.Request.Context(), h.service.db, me)
	h.write(c, prefs, err)
}

// privacyPutBody 结构体：隐私写入Body。
type privacyPutBody struct {
	HideOnline     *bool `json:"hideOnline"`
	HidePopularity *bool `json:"hidePopularity"`
	AllowViewFans  *bool `json:"allowViewFans"`
	BlockShare     *bool `json:"blockShare"`
}

// privacyPut：隐私写入。
func (h handler) privacyPut(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	var body privacyPutBody
	if err := securejson.Bind(c, &body); err != nil ||
		(body.HideOnline == nil && body.HidePopularity == nil && body.AllowViewFans == nil && body.BlockShare == nil) {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "参数不正确")
		return
	}
	if h.service.db == nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	ctx := c.Request.Context()
	prefs, err := SetPrivacy(ctx, h.service.db, me, body.HideOnline, body.HidePopularity, body.AllowViewFans, body.BlockShare)
	if err == nil && body.HideOnline != nil {
		h.service.PresenceChanged(ctx, me)
	}
	h.write(c, prefs, err)
}

// peerPrivacy：对手隐私。
func (h handler) peerPrivacy(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	peerID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("userId")), 10, 64)
	if peerID <= 0 || peerID == me {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "userId 不合法")
		return
	}
	if h.service.db == nil {
		response.Error(c, http.StatusServiceUnavailable, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	// Fail-closed for the peer's protected content: if lookup fails, treat as blocked.
	block := BlockShareActive(c.Request.Context(), h.service.db, peerID)
	h.write(c, map[string]any{"blockShare": block}, nil)
}

// autoReplyGet：autoReply获取。
func (h handler) autoReplyGet(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	if h.service.db == nil {
		response.Error(c, http.StatusServiceUnavailable, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	cfg, err := LoadAutoReply(c.Request.Context(), h.service.db, me)
	h.write(c, cfg, err)
}

// autoReplyPut：autoReply写入。
func (h handler) autoReplyPut(c *gin.Context) {
	me, ok := h.uid(c)
	if !ok {
		return
	}
	var body AutoReplyUpdate
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "参数不正确")
		return
	}
	if h.service.db == nil {
		response.Error(c, http.StatusServiceUnavailable, "INTERNAL_ERROR", "服务暂时不可用")
		return
	}
	cfg, err := SaveAutoReply(c.Request.Context(), h.service.db, me, body)
	h.write(c, cfg, err)
}
