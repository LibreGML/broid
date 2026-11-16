// Package party — 语聊房/派对房。
//
// 【Java对照】RoomService（麦位、进出）。
// 【路由】/api/party
// 【入口】handler.go → 同包
// 【表】Nest/派对相关表 + ugb 扩展
// 【排查】上麦失败：seat / 房间状态；封面媒体路径见 Register。
package party

import (
	"bytes"
	"errors"
	"github.com/yougeban/ugb-server/internal/server/request"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/party/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/handler.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 Error Register /api/party /api/party/media/room-cover-catalog /api/party/media/room-covers/:filename INTERNAL_ERROR PARTY_ROOM_ID_INVALI...
// API: /api/party /api/party/media/room-cover-catalog /api/party/media/room-covers/:filename
// ERR: INTERNAL_ERROR PARTY_ROOM_ID_INVALID VALIDATION_FAILED
// serviceError 结构体：service错误。
type serviceError struct {
	status    int
	errorCode string
	message   string
}

// Error 实现 Go 的 error 接口（类似 Throwable#getMessage）。
func (e *serviceError) Error() string { return e.message }

var errInvalidQuery = &serviceError{
	status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED",
	message: "房间列表参数不正确",
}

var (
	errRoomIDInvalid = &serviceError{
		status: http.StatusBadRequest, errorCode: "PARTY_ROOM_ID_INVALID",
		message: "房间 ID 不合法",
	}
	errBodyInvalid = &serviceError{
		status: http.StatusBadRequest, errorCode: "VALIDATION_FAILED",
		message: "请求体不合法",
	}
)

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ service *Service }

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/party、/api/party/media/room-cover-catalog、/api/party/media/room-covers/:filename。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc) {
	h := handler{service: service}
	// AI 房间封面公开静态资源（建房缺省封面 / 列表展示）。
	router.GET("/api/party/media/room-cover-catalog", h.coverCatalog)
	router.GET("/api/party/media/room-covers/:filename", h.roomCover)
	group := router.Group("/api/party")
	group.Use(authMiddleware)
	group.GET("/categories", h.categories)
	group.GET("/rooms", h.rooms)
	group.GET("/rooms/mine-open", h.mineOpenRoom)
	group.POST("/rooms", h.createRoom)
	group.POST("/rooms/:roomId/join", h.join)
	group.POST("/rooms/:roomId/leave", h.leave)
	group.POST("/rooms/:roomId/close", h.close)
	group.POST("/rooms/:roomId/seats/:seatNo/apply", h.applySeat)
	group.POST("/rooms/:roomId/seats/:seatNo/off", h.leaveSeat)
	group.POST("/rooms/:roomId/seats/:seatNo/mute", h.muteSeat)
	group.POST("/rooms/:roomId/seats/:seatNo/lock", h.lockSeat)
	group.POST("/rooms/:roomId/seats/:seatNo/host-mute", h.hostMuteSeat)
	group.POST("/rooms/:roomId/seats/:seatNo/kick", h.kickSeat)
	group.POST("/rooms/:roomId/hands", h.raiseHand)
	group.DELETE("/rooms/:roomId/hands", h.cancelHand)
	group.POST("/rooms/:roomId/hands/:memberId/approve", h.approveHand)
	group.POST("/rooms/:roomId/hands/:memberId/deny", h.denyHand)
	group.GET("/rooms/:roomId/seats", h.seatList)
	group.GET("/rooms/:roomId/hands", h.handList)
	group.GET("/rooms/:roomId/events", h.eventList)
	group.POST("/rooms/:roomId/barrage", h.barrage)
	group.GET("/rooms/:roomId", h.roomDetail)
	group.PATCH("/rooms/:roomId/settings", h.updateSettings)
	group.POST("/rooms/:roomId/favorite", h.addFavorite)
	group.DELETE("/rooms/:roomId/favorite", h.removeFavorite)
	group.GET("/rooms/:roomId/favorite", h.favoriteStatus)
}

// join：加入。
func (h handler) join(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	body, malformed := parseJoinBody(c)
	if malformed != nil {
		writeError(c, malformed)
		return
	}
	snapshot, err := h.service.Join(c.Request.Context(), roomID, auth.CurrentUser(c).ID, body.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// leave：离开。
func (h handler) leave(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	snapshot, err := h.service.Leave(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// close：关闭。
func (h handler) close(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	snapshot, err := h.service.Close(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// categories：categories（见实现）。
func (h handler) categories(c *gin.Context) {
	result, err := h.service.Categories(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// rooms：rooms（见实现）。
func (h handler) rooms(c *gin.Context) {
	query, err := parseListQuery(c)
	if err != nil {
		writeError(c, err)
		return
	}
	if query.FavoriteUser < 0 {
		query.FavoriteUser = auth.CurrentUser(c).ID
	}
	query.ViewerUser = auth.CurrentUser(c).ID
	result, serviceErr := h.service.Rooms(c.Request.Context(), query)
	if serviceErr != nil {
		writeError(c, serviceErr)
		return
	}
	response.Paged(c, http.StatusOK, result, result.NextCursor, result.HasMore)
}

// parseListQuery：解析列出Query。
func parseListQuery(c *gin.Context) (ListQuery, error) {
	allowed := map[string]bool{"keyword": true, "category": true, "page": true, "pageSize": true, "favorited": true}
	for key, values := range c.Request.URL.Query() {
		if !allowed[key] || len(values) != 1 {
			return ListQuery{}, errInvalidQuery
		}
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	category := c.Query("category")
	if utf8.RuneCountInString(keyword) > 30 || utf8.RuneCountInString(category) > 32 {
		return ListQuery{}, errInvalidQuery
	}
	page, ok := positiveQueryInt(c, "page", 1, 0)
	if !ok {
		return ListQuery{}, errInvalidQuery
	}
	pageSize, ok := positiveQueryInt(c, "pageSize", 20, 50)
	if !ok {
		return ListQuery{}, errInvalidQuery
	}
	favorited := strings.TrimSpace(c.Query("favorited"))
	favoriteUser := int64(0)
	if favorited == "1" || strings.EqualFold(favorited, "true") {
		favoriteUser = -1 // sentinel: handler fills from auth
	} else if favorited != "" {
		return ListQuery{}, errInvalidQuery
	}
	return ListQuery{Keyword: keyword, Category: category, Page: page, PageSize: pageSize, FavoriteUser: favoriteUser}, nil
}

// positiveQueryInt：positiveQueryInt（见实现）。
func positiveQueryInt(c *gin.Context, key string, fallback, maximum int) (int, bool) {
	raw, exists := c.GetQuery(key)
	if !exists {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || maximum > 0 && value > maximum {
		return 0, false
	}
	return value, true
}

// barrage：barrage（见实现）。
func (h handler) barrage(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	var payload struct {
		Text string `json:"text"`
	}
	raw, readErr := request.ReadBody(c, 8192)
	if readErr != nil || len(bytes.TrimSpace(raw)) == 0 {
		writeError(c, errBodyInvalid)
		return
	}
	if err := request.DecodeBytes(raw, &payload); err != nil {
		writeError(c, errBodyInvalid)
		return
	}
	created, err := h.service.Barrage(c.Request.Context(), roomID, auth.CurrentUser(c).ID, payload.Text)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, created)
}

// parseRoomID：解析房间ID。
func parseRoomID(c *gin.Context) (int64, *serviceError) {
	raw := c.Param("roomId")
	if len(raw) == 0 || len(raw) > 19 {
		return 0, errRoomIDInvalid
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] < '0' || raw[index] > '9' {
			return 0, errRoomIDInvalid
		}
	}
	if raw[0] == '0' {
		return 0, errRoomIDInvalid
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, errRoomIDInvalid
	}
	return value, nil
}

// parseJoinBody：解析加入Body。
func parseJoinBody(c *gin.Context) (JoinRequest, *serviceError) {
	var body JoinRequest
	raw, err := request.ReadBody(c, 8192)
	if err != nil {
		return body, errBodyInvalid
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return body, nil
	}
	if err := request.DecodeBytes(raw, &body); err != nil {
		return body, errBodyInvalid
	}
	if utf8.RuneCountInString(body.Password) > 64 {
		return body, errBodyInvalid
	}
	return body, nil
}

// parseSeatNo：解析座位No。
func parseSeatNo(c *gin.Context) (int, *serviceError) {
	raw := c.Param("seatNo")
	if len(raw) == 0 || len(raw) > 2 {
		return 0, errSeatInvalid
	}
	if raw[0] == '0' {
		return 0, errSeatInvalid
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] < '0' || raw[index] > '9' {
			return 0, errSeatInvalid
		}
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errSeatInvalid
	}
	return value, nil
}

// parseMemberIDParam：解析成员IDParam。
func parseMemberIDParam(c *gin.Context) (int64, *serviceError) {
	raw := c.Param("memberId")
	if len(raw) == 0 || len(raw) > 19 {
		return 0, errRoomIDInvalid
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] < '0' || raw[index] > '9' {
			return 0, errRoomIDInvalid
		}
	}
	if raw[0] == '0' {
		return 0, errRoomIDInvalid
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, errRoomIDInvalid
	}
	return value, nil
}

// parseSeatFlagBody：解析座位插旗Body。
func parseSeatFlagBody(c *gin.Context, flag string) (bool, *serviceError) {
	raw, err := request.ReadBody(c, 8192)
	if err != nil || len(bytes.TrimSpace(raw)) == 0 {
		return false, errSeatFlagInvalid
	}
	var payload struct {
		Muted  *bool `json:"muted"`
		Locked *bool `json:"locked"`
	}
	if err := request.DecodeBytes(raw, &payload); err != nil {
		return false, errSeatFlagInvalid
	}
	selected := payload.Muted
	if flag == "locked" {
		selected = payload.Locked
	}
	if selected == nil {
		return false, errSeatFlagInvalid
	}
	return *selected, nil
}

// parseApproveBody：解析通过Body。
func parseApproveBody(c *gin.Context) (int, *serviceError) {
	raw, err := request.ReadBody(c, 8192)
	if err != nil {
		return 0, errSeatFlagInvalid
	}
	var body ApproveHandRequest
	if len(bytes.TrimSpace(raw)) == 0 || request.DecodeBytes(raw, &body) != nil {
		return 0, errSeatFlagInvalid
	}
	if body.SeatNo < 1 || body.SeatNo > 8 {
		return 0, errSeatInvalid
	}
	return body.SeatNo, nil
}

// applySeat：应用座位。
func (h handler) applySeat(c *gin.Context) {
	roomID, userID, seatNo, serr := h.seatParams(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.ApplyForSeat(c.Request.Context(), roomID, userID, seatNo)
	h.writeSeat(c, snapshot, err)
}

// leaveSeat：离开座位。
func (h handler) leaveSeat(c *gin.Context) {
	roomID, userID, seatNo, serr := h.seatParams(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.LeaveSeat(c.Request.Context(), roomID, userID, seatNo)
	h.writeSeat(c, snapshot, err)
}

// muteSeat：禁言座位。
func (h handler) muteSeat(c *gin.Context) {
	roomID, userID, seatNo, serr := h.seatParams(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	muted, serr := parseSeatFlagBody(c, "muted")
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.SetMySeatMuted(c.Request.Context(), roomID, userID, seatNo, muted)
	h.writeSeat(c, snapshot, err)
}

// lockSeat：锁座位。
func (h handler) lockSeat(c *gin.Context) {
	roomID, userID, seatNo, serr := h.seatParams(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	locked, serr := parseSeatFlagBody(c, "locked")
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.SetSeatLocked(c.Request.Context(), roomID, userID, seatNo, locked)
	h.writeSeat(c, snapshot, err)
}

// hostMuteSeat：host禁言座位。
func (h handler) hostMuteSeat(c *gin.Context) {
	roomID, userID, seatNo, serr := h.seatParams(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	muted, serr := parseSeatFlagBody(c, "muted")
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.HostMuteSeat(c.Request.Context(), roomID, userID, seatNo, muted)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// kickSeat：踢出座位。
func (h handler) kickSeat(c *gin.Context) {
	roomID, userID, seatNo, serr := h.seatParams(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.KickFromSeat(c.Request.Context(), roomID, userID, seatNo)
	h.writeSeat(c, snapshot, err)
}

// raiseHand：raiseHand（见实现）。
func (h handler) raiseHand(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.RaiseHand(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// cancelHand：取消Hand。
func (h handler) cancelHand(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.CancelHand(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// approveHand：通过Hand。
func (h handler) approveHand(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	memberID, serr := parseMemberIDParam(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	seatNo, serr := parseApproveBody(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.ApproveHand(c.Request.Context(), roomID, auth.CurrentUser(c).ID, memberID, seatNo)
	h.writeSeat(c, snapshot, err)
}

// denyHand：拒绝Hand。
func (h handler) denyHand(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	memberID, serr := parseMemberIDParam(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	snapshot, err := h.service.DenyHand(c.Request.Context(), roomID, auth.CurrentUser(c).ID, memberID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// mineOpenRoom：mine打开房间。
func (h handler) mineOpenRoom(c *gin.Context) {
	room, err := h.service.MyOpenRoom(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"room": room})
}

// createRoom：创建房间。
func (h handler) createRoom(c *gin.Context) {
	request, serr := parseCreateRoomBody(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	room, err := h.service.CreateRoom(c.Request.Context(), auth.CurrentUser(c).ID, request)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusCreated, room)
}

// parseCreateRoomBody：解析创建房间Body。
func parseCreateRoomBody(c *gin.Context) (CreateRoomRequest, *serviceError) {
	raw, err := request.ReadBody(c, 16384)
	if err != nil {
		return CreateRoomRequest{}, errBodyInvalid
	}
	var payload struct {
		Title        *string `json:"title"`
		Category     *string `json:"category"`
		CoverURL     *string `json:"coverUrl"`
		Announcement *string `json:"announcement"`
		Visibility   *string `json:"visibility"`
		Password     *string `json:"password"`
		Capacity     *int    `json:"capacity"`
		SeatCount    *int    `json:"seatCount"`
	}
	if err := request.DecodeBytes(raw, &payload); err != nil {
		return CreateRoomRequest{}, errBodyInvalid
	}
	request := CreateRoomRequest{Capacity: 20, SeatCount: 8, Visibility: "PUBLIC"}
	if payload.Title != nil {
		request.Title = *payload.Title
	}
	if payload.Category != nil {
		request.Category = *payload.Category
	}
	request.CoverURL = payload.CoverURL
	request.Announcement = payload.Announcement
	if payload.Visibility != nil {
		request.Visibility = *payload.Visibility
	}
	if payload.Password != nil {
		request.Password = *payload.Password
	}
	if payload.Capacity != nil {
		request.Capacity = *payload.Capacity
	}
	if payload.SeatCount != nil {
		request.SeatCount = *payload.SeatCount
	}
	if err := validateCreateRequest(request); err != nil {
		var domain *serviceError
		if errors.As(err, &domain) {
			return CreateRoomRequest{}, domain
		}
		return CreateRoomRequest{}, errBodyInvalid
	}
	return request, nil
}

// seatList：座位列出。
func (h handler) seatList(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	list, err := h.service.SeatList(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, list)
}

// handList：hand列出。
func (h handler) handList(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	list, err := h.service.HandList(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, list)
}

// eventList：event列出。
func (h handler) eventList(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	afterID := int64(0)
	if raw := c.Query("afterId"); raw != "" {
		parsed, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || parsed < 0 {
			writeError(c, errInvalidQuery)
			return
		}
		afterID = parsed
	}
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil || parsed < 1 || parsed > maxEventLimit {
			writeError(c, errInvalidQuery)
			return
		}
		limit = parsed
	}
	list, err := h.service.EventList(c.Request.Context(), roomID, afterID, limit, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, list)
}

// roomDetail：房间Detail。
func (h handler) roomDetail(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	room, err := h.service.RoomDetail(c.Request.Context(), roomID, auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, room)
}

// updateSettings：更新Settings。
func (h handler) updateSettings(c *gin.Context) {
	roomID, serr := parseRoomID(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	request, serr := parseSettingsBody(c)
	if serr != nil {
		writeError(c, serr)
		return
	}
	room, err := h.service.UpdateSettings(c.Request.Context(), roomID, auth.CurrentUser(c).ID, request)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, room)
}

// parseSettingsBody：解析SettingsBody。
func parseSettingsBody(c *gin.Context) (UpdateSettingsRequest, *serviceError) {
	raw, err := request.ReadBody(c, 16384)
	if err != nil {
		return UpdateSettingsRequest{}, errBodyInvalid
	}
	var payload struct {
		BaseRevision *int    `json:"baseRevision"`
		Title        *string `json:"title"`
		Announcement *string `json:"announcement"`
		Visibility   *string `json:"visibility"`
		Password     *string `json:"password"`
		Capacity     *int    `json:"capacity"`
		CoverURL     *string `json:"coverUrl"`
		WallpaperURL *string `json:"wallpaperUrl"`
	}
	if err := request.DecodeBytes(raw, &payload); err != nil || payload.BaseRevision == nil {
		return UpdateSettingsRequest{}, errBodyInvalid
	}
	request := UpdateSettingsRequest{BaseRevision: *payload.BaseRevision}
	request.Title = payload.Title
	request.Announcement = payload.Announcement
	request.Visibility = payload.Visibility
	request.Password = payload.Password
	request.Capacity = payload.Capacity
	request.CoverURL = payload.CoverURL
	request.WallpaperURL = payload.WallpaperURL
	return request, nil
}

// seatParams：座位Params。
func (h handler) seatParams(c *gin.Context) (roomID, userID int64, seatNo int, serr *serviceError) {
	if roomID, serr = parseRoomID(c); serr != nil {
		return
	}
	if seatNo, serr = parseSeatNo(c); serr != nil {
		return
	}
	userID = auth.CurrentUser(c).ID
	return
}

// writeSeat：写入座位。
func (h handler) writeSeat(c *gin.Context, snapshot SeatSnapshot, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, snapshot)
}

// addFavorite：添加Favorite。
func (h handler) addFavorite(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	if err := h.service.AddFavorite(c.Request.Context(), auth.CurrentUser(c).ID, roomID); err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"favorited": true})
}

// removeFavorite：移除Favorite。
func (h handler) removeFavorite(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	if err := h.service.RemoveFavorite(c.Request.Context(), auth.CurrentUser(c).ID, roomID); err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"favorited": false})
}

// favoriteStatus：favorite状态。
func (h handler) favoriteStatus(c *gin.Context) {
	roomID, invalid := parseRoomID(c)
	if invalid != nil {
		writeError(c, invalid)
		return
	}
	ok, err := h.service.IsFavorite(c.Request.Context(), auth.CurrentUser(c).ID, roomID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"favorited": ok})
}

// coverCatalog：cover目录。
func (h handler) coverCatalog(c *gin.Context) {
	response.Data(c, http.StatusOK, gin.H{"items": CoverCatalog()})
}

// roomCover：房间Cover。
func (h handler) roomCover(c *gin.Context) {
	name := filepath.Base(c.Param("filename"))
	if !strings.HasPrefix(name, "room_cover_") || !strings.HasSuffix(name, ".png") {
		c.Status(http.StatusNotFound)
		return
	}
	roots := []string{
		strings.TrimSpace(os.Getenv("UGB_ROOM_COVER_DIR")),
		"/assets/room-covers",
		"assets/room-covers",
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		path := filepath.Join(root, name)
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			c.File(path)
			return
		}
	}
	c.Status(http.StatusNotFound)
}

// writeError：写入错误。
func writeError(c *gin.Context, err error) {
	var domain *serviceError
	if !errors.As(err, &domain) {
		slog.Warn("party request failed with unknown error",
			"path", c.Request.URL.Path, "error", err)
		domain = &serviceError{
			status: http.StatusInternalServerError, errorCode: "INTERNAL_ERROR",
			message: "服务器内部错误",
		}
	}
	response.Error(c, domain.status, domain.errorCode, domain.message)
}
