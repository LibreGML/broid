// Package gift owns the diamond gift economy: catalog reads, wallet reads
// and the idempotent send transaction. Money movement (recharge) lands in M8;
// balances start at zero.
package gift

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/gift/service.go — 业务服务（Service）：核心逻辑与事务；对 Handler 返回 (T, error)。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/gift/service.go
// 搜: 礼物 赠送 gift tim custom send failed chat persist 房间成员 GIFT_ROOM_MEMBER_REQUIRED BlockedEitherWay Catalog CatalogItem ChatGiftPersister CreditBalance DeductBalance EnsureWallet Error GiftByID IMSender InsertRecord Member...
// API: （本文件无直接路由字符串）
// ERR: GIFT_BLOCKED GIFT_NOT_FOUND GIFT_RECEIVER_INVALID GIFT_RECEIVER_REQUIRED GIFT_RETRY_CONFLICT GIFT_ROOM_MEMBER_REQUIRED GIFT_SELF_FORBIDDEN GIFT_WALLET_INVARIANT IDEMPOTENCY_CONFLICT INSUFFICIENT_BALANCE USER_NOT_FOUND VALIDATION_FAILED WELFARE_DAILY_LIMIT
var (
	ErrGiftNotFound        = &Error{Status: http.StatusNotFound, Code: "GIFT_NOT_FOUND", Message: "礼物不存在或已下架"}
	ErrInvalidCount        = &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "赠送数量不合法"}
	ErrInvalidRequest      = &Error{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "请求参数不合法"}
	ErrNotRoomMember       = &Error{Status: http.StatusForbidden, Code: "GIFT_ROOM_MEMBER_REQUIRED", Message: "只有房间成员可以赠送礼物"}
	ErrReceiverNotMember   = &Error{Status: http.StatusConflict, Code: "GIFT_RECEIVER_INVALID", Message: "收礼对象不在该房间"}
	ErrInsufficientBalance = &Error{Status: http.StatusConflict, Code: "INSUFFICIENT_BALANCE", Message: "U币余额不足，请先充值"}
	ErrWelfareDailyLimit   = &Error{Status: http.StatusConflict, Code: "WELFARE_DAILY_LIMIT", Message: "福利U币每日限额10U，今日剩余不足完成本次消费，请充值U币或明日再试"}
	ErrReceiverRequired    = &Error{Status: http.StatusBadRequest, Code: "GIFT_RECEIVER_REQUIRED", Message: "请指定收礼对象"}
	ErrSelfGift            = &Error{Status: http.StatusBadRequest, Code: "GIFT_SELF_FORBIDDEN", Message: "不能给自己送礼物"}
	ErrBlockedPeer         = &Error{Status: http.StatusForbidden, Code: "GIFT_BLOCKED", Message: "双方存在拉黑关系，无法赠送礼物"}
	ErrRequestConflict     = &Error{Status: http.StatusConflict, Code: "IDEMPOTENCY_CONFLICT", Message: "请求标识已用于其它赠礼"}
	ErrWalletInvariant     = &Error{Status: http.StatusConflict, Code: "GIFT_WALLET_INVARIANT", Message: "钱包状态异常，请稍后重试"}
	errDuplicateRecord     = errors.New("gift: duplicate gift record")
	errDuplicateWallet     = errors.New("gift: duplicate wallet row")
)

// IMSender 接口：IMSender（见实现）（≈ Java interface）。
type IMSender interface {
	SendCustomC2C(fromBusinessID, toBusinessID int64, data []byte, desc string) error
}

// ChatGiftPersister 接口：Chat礼物Persister（≈ Java interface）。
type ChatGiftPersister interface {
	PersistGiftCard(ctx context.Context, senderID, receiverID int64, payload map[string]any) error
}

// Error 失败响应：{error:{code,message,details,requestId}}。
type Error struct {
	Status  int
	Code    string
	Message string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *Error) Error() string { return e.Message }

// welfareDailyLimitError：福利池DailyLimit错误。
func welfareDailyLimitError(need int64) *Error {
	msg := fmt.Sprintf(
		"福利U币每日限额%dU，今日剩余不足完成本次消费（需%dU），请充值U币或明日再试",
		walletpkg.WelfareDailyCap, need,
	)
	return &Error{Status: http.StatusConflict, Code: "WELFARE_DAILY_LIMIT", Message: msg}
}

// Membership 接口：Membership（见实现）（≈ Java interface）。
type Membership interface {
	ActiveMemberID(ctx context.Context, roomID, userID int64) (int64, error)
	RoomMemberActive(ctx context.Context, roomID, memberID int64) (bool, error)
	AppendGiftAudit(ctx context.Context, roomID, senderMemberID int64, receiverMemberID *int64, giftName string, count int, giftID int64, giftCode, animationURL, recordNo string) error
}

// Store 接口：Store（见实现）（≈ Java interface）。
type Store interface {
	Catalog(ctx context.Context) ([]ugb.Gift, error)
	GiftByID(ctx context.Context, giftID int64) (*ugb.Gift, error)
	RecordByNo(ctx context.Context, recordNo string) (*ugb.GiftRecord, error)
	ResolveReceiver(ctx context.Context, roomID, memberID, userID int64) (int64, int64, error)
	RecentRecords(ctx context.Context, limit int) ([]RecentRecordRow, error)
	EnsureWallet(ctx context.Context, userID int64) error
	WalletForUpdate(ctx context.Context, userID int64) (*ugb.Wallet, error)
	DeductBalance(ctx context.Context, userID, amount int64) (bool, error)
	CreditBalance(ctx context.Context, userID, amount int64) error
	BlockedEitherWay(ctx context.Context, userA, userB int64) (bool, error)
	InsertRecord(ctx context.Context, record *ugb.GiftRecord) error
	Transact(ctx context.Context, fn func(store Store) error) error
}

// RecentRecordRow 结构体：RecentRecordRow（见实现）。
type RecentRecordRow struct {
	ID             int64     `gorm:"column:id"`
	RecordNo       string    `gorm:"column:record_no"`
	RoomID         int64     `gorm:"column:room_id"`
	RoomTitle      *string   `gorm:"column:roomTitle"`
	SenderUserID   int64     `gorm:"column:sender_user_id"`
	SenderNickname *string   `gorm:"column:senderNickname"`
	GiftName       string    `gorm:"column:gift_name"`
	GiftCount      int       `gorm:"column:gift_count"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

// gormStore 结构体：gormStore（见实现）。
type gormStore struct{ db *gorm.DB }

// ResolveReceiver：ResolveReceiver（见实现）。
func (s gormStore) ResolveReceiver(ctx context.Context, roomID, memberID, userID int64) (int64, int64, error) {
	if roomID > 0 {
		if memberID == 0 && userID == 0 {
			return 0, 0, nil
		}
		var member legacy.PartyMember
		q := s.db.WithContext(ctx).Table("PartyMember AS m").Select("m.*").
			Joins("JOIN User u ON u.id = m.userId AND u.status = ?", "ACTIVE").
			Where("m.roomId = ? AND m.status = ?", roomID, "ACTIVE")
		if memberID > 0 {
			q = q.Where("m.id = ?", memberID)
		} else {
			q = q.Where("m.userId = ?", userID)
		}
		if err := q.Take(&member).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, ErrReceiverNotMember
		} else if err != nil {
			return 0, 0, err
		}
		if userID > 0 && userID != member.UserID {
			return 0, 0, ErrInvalidRequest
		}
		return member.UserID, member.ID, nil
	}
	if memberID != 0 || userID <= 0 {
		return 0, 0, ErrReceiverRequired
	}
	var count int64
	if err := s.db.WithContext(ctx).Table("User").Where("id = ? AND status = ?", userID, "ACTIVE").Count(&count).Error; err != nil {
		return 0, 0, err
	}
	if count != 1 {
		return 0, 0, &Error{Status: http.StatusNotFound, Code: "USER_NOT_FOUND", Message: "收礼用户不存在"}
	}
	return userID, 0, nil
}

// sameGiftRequest：same礼物Request。
func sameGiftRequest(row *ugb.GiftRecord, actor int64, request SendRequest) bool {
	memberID, userID := int64(0), int64(0)
	if row.ReceiverMemberID != nil {
		memberID = *row.ReceiverMemberID
	}
	if row.ReceiverUserID != nil {
		userID = *row.ReceiverUserID
	}
	expectedUser := request.ReceiverUserID
	if expectedUser == actor {
		expectedUser = 0
	}
	return row.SenderUserID == actor && row.RoomID == request.RoomID && row.GiftID == request.GiftID && row.GiftCount == request.Count && memberID == request.ReceiverMemberID && userID == expectedUser
}

// New 构造本包服务实例（类似构造方法）。
func New(db *gorm.DB) Store { return gormStore{db: db} }

// Transact：Transact（见实现）。
func (s gormStore) Transact(ctx context.Context, fn func(store Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormStore{db: tx})
	})
}

// Catalog：目录。
func (s gormStore) Catalog(ctx context.Context) ([]ugb.Gift, error) {
	var gifts []ugb.Gift
	err := s.db.WithContext(ctx).
		Where("status = ?", 1).
		Order("sort_order ASC").Order("id ASC").
		Find(&gifts).Error
	return gifts, err
}

// GiftByID：礼物ByID。
func (s gormStore) GiftByID(ctx context.Context, giftID int64) (*ugb.Gift, error) {
	var gift ugb.Gift
	err := s.db.WithContext(ctx).Where("id = ? AND status = ?", giftID, 1).Take(&gift).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gift, nil
}

// RecordByNo：RecordByNo（见实现）。
func (s gormStore) RecordByNo(ctx context.Context, recordNo string) (*ugb.GiftRecord, error) {
	var record ugb.GiftRecord
	err := s.db.WithContext(ctx).Where("record_no = ?", recordNo).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// RecentRecords joins the latest gift ledger rows with shared User/PartyRoom
// rows for the home banner strip. Only OPEN+PUBLIC rooms are joinable for
// "去围观"; CLOSED/PRIVATE gifts stay in the ledger but never surface here.
// Read-only, never mutates shared tables.
// RecentRecords：RecentRecords（见实现）。
func (s gormStore) RecentRecords(ctx context.Context, limit int) ([]RecentRecordRow, error) {
	var rows []RecentRecordRow
	cutoff := time.Now().Add(-recentGiftMaxAge)
	err := s.db.WithContext(ctx).
		Table("ugb_gift_record r").
		Select("r.id, r.record_no, r.room_id, p.title AS roomTitle, r.sender_user_id, u.nickname AS senderNickname, r.gift_name, r.gift_count, r.created_at").
		Joins("INNER JOIN `PartyRoom` p ON p.id = r.room_id AND p.status = ? AND p.visibility = ?", "OPEN", "PUBLIC").
		Joins("LEFT JOIN `User` u ON u.id = r.sender_user_id").
		Where("r.created_at >= ?", cutoff).
		Order("r.id DESC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// EnsureWallet lazily creates the starter wallet (1000 U币) if missing.
// EnsureWallet：确保钱包。
func (s gormStore) EnsureWallet(ctx context.Context, userID int64) error {
	return ugb.EnsureWallet(ctx, s.db, userID)
}

// WalletForUpdate：钱包For更新。
func (s gormStore) WalletForUpdate(ctx context.Context, userID int64) (*ugb.Wallet, error) {
	var wallet ugb.Wallet
	err := s.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ?", userID).
		Take(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

// DeductBalance：DeductBalance（见实现）。
func (s gormStore) DeductBalance(ctx context.Context, userID, amount int64) (bool, error) {
	result := s.db.WithContext(ctx).Model(&ugb.Wallet{}).
		Where("user_id = ? AND balance_diamond >= ?", userID, amount).
		Update("balance_diamond", gorm.Expr("balance_diamond - ?", amount))
	return result.RowsAffected == 1, result.Error
}

// CreditBalance adds U币 (balance_diamond) to the receiver wallet (gift income).
// Requires the locked wallet row to exist (RowsAffected == 1).
// CreditBalance：入账Balance。
func (s gormStore) CreditBalance(ctx context.Context, userID, amount int64) error {
	if amount <= 0 {
		return ErrInvalidRequest
	}
	result := s.db.WithContext(ctx).Exec(
		`UPDATE ugb_wallet SET balance_diamond = balance_diamond + ?, updated_at = NOW(3) WHERE user_id = ?`,
		amount, userID,
	)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrWalletInvariant
	}
	return nil
}

// BlockedEitherWay：BlockedEitherWay（见实现）。
func (s gormStore) BlockedEitherWay(ctx context.Context, userA, userB int64) (bool, error) {
	if userA <= 0 || userB <= 0 || userA == userB {
		return false, nil
	}
	var count int64
	err := s.db.WithContext(ctx).Table("BlockRelation").Where(
		"(blockerId = ? AND blockedId = ?) OR (blockerId = ? AND blockedId = ?)",
		userA, userB, userB, userA,
	).Count(&count).Error
	return count > 0, err
}

// InsertRecord：InsertRecord（见实现）。
func (s gormStore) InsertRecord(ctx context.Context, record *ugb.GiftRecord) error {
	err := s.db.WithContext(ctx).Create(record).Error
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return errDuplicateRecord
		}
		return err
	}
	return nil
}

// Service 业务服务（类似 Spring @Service），一般持有 *gorm.DB。
type Service struct {
	store      Store
	membership Membership
	notices    *notice.Publisher
	im         IMSender
	chat       ChatGiftPersister
	db         *gorm.DB // optional: resolve room member → user for notices
}

// NewService 构造器（类似构造方法 / Bean 工厂）。
func NewService(store Store, membership Membership) *Service {
	return &Service{store: store, membership: membership}
}

// SetNotices：设置Notices。
func (s *Service) SetNotices(p *notice.Publisher, db *gorm.DB) {
	s.notices = p
	s.db = db
}

// SetIM：设置IM。
func (s *Service) SetIM(im IMSender) { s.im = im }

// SetChat：设置Chat。
func (s *Service) SetChat(chat ChatGiftPersister) { s.chat = chat }

// CatalogItem 结构体：目录道具。
type CatalogItem struct {
	ID           string `json:"id"`
	GiftCode     string `json:"giftCode"`
	Name         string `json:"name"`
	PriceDiamond int64  `json:"priceDiamond"`
	IconURL      string `json:"iconUrl"`
	AnimationURL string `json:"animationUrl"`
}

// Catalog：目录。
func (s *Service) Catalog(ctx context.Context) ([]CatalogItem, error) {
	gifts, err := s.store.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]CatalogItem, 0, len(gifts))
	for _, gift := range gifts {
		items = append(items, CatalogItem{
			ID:           strconv.FormatInt(gift.ID, 10),
			GiftCode:     gift.GiftCode,
			Name:         gift.Name,
			PriceDiamond: gift.PriceDiamond,
			IconURL:      gift.IconURL,
			AnimationURL: gift.AnimationURL,
		})
	}
	return items, nil
}

// RecentGiftItem 结构体：Recent礼物道具。
type RecentGiftItem struct {
	RecordNo       string `json:"recordNo"`
	RoomID         string `json:"roomId"`
	RoomTitle      string `json:"roomTitle"`
	SenderNickname string `json:"senderNickname"`
	GiftName       string `json:"giftName"`
	GiftCount      int    `json:"giftCount"`
	CreatedAt      string `json:"createdAt"`
	Joinable       bool   `json:"joinable"`
}

// recentGiftMaxAge drops stale ledger rows so home/mine banners never replay
// days-old gifts. Multi-room sends still share one feed; clients queue one-shot.
const recentGiftMaxAge = 2 * time.Hour

// Recent：Recent（见实现）。
func (s *Service) Recent(ctx context.Context, limit int) ([]RecentGiftItem, error) {
	rows, err := s.store.RecentRecords(ctx, limit)
	if err != nil {
		return nil, err
	}
	cutoff := time.Now().Add(-recentGiftMaxAge)
	items := make([]RecentGiftItem, 0, len(rows))
	for _, row := range rows {
		if row.CreatedAt.Before(cutoff) {
			continue
		}
		item := RecentGiftItem{
			RecordNo:  row.RecordNo,
			RoomID:    strconv.FormatInt(row.RoomID, 10),
			GiftName:  row.GiftName,
			GiftCount: row.GiftCount,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
			Joinable:  true,
		}
		if row.RoomTitle != nil {
			item.RoomTitle = *row.RoomTitle
		}
		if row.SenderNickname != nil {
			item.SenderNickname = *row.SenderNickname
		}
		items = append(items, item)
	}
	return items, nil
}

// WalletBalance is the caller's dual-pool U币 snapshot.
// WalletBalance 结构体：钱包Balance。
type WalletBalance struct {
	UserID             string `json:"userId"`
	BalanceU           int64  `json:"balanceU"`
	BalanceDiamond     int64  `json:"balanceDiamond"` // 同 balanceU，过渡兼容
	BalanceWelfare     int64  `json:"balanceWelfare"`
	BalancePaid        int64  `json:"balancePaid"`
	TodayWelfareLeft   int64  `json:"todayWelfareLeft"`
	TodayWelfareCap    int64  `json:"todayWelfareCap"`
}

// Wallet 用户钻石钱包余额行。
func (s *Service) Wallet(ctx context.Context, userID int64) (WalletBalance, error) {
	if err := s.store.EnsureWallet(ctx, userID); err != nil {
		return WalletBalance{}, err
	}
	if gs, ok := s.store.(gormStore); ok {
		snap, err := walletpkg.SnapshotTx(ctx, gs.db, userID, false, time.Now())
		if err != nil {
			return WalletBalance{}, err
		}
		return WalletBalance{
			UserID:           strconv.FormatInt(userID, 10),
			BalanceU:         snap.Total(),
			BalanceDiamond:   snap.Total(),
			BalanceWelfare:   snap.Welfare,
			BalancePaid:      snap.Paid,
			TodayWelfareLeft: snap.TodayWelfareLeft,
			TodayWelfareCap:  snap.TodayWelfareCap,
		}, nil
	}
	w, err := s.store.WalletForUpdate(ctx, userID)
	if err != nil {
		return WalletBalance{}, err
	}
	if w == nil {
		return WalletBalance{}, errDuplicateWallet
	}
	return WalletBalance{
		UserID:         strconv.FormatInt(userID, 10),
		BalanceU:       w.BalanceDiamond,
		BalanceDiamond: w.BalanceDiamond,
		BalanceWelfare: w.BalanceWelfare,
		BalancePaid:    w.BalancePaid,
	}, nil
}

// SendRequest 结构体：发送Request。
type SendRequest struct {
	RoomID           int64
	GiftID           int64
	Count            int
	ReceiverMemberID int64 // 0 = send to the room (room gifts)
	ReceiverUserID   int64 // private-chat / direct user target; preferred for notices
	RequestID        string
}

// SendResult 结构体：发送Result。
type SendResult struct {
	RecordNo       string `json:"recordNo"`
	BalanceU       int64  `json:"balanceU"`
	BalanceDiamond int64  `json:"balanceDiamond"` // 同 balanceU
	WelfareDebit   int64  `json:"welfareDebit,omitempty"`
	PaidDebit      int64  `json:"paidDebit,omitempty"`
	GiftName       string `json:"giftName"`
	GiftCount      int    `json:"giftCount"`
	TotalU         int64  `json:"totalU"`
	TotalDiamond   int64  `json:"totalDiamond"` // 同 totalU
	CreditedU      int64  `json:"creditedU"`
	ReceiverUserID string `json:"receiverUserId,omitempty"`
	GiftID         string `json:"giftId,omitempty"`
	GiftCode       string `json:"giftCode,omitempty"`
	AnimationURL   string `json:"animationUrl,omitempty"`
}

// Send settles one gift inside a single locked transaction: wallet row lock,
// idempotency lookup, membership checks, balance check, deduction, receiver
// U币 credit and ledger insert. TIM / notices afterwards are best-effort.
// Send：发送。
func (s *Service) Send(ctx context.Context, userID int64, request SendRequest) (SendResult, error) {
	return s.send(ctx, userID, request, true)
}

// send：发送。
func (s *Service) send(ctx context.Context, userID int64, request SendRequest, retryDuplicate bool) (SendResult, error) {
	if request.Count < 1 || request.Count > 999 || request.RequestID == "" || len(request.RequestID) > 64 {
		return SendResult{}, ErrInvalidCount
	}
	if _, err := securityops.RequireRequestID(request.RequestID); err != nil {
		return SendResult{}, ErrInvalidRequest
	}
	if request.RoomID == 0 {
		if request.ReceiverUserID <= 0 {
			return SendResult{}, ErrReceiverRequired
		}
		if request.ReceiverUserID == userID {
			return SendResult{}, ErrSelfGift
		}
	}
	operationParameters := request
	var result SendResult
	var replayed bool
	var senderMemberID int64
	var giftCode string
	var giftID int64
	var animationURL string
	var settledReceiverUID int64
	settleErr := s.store.Transact(ctx, func(store Store) error {
		mutated := false
		settle := func(operationID int64) (SendResult, error) {
			mutated = true
			err := func() error {
				// 先解析房间/收礼人，再锁钱包，最后重读礼物价：扣款只用库内最新 price_diamond。
				if request.RoomID > 0 {
					var err error
					senderMemberID, err = s.membership.ActiveMemberID(ctx, request.RoomID, userID)
					if err != nil {
						return err
					}
					if request.ReceiverMemberID > 0 {
						receiverActive, err := s.membership.RoomMemberActive(ctx, request.RoomID, request.ReceiverMemberID)
						if err != nil {
							return err
						}
						if !receiverActive {
							return ErrReceiverNotMember
						}
					}
				} else {
					senderMemberID = 0
				}
				wantReceiver := request.ReceiverMemberID > 0 || request.ReceiverUserID > 0
				receiverUID, receiverMemberID, err := store.ResolveReceiver(ctx, request.RoomID, request.ReceiverMemberID, request.ReceiverUserID)
				if err != nil {
					return err
				}
				if receiverUID == userID {
					return ErrSelfGift
				}
				// Room public-screen gifts may omit a receiver (coins burn by design).
				// Any explicit target must resolve to a real peer.
				if wantReceiver && receiverUID <= 0 {
					return ErrReceiverNotMember
				}
				if receiverUID > 0 {
					blocked, err := store.BlockedEitherWay(ctx, userID, receiverUID)
					if err != nil {
						return err
					}
					if blocked {
						return ErrBlockedPeer
					}
				}
				request.ReceiverUserID, request.ReceiverMemberID = receiverUID, receiverMemberID
				walletIDs := []int64{userID}
				if receiverUID > 0 {
					walletIDs = append(walletIDs, receiverUID)
				}
				sort.Slice(walletIDs, func(i, j int) bool { return walletIDs[i] < walletIDs[j] })
				var wallet *ugb.Wallet
				var receiverWalletBefore int64
				for _, id := range walletIDs {
					// Initialization takes an exclusive duplicate-key lock too; all wallet
					// acquisition follows the same order, including opposing gifts.
					if err := store.EnsureWallet(ctx, id); err != nil {
						return err
					}
					locked, err := store.WalletForUpdate(ctx, id)
					if err != nil {
						return err
					}
					if locked == nil {
						return errDuplicateWallet
					}
					if id == userID {
						wallet = locked
					}
					if id == receiverUID {
						receiverWalletBefore = locked.BalanceDiamond
					}
				}
				if existing, err := store.RecordByNo(ctx, request.RequestID); err != nil {
					return err
				} else if existing != nil {
					if !sameGiftRequest(existing, userID, request) {
						return ErrRequestConflict
					}
					result = resultFromRecord(existing, wallet.BalanceDiamond)
					replayed = true
					return nil
				}
				// 钱包已锁后再读价：禁止客户端传价；禁止浮点；溢出在乘法前拦截。
				gift, err := store.GiftByID(ctx, request.GiftID)
				if err != nil {
					return err
				}
				if gift == nil || gift.PriceDiamond <= 0 || gift.PriceDiamond > math.MaxInt64/int64(request.Count) {
					return ErrGiftNotFound
				}
				giftCode = gift.GiftCode
				giftID = gift.ID
				animationURL = gift.AnimationURL
				total := gift.PriceDiamond * int64(request.Count)
				if total <= 0 {
					return ErrGiftNotFound
				}
				senderBefore := wallet.BalanceDiamond
				if senderBefore < total {
					return ErrInsufficientBalance
				}
				gs, isGorm := store.(gormStore)
				var spend walletpkg.SpendResult
				if isGorm {
					var err error
					spend, err = walletpkg.Spend(ctx, gs.db, userID, total, walletpkg.DayKey(time.Now()), "GIFT_SEND", request.RequestID, &operationID)
					if errors.Is(err, walletpkg.ErrWelfareDailyLimited) {
						return welfareDailyLimitError(total)
					}
					if errors.Is(err, walletpkg.ErrInsufficient) {
						return ErrInsufficientBalance
					}
					if err != nil {
						return err
					}
				} else {
					deducted, err := store.DeductBalance(ctx, userID, total)
					if err != nil {
						return err
					}
					if !deducted {
						return ErrInsufficientBalance
					}
					spend = walletpkg.SpendResult{
						PaidDebit: total, WelfareAfter: 0, PaidAfter: senderBefore - total,
					}
				}
				var credited int64
				var receiverUserPtr *int64
				if receiverUID > 0 {
					// 按来源入账：A 花福利 → B 加福利；A 花充值 → B 加充值。
					credited = total
					if isGorm {
						if spend.WelfareDebit > 0 {
							if _, err := walletpkg.CreditWelfare(ctx, gs.db, receiverUID, spend.WelfareDebit, "GIFT_RECEIVE", request.RequestID+":W", &operationID); err != nil {
								return err
							}
						}
						if spend.PaidDebit > 0 {
							if _, err := walletpkg.CreditPaid(ctx, gs.db, receiverUID, spend.PaidDebit, "GIFT_RECEIVE", request.RequestID+":P", &operationID); err != nil {
								return err
							}
						}
					} else if err := store.CreditBalance(ctx, receiverUID, credited); err != nil {
						return err
					}
					receiverUserPtr = &receiverUID
					settledReceiverUID = receiverUID
				}
				var receiverMemberPtr *int64
				if request.ReceiverMemberID > 0 {
					receiverMemberPtr = &request.ReceiverMemberID
				}
				record := &ugb.GiftRecord{
					RecordNo: request.RequestID, RoomID: request.RoomID, SenderUserID: userID,
					ReceiverMemberID: receiverMemberPtr, ReceiverUserID: receiverUserPtr,
					GiftID: gift.ID, GiftName: gift.Name,
					GiftCount: request.Count, UnitPrice: gift.PriceDiamond, TotalDiamond: total,
					CreditedSilver: credited, CreatedAt: time.Now().UTC(),
				}
				if err := store.InsertRecord(ctx, record); err != nil {
					return err // A duplicate must roll back every preceding asset mutation.
				}
				updatedTotal := spend.TotalAfter()
				if !isGorm {
					updated, err := store.WalletForUpdate(ctx, userID)
					if err != nil {
						return err
					}
					if updated == nil {
						return errDuplicateWallet
					}
					if updated.BalanceDiamond != senderBefore-total {
						return ErrWalletInvariant
					}
					updatedTotal = updated.BalanceDiamond
				} else if updatedTotal != senderBefore-total {
					return ErrWalletInvariant
				}
				if settledReceiverUID > 0 && !isGorm {
					recvAfter, err := store.WalletForUpdate(ctx, settledReceiverUID)
					if err != nil {
						return err
					}
					if recvAfter == nil || recvAfter.BalanceDiamond != receiverWalletBefore+credited {
						return ErrWalletInvariant
					}
				}
				result = SendResult{
					RecordNo: request.RequestID,
					BalanceU: updatedTotal, BalanceDiamond: updatedTotal,
					GiftName: gift.Name, GiftCount: request.Count,
					TotalU: total, TotalDiamond: total, CreditedU: credited,
					GiftID: strconv.FormatInt(gift.ID, 10), GiftCode: gift.GiftCode,
					AnimationURL: gift.AnimationURL,
					WelfareDebit: spend.WelfareDebit, PaidDebit: spend.PaidDebit,
				}
				if settledReceiverUID > 0 {
					result.ReceiverUserID = strconv.FormatInt(settledReceiverUID, 10)
				}
				return nil
			}()
			return result, err
		}
		var operationErr error
		if gs, ok := store.(gormStore); ok {
			result, operationErr = securityops.Execute(gs.db.WithContext(ctx), userID, "GIFT", operationParameters.RequestID, operationParameters, settle)
			if !mutated {
				replayed = true
			}
		} else {
			result, operationErr = settle(0)
		}
		if errors.Is(operationErr, securityops.ErrConflict) {
			return ErrRequestConflict
		}
		return operationErr
	})
	var transient *mysql.MySQLError
	retryable := errors.Is(settleErr, errDuplicateRecord) || (errors.As(settleErr, &transient) && (transient.Number == 1213 || transient.Number == 1205))
	if retryable {
		if retryDuplicate {
			return s.send(ctx, userID, operationParameters, false)
		}
		// 锁冲突且重试后仍失败：同一个 RequestID 的并发请求落在别的 actor 上，
		// 语义是「请求标识已用于其它操作」而不是「稍后重试」。幂等键冲突优先。
		if !errors.Is(settleErr, errDuplicateRecord) {
			return SendResult{}, ErrRequestConflict
		}
		return SendResult{}, &Error{Status: http.StatusConflict, Code: "GIFT_RETRY_CONFLICT", Message: "赠礼处理中，请稍后重试"}
	}
	if settleErr != nil {
		return SendResult{}, settleErr
	}
	var receiverMemberID *int64
	if request.ReceiverMemberID > 0 {
		receiverMemberID = &request.ReceiverMemberID
	}
	if !replayed {
		if request.RoomID > 0 {
			if err := s.membership.AppendGiftAudit(ctx, request.RoomID, senderMemberID, receiverMemberID, result.GiftName, result.GiftCount, giftID, giftCode, animationURL, result.RecordNo); err != nil {
				slog.Warn("gift audit append failed", "recordNo", result.RecordNo, "error", err)
			}
		}
		recvUID := settledReceiverUID
		if recvUID <= 0 && request.ReceiverUserID > 0 {
			recvUID = request.ReceiverUserID
		}
		if s.notices != nil && recvUID > 0 && recvUID != userID {
			nick := s.notices.Nickname(ctx, userID)
			body := fmt.Sprintf("%s 送你 %s×%d", nick, result.GiftName, result.GiftCount)
			refType, refID := "user", strconv.FormatInt(userID, 10)
			if request.RoomID > 0 {
				refType, refID = "room", strconv.FormatInt(request.RoomID, 10)
			}
			s.notices.Notify(ctx, notice.Event{
				UserID: recvUID, Category: ugb.CategorySocial, EventType: ugb.EventGiftReceived,
				Title: "收到礼物", Content: body,
				ActorUserID: userID, RefType: refType, RefID: refID,
			})
		}
		if request.RoomID == 0 && recvUID > 0 && recvUID != userID {
			card := map[string]any{
				"type": "ugb_gift", "giftId": strconv.FormatInt(giftID, 10), "giftCode": giftCode,
				"giftName": result.GiftName, "giftCount": result.GiftCount,
				"totalU": result.TotalU, "totalDiamond": result.TotalDiamond, "creditedU": result.CreditedU,
				"recordNo": result.RecordNo, "iconKey": giftCode, "animationUrl": animationURL,
			}
			if s.chat != nil {
				if err := s.chat.PersistGiftCard(ctx, userID, recvUID, card); err != nil {
					slog.Warn("gift chat persist failed", "recordNo", result.RecordNo, "error", err)
				}
			}
			if s.im != nil {
				payload, _ := json.Marshal(card)
				desc := fmt.Sprintf("送你%s×%d", result.GiftName, result.GiftCount)
				if err := s.im.SendCustomC2C(userID, recvUID, payload, desc); err != nil {
					slog.Warn("gift tim custom send failed", "recordNo", result.RecordNo, "error", err)
				}
			}
		}
	}
	return result, nil
}

// resultFromRecord：resultFromRecord（见实现）。
func resultFromRecord(record *ugb.GiftRecord, balance int64) SendResult {
	out := SendResult{
		RecordNo: record.RecordNo,
		BalanceU: balance, BalanceDiamond: balance,
		GiftName: record.GiftName, GiftCount: record.GiftCount,
		TotalU: record.TotalDiamond, TotalDiamond: record.TotalDiamond,
		CreditedU: record.CreditedSilver, GiftID: strconv.FormatInt(record.GiftID, 10),
	}
	if record.ReceiverUserID != nil && *record.ReceiverUserID > 0 {
		out.ReceiverUserID = strconv.FormatInt(*record.ReceiverUserID, 10)
	}
	return out
}
