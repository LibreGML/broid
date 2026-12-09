// Package fate — 缘分匹配与每日额度。
//
// 【Java对照】FateService。
// 【路由】/api/ugb/fate
// 【入口】fate.go
// 【表】ugb_fate_daily / ugb_fate_match_log
// 【排查】次数用尽：day_key（上海时区）；unlimited_unlocked。
package fate

import (
	"context"
	"errors"
	"fmt"
	"github.com/yougeban/ugb-server/internal/securejson"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"github.com/yougeban/ugb-server/internal/upload"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/fate/fate.go — 本文件职责：缘分（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/fate/fate.go
// 搜: 缘分 匹配次数 day_key fate quota failed match log insert unlock unlimited ChatDirect Consume DeductDiamond EnsureWallet Error GetDaily HasUnlockPayment InsertLog ListLogs MarkUnlimited Match MatchRequest /api/ugb/fate /api/...
// API: /api/ugb/fate /api/users/media/platform-avatars/
// ERR: AUTH_UNAUTHORIZED DIAMOND_INSUFFICIENT FATE_NO_CANDIDATE FATE_QUOTA_EXHAUSTED IDEMPOTENCY_CONFLICT INTERNAL_ERROR VALIDATION_FAILED
var (
	presetFilename  = regexp.MustCompile(`^avatar-[a-z0-9-]+\.png$`)
	managedFilename = regexp.MustCompile(`^[a-f0-9]{48}\.(?:jpg|png|webp)$`)
)

const (
	baseDailyLimit = 10
	vipBonus       = 5
	svipBonus      = 10
	tierVIP        = "VIP"
	tierSVIP       = "SVIP"
	unlockCost     = int64(5)
)

// ChatDirect 接口：ChatDirect（见实现）（≈ Java interface）。
type ChatDirect interface {
	Direct(ctx context.Context, userID, targetID int64) (chat.ConversationItem, error)
}

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	Transact(ctx context.Context, fn func(Store) error) error
	VipTier(ctx context.Context, userID int64, now time.Time) (string, error)
	UserExists(ctx context.Context, userID int64) (bool, error)
	// PickRandomPeer returns one ACTIVE user id ≠ self (true random; ignores client picks).
	// gender: empty=any; 男/女 also accept legacy MALE/FEMALE rows.
	// minAge/maxAge: 0/0 = 不限；有效时按 birthYear 换算出的年龄带过滤，与性别可同时生效。
	PickRandomPeer(ctx context.Context, userID int64, gender string, minAge, maxAge int) (int64, error)
	GetDaily(ctx context.Context, userID int64, dayKey string) (*ugb.FateDaily, error)
	UpsertDailyLimit(ctx context.Context, userID int64, dayKey string, limit int) error
	Consume(ctx context.Context, userID int64, dayKey string, limit int) (used int, ok bool, err error)
	Refund(ctx context.Context, userID int64, dayKey string) error
	MarkUnlimited(ctx context.Context, userID int64, dayKey string, limit int) error
	// HasUnlockPayment reports a committed FATE_UNLOCK_UNLIMITED ledger for the Shanghai day.
	HasUnlockPayment(ctx context.Context, userID int64, dayKey string) (bool, error)
	EnsureWallet(ctx context.Context, userID int64) error
	DeductDiamond(ctx context.Context, userID, amount int64) (ok bool, err error)
	// RefundDiamond credits diamond inside the same txn (unlock race undo only).
	RefundDiamond(ctx context.Context, userID, amount int64) error
	WalletDiamond(ctx context.Context, userID int64) (int64, error)
	InsertLog(ctx context.Context, row *ugb.FateMatchLog) error
	ListLogs(ctx context.Context, userID int64, limit int) ([]RecordRow, error)
}

// RecordRow 结构体：RecordRow（见实现）。
type RecordRow struct {
	ID             int64
	PeerID         int64
	Nickname       string
	AvatarURL      *string
	ConversationID *int64
	CreatedAt      time.Time
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// NewStore 构造器（类似构造方法 / Bean 工厂）。
func NewStore(db *gorm.DB) Store { return gormStore{db: db} }

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// VipTier：会员Tier。
func (s gormStore) VipTier(ctx context.Context, userID int64, now time.Time) (string, error) {
	var row ugb.VipMembership
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	tier := strings.ToUpper(strings.TrimSpace(row.Tier))
	permanent := tier == "PURPLE" && row.ExpireAt == nil
	if !permanent && (row.ExpireAt == nil || !row.ExpireAt.After(now.UTC())) {
		return "", nil
	}
	switch tier {
	case tierVIP, tierSVIP, "BLUE", "RED", "GOLD", "PURPLE":
		return tier, nil
	default:
		return "", nil
	}
}

// UserExists：用户是否存在。
func (s gormStore) UserExists(ctx context.Context, userID int64) (bool, error) {
	var n int64
	err := s.db.WithContext(ctx).
		Table("User").
		Where("id = ? AND status = ?", userID, "ACTIVE").
		Count(&n).Error
	return n > 0, err
}

// PickRandomPeer：PickRandom对手。
func (s gormStore) PickRandomPeer(ctx context.Context, userID int64, gender string, minAge, maxAge int) (int64, error) {
	var peerID int64
	// MySQL RAND()：服务端真随机，不接受客户端指定对象。
	g := normalizeFateGender(gender)
	lo, hi := normalizeFateAgeBand(minAge, maxAge)
	year := time.Now().Year()
	args := []any{userID}
	where := "u.status = 'ACTIVE' AND u.id <> ?"
	if g != "" {
		where += " AND (u.gender = ? OR u.gender = ?)"
		args = append(args, g, fateGenderLegacy(g))
	}
	if lo > 0 {
		// 年龄带与性别同时生效：birthYear 缺省/越界的历史行不进结果。
		where += " AND u.birthYear IS NOT NULL AND u.birthYear > 1900 AND u.birthYear <= ? AND u.birthYear >= ?"
		args = append(args, year-lo, year-hi)
	}
	err := s.db.WithContext(ctx).Raw(
		"SELECT u.id FROM User u WHERE "+where+" ORDER BY RAND() LIMIT 1", args...).Scan(&peerID).Error
	if err != nil {
		return 0, err
	}
	if peerID <= 0 {
		return 0, &Error{Status: http.StatusNotFound, Code: "FATE_NO_CANDIDATE", Message: "暂时没有可匹配的游伴"}
	}
	return peerID, nil
}

// normalizeFateGender：normalize缘分Gender。
func normalizeFateGender(raw string) string {
	switch strings.TrimSpace(raw) {
	case "男", "MALE", "male":
		return "男"
	case "女", "FEMALE", "female":
		return "女"
	default:
		return ""
	}
}

// fateGenderLegacy：缘分GenderLegacy。
func fateGenderLegacy(canonical string) string {
	if canonical == "男" {
		return "MALE"
	}
	if canonical == "女" {
		return "FEMALE"
	}
	return canonical
}

// GetDaily：获取Daily。
func (s gormStore) GetDaily(ctx context.Context, userID int64, dayKey string) (*ugb.FateDaily, error) {
	var row ugb.FateDaily
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND day_key = ?", userID, dayKey).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpsertDailyLimit：UpsertDailyLimit（见实现）。
func (s gormStore) UpsertDailyLimit(ctx context.Context, userID int64, dayKey string, limit int) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).Exec(
		`INSERT INTO ugb_fate_daily (user_id, day_key, used, daily_limit, unlimited_unlocked, updated_at)
		 VALUES (?, ?, 0, ?, 0, ?)
		 ON DUPLICATE KEY UPDATE daily_limit = GREATEST(daily_limit, VALUES(daily_limit)), updated_at = VALUES(updated_at)`,
		userID, dayKey, limit, now,
	).Error
}

// Consume：Consume（见实现）。
func (s gormStore) Consume(ctx context.Context, userID int64, dayKey string, limit int) (int, bool, error) {
	now := time.Now().UTC()
	if err := s.UpsertDailyLimit(ctx, userID, dayKey, limit); err != nil {
		return 0, false, err
	}
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_fate_daily
		 SET used = used + 1, daily_limit = GREATEST(daily_limit, ?), updated_at = ?
		 WHERE user_id = ? AND day_key = ?
		   AND (unlimited_unlocked = 1 OR used < GREATEST(daily_limit, ?))`,
		limit, now, userID, dayKey, limit,
	)
	if res.Error != nil {
		return 0, false, res.Error
	}
	if res.RowsAffected != 1 {
		row, err := s.GetDaily(ctx, userID, dayKey)
		if err != nil {
			return 0, false, err
		}
		used := 0
		if row != nil {
			used = row.Used
		}
		return used, false, nil
	}
	row, err := s.GetDaily(ctx, userID, dayKey)
	if err != nil {
		return 0, false, err
	}
	if row == nil {
		return 0, false, fmt.Errorf("fate daily missing after consume")
	}
	return row.Used, true, nil
}

// MarkUnlimited：MarkUnlimited（见实现）。
func (s gormStore) MarkUnlimited(ctx context.Context, userID int64, dayKey string, limit int) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).Exec(
		`INSERT INTO ugb_fate_daily (user_id, day_key, used, daily_limit, unlimited_unlocked, updated_at)
		 VALUES (?, ?, 0, ?, 1, ?)
		 ON DUPLICATE KEY UPDATE unlimited_unlocked = 1, daily_limit = GREATEST(daily_limit, VALUES(daily_limit)), updated_at = VALUES(updated_at)`,
		userID, dayKey, limit, now,
	).Error
}

// HasUnlockPayment：Has解锁Payment。
func (s gormStore) HasUnlockPayment(ctx context.Context, userID int64, dayKey string) (bool, error) {
	var n int64
	err := s.db.WithContext(ctx).Raw(
		`SELECT COUNT(1) FROM ugb_asset_ledger
		 WHERE user_id = ? AND currency = 'DIAMOND' AND biz_type = 'FATE_UNLOCK_UNLIMITED' AND biz_id = ?`,
		userID, dayKey,
	).Scan(&n).Error
	return n > 0, err
}

// EnsureWallet：确保钱包。
func (s gormStore) EnsureWallet(ctx context.Context, userID int64) error {
	return ugb.EnsureWallet(ctx, s.db, userID)
}

// DeductDiamond：DeductDiamond（见实现）。
func (s gormStore) DeductDiamond(ctx context.Context, userID, amount int64) (bool, error) {
	if amount <= 0 {
		return false, fmt.Errorf("invalid diamond debit")
	}
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET balance_diamond = balance_diamond - ?, updated_at = NOW(3)
		 WHERE user_id = ? AND balance_diamond >= ?`,
		amount, userID, amount,
	)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

// RefundDiamond：退款Diamond。
func (s gormStore) RefundDiamond(ctx context.Context, userID, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid diamond credit")
	}
	res := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET balance_diamond = balance_diamond + ?, updated_at = NOW(3)
		 WHERE user_id = ?`,
		amount, userID,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return fmt.Errorf("diamond refund missed wallet row")
	}
	return nil
}

// WalletDiamond：钱包Diamond。
func (s gormStore) WalletDiamond(ctx context.Context, userID int64) (int64, error) {
	var bal int64
	err := s.db.WithContext(ctx).Raw(`SELECT balance_diamond FROM ugb_wallet WHERE user_id = ?`, userID).Scan(&bal).Error
	return bal, err
}

// Refund：退款。
func (s gormStore) Refund(ctx context.Context, userID int64, dayKey string) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE ugb_fate_daily SET used = GREATEST(used - 1, 0), updated_at = ?
		 WHERE user_id = ? AND day_key = ? AND used > 0`,
		time.Now().UTC(), userID, dayKey,
	).Error
}

// InsertLog：InsertLog（见实现）。
func (s gormStore) InsertLog(ctx context.Context, row *ugb.FateMatchLog) error {
	return s.db.WithContext(ctx).Create(row).Error
}

// ListLogs：列出Logs。
func (s gormStore) ListLogs(ctx context.Context, userID int64, limit int) ([]RecordRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	// raw 结构体：raw（见实现）。
	type raw struct {
		ID             int64     `gorm:"column:id"`
		PeerID         int64     `gorm:"column:peer_id"`
		Nickname       string    `gorm:"column:nickname"`
		AvatarURL      *string   `gorm:"column:avatarUrl"`
		UploadPath     *string   `gorm:"column:uploadPath"`
		ConversationID *int64    `gorm:"column:conversation_id"`
		CreatedAt      time.Time `gorm:"column:created_at"`
	}
	var rows []raw
	err := s.db.WithContext(ctx).Raw(
		`SELECT l.id, l.peer_id, COALESCE(u.nickname, '') AS nickname,
		        avatar.path AS avatarUrl, media.path AS uploadPath,
		        l.conversation_id, l.created_at
		 FROM ugb_fate_match_log l
		 LEFT JOIN User u ON u.id = l.peer_id
		 LEFT JOIN PlatformAvatar avatar
		   ON avatar.id = u.avatarId AND avatar.enabled = 1 AND avatar.deletedAt IS NULL
		 LEFT JOIN ugb_user_avatar ua ON ua.user_id = u.id
		 LEFT JOIN ugb_media media ON media.id = ua.media_id AND media.status = 'NORMAL'
		 WHERE l.user_id = ?
		 ORDER BY l.created_at DESC
		 LIMIT ?`,
		userID, limit,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]RecordRow, 0, len(rows))
	for _, r := range rows {
		resolved := ""
		if path := strings.TrimSpace(derefStr(r.UploadPath)); path != "" {
			resolved = upload.PublicURL(path)
		} else {
			resolved = resolveAvatar(derefStr(r.AvatarURL))
		}
		var avatar *string
		if resolved != "" {
			avatar = &resolved
		}
		out = append(out, RecordRow{
			ID: r.ID, PeerID: r.PeerID, Nickname: r.Nickname, AvatarURL: avatar,
			ConversationID: r.ConversationID, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store   Store
	chat    ChatDirect
	redis   *redis.Client
	prefix  string
	now     func() time.Time
	notices *notice.Publisher
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store, chatDirect ChatDirect, redisClient *redis.Client, keyPrefix string) *Service {
	return &Service{
		store:  store,
		chat:   chatDirect,
		redis:  redisClient,
		prefix: strings.TrimRight(keyPrefix, ":"),
		now:    time.Now,
	}
}

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher) { s.notices = p }

// Quota 结构体：Quota（见实现）。
type Quota struct {
	Remaining         int    `json:"remaining"`
	Used              int    `json:"used"`
	DailyLimit        int    `json:"dailyLimit"`
	VipBonus          int    `json:"vipBonus"`
	Date              string `json:"date"`
	ResetAt           string `json:"resetAt"`
	UnlimitedUnlocked bool   `json:"unlimitedUnlocked"`
	UnlockCost        int64  `json:"unlockCost"`
}

// UnlockRequest 结构体：解锁Request。
type UnlockRequest struct {
	RequestID string `json:"requestId"`
}

// UnlockResult 结构体：解锁Result。
type UnlockResult struct {
	UnlimitedUnlocked bool   `json:"unlimitedUnlocked"`
	Cost              int64  `json:"cost"`
	BalanceDiamond    int64  `json:"balanceDiamond"`
	Date              string `json:"date"`
	Remaining         int    `json:"remaining"`
}

// MatchRequest 结构体：匹配Request。
// gender 与 minAge/maxAge 可同时生效；peerId 保留兼容旧包，服务端一律忽略（真随机）。
type MatchRequest struct {
	PeerID string `json:"peerId"`
	Gender string `json:"gender"`
	MinAge int    `json:"minAge,omitempty"`
	MaxAge int    `json:"maxAge,omitempty"`
}

// MatchResult 结构体：匹配Result。
type MatchResult struct {
	ConversationID string `json:"conversationId"`
	PeerID         string `json:"peerId"`
	Remaining      int    `json:"remaining"`
	Used           int    `json:"used"`
	DailyLimit     int    `json:"dailyLimit"`
}

// RecordItem 结构体：Record道具。
type RecordItem struct {
	ID             string  `json:"id"`
	PeerID         string  `json:"peerId"`
	Nickname       string  `json:"nickname"`
	AvatarURL      *string `json:"avatarUrl"`
	ConversationID string  `json:"conversationId"`
	MatchedAt      string  `json:"matchedAt"`
}

// RecordList 结构体：Record列出。
type RecordList struct {
	Items []RecordItem `json:"items"`
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// shanghaiLoc：shanghaiLoc（见实现）。
func shanghaiLoc() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

// dayKeyOf：dayKeyOf（见实现）。
func dayKeyOf(t time.Time) (dayKey string, resetAt time.Time) {
	loc := shanghaiLoc()
	local := t.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return day.Format("20060102"), day.Add(24 * time.Hour)
}

// dailyLimitForTier：dailyLimitForTier（见实现）。
func dailyLimitForTier(tier string) (limit, bonus int) {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case tierSVIP, "GOLD", "PURPLE":
		return baseDailyLimit + svipBonus, svipBonus
	case tierVIP, "BLUE", "RED":
		return baseDailyLimit + vipBonus, vipBonus
	default:
		return baseDailyLimit, 0
	}
}

// resolveLimit：resolveLimit（见实现）。
func (s *Service) resolveLimit(ctx context.Context, userID int64) (limit, bonus int, err error) {
	tier, err := s.store.VipTier(ctx, userID, s.now())
	if err != nil {
		return 0, 0, err
	}
	limit, bonus = dailyLimitForTier(tier)
	return limit, bonus, nil
}

// Quota：Quota（见实现）。
func (s *Service) Quota(ctx context.Context, userID int64) (Quota, error) {
	limit, bonus, err := s.resolveLimit(ctx, userID)
	if err != nil {
		return Quota{}, err
	}
	dayKey, resetAt := dayKeyOf(s.now())
	used := 0
	unlimited := false
	row, err := s.store.GetDaily(ctx, userID, dayKey)
	if err != nil {
		return Quota{}, err
	}
	if row != nil {
		used = row.Used
		unlimited = row.UnlimitedUnlocked
		if row.DailyLimit > limit {
			limit = row.DailyLimit
		}
	}
	// Self-heal: paid unlock ledger exists but flag lost → restore unlimited for the day.
	if !unlimited {
		if paid, pErr := s.store.HasUnlockPayment(ctx, userID, dayKey); pErr != nil {
			return Quota{}, pErr
		} else if paid {
			if mErr := s.store.MarkUnlimited(ctx, userID, dayKey, limit); mErr != nil {
				return Quota{}, mErr
			}
			unlimited = true
			s.redisDelUsed(ctx, userID, dayKey)
		}
	}
	if cached, ok := s.redisGetUsed(ctx, userID, dayKey); ok && !unlimited {
		used = cached
	} else {
		s.redisSetUsed(ctx, userID, dayKey, used, resetAt)
	}
	remaining := limit - used
	if remaining < 0 {
		remaining = 0
	}
	if unlimited {
		remaining = -1
	}
	return Quota{
		Remaining:         remaining,
		Used:              used,
		DailyLimit:        limit,
		VipBonus:          bonus,
		Date:              dayKey,
		ResetAt:           resetAt.UTC().Format(time.RFC3339),
		UnlimitedUnlocked: unlimited,
		UnlockCost:        unlockCost,
	}, nil
}

// UnlockUnlimited：解锁Unlimited。
func (s *Service) UnlockUnlimited(ctx context.Context, userID int64, req UnlockRequest) (UnlockResult, error) {
	requestID, idErr := securityops.RequireRequestID(req.RequestID)
	if idErr != nil {
		return UnlockResult{}, &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "请求标识不能为空"}
	}
	limit, _, err := s.resolveLimit(ctx, userID)
	if err != nil {
		return UnlockResult{}, err
	}
	dayKey, _ := dayKeyOf(s.now())
	var out UnlockResult
	err = s.store.Transact(ctx, func(store Store) error {
		walletBalance := func() (int64, error) {
			bal, bErr := store.WalletDiamond(ctx, userID)
			if bErr != nil {
				if eErr := store.EnsureWallet(ctx, userID); eErr != nil {
					return 0, eErr
				}
				return store.WalletDiamond(ctx, userID)
			}
			return bal, nil
		}
		activatePaid := func(cost int64) error {
			if err := store.MarkUnlimited(ctx, userID, dayKey, limit); err != nil {
				return err
			}
			bal, bErr := walletBalance()
			if bErr != nil {
				return bErr
			}
			out = UnlockResult{
				UnlimitedUnlocked: true,
				Cost:              cost,
				BalanceDiamond:    bal,
				Date:              dayKey,
				Remaining:         -1,
			}
			return nil
		}

		row, gErr := store.GetDaily(ctx, userID, dayKey)
		if gErr != nil {
			return gErr
		}
		if row != nil && row.UnlimitedUnlocked {
			return activatePaid(0)
		}
		paid, pErr := store.HasUnlockPayment(ctx, userID, dayKey)
		if pErr != nil {
			return pErr
		}
		if paid {
			// Already charged today (ledger committed) but flag missing → restore, never charge twice.
			return activatePaid(0)
		}

		settle := func(operationID int64) (UnlockResult, error) {
			// Re-check inside the receipt mutation to close concurrent unlock races.
			if row2, err := store.GetDaily(ctx, userID, dayKey); err != nil {
				return UnlockResult{}, err
			} else if row2 != nil && row2.UnlimitedUnlocked {
				bal, err := walletBalance()
				if err != nil {
					return UnlockResult{}, err
				}
				return UnlockResult{UnlimitedUnlocked: true, Cost: 0, BalanceDiamond: bal, Date: dayKey, Remaining: -1}, nil
			}
			if paid2, err := store.HasUnlockPayment(ctx, userID, dayKey); err != nil {
				return UnlockResult{}, err
			} else if paid2 {
				if err := store.MarkUnlimited(ctx, userID, dayKey, limit); err != nil {
					return UnlockResult{}, err
				}
				bal, err := walletBalance()
				if err != nil {
					return UnlockResult{}, err
				}
				return UnlockResult{UnlimitedUnlocked: true, Cost: 0, BalanceDiamond: bal, Date: dayKey, Remaining: -1}, nil
			}
			if err := store.EnsureWallet(ctx, userID); err != nil {
				return UnlockResult{}, err
			}
			var bal int64
			if gs, ok := store.(gormStore); ok {
				// biz_id=dayKey 仍是「每天一次付费解锁」的唯一键；日限额必须用钱包的 DayKey
				// 契约（2006-01-02），否则福利日限额统计永远查不到缘分这天的支出。
				spend, err := walletpkg.Spend(ctx, gs.db, userID, unlockCost, walletpkg.DayKey(s.now()), "FATE_UNLOCK_UNLIMITED", dayKey, &operationID)
				if errors.Is(err, walletpkg.ErrInsufficient) {
					return UnlockResult{}, &Error{Status: http.StatusPaymentRequired, Code: "DIAMOND_INSUFFICIENT", Message: "U币不足，请先充值"}
				}
				if errors.Is(err, walletpkg.ErrWelfareDailyLimited) {
					return UnlockResult{}, &Error{Status: http.StatusTooManyRequests, Code: "WELFARE_DAILY_LIMITED", Message: "福利 U币 今日额度已用完，请明天再试"}
				}
				if err != nil {
					if isDuplicateKey(err) {
						if err := store.MarkUnlimited(ctx, userID, dayKey, limit); err != nil {
							return UnlockResult{}, err
						}
						bal2, bErr := store.WalletDiamond(ctx, userID)
						if bErr != nil {
							return UnlockResult{}, bErr
						}
						return UnlockResult{UnlimitedUnlocked: true, Cost: 0, BalanceDiamond: bal2, Date: dayKey, Remaining: -1}, nil
					}
					return UnlockResult{}, err
				}
				bal = spend.TotalAfter()
			} else {
				ok, err := store.DeductDiamond(ctx, userID, unlockCost)
				if err != nil {
					return UnlockResult{}, err
				}
				if !ok {
					return UnlockResult{}, &Error{Status: http.StatusPaymentRequired, Code: "DIAMOND_INSUFFICIENT", Message: "U币不足，请先充值"}
				}
				bal, err = store.WalletDiamond(ctx, userID)
				if err != nil {
					return UnlockResult{}, err
				}
			}
			if err := store.MarkUnlimited(ctx, userID, dayKey, limit); err != nil {
				return UnlockResult{}, err
			}
			return UnlockResult{UnlimitedUnlocked: true, Cost: unlockCost, BalanceDiamond: bal, Date: dayKey, Remaining: -1}, nil
		}
		var opErr error
		if gs, ok := store.(gormStore); ok {
			out, opErr = securityops.Execute(gs.db.WithContext(ctx), userID, "FATE_UNLOCK", requestID, map[string]any{"dayKey": dayKey, "cost": unlockCost}, settle)
		} else {
			out, opErr = settle(0)
		}
		if errors.Is(opErr, securityops.ErrConflict) {
			return &Error{Status: http.StatusConflict, Code: "IDEMPOTENCY_CONFLICT", Message: "请求标识已用于其它操作"}
		}
		return opErr
	})
	if err != nil {
		return UnlockResult{}, err
	}
	s.redisDelUsed(ctx, userID, dayKey)
	return out, nil
}

// isDuplicateKey：isDuplicateKey（见实现）。
func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Duplicate entry") || strings.Contains(msg, "1062")
}

// Match 服务端真随机选人；peerIDRaw 保留入参兼容旧客户端，一律忽略。gender 可选：男/女。
// Match：匹配。
func (s *Service) Match(ctx context.Context, userID int64, _ string, gender string, minAge, maxAge int) (MatchResult, error) {
	peerID, err := s.store.PickRandomPeer(ctx, userID, gender, minAge, maxAge)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			return MatchResult{}, domain
		}
		return MatchResult{}, err
	}

	limit, _, err := s.resolveLimit(ctx, userID)
	if err != nil {
		return MatchResult{}, err
	}
	dayKey, resetAt := dayKeyOf(s.now())

	var used int
	var consumed bool
	err = s.store.Transact(ctx, func(tx Store) error {
		var cErr error
		used, consumed, cErr = tx.Consume(ctx, userID, dayKey, limit)
		return cErr
	})
	if err != nil {
		return MatchResult{}, err
	}
	if !consumed {
		s.redisSetUsed(ctx, userID, dayKey, used, resetAt)
		return MatchResult{}, &Error{Status: http.StatusForbidden, Code: "FATE_QUOTA_EXHAUSTED", Message: "今日次数已用完"}
	}
	s.redisSetUsed(ctx, userID, dayKey, used, resetAt)

	conv, err := s.chat.Direct(ctx, userID, peerID)
	if err != nil {
		_ = s.store.Refund(ctx, userID, dayKey)
		s.redisDelUsed(ctx, userID, dayKey)
		var domain *chat.Error
		if errors.As(err, &domain) {
			return MatchResult{}, &Error{Status: domain.Status, Code: domain.Code, Message: domain.Message}
		}
		return MatchResult{}, err
	}

	var convID *int64
	if id, pErr := strconv.ParseInt(conv.ConversationID, 10, 64); pErr == nil && id > 0 {
		convID = &id
	}
	logRow := &ugb.FateMatchLog{
		UserID: userID, PeerID: peerID, ConversationID: convID,
		DayKey: dayKey, CreatedAt: s.now().UTC(),
	}
	if err := s.store.InsertLog(ctx, logRow); err != nil {
		slog.Error("fate match log insert failed", "userId", userID, "peerId", peerID, "error", err)
	}

	if s.notices != nil {
		meNick := s.notices.Nickname(ctx, userID)
		peerNick := s.notices.Nickname(ctx, peerID)
		s.notices.Notify(ctx, notice.Event{
			UserID: peerID, Category: ugb.CategorySocial, EventType: ugb.EventFateMatch,
			Title: "缘分匹配", Content: meNick + " 与你随缘匹配成功",
			ActorUserID: userID, RefType: "user", RefID: strconv.FormatInt(userID, 10),
		})
		s.notices.Notify(ctx, notice.Event{
			UserID: userID, Category: ugb.CategorySocial, EventType: ugb.EventFateMatch,
			Title: "缘分匹配", Content: "你与 " + peerNick + " 随缘匹配成功",
			ActorUserID: peerID, RefType: "user", RefID: strconv.FormatInt(peerID, 10),
		})
	}

	remaining := limit - used
	if remaining < 0 {
		remaining = 0
	}
	if row, _ := s.store.GetDaily(ctx, userID, dayKey); row != nil && row.UnlimitedUnlocked {
		remaining = -1
	}
	return MatchResult{
		ConversationID: conv.ConversationID,
		PeerID:         strconv.FormatInt(peerID, 10),
		Remaining:      remaining,
		Used:           used,
		DailyLimit:     limit,
	}, nil
}

// Records：Records（见实现）。
func (s *Service) Records(ctx context.Context, userID int64, limit int) (RecordList, error) {
	rows, err := s.store.ListLogs(ctx, userID, limit)
	if err != nil {
		return RecordList{}, err
	}
	items := make([]RecordItem, 0, len(rows))
	for _, r := range rows {
		nick := strings.TrimSpace(r.Nickname)
		if nick == "" {
			nick = "游伴"
		}
		cid := ""
		if r.ConversationID != nil {
			cid = strconv.FormatInt(*r.ConversationID, 10)
		}
		items = append(items, RecordItem{
			ID:             strconv.FormatInt(r.ID, 10),
			PeerID:         strconv.FormatInt(r.PeerID, 10),
			Nickname:       nick,
			AvatarURL:      r.AvatarURL,
			ConversationID: cid,
			MatchedAt:      r.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return RecordList{Items: items}, nil
}

// derefStr：derefStr（见实现）。
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// resolveAvatar：resolve头像。
func resolveAvatar(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if presetFilename.MatchString(path) {
		value := "/api/users/media/platform-avatars/" + path
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PROFILE_MEDIA_PUBLIC_BASE_URL")), "/")
		if base != "" {
			return base + value
		}
		return value
	}
	if managedFilename.MatchString(path) || strings.Contains(path, "/") {
		return upload.PublicURL(path)
	}
	return path
}

// redisKey：redisKey（见实现）。
func (s *Service) redisKey(userID int64, dayKey string) string {
	return fmt.Sprintf("%s:fate:used:%d:%s", s.prefix, userID, dayKey)
}

// redisGetUsed：redis获取Used。
func (s *Service) redisGetUsed(ctx context.Context, userID int64, dayKey string) (int, bool) {
	if s.redis == nil || s.prefix == "" {
		return 0, false
	}
	val, err := s.redis.Get(ctx, s.redisKey(userID, dayKey)).Int()
	if err != nil {
		return 0, false
	}
	return val, true
}

// redisSetUsed：redis设置Used。
func (s *Service) redisSetUsed(ctx context.Context, userID int64, dayKey string, used int, resetAt time.Time) {
	if s.redis == nil || s.prefix == "" {
		return
	}
	ttl := time.Until(resetAt) + time.Hour
	if ttl < time.Minute {
		ttl = 25 * time.Hour
	}
	_ = s.redis.Set(ctx, s.redisKey(userID, dayKey), used, ttl).Err()
}

// redisDelUsed：redisDelUsed（见实现）。
func (s *Service) redisDelUsed(ctx context.Context, userID int64, dayKey string) {
	if s.redis == nil || s.prefix == "" {
		return
	}
	_ = s.redis.Del(ctx, s.redisKey(userID, dayKey)).Err()
}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/fate、/api/users/media/platform-avatars/。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	g := router.Group("/api/ugb/fate")
	g.Use(authMiddleware)
	g.GET("/quota", h.quota)
	g.GET("/planet-preview", h.planetPreview)
	g.POST("/match", h.match)
	g.POST("/unlock-unlimited", h.unlockUnlimited)
	g.GET("/records", h.records)
}

// planetPreview：planetPreview（见实现）。
func (h handler) planetPreview(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	minAge, _ := strconv.Atoi(c.Query("minAge"))
	maxAge, _ := strconv.Atoi(c.Query("maxAge"))
	out, err := h.service.PlanetPreview(c.Request.Context(), uid, c.Query("gender"), minAge, maxAge)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		slog.Error("fate planet preview failed", "error", err)
		return
	}
	response.Data(c, http.StatusOK, out)
}

// uid：uid（见实现）。
func (h handler) uid(c *gin.Context) (int64, bool) {
	id, ok := h.currentUser(c)
	if !ok || id <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return 0, false
	}
	return id, true
}

// quota：quota（见实现）。
func (h handler) quota(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	q, err := h.service.Quota(c.Request.Context(), uid)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		slog.Error("fate quota failed", "error", err)
		return
	}
	response.Data(c, http.StatusOK, q)
}

// match：匹配。
func (h handler) match(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	var body MatchRequest
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	out, err := h.service.Match(c.Request.Context(), uid, body.PeerID, body.Gender, body.MinAge, body.MaxAge)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		slog.Error("fate match failed", "error", err)
		return
	}
	response.Data(c, http.StatusOK, out)
}

// unlockUnlimited：解锁Unlimited。
func (h handler) unlockUnlimited(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	var body UnlockRequest
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	out, err := h.service.UnlockUnlimited(c.Request.Context(), uid, body)
	if err != nil {
		var domain *Error
		if errors.As(err, &domain) {
			response.Error(c, domain.Status, domain.Code, domain.Message)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		slog.Error("fate unlock unlimited failed", "error", err)
		return
	}
	response.Data(c, http.StatusOK, out)
}

// records：records（见实现）。
func (h handler) records(c *gin.Context) {
	uid, ok := h.uid(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	out, err := h.service.Records(c.Request.Context(), uid, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		slog.Error("fate records failed", "error", err)
		return
	}
	response.Data(c, http.StatusOK, out)
}
