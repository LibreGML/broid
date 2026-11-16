package pay

import (
	"context"
	"errors"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"gorm.io/gorm"
)

var errOrderMissing = errors.New("order not found")
var orderNumber = regexp.MustCompile(`^[A-Za-z0-9_-]{1,96}$`)
// OrderStatus 订单状态查询结果。
type OrderStatus struct {
	OrderNo string `json:"orderNo"`
	Status  string `json:"status"`
}
// OrderStatus 查询订单状态（仅下单人可见）。
func (s *Service) OrderStatus(ctx context.Context, actor int64, number string) (OrderStatus, error) {
	if actor <= 0 || !orderNumber.MatchString(number) {
		return OrderStatus{}, errOrderMissing
	}
	var row ugb.RechargeOrder
	err := s.db.WithContext(ctx).Select("order_no,status").Where("user_id=? AND order_no=?", actor, number).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return OrderStatus{}, errOrderMissing
	}
	if err != nil {
		return OrderStatus{}, err
	}
	return OrderStatus{OrderNo: row.OrderNo, Status: row.Status}, nil
}
// orderStatus GET 订单状态。
func (h handler) orderStatus(c *gin.Context) {
	actor, ok := h.currentUser(c)
	if !ok || actor <= 0 {
		response.Error(c, 401, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	status, err := h.service.OrderStatus(c.Request.Context(), actor, c.Param("orderNo"))
	if errors.Is(err, errOrderMissing) {
		response.Error(c, 404, "NOT_FOUND", "订单不存在")
		return
	}
	if err != nil {
		response.Error(c, 503, "PAY_UNAVAILABLE", "支付结果暂时无法确认，请稍后重试")
		return
	}
	response.Data(c, 200, status)
}
