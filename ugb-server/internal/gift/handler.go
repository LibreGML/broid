// gift HTTP surface: catalog, wallet and the idempotent send endpoint.
package gift

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/securejson"

	"github.com/yougeban/ugb-server/internal/party"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/gift/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/gift/handler.go
// 搜: 礼物 赠送 gift tim custom send failed chat persist 房间成员 GIFT_ROOM_MEMBER_REQUIRED Register /api/ugb AUTH_UNAUTHORIZED INTERNAL_ERROR PARTY_ROOM_NOT_FOUND PARTY_ROOM_NOT_OPEN VALIDATION_FAILED
// API: /api/ugb
// ERR: AUTH_UNAUTHORIZED GIFT_ROOM_MEMBER_REQUIRED INTERNAL_ERROR PARTY_ROOM_NOT_FOUND PARTY_ROOM_NOT_OPEN VALIDATION_FAILED
// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct {
	service     *Service
	currentUser func(*gin.Context) (int64, bool)
}

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, membership Membership, authMiddleware gin.HandlerFunc, currentUser func(*gin.Context) (int64, bool)) {
	h := &handler{service: service, currentUser: currentUser}
	group := router.Group("/api/ugb")
	group.Use(authMiddleware)
	group.GET("/gift/list", h.catalog)
	group.GET("/gift/recent", h.recent)
	group.GET("/wallet/me", h.wallet)
	group.POST("/gift/send", h.send)
}

// recent：recent（见实现）。
func (h handler) recent(c *gin.Context) {
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 50 {
			response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "limit 参数不合法")
			return
		}
		limit = parsed
	}
	items, err := h.service.Recent(c.Request.Context(), limit)
	if err != nil {
		writeGiftError(c, err)
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"items": items})
}

// catalog：目录。
func (h handler) catalog(c *gin.Context) {
	items, err := h.service.Catalog(c.Request.Context())
	if err != nil {
		writeGiftError(c, err)
		return
	}
	response.Data(c, http.StatusOK, items)
}

// wallet：钱包。
func (h handler) wallet(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	balance, err := h.service.Wallet(c.Request.Context(), userID)
	if err != nil {
		writeGiftError(c, err)
		return
	}
	response.Data(c, http.StatusOK, balance)
}

// send：发送。
func (h handler) send(c *gin.Context) {
	userID, ok := h.currentUser(c)
	if !ok || userID <= 0 {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	request, serr := parseSendBody(c)
	if serr != nil {
		writeGiftError(c, serr)
		return
	}
	result, err := h.service.Send(c.Request.Context(), userID, request)
	if err != nil {
		writeGiftError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// parseSendBody：解析发送Body。
func parseSendBody(c *gin.Context) (SendRequest, error) {
	var payload struct {
		RoomID           *string `json:"roomId"`
		GiftID           *string `json:"giftId"`
		Count            *int    `json:"count"`
		ReceiverMemberID *string `json:"receiverMemberId"`
		ReceiverUserID   *string `json:"receiverUserId"`
		RequestID        *string `json:"requestId"`
	}
	if err := securejson.Bind(c, &payload); err != nil {
		return SendRequest{}, ErrInvalidRequest
	}
	request := SendRequest{}
	var parseErr error
	if payload.RoomID == nil || *payload.RoomID == "" {
		return SendRequest{}, ErrInvalidRequest
	}
	if *payload.RoomID == "0" {
		request.RoomID = 0
	} else if request.RoomID, parseErr = requiredID(payload.RoomID); parseErr != nil {
		return SendRequest{}, ErrInvalidRequest
	}
	if request.GiftID, parseErr = requiredID(payload.GiftID); parseErr != nil {
		return SendRequest{}, ErrInvalidRequest
	}
	if payload.Count != nil {
		request.Count = *payload.Count
	} else {
		request.Count = 1
	}
	if payload.ReceiverMemberID != nil && *payload.ReceiverMemberID != "" && *payload.ReceiverMemberID != "0" {
		if request.ReceiverMemberID, parseErr = requiredID(payload.ReceiverMemberID); parseErr != nil {
			return SendRequest{}, ErrInvalidRequest
		}
	}
	if payload.ReceiverUserID != nil && *payload.ReceiverUserID != "" && *payload.ReceiverUserID != "0" {
		if request.ReceiverUserID, parseErr = requiredID(payload.ReceiverUserID); parseErr != nil {
			return SendRequest{}, ErrInvalidRequest
		}
	}
	if payload.RequestID != nil {
		request.RequestID = *payload.RequestID
	}
	return request, nil
}

// requiredID：requiredID（见实现）。
func requiredID(raw *string) (int64, error) {
	if raw == nil || *raw == "" {
		return 0, ErrInvalidRequest
	}
	value, err := strconv.ParseInt(*raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, ErrInvalidRequest
	}
	return value, nil
}

// writeGiftError：写入礼物错误。
func writeGiftError(c *gin.Context, err error) {
	var domain *Error
	switch {
	case errors.As(err, &domain):
		response.Error(c, domain.Status, domain.Code, domain.Message)
	case party.IsRoomNotFound(err):
		response.Error(c, http.StatusNotFound, "PARTY_ROOM_NOT_FOUND", "派对房间不存在")
	case party.IsRoomNotOpen(err):
		response.Error(c, http.StatusConflict, "PARTY_ROOM_NOT_OPEN", "房间已关闭")
	case party.IsMemberNotActive(err):
		response.Error(c, http.StatusForbidden, "GIFT_ROOM_MEMBER_REQUIRED", ErrNotRoomMember.Message)
	default:
		slog.Warn("gift request failed with unknown error",
			"path", c.Request.URL.Path, "error", err)
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
	}
}
