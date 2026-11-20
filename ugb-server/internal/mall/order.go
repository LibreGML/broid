package mall

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	walletpkg "github.com/yougeban/ugb-server/internal/wallet"
)

// 文件 ugb-server/internal/mall/order.go — 本文件职责：订单（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/order.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable AdminRefundOrder AdminShipOrder Buy OrderDetail Orders RefundResult
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
var errNoDB = errors.New("mall: database not configured")

// requireDB：要求DB。
func (s *Service) requireDB() (*gorm.DB, error) {
	if s.db == nil {
		return nil, errNoDB
	}
	return s.db, nil
}

// Buy deducts U币 and creates a PAID order. 价格、拆分、应付全部服务端计算。
//   - OFFICIAL（UGB 商城）：allow_welfare=1 时福利优先（日限额）后充值；无应付。
//   - MERCHANT（周边商家）：仅充值池 DebitPaidOnly；同事务写 ugb_mall_merchant_payable。
//
// 幂等：requestId 落 (user_id, request_id) 唯一键；重放返回原单。防超卖：stock >= qty 条件更新。
// Buy：Buy（见实现）。
func (s *Service) Buy(ctx context.Context, userID int64, req BuyRequest) (BuyResult, error) {
	db, err := s.requireDB()
	if err != nil {
		return BuyResult{}, err
	}
	requestID, idErr := securityops.RequireRequestID(strings.TrimSpace(req.RequestID))
	if idErr != nil {
		return BuyResult{}, &serviceError{status: 400, code: "VALIDATION_FAILED", message: "请求标识不能为空"}
	}
	productID, err := strconv.ParseInt(strings.TrimSpace(req.ProductID), 10, 64)
	if err != nil || productID <= 0 {
		return BuyResult{}, errProductNotFound
	}
	payWith := strings.ToUpper(strings.TrimSpace(req.PayWith))
	if payWith == "" || payWith == "U" || payWith == "UCOIN" {
		payWith = payDiamond
	}
	if payWith != payDiamond {
		return BuyResult{}, errPayMethod
	}
	qty := req.Qty
	if qty == 0 {
		qty = 1
	}
	if qty < 1 || qty > maxOrderQty {
		return BuyResult{}, errQtyInvalid
	}
	var addressID int64
	if raw := strings.TrimSpace(req.AddressID); raw != "" {
		addressID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || addressID <= 0 {
			return BuyResult{}, errAddressInvalid
		}
	}
	// 幂等参数只含客户端可控字段；金额不参与（服务端定价）。
	params := struct {
		ProductID int64 `json:"productId"`
		Qty       int   `json:"qty"`
		AddressID int64 `json:"addressId"`
	}{productID, qty, addressID}

	var result BuyResult
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if prev, ok, err := findOrderByRequest(ctx, tx, userID, requestID); err != nil {
			return err
		} else if ok {
			if prev.ProductID != productID || max(prev.Qty, 1) != qty {
				return &serviceError{status: 409, code: "IDEMPOTENCY_CONFLICT", message: "请求标识已用于其它操作"}
			}
			result = buyResultFromOrder(prev)
			result.Replayed = true
			return fillBalances(ctx, tx, userID, &result)
		}
		settle := func(operationID int64) (BuyResult, error) {
			var opID *int64
			if operationID > 0 {
				opID = &operationID
			}
			return s.settleBuy(ctx, tx, userID, requestID, productID, qty, addressID, payWith, opID)
		}
		var opErr error
		result, opErr = securityops.Execute(tx.WithContext(ctx), userID, "BUY", requestID, params, settle)
		if errors.Is(opErr, securityops.ErrConflict) {
			return &serviceError{status: 409, code: "IDEMPOTENCY_CONFLICT", message: "请求标识已用于其它操作"}
		}
		return opErr
	})
	if err != nil {
		return BuyResult{}, err
	}
	if s.notices != nil && !result.Replayed {
		s.notices.Notify(ctx, notice.Event{
			UserID: userID, Category: ugb.CategoryAsset, EventType: ugb.EventMallOrder,
			Title: "商城订单", Content: fmt.Sprintf("已购买「%s」×%d，等待发货", result.Title, max(result.Qty, 1)),
			RefType: "mall", RefID: result.OrderID,
		})
	}
	return result, nil
}

// settleBuy：结算Buy。
func (s *Service) settleBuy(ctx context.Context, tx *gorm.DB, userID int64, requestID string, productID int64, qty int, addressID int64, payWith string, opID *int64) (BuyResult, error) {
	if err := ugb.EnsureWallet(ctx, tx, userID); err != nil {
		return BuyResult{}, err
	}
	var product ugb.MallProduct
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = ?", productID, "ACTIVE").Take(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BuyResult{}, errProductNotFound
	}
	if err != nil {
		return BuyResult{}, err
	}
	var shop ugb.MallShop
	if err := tx.WithContext(ctx).Where("id = ?", product.ShopID).Take(&shop).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return BuyResult{}, errProductNotFound
		}
		return BuyResult{}, err
	}
	if !shopBuyable(&shop) {
		return BuyResult{}, errShopNotBuyable
	}
	if product.Stock < qty {
		return BuyResult{}, errProductSoldOut
	}
	if product.PriceDiamond <= 0 {
		return BuyResult{}, errProductNotFound
	}
	amount := product.PriceDiamond * int64(qty)
	addr, err := resolveOrderAddress(ctx, tx, userID, addressID)
	if err != nil {
		return BuyResult{}, err
	}

	var spend walletpkg.SpendResult
	if shopPaidOnly(&shop) {
		w, err := walletpkg.Lock(ctx, tx, userID)
		if err != nil {
			return BuyResult{}, err
		}
		if err := CheckPaidOnly(w.BalancePaid, amount); err != nil {
			return BuyResult{}, err
		}
		spend, err = walletpkg.DebitPaidOnly(ctx, tx, userID, amount, "MALL_BUY", requestID, opID)
		if errors.Is(err, walletpkg.ErrInsufficient) {
			return BuyResult{}, errMerchantPaidShort
		}
		if err != nil {
			return BuyResult{}, err
		}
		// 与 Spend 口径一致：充值池消费同步扣减 VIP 赠币剩余，避免后续回收多扣。
		if err := walletpkg.ConsumeVipGiftRemaining(ctx, tx, userID, spend.PaidDebit); err != nil {
			return BuyResult{}, err
		}
	} else {
		spend, err = walletpkg.Spend(ctx, tx, userID, amount, walletpkg.DayKey(time.Now()), "MALL_BUY", requestID, opID)
		switch {
		case errors.Is(err, walletpkg.ErrWelfareDailyLimited):
			return BuyResult{}, errWelfareDailyCap
		case errors.Is(err, walletpkg.ErrInsufficient):
			return BuyResult{}, errBalanceShort
		case err != nil:
			return BuyResult{}, err
		}
	}

	res := tx.WithContext(ctx).Exec(
		`UPDATE ugb_mall_product SET sold = sold + ?, stock = stock - ?, updated_at = NOW(3)
		 WHERE id = ? AND stock >= ?`, qty, qty, product.ID, qty,
	)
	if res.Error != nil {
		return BuyResult{}, res.Error
	}
	if res.RowsAffected != 1 {
		return BuyResult{}, errProductSoldOut
	}

	now := time.Now().UTC()
	reqID := requestID
	order := &ugb.MallOrder{
		OrderNo:      newOrderNo(),
		UserID:       userID,
		ShopID:       shop.ID,
		ProductID:    product.ID,
		ProductTitle: product.Title,
		Qty:          qty,
		PayCurrency:  payWith,
		PayChannel:   collectWallet,
		Amount:       amount,
		AmountU:      amount,
		WelfareDebit: spend.WelfareDebit,
		PaidDebit:    spend.PaidDebit,
		RequestID:    &reqID,
		Status:       orderPaid,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if addr != nil {
		id := addr.ID
		order.AddressID = &id
		order.ReceiverName = addr.Name
		order.ReceiverPhone = addr.Phone
		order.ReceiverRegion = addr.Region
		order.ReceiverDetail = addr.Detail
	}
	var plan PayablePlan
	if shop.Kind == kindMerchant {
		order.CommissionBps = clampBps(shop.CommissionBps)
		plan = ComputePayable(amount, s.fenPerU, order.CommissionBps)
		order.PayableFen = plan.PayableFen
	}
	if err := tx.WithContext(ctx).Create(order).Error; err != nil {
		return BuyResult{}, err
	}
	if shop.Kind == kindMerchant {
		var merchantID int64
		if shop.MerchantID != nil {
			merchantID = *shop.MerchantID
		}
		row := &ugb.MallMerchantPayable{
			OrderID:       order.ID,
			ShopID:        shop.ID,
			MerchantID:    merchantID,
			AmountFen:     plan.PayableFen,
			CommissionFen: plan.CommissionFen,
			Status:        payablePending,
			Kind:          payableOrder,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := tx.WithContext(ctx).Create(row).Error; err != nil {
			return BuyResult{}, err
		}
	}
	result := buyResultFromOrder(order)
	result.ShopKind = shop.Kind
	result.ShopName = shop.Name
	result.BalanceWelfare = spend.WelfareAfter
	result.BalancePaid = spend.PaidAfter
	result.BalanceU = spend.TotalAfter()
	result.BalanceDiamond = result.BalanceU
	return result, nil
}

// findOrderByRequest：findOrderByRequest：find/订单/By/Request。
func findOrderByRequest(ctx context.Context, tx *gorm.DB, userID int64, requestID string) (*ugb.MallOrder, bool, error) {
	var row ugb.MallOrder
	err := tx.WithContext(ctx).Where("user_id = ? AND request_id = ?", userID, requestID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &row, true, nil
}

// fillBalances：fillBalances（见实现）。
func fillBalances(ctx context.Context, tx *gorm.DB, userID int64, r *BuyResult) error {
	var w ugb.Wallet
	if err := tx.WithContext(ctx).Where("user_id = ?", userID).Take(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	r.BalanceWelfare = w.BalanceWelfare
	r.BalancePaid = w.BalancePaid
	r.BalanceU = w.BalanceDiamond
	r.BalanceDiamond = w.BalanceDiamond
	return nil
}

// buyResultFromOrder：buyResultFromOrder：buy/Result/From/订单。
func buyResultFromOrder(o *ugb.MallOrder) BuyResult {
	amt := o.AmountU
	if amt <= 0 {
		amt = o.Amount
	}
	return BuyResult{
		OrderID:      strconv.FormatInt(o.ID, 10),
		OrderNo:      o.OrderNo,
		ProductID:    strconv.FormatInt(o.ProductID, 10),
		Title:        o.ProductTitle,
		Qty:          max(o.Qty, 1),
		PayCurrency:  o.PayCurrency,
		Amount:       amt,
		WelfareDebit: o.WelfareDebit,
		PaidDebit:    o.PaidDebit,
		ShopID:       strconv.FormatInt(o.ShopID, 10),
		Status:       o.Status,
		StatusLabel:  orderStatusLabel(o.Status),
	}
}

// resolveOrderAddress：指定 addressId 须属本人且未删除；未指定取默认地址；都没有则拒绝下单（实物必须有收货地址）。
func resolveOrderAddress(ctx context.Context, tx *gorm.DB, userID, addressID int64) (*ugb.MallUserAddress, error) {
	var row ugb.MallUserAddress
	q := tx.WithContext(ctx).Where("user_id = ? AND deleted_at IS NULL", userID)
	if addressID > 0 {
		q = q.Where("id = ?", addressID)
	} else {
		q = q.Order("is_default DESC, updated_at DESC")
	}
	err := q.Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if addressID > 0 {
			return nil, &serviceError{http.StatusBadRequest, "MALL_ADDRESS_NOT_FOUND", "收货地址不存在，请重新选择"}
		}
		return nil, &serviceError{http.StatusBadRequest, "MALL_ADDRESS_REQUIRED", "请先添加收货地址"}
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Orders：订单。
func (s *Service) Orders(ctx context.Context, userID int64) ([]OrderItem, error) {
	db, err := s.requireDB()
	if err != nil {
		return nil, err
	}
	var rows []ugb.MallOrder
	if err := db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Limit(50).Find(&rows).Error; err != nil {
		return nil, err
	}
	return s.decorateOrders(ctx, db, rows)
}

// OrderDetail：订单Detail。
func (s *Service) OrderDetail(ctx context.Context, userID, orderID int64) (OrderItem, error) {
	db, err := s.requireDB()
	if err != nil {
		return OrderItem{}, err
	}
	var row ugb.MallOrder
	err = db.WithContext(ctx).Where("id = ? AND user_id = ?", orderID, userID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return OrderItem{}, errOrderNotFound
	}
	if err != nil {
		return OrderItem{}, err
	}
	items, err := s.decorateOrders(ctx, db, []ugb.MallOrder{row})
	if err != nil {
		return OrderItem{}, err
	}
	return items[0], nil
}

// decorateOrders：decorate订单。
func (s *Service) decorateOrders(ctx context.Context, db *gorm.DB, rows []ugb.MallOrder) ([]OrderItem, error) {
	shopIDs := make([]int64, 0, len(rows))
	productIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		shopIDs = append(shopIDs, r.ShopID)
		productIDs = append(productIDs, r.ProductID)
	}
	shops := map[int64]ugb.MallShop{}
	icons := map[int64]string{}
	if len(rows) > 0 {
		var shopRows []ugb.MallShop
		if err := db.WithContext(ctx).Where("id IN ?", shopIDs).Find(&shopRows).Error; err != nil {
			return nil, err
		}
		for _, sh := range shopRows {
			shops[sh.ID] = sh
		}
		var prodRows []ugb.MallProduct
		if err := db.WithContext(ctx).Select("id", "icon_url").Where("id IN ?", productIDs).Find(&prodRows).Error; err != nil {
			return nil, err
		}
		for _, p := range prodRows {
			icons[p.ID] = p.IconURL
		}
	}
	out := make([]OrderItem, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		sh := shops[r.ShopID]
		amt := r.AmountU
		if amt <= 0 {
			amt = r.Amount
		}
		item := OrderItem{
			ID:             strconv.FormatInt(r.ID, 10),
			OrderNo:        r.OrderNo,
			ProductID:      strconv.FormatInt(r.ProductID, 10),
			Title:          r.ProductTitle,
			IconURL:        icons[r.ProductID],
			Qty:            max(r.Qty, 1),
			PayCurrency:    r.PayCurrency,
			Amount:         amt,
			WelfareDebit:   r.WelfareDebit,
			PaidDebit:      r.PaidDebit,
			Status:         r.Status,
			StatusLabel:    orderStatusLabel(r.Status),
			ShopID:         strconv.FormatInt(r.ShopID, 10),
			ShopName:       sh.Name,
			ShopKind:       sh.Kind,
			IsOfficial:     sh.Kind == kindOfficial,
			ReceiverName:   r.ReceiverName,
			ReceiverPhone:  r.ReceiverPhone,
			ReceiverRegion: r.ReceiverRegion,
			ReceiverDetail: r.ReceiverDetail,
			RefundReason:   r.RefundReason,
			CreatedAt:      r.CreatedAt.UTC().Format(time.RFC3339Nano),
		}
		if r.ShippedAt != nil {
			item.ShippedAt = r.ShippedAt.UTC().Format(time.RFC3339Nano)
		}
		if r.RefundedAt != nil {
			item.RefundedAt = r.RefundedAt.UTC().Format(time.RFC3339Nano)
		}
		out = append(out, item)
	}
	return out, nil
}

// RefundResult 结构体：退款Result。
type RefundResult struct {
	OrderID       string `json:"orderId"`
	Status        string `json:"status"`
	CreditWelfare int64  `json:"creditWelfare"`
	CreditPaid    int64  `json:"creditPaid"`
	PayableAction string `json:"payableAction"` // NONE | REVERSED | REVERSAL_INSERTED
	Replayed      bool   `json:"replayed"`
}

// AdminRefundOrder：PAID/SHIPPED → REFUNDED；回库存；原路退回福利/充值池；应付 PENDING→REVERSED 或插负数冲正行。
// 全部同一事务；对已退款订单重放返回 replayed=true，不重复入账。
func (s *Service) AdminRefundOrder(ctx context.Context, orderID int64, reason string) (RefundResult, error) {
	db, err := s.requireDB()
	if err != nil {
		return RefundResult{}, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "运营退款"
	}
	if len([]rune(reason)) > 120 {
		return RefundResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "退款原因最多 120 字"}
	}
	var out RefundResult
	var userID int64
	var title string
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order ugb.MallOrder
		err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", orderID).Take(&order).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errOrderNotFound
		}
		if err != nil {
			return err
		}
		userID, title = order.UserID, order.ProductTitle
		var payable *ugb.MallMerchantPayable
		var p ugb.MallMerchantPayable
		err = tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_id = ? AND kind = ?", order.ID, payableOrder).Take(&p).Error
		if err == nil {
			payable = &p
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		plan, err := PlanRefund(&order, payable)
		if err != nil {
			return err
		}
		out = RefundResult{OrderID: strconv.FormatInt(order.ID, 10), Status: orderRefunded, PayableAction: "NONE"}
		if plan.AlreadyRefunded {
			out.Replayed = true
			return nil
		}
		// 福利/充值两笔入账必须用不同 bizID：ugb_asset_ledger 有
		// (user_id,currency,biz_type,biz_id) 唯一键，且两笔 currency 都是 DIAMOND，
		// 共用同 bizID 会撞 1062 使整个退款事务回滚（gift 模块同场景用 :W/:P 区分）。
		bizIDW := "refund:" + order.OrderNo + ":W"
		bizIDP := "refund:" + order.OrderNo + ":P"
		if err := ugb.EnsureWallet(ctx, tx, order.UserID); err != nil {
			return err
		}
		if plan.CreditWelfare > 0 {
			// 下单时福利扣款已 ReturnIssued 回池；退款需从池里重新预留再入账，保持 issued == SUM(welfare)。
			if err := walletpkg.ReserveIssued(ctx, tx, plan.CreditWelfare); err != nil {
				return err
			}
			if _, err := walletpkg.Credit(ctx, tx, order.UserID, plan.CreditWelfare, walletpkg.PoolWelfare, "MALL_REFUND", bizIDW, nil); err != nil {
				return err
			}
		}
		if plan.CreditPaid > 0 {
			if _, err := walletpkg.CreditPaid(ctx, tx, order.UserID, plan.CreditPaid, "MALL_REFUND", bizIDP, nil); err != nil {
				return err
			}
		}
		if err := tx.WithContext(ctx).Exec(
			`UPDATE ugb_mall_product SET stock = stock + ?, sold = GREATEST(sold - ?, 0), updated_at = NOW(3) WHERE id = ?`,
			plan.RestoreQty, plan.RestoreQty, order.ProductID,
		).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		res := tx.WithContext(ctx).Model(&ugb.MallOrder{}).
			Where("id = ? AND status IN ?", order.ID, []string{orderPaid, orderShipped}).
			Updates(map[string]any{"status": orderRefunded, "refunded_at": now, "refund_reason": reason, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return errOrderNotRefund
		}
		if plan.ReversePendingID > 0 {
			if err := tx.WithContext(ctx).Model(&ugb.MallMerchantPayable{}).
				Where("id = ? AND status = ?", plan.ReversePendingID, payablePending).
				Updates(map[string]any{"status": payableReversed, "remark": "退款撤销：" + reason, "updated_at": now}).Error; err != nil {
				return err
			}
			out.PayableAction = "REVERSED"
		}
		if plan.InsertReversal != nil {
			row := plan.InsertReversal
			row.Remark = "退款冲正：" + reason
			row.CreatedAt, row.UpdatedAt = now, now
			if err := tx.WithContext(ctx).Create(row).Error; err != nil {
				return err
			}
			out.PayableAction = "REVERSAL_INSERTED"
		}
		out.CreditWelfare, out.CreditPaid = plan.CreditWelfare, plan.CreditPaid
		return nil
	})
	if err != nil {
		return RefundResult{}, err
	}
	if s.notices != nil && !out.Replayed {
		s.notices.Notify(ctx, notice.Event{
			UserID: userID, Category: ugb.CategoryAsset, EventType: ugb.EventMallOrder,
			Title: "商城订单已退款", Content: fmt.Sprintf("「%s」已退款，U币已原路退回", title),
			RefType: "mall", RefID: out.OrderID,
		})
	}
	return out, nil
}

// AdminShipOrder：管理员发货订单。
func (s *Service) AdminShipOrder(ctx context.Context, orderID int64) error {
	db, err := s.requireDB()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	res := db.WithContext(ctx).Model(&ugb.MallOrder{}).Where("id = ? AND status = ?", orderID, orderPaid).
		Updates(map[string]any{"status": orderShipped, "shipped_at": now, "updated_at": now})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return errOrderNotShip
	}
	return nil
}
