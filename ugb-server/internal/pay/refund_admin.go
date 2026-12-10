package pay

// refund_admin.go — 「钱已收、权益无法给」的现金会员单的退款出口（#72）。
//
// 为什么需要：现金单被更高钻级覆盖时，MarkPaid 会把订单落成
// status=PAID + refund_state=REFUND_REQUIRED（钱已进商户号，权益没法给）。
// 改造前这个状态只有写入方：管理端财务订单的列表/筛选/接口都不读它，
// 于是「应该退的钱」只存在于日志里，没有人看得到、也没有人能标记已退。
//
// 这里只提供两个领域函数（由 admin 层调用，本包不依赖 internal/admin）：
//
//	func (s *Service) MarkRefunded(ctx context.Context, orderNo, refundNo string) error
//	func (s *Service) ListRefundRequired(ctx context.Context, limit int) ([]ugb.RechargeOrder, error)
//
// admin 层接线方式：
//   - 财务订单列表：调 ListRefundRequired（或自己在查询里加 refund_state 条件）；
//     每行带 ugb.RechargeOrder.RefundState，列表接口把它作为 refundState 返回，
//     并支持 refundState=REFUND_REQUIRED 筛选。
//   - 「标记已退款」：调 MarkRefunded(ctx, orderNo, refundNo)，必填退款流水号；
//     之后请 admin 层再写一条 ugb_admin_audit（AppendAudit）记录操作人与来源 IP——
//     本函数不依赖 internal/admin，已在 ugb_security_operation 写下 refundNo 的资金审计行。
//   - 错误映射：ErrRefundOrderNotFound → 404；ErrRefundNotRequired → 400/409；
//     ErrRefundNoConflict → 409；其它 → 500。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 现金会员单的退款态取值（与 MarkPaid 的写入口径一致）。
const (
	RefundStateRequired = "REFUND_REQUIRED"
	RefundStateRefunded = "REFUNDED"
)

// 可映射的领域错误：admin 层据此回 404 / 400 / 409，不要统一回 500。
var (
	// ErrRefundOrderNotFound：订单号不存在。
	ErrRefundOrderNotFound = errors.New("refund order not found")
	// ErrRefundNotRequired：该订单不在「待退款」状态（未支付 / 没被标记待退款）。
	ErrRefundNotRequired = errors.New("order does not require refund")
	// ErrRefundNoConflict：同一个退款流水号已经被另一笔订单使用。
	ErrRefundNoConflict = errors.New("refund no used for another order")
)

// ListRefundRequired 列出「钱已收、权益无法给」、必须补退款的现金会员单。
//
// 排序按 paid_at 升序（先付的先退），同时间按 id 升序，保证财务处理顺序稳定。
// limit <= 0 取 50，最大 200：管理端是分页列表，这里只做「待退款队列」读取。
func (s *Service) ListRefundRequired(ctx context.Context, limit int) ([]ugb.RechargeOrder, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	var rows []ugb.RechargeOrder
	if err := s.db.WithContext(ctx).
		Where("status = ? AND refund_state = ?", ugb.RechargeStatusPaid, RefundStateRequired).
		Order("paid_at ASC, id ASC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// MarkRefunded 把一笔「待退款」的现金会员单标记为已退款，幂等。
//
// 语义（admin 层按此接线）：
//   - orderNo 必填（<=32），refundNo 必填（<=64，微信/银行退款流水号，落库可核对）；
//   - 只有 status=PAID 且 refund_state=REFUND_REQUIRED 的单可以标记；
//   - 同一订单重复标记返回 nil（幂等），不覆盖第一次的流水号；
//   - 返回 ErrRefundOrderNotFound / ErrRefundNotRequired / ErrRefundNoConflict，
//     其它为数据库错误，admin 层映射成 500。
//
// 审计：在 ugb_security_operation 写一行
// (actor_user_id=0, operation='VIP_CASH_ORDER_REFUND', request_id=refundNo)，
// result_json 存订单号；同一个 refundNo 指向不同订单返回 ErrRefundNoConflict。
// 「谁点的」管理端审计仍需 admin 层调用 AppendAudit（本包不依赖 internal/admin）。
func (s *Service) MarkRefunded(ctx context.Context, orderNo, refundNo string) error {
	orderNo = strings.TrimSpace(orderNo)
	refundNo = strings.TrimSpace(refundNo)
	if orderNo == "" || len(orderNo) > 32 {
		return ErrRefundOrderNotFound
	}
	if refundNo == "" || len(refundNo) > 64 {
		return fmt.Errorf("invalid refund no")
	}
	// 审计行用 orderNo 的哈希做一致性校验：同一个 refundNo 不能指向两笔订单。
	// 口径与 securityops 一致：sha256(JSON(params))，这里的 params 就是订单号字符串。
	payload, err := json.Marshal(orderNo)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(payload)
	hash := hex.EncodeToString(digest[:])

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order ugb.RechargeOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", orderNo).Take(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRefundOrderNotFound
			}
			return err
		}
		if order.RefundState == RefundStateRefunded {
			// 已经退过：幂等成功（不比对流水号，财务可能有补录/更正需求）。
			return nil
		}
		if order.Status != ugb.RechargeStatusPaid || order.RefundState != RefundStateRequired {
			return ErrRefundNotRequired
		}
		now := time.Now().UTC()
		// 条件更新：并发两次标记只有一次能改到；另一个事务读到 REFUNDED 后幂等返回。
		res := tx.Model(&ugb.RechargeOrder{}).
			Where("id = ? AND refund_state = ?", order.ID, RefundStateRequired).
			Updates(map[string]any{
				"refund_state": RefundStateRefunded,
				"refund_no":    refundNo,
				"updated_at":   now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			var latest ugb.RechargeOrder
			if err := tx.Where("id = ?", order.ID).Take(&latest).Error; err != nil {
				return err
			}
			if latest.RefundState == RefundStateRefunded {
				return nil
			}
			return ErrRefundNotRequired
		}
		return appendRefundAudit(tx, orderNo, refundNo, hash, now)
	})
}

// appendRefundAudit 写一条资金审计行（ugb_security_operation）。
// 审计写失败 → 整个标记回滚：没有留痕的退款等于没退，不能只改状态不记流水号。
func appendRefundAudit(tx *gorm.DB, orderNo, refundNo, hash string, now time.Time) error {
	var existing struct {
		RequestHash string
	}
	if err := tx.Raw(`SELECT request_hash FROM ugb_security_operation
		WHERE actor_user_id=0 AND operation='VIP_CASH_ORDER_REFUND' AND request_id=?`, refundNo).Scan(&existing).Error; err != nil {
		return err
	}
	if existing.RequestHash != "" && existing.RequestHash != hash {
		return ErrRefundNoConflict
	}
	resultJSON, err := json.Marshal(orderNo)
	if err != nil {
		return err
	}
	return tx.Exec(`INSERT INTO ugb_security_operation
		(actor_user_id,operation,request_id,request_hash,status,result_json,created_at,updated_at)
		VALUES (0,'VIP_CASH_ORDER_REFUND',?,?,'DONE',?,?,?)
		ON DUPLICATE KEY UPDATE status='DONE',updated_at=VALUES(updated_at)`,
		refundNo, hash, string(resultJSON), now, now).Error
}
