package user

import (
	"bytes"
	"encoding/json"
	"github.com/yougeban/ugb-server/internal/securejson"
	"github.com/yougeban/ugb-server/internal/server/request"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/user/handler.go — HTTP 入口（Controller）：Register 挂路由，方法内取参/鉴权后调 Service。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/user/handler.go
// 搜: 资料 主页 形象照 拉黑 PublicProfile updateInput Register /api/blocks /api/ugb/geo/cities /api/ugb/social /api/ugb/users /api/users /api/users/media/platform-avatars/:filename
// API: /api/blocks /api/ugb/geo/cities /api/ugb/social /api/ugb/users /api/users /api/users/media/platform-avatars/:filename
// ERR: （本文件无直接 response.Error/Failure 码）
// voiceTypes is the closed set of selectable 声线 labels (未设置 = null).
var voiceTypes = map[string]bool{"甜妹音": true, "御姐音": true, "萝莉音": true, "正太音": true, "少年音": true, "大叔音": true}

// handler HTTP 控制器（类似 Spring @RestController），方法参数多是 *gin.Context。
type handler struct{ service *Service }

// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/blocks、/api/ugb/geo/cities、/api/ugb/social、/api/ugb/users、/api/users、/api/users/media/platform-avatars/:filename。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, service *Service, authMiddleware gin.HandlerFunc) {
	h := handler{service: service}
	// 平台预设头像：公开静态资源（对照 Nest GET /api/users/media/platform-avatars/:filename）。
	router.GET("/api/users/media/platform-avatars/:filename", h.platformAvatar)
	group := router.Group("/api/users")
	group.Use(authMiddleware)
	group.GET("/me", h.me)
	group.PATCH("/me", h.update)
	group.POST("/me/location", h.updateLocation)
	group.GET("/me/avatar-presets", h.avatarPresets)

	// 城市选择目录（静态省市表，公开只读，供交友筛选 / 资料编辑）。
	router.GET("/api/ugb/geo/cities", h.cityCatalog)
	group.GET("/me/photos", h.photoList)
	group.POST("/me/photos", h.photoAdd)
	group.DELETE("/me/photos/:id", h.photoDelete)
	group.GET("/:id", h.profile)

	// 交友页全量用户列表（筛选/搜索）；挂 /api/ugb 避免与 Nest /users/:id 冲突语义。
	ugbUsers := router.Group("/api/ugb/users")
	ugbUsers.Use(authMiddleware)
	ugbUsers.GET("", h.listUsers)

	// 我的页访客/粉丝红角标：汇总 + 进入列表后标记已读。
	social := router.Group("/api/ugb/social")
	social.Use(authMiddleware)
	social.GET("/summary", h.socialSummary)
	social.GET("/visitors", h.listVisitors)
	social.POST("/visitors/read", h.markVisitorsRead)
	social.POST("/fans/read", h.markFansRead)

	group.GET("/me/following", h.following)
	group.GET("/me/followers", h.followers)
	group.GET("/me/blocks", h.blocks)
	group.GET("/:id/following", h.peerFollowing)
	group.GET("/:id/followers", h.peerFollowers)
	group.POST("/:id/follow", h.follow)
	group.DELETE("/:id/follow", h.unfollow)
	group.POST("/:id/block", h.blockUser)
	group.DELETE("/:id/block", h.unblockUser)

	// Nest SafetyController isomorphic routes (yougeban /api/blocks).
	blocks := router.Group("/api/blocks")
	blocks.Use(authMiddleware)
	blocks.GET("", h.blocksNest)
	blocks.POST("", h.blockNest)
	blocks.DELETE("/:id", h.unblockNest)
}

// me：当前用户。
func (h handler) me(c *gin.Context) {
	result, err := h.service.Me(c.Request.Context(), auth.CurrentUser(c).ID)
	h.write(c, result, err)
}

// updateLocation：更新Location。
func (h handler) updateLocation(c *gin.Context) {
	var body struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
		CityHint  string   `json:"cityHint"`
	}
	if err := securejson.Bind(c, &body); err != nil || body.Latitude == nil || body.Longitude == nil {
		writeError(c, errLocationInvalid)
		return
	}
	result, err := h.service.UpdateLocation(
		c.Request.Context(),
		auth.CurrentUser(c).ID,
		*body.Latitude,
		*body.Longitude,
		body.CityHint,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// cityCatalog：city目录。
func (h handler) cityCatalog(c *gin.Context) {
	result, err := h.service.CityCatalog()
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// socialSummary：社交汇总。
func (h handler) socialSummary(c *gin.Context) {
	result, err := h.service.SocialSummary(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// listVisitors：列出Visitors。
func (h handler) listVisitors(c *gin.Context) {
	direction := c.DefaultQuery("direction", "inbound")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	result, err := h.service.ListVisitors(c.Request.Context(), auth.CurrentUser(c).ID, direction, limit)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// markVisitorsRead：markVisitors读取。
func (h handler) markVisitorsRead(c *gin.Context) {
	if err := h.service.MarkVisitorsRead(c.Request.Context(), auth.CurrentUser(c).ID); err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// markFansRead：markFans读取。
func (h handler) markFansRead(c *gin.Context) {
	if err := h.service.MarkFansRead(c.Request.Context(), auth.CurrentUser(c).ID); err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, gin.H{"ok": true})
}

// listUsers：列出用户。
func (h handler) listUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	minAge, _ := strconv.Atoi(c.DefaultQuery("minAge", "0"))
	maxAge, _ := strconv.Atoi(c.DefaultQuery("maxAge", "0"))
	if minAge > 0 {
		if minAge < 18 {
			minAge = 18
		}
		if minAge > 65 {
			minAge = 65
		}
	}
	if maxAge > 0 {
		if maxAge < 18 {
			maxAge = 18
		}
		if maxAge > 65 {
			maxAge = 65
		}
	}
	voiceType := strings.TrimSpace(c.Query("voiceType"))
	if voiceType != "" && !voiceTypes[voiceType] {
		voiceType = ""
	}
	result, err := h.service.ListUsers(c.Request.Context(), auth.CurrentUser(c).ID, ListUsersQuery{
		Keyword:   c.Query("keyword"),
		Gender:    c.Query("gender"),
		City:      c.Query("city"),
		Interest:  c.Query("interest"),
		Zodiac:    c.Query("zodiac"),
		VoiceType: voiceType,
		MinAge:    minAge,
		MaxAge:    maxAge,
		Page:      page,
		PageSize:  pageSize,
		Sort:      c.DefaultQuery("sort", "ACTIVE"),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	response.Data(c, http.StatusOK, result)
}

// platformAvatar：平台头像。
func (h handler) platformAvatar(c *gin.Context) {
	name := filepath.Base(c.Param("filename"))
	if !strings.HasPrefix(name, "avatar-") || !strings.HasSuffix(name, ".png") {
		c.Status(404)
		return
	}
	roots := []string{
		strings.TrimSpace(os.Getenv("UGB_PLATFORM_AVATAR_DIR")),
		"/assets/platform-avatars",
		"assets/platform-avatars",
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		path := filepath.Join(root, name)
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			// Public avatars also render in packaged file:// H5 (an opaque origin).
			// Keep API/private-media defaults and CORS permissions unchanged.
			c.Header("Cross-Origin-Resource-Policy", "cross-origin")
			c.File(path)
			return
		}
	}
	c.Status(404)
}

// avatarPresets：头像Presets。
func (h handler) avatarPresets(c *gin.Context) {
	result, err := h.service.AvatarPresets(c.Request.Context())
	h.write(c, result, err)
}

// photoList：照片列出。
func (h handler) photoList(c *gin.Context) {
	result, err := h.service.Photos(c.Request.Context(), auth.CurrentUser(c).ID)
	h.write(c, result, err)
}

// photoAdd：照片添加。
func (h handler) photoAdd(c *gin.Context) {
	var body struct {
		MediaID string `json:"mediaId"`
	}
	if err := request.DecodeJSON(c, &body, 4<<10); err != nil || body.MediaID == "" {
		writeError(c, validationError())
		return
	}
	mediaID, err := parseID(body.MediaID)
	if err != nil {
		writeError(c, err)
		return
	}
	result, serviceErr := h.service.PhotoAdd(c.Request.Context(), auth.CurrentUser(c).ID, mediaID)
	h.write(c, result, serviceErr)
}

// photoDelete：照片删除。
func (h handler) photoDelete(c *gin.Context) {
	photoID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.PhotoDelete(c.Request.Context(), auth.CurrentUser(c).ID, photoID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"deleted": true})
}

// update：更新。
func (h handler) update(c *gin.Context) {
	input, err := decodeUpdate(c.Request.Body)
	if err != nil {
		writeError(c, err)
		return
	}
	result, serviceErr := h.service.Update(c.Request.Context(), auth.CurrentUser(c).ID, input)
	h.write(c, result, serviceErr)
}

// following：following（见实现）。
func (h handler) following(c *gin.Context) {
	items, err := h.service.Following(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "INTERNAL_ERROR"})
		return
	}
	if items == nil {
		items = []FollowUser{}
	}
	c.JSON(200, items)
}

// followers：followers（见实现）。
func (h handler) followers(c *gin.Context) {
	items, err := h.service.Followers(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "INTERNAL_ERROR"})
		return
	}
	if items == nil {
		items = []FollowUser{}
	}
	c.JSON(200, items)
}

// follow：关注。
func (h handler) follow(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Follow(c.Request.Context(), auth.CurrentUser(c).ID, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"following": true})
}

// unfollow：unfollow（见实现）。
func (h handler) unfollow(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Unfollow(c.Request.Context(), auth.CurrentUser(c).ID, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"following": false})
}

// blocks：blocks（见实现）。
func (h handler) blocks(c *gin.Context) {
	items, err := h.service.Blocks(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "INTERNAL_ERROR"})
		return
	}
	c.JSON(200, items)
}

// blockUser：拉黑用户。
func (h handler) blockUser(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Block(c.Request.Context(), auth.CurrentUser(c).ID, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"blocked": true})
}

// unblockUser：unblock用户。
func (h handler) unblockUser(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Unblock(c.Request.Context(), auth.CurrentUser(c).ID, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"blocked": false})
}

// blocksNest：blocksNest（见实现）。
func (h handler) blocksNest(c *gin.Context) {
	items, err := h.service.Blocks(c.Request.Context(), auth.CurrentUser(c).ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "INTERNAL_ERROR"})
		return
	}
	out := make([]gin.H, 0, len(items))
	for _, item := range items {
		out = append(out, gin.H{
			"blocked": gin.H{
				"id":        strconv.FormatInt(item.ID, 10),
				"nickname":  item.Nickname,
				"avatarUrl": item.AvatarURL,
			},
			"createdAt": item.CreatedAt,
		})
	}
	c.JSON(200, gin.H{"items": out, "total": len(out), "page": 1, "pageSize": len(out)})
}

// blockNest：拉黑Nest。
func (h handler) blockNest(c *gin.Context) {
	var body struct {
		BlockedUserID string `json:"blockedUserId"`
	}
	if err := request.DecodeJSON(c, &body, 4<<10); err != nil || body.BlockedUserID == "" {
		writeError(c, validationError())
		return
	}
	targetID, err := parseID(body.BlockedUserID)
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Block(c.Request.Context(), auth.CurrentUser(c).ID, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"success": true, "blockedUserId": body.BlockedUserID})
}

// unblockNest：unblockNest（见实现）。
func (h handler) unblockNest(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.service.Unblock(c.Request.Context(), auth.CurrentUser(c).ID, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// profile：profile（见实现）。
func (h handler) profile(c *gin.Context) {
	raw := c.Param("id")
	id, err := parseID(raw)
	if err != nil {
		// 兼容公开号（如 1770）：按 publicId 反查内部主键。
		resolved, lookupErr := h.service.ResolvePublicID(c.Request.Context(), raw)
		if lookupErr != nil {
			writeError(c, err)
			return
		}
		id = resolved
	}
	recordVisit := c.Query("recordVisit") == "1" || strings.EqualFold(c.Query("recordVisit"), "true")
	result, serviceErr := h.service.Profile(c.Request.Context(), auth.CurrentUser(c).ID, id, recordVisit)
	h.write(c, result, serviceErr)
}

// peerFollowing：对手Following。
func (h handler) peerFollowing(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	items, serviceErr := h.service.PeerFollowing(c.Request.Context(), auth.CurrentUser(c).ID, targetID)
	if serviceErr != nil {
		writeError(c, serviceErr)
		return
	}
	if items == nil {
		items = []FollowUser{}
	}
	c.JSON(200, items)
}

// peerFollowers：对手Followers。
func (h handler) peerFollowers(c *gin.Context) {
	targetID, err := parseID(c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	items, serviceErr := h.service.PeerFollowers(c.Request.Context(), auth.CurrentUser(c).ID, targetID)
	if serviceErr != nil {
		writeError(c, serviceErr)
		return
	}
	if items == nil {
		items = []FollowUser{}
	}
	c.JSON(200, items)
}

// write：写入。
func (h handler) write(c *gin.Context, result any, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, result)
}

// parseID：解析ID。
func parseID(raw string) (int64, error) {
	if raw == "" || raw[0] == '0' || len(raw) > 19 {
		return 0, errInvalidID
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errInvalidID
	}
	return id, nil
}

// decodeUpdate：解码更新。
func decodeUpdate(body io.Reader) (updateInput, error) {
	var fields map[string]json.RawMessage
	if err := request.DecodeReader(body, &fields, 1<<20); err != nil || fields == nil {
		return updateInput{}, validationError()
	}
	if len(fields) == 0 {
		return updateInput{}, errProfileInvalid
	}
	allowed := map[string]bool{
		"nickname": true, "avatarId": true, "avatarMediaId": true, "backgroundMediaId": true,
		"bio": true, "city": true, "region": true,
		"gender": true, "birthYear": true, "birthday": true, "voiceType": true, "personaTags": true,
		"interests": true, "purposes": true,
		"nearbyVisible": true, "strangerGreetingEnabled": true, "onboardingCompleted": true,
	}
	for key := range fields {
		if !allowed[key] {
			return updateInput{}, validationError()
		}
	}
	var out updateInput
	publicChanges := 0
	if raw, ok := fields["nickname"]; ok {
		value, valid := requiredString(raw, 32, 1)
		if !valid {
			return updateInput{}, validationError()
		}
		out.Nickname = &value
		publicChanges++
	}
	if raw, ok := fields["avatarId"]; ok {
		if isNull(raw) {
			var value *int64
			out.AvatarID = &value
		} else {
			value, valid := requiredString(raw, 64, 1)
			if !valid {
				return updateInput{}, validationError()
			}
			id, parseErr := parseID(value)
			if parseErr != nil {
				return updateInput{}, validationError()
			}
			pointer := &id
			out.AvatarID = &pointer
		}
	}
	if raw, ok := fields["avatarMediaId"]; ok {
		value, valid := requiredString(raw, 64, 1)
		if !valid {
			return updateInput{}, validationError()
		}
		id, parseErr := parseID(value)
		if parseErr != nil {
			return updateInput{}, validationError()
		}
		out.AvatarMediaID = &id
		publicChanges++
	}
	if raw, ok := fields["backgroundMediaId"]; ok {
		if isNull(raw) {
			out.ClearBackground = true
			publicChanges++
		} else {
			value, valid := requiredString(raw, 64, 1)
			if !valid {
				return updateInput{}, validationError()
			}
			id, parseErr := parseID(value)
			if parseErr != nil {
				return updateInput{}, validationError()
			}
			out.BackgroundMediaID = &id
			publicChanges++
		}
	}
	if raw, ok := fields["bio"]; ok {
		value, valid := optionalNullableString(raw, 500, 1)
		if !valid {
			return updateInput{}, validationError()
		}
		out.Bio = &value
		publicChanges++
	}
	if raw, ok := fields["city"]; ok {
		value, valid := optionalNullableString(raw, 64, 1)
		if !valid {
			return updateInput{}, validationError()
		}
		out.City = &value
		publicChanges++
	}
	if raw, ok := fields["region"]; ok {
		value, valid := optionalNullableString(raw, 64, 0)
		if !valid {
			return updateInput{}, validationError()
		}
		out.Region = &value
		publicChanges++
	}
	if raw, ok := fields["gender"]; ok {
		if isNull(raw) {
			var value *string
			out.Gender = &value
		} else {
			value, valid := requiredString(raw, 2, 1)
			if !valid || !map[string]bool{"男": true, "女": true, "其他": true, "保密": true}[value] {
				return updateInput{}, validationError()
			}
			pointer := &value
			out.Gender = &pointer
		}
		publicChanges++
	}
	if raw, ok := fields["birthYear"]; ok {
		if isNull(raw) {
			var value *int
			out.BirthYear = &value
		} else {
			var value int
			nowYear := time.Now().In(time.Local).Year()
			// 闭区间年龄 [18,65] → 出生年落在 [now-65, now-18]
			minYear, maxYear := nowYear-65, nowYear-18
			if json.Unmarshal(raw, &value) != nil || value < minYear || value > maxYear {
				return updateInput{}, validationError()
			}
			pointer := &value
			out.BirthYear = &pointer
		}
		publicChanges++
	}
	if raw, ok := fields["birthday"]; ok {
		if isNull(raw) {
			var value *string
			out.Birthday = &value
		} else {
			value, valid := requiredString(raw, 10, 10)
			if !valid {
				return updateInput{}, validationError()
			}
			day, parseErr := time.ParseInLocation("2006-01-02", value, time.Local)
			if parseErr != nil {
				return updateInput{}, validationError()
			}
			if age := ageYears(day, time.Now().In(time.Local)); age < 18 || age > 65 {
				return updateInput{}, validationError()
			}
			pointer := &value
			out.Birthday = &pointer
		}
		publicChanges++
	}
	if raw, ok := fields["voiceType"]; ok {
		if isNull(raw) {
			var value *string
			out.VoiceType = &value
		} else {
			value, valid := requiredString(raw, 16, 2)
			if !valid || !voiceTypes[value] {
				return updateInput{}, validationError()
			}
			pointer := &value
			out.VoiceType = &pointer
		}
		publicChanges++
	}
	if raw, ok := fields["personaTags"]; ok {
		value, valid := stringList(raw, 6, 12)
		if !valid {
			return updateInput{}, validationError()
		}
		out.PersonaTags = &value
		publicChanges++
	}
	if raw, ok := fields["interests"]; ok {
		value, valid := stringList(raw, 12, 50)
		if !valid {
			return updateInput{}, validationError()
		}
		out.Interests = &value
		publicChanges++
	}
	if raw, ok := fields["purposes"]; ok {
		value, valid := stringList(raw, 8, 50)
		if !valid {
			return updateInput{}, validationError()
		}
		out.Purposes = &value
		publicChanges++
	}
	for key, target := range map[string]**bool{
		"nearbyVisible":           &out.NearbyVisible,
		"strangerGreetingEnabled": &out.StrangerGreetingEnabled,
		"onboardingCompleted":     &out.OnboardingCompleted,
	} {
		if raw, ok := fields[key]; ok {
			var value bool
			if json.Unmarshal(raw, &value) != nil {
				return updateInput{}, validationError()
			}
			*target = &value
		}
	}
	if out.OnboardingCompleted != nil && (!*out.OnboardingCompleted || publicChanges == 0) {
		return updateInput{}, errProfileInvalid
	}
	return out, nil
}

// ensureEOF：确保EOF。
func ensureEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if err == io.EOF {
		return nil
	}
	if err == nil {
		return io.ErrUnexpectedEOF
	}
	return err
}

// isNull：isNull（见实现）。
func isNull(raw json.RawMessage) bool { return bytes.Equal(bytes.TrimSpace(raw), []byte("null")) }

// ageYears 按本地日切计算周岁（闭区间校验用）。
// ageYears：ageYears（见实现）。
func ageYears(birth, now time.Time) int {
	age := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		age--
	}
	return age
}

// requiredString：requiredString（见实现）。
func requiredString(raw json.RawMessage, max, min int) (string, bool) {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	value = strings.TrimSpace(value)
	length := utf8.RuneCountInString(value)
	return value, length >= min && length <= max
}

// optionalNullableString：optionalNullableString（见实现）。
func optionalNullableString(raw json.RawMessage, max, min int) (*string, bool) {
	if isNull(raw) {
		return nil, true
	}
	// 客户端常误传 ""；对可选字段一律视为清空，避免 VALIDATION 卡死注册/资料引导。
	var blank string
	if json.Unmarshal(raw, &blank) == nil && strings.TrimSpace(blank) == "" {
		return nil, true
	}
	value, valid := requiredString(raw, max, min)
	if !valid {
		return nil, false
	}
	return &value, true
}

// stringList：string列出。
func stringList(raw json.RawMessage, maxItems, maxLength int) ([]string, bool) {
	var values []string
	if json.Unmarshal(raw, &values) != nil || values == nil || len(values) > maxItems {
		return nil, false
	}
	for index := range values {
		values[index] = strings.TrimSpace(values[index])
		length := utf8.RuneCountInString(values[index])
		if length == 0 || length > maxLength {
			return nil, false
		}
	}
	return values, true
}
