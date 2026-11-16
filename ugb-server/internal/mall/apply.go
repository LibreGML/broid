package mall

import (
	"context"
	"github.com/yougeban/ugb-server/internal/securejson"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/mall/apply.go — 本文件职责：应用（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/apply.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable ApplyRequest ApplyResult SubmitApply AUTH_UNAUTHORIZED VALIDATION_FAILED
// API: （本文件无直接路由字符串）
// ERR: AUTH_UNAUTHORIZED VALIDATION_FAILED
var phoneRE = regexp.MustCompile(`^1\d{10}$`)

// ApplyRequest 结构体：应用Request。
type ApplyRequest struct {
	BrandName    string `json:"brandName"`
	ContactName  string `json:"contactName"`
	ContactPhone string `json:"contactPhone"`
	Category     string `json:"category"`
	City         string `json:"city"`
	CollectPref  string `json:"collectPref"` // SELF | PLATFORM | UNSURE
	Remark       string `json:"remark"`
}

// ApplyResult 结构体：应用Result。
type ApplyResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// SubmitApply：Submit应用。
func (s *Service) SubmitApply(ctx context.Context, userID int64, req ApplyRequest) (ApplyResult, error) {
	brand := strings.TrimSpace(req.BrandName)
	contact := strings.TrimSpace(req.ContactName)
	phone := strings.TrimSpace(req.ContactPhone)
	category := strings.TrimSpace(req.Category)
	city := strings.TrimSpace(req.City)
	pref := strings.ToUpper(strings.TrimSpace(req.CollectPref))
	remark := strings.TrimSpace(req.Remark)

	if brand == "" || utf8.RuneCountInString(brand) > 64 {
		return ApplyResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请填写品牌/企业名称"}
	}
	if contact == "" || utf8.RuneCountInString(contact) > 32 {
		return ApplyResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请填写联系人"}
	}
	if !phoneRE.MatchString(phone) {
		return ApplyResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "请填写正确的手机号"}
	}
	if category == "" {
		category = "其他"
	}
	if utf8.RuneCountInString(category) > 32 {
		return ApplyResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "品类过长"}
	}
	if utf8.RuneCountInString(city) > 32 {
		return ApplyResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "城市过长"}
	}
	if pref != "SELF" && pref != "PLATFORM" && pref != "UNSURE" {
		pref = "UNSURE"
	}
	if utf8.RuneCountInString(remark) > 400 {
		return ApplyResult{}, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "备注最多400字"}
	}

	if s.db != nil {
		var pending int64
		if err := s.db.WithContext(ctx).Model(&ugb.MallMerchantApply{}).
			Where("user_id = ? AND status IN ?", userID, []string{"PENDING", "CONTACTED"}).Count(&pending).Error; err != nil {
			return ApplyResult{}, err
		}
		if pending > 0 {
			return ApplyResult{}, &serviceError{http.StatusConflict, "MALL_APPLY_PENDING", "你已有待审核的入驻申请，请耐心等待"}
		}
	}

	now := time.Now().UTC()
	row := &ugb.MallMerchantApply{
		UserID:       userID,
		BrandName:    brand,
		ContactName:  contact,
		ContactPhone: phone,
		Category:     category,
		City:         city,
		CollectPref:  pref,
		Remark:       remark,
		Status:       "PENDING",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.InsertMerchantApply(ctx, row); err != nil {
		return ApplyResult{}, err
	}
	return ApplyResult{ID: strconv.FormatInt(row.ID, 10), Status: row.Status}, nil
}

// apply：应用。
func (h handler) apply(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	var body ApplyRequest
	if err := securejson.Bind(c, &body); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	result, err := h.service.SubmitApply(c.Request.Context(), userID, body)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}
