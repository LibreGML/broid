package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

func (h handler) patchMallShop(c *gin.Context) {
	sid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "参数错误")
		return
	}
	delete(body, "id")
	delete(body, "created_at")
	body["updated_at"] = time.Now().UTC()
	if v, ok := body["status"]; ok {
		body["status"] = strings.ToUpper(fmtAnyString(v))
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.MallShop{}).Where("id = ?", sid).Updates(body)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "店铺不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

func fmtAnyString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		return ""
	}
}

func (h handler) listMallProducts(c *gin.Context) {
	limit := parseLimit(c, 100, 500)
	var rows []ugb.MallProduct
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

func (h handler) patchMallProduct(c *gin.Context) {
	pid, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Status *string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Status == nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", "status 必填")
		return
	}
	res := h.svc.db.WithContext(c.Request.Context()).Model(&ugb.MallProduct{}).Where("id = ?", pid).
		Updates(map[string]any{"status": strings.ToUpper(*body.Status), "updated_at": time.Now().UTC()})
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "商品不存在")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

func (h handler) listMallOrders(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.MallOrder
	if err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

func (h handler) listMallSettlements(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.MallSettlementOrder
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}

func (h handler) listMallPlatformPayments(c *gin.Context) {
	limit := parseLimit(c, 50, 200)
	var rows []ugb.MallPlatformPayment
	err := h.svc.db.WithContext(c.Request.Context()).Order("id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, gin.H{"items": rows})
}
