package user

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/testutil/mysqltest"
	"gorm.io/gorm"
)

// 为什么测 HTTP 层：Service 返回的是 *serviceError，真正落到客户端的是
// status + error 码 + 中文提示原文。用户看到的「资料参数不正确」是不是 400、
// reason 是不是 USER_PROFILE_INVALID、requestId 有没有透传，只有走一遍路由才能钉死。

// httpFixture 复用真实库夹具，再挂上带身份注入的路由。
type httpFixture struct {
	*userFixture
	router *gin.Engine
}

func newHTTPFixture(t *testing.T, database string) *httpFixture {
	t.Helper()
	base := newUserFixture(t, database)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(response.RequestIDKey, "req-user-1")
		c.Next()
	})
	Register(router, base.service, func(c *gin.Context) {
		raw := c.GetHeader("X-Test-User")
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set("auth.identity", auth.Identity{ID: id, Role: "USER"})
		c.Next()
	})
	return &httpFixture{userFixture: base, router: router}
}

// do 发一次请求，返回状态码、解析后的 JSON 对象（仅当响应是对象时）与原始 body。
// 本包的写接口成功时直接返回对象/数组（不是 {data:...} envelope），
// 失败时才是 Nest 风格错误体，所以两种形状都要能断言。
func (f *httpFixture) do(t *testing.T, method, path, userID, body string) (int, map[string]any, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if userID != "" {
		req.Header.Set("X-Test-User", userID)
	}
	out := httptest.NewRecorder()
	f.router.ServeHTTP(out, req)
	raw := out.Body.String()
	var payload map[string]any
	_ = json.Unmarshal([]byte(raw), &payload)
	return out.Code, payload, raw
}

// wantErrorBody 断言 Nest 风格错误体：code/error/message/reason/path/requestId。
func wantErrorBody(t *testing.T, status int, payload map[string]any, wantStatus int, wantError, wantReason, wantMessage string) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("状态码 = %d，期望 %d（body=%v）", status, wantStatus, payload)
	}
	if payload["error"] != wantError {
		t.Fatalf("error = %v，期望 %s", payload["error"], wantError)
	}
	if wantReason != "" && payload["reason"] != wantReason {
		t.Fatalf("reason = %v，期望 %s", payload["reason"], wantReason)
	}
	if wantMessage != "" && payload["message"] != wantMessage {
		t.Fatalf("message = %v，期望 %q", payload["message"], wantMessage)
	}
	if payload["requestId"] != "req-user-1" {
		t.Fatalf("requestId = %v", payload["requestId"])
	}
	if payload["success"] != false {
		t.Fatalf("success = %v", payload["success"])
	}
}

// TestHTTPUpdateRejectsWithExactErrorBody 覆盖 PATCH /api/users/me 的各条错误分支。
func TestHTTPUpdateRejectsWithExactErrorBody(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_update")
	userID := int64(20001)
	f.seedUser(t, userID, "接口用户")
	uid := strconv.FormatInt(userID, 10)

	cases := []struct {
		name        string
		body        string
		wantStatus  int
		wantError   string
		wantReason  string
		wantMessage string
	}{
		{
			name: "未知字段", body: `{"status":"BANNED"}`,
			wantStatus: 400, wantError: "VALIDATION_ERROR", wantReason: "USER_PROFILE_INVALID",
			wantMessage: "资料参数不正确，请至少提供一个合法字段",
		},
		{
			name: "昵称超长", body: `{"nickname":"` + strings.Repeat("游", 33) + `"}`,
			wantStatus: 400, wantError: "VALIDATION_ERROR", wantReason: "USER_PROFILE_INVALID",
		},
		{
			name: "空对象", body: `{}`,
			wantStatus: 400, wantError: "BAD_REQUEST", wantReason: "USER_PROFILE_INVALID",
			wantMessage: "资料参数不正确，请至少提供一个合法字段",
		},
		{
			name: "违禁词", body: `{"nickname":"法轮功"}`,
			wantStatus: 400, wantError: "BAD_REQUEST", wantReason: "SENSITIVE_WORD",
			wantMessage: "包含违禁词，请修改后重试",
		},
		{
			name: "不存在的头像", body: `{"avatarMediaId":"999999"}`,
			wantStatus: 400, wantError: "BAD_REQUEST", wantReason: "USER_AVATAR_PRESET_INVALID",
			wantMessage: "头像不存在或已下架，请从平台预设头像中重新选择",
		},
		{
			name: "非法生日", body: `{"birthday":"2000-13-40"}`,
			wantStatus: 400, wantError: "VALIDATION_ERROR", wantReason: "USER_PROFILE_INVALID",
		},
		{
			name: "非法JSON", body: `{"nickname":`,
			wantStatus: 400, wantError: "VALIDATION_ERROR", wantReason: "USER_PROFILE_INVALID",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, payload, raw := f.do(t, http.MethodPatch, "/api/users/me", uid, tc.body)
			if status != tc.wantStatus {
				t.Fatalf("状态码 = %d，期望 %d（body=%s）", status, tc.wantStatus, raw)
			}
			wantErrorBody(t, status, payload, tc.wantStatus, tc.wantError, tc.wantReason, tc.wantMessage)
		})
	}

	// 所有被拒请求都不能改库。
	row := f.mustUser(t, userID)
	if row.Nickname != "接口用户" {
		t.Fatalf("被拒请求改动了昵称: %q", row.Nickname)
	}
}

// TestHTTPUpdateSuccessBody 覆盖成功路径的响应结构：data 里必须是更新后的资料。
func TestHTTPUpdateSuccessBody(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_ok")
	userID := int64(21001)
	f.seedUser(t, userID, "接口前")
	uid := strconv.FormatInt(userID, 10)

	status, payload, raw := f.do(t, http.MethodPatch, "/api/users/me", uid, `{"nickname":"接口后","bio":"接口简介"}`)
	if status != 200 {
		t.Fatalf("状态码 = %d（body=%s）", status, raw)
	}
	// 成功响应直接是资料对象，没有 envelope 包裹。
	if payload["nickname"] != "接口后" || payload["bio"] != "接口简介" {
		t.Fatalf("响应未反映更新: %v", payload)
	}
	// ID 必须序列化成字符串，安卓端按 String 解析。
	if _, ok := payload["id"].(string); !ok {
		t.Fatalf("id 不是字符串: %T", payload["id"])
	}
	if payload["vipTier"] != "NONE" || payload["profileModeration"] != nil {
		t.Fatalf("VIP/待审字段异常: %v", payload)
	}
	row := f.mustUser(t, userID)
	if row.Nickname != "接口后" {
		t.Fatalf("库里昵称 = %q", row.Nickname)
	}
}

// TestHTTPUnauthenticatedAndForeignResource 覆盖 401 与越权访问。
func TestHTTPUnauthenticatedAndForeignResource(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_perm")
	owner := int64(22001)
	other := int64(22002)
	f.seedUser(t, owner, "资源主")
	f.seedUser(t, other, "路人")

	t.Run("未登录", func(t *testing.T) {
		status, _, raw := f.do(t, http.MethodGet, "/api/users/me", "", "")
		if status != http.StatusUnauthorized {
			t.Fatalf("未登录状态码 = %d（body=%s）", status, raw)
		}
	})

	t.Run("改他人资料必须走自己的me", func(t *testing.T) {
		// PATCH /api/users/me 只认登录身份，路径里没有别人 ID；这里断言即使
		// 头部声明成别人，落库的也只能是「登录身份本人」。
		uid := strconv.FormatInt(other, 10)
		status, _, raw := f.do(t, http.MethodPatch, "/api/users/me", uid, `{"nickname":"路人改名"}`)
		if status != 200 {
			t.Fatalf("状态码 = %d（body=%s）", status, raw)
		}
		if f.mustUser(t, other).Nickname != "路人改名" {
			t.Fatal("登录者自己的昵称未更新")
		}
		if f.mustUser(t, owner).Nickname != "资源主" {
			t.Fatal("他人资料被越权修改")
		}
	})

	t.Run("删除他人照片", func(t *testing.T) {
		// 构造 owner 的照片，然后用 other 的身份删除。
		if err := f.db.Exec("INSERT INTO ugb_user_photo (user_id, media_id, created_at) VALUES (?, ?, NOW(3))", owner, 1).Error; err != nil {
			t.Fatalf("插入照片失败: %v", err)
		}
		var photoID int64
		if err := f.db.Raw("SELECT id FROM ugb_user_photo WHERE user_id = ? LIMIT 1", owner).Scan(&photoID).Error; err != nil {
			t.Fatal(err)
		}
		uid := strconv.FormatInt(other, 10)
		status, _, _ := f.do(t, http.MethodDelete, "/api/users/me/photos/"+strconv.FormatInt(photoID, 10), uid, "")
		// 越权删除必须不成功（404 或 400），且原行仍在。
		if status == 200 {
			t.Fatal("越权删除返回 200")
		}
		var count int64
		if err := f.db.Raw("SELECT COUNT(*) FROM ugb_user_photo WHERE id = ?", photoID).Scan(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatal("越权删除真的删掉了他人照片")
		}
	})
}

// TestHTTPBlockRoutesAndErrors 覆盖 /api/users/:id/block 与 /api/blocks 的错误码。
func TestHTTPBlockRoutesAndErrors(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_block")
	blocker := int64(23001)
	target := int64(23002)
	f.seedUser(t, blocker, "拉黑者")
	f.seedUser(t, target, "目标")
	uid := strconv.FormatInt(blocker, 10)

	t.Run("非法ID", func(t *testing.T) {
		for _, raw := range []string{"0", "abc", "01", "-1"} {
			status, payload, _ := f.do(t, http.MethodPost, "/api/users/"+raw+"/block", uid, "")
			if status != 400 {
				t.Fatalf("id=%s 状态码 = %d", raw, status)
			}
			if payload["reason"] != "" && payload["reason"] != nil {
				// errInvalidID 的 reason 为空串，不出现在 body 里。
				t.Fatalf("id=%s 不应带 reason: %v", raw, payload["reason"])
			}
			if payload["message"] != "实体 ID 格式不正确" {
				t.Fatalf("id=%s message = %v", raw, payload["message"])
			}
		}
	})

	t.Run("拉黑不存在的人", func(t *testing.T) {
		status, payload, _ := f.do(t, http.MethodPost, "/api/users/999999/block", uid, "")
		wantErrorBody(t, status, payload, 404, "NOT_FOUND", "", "操作对象不存在")
	})

	t.Run("拉黑自己", func(t *testing.T) {
		status, payload, _ := f.do(t, http.MethodPost, "/api/users/"+uid+"/block", uid, "")
		wantErrorBody(t, status, payload, 400, "BAD_REQUEST", "", "实体 ID 格式不正确")
	})

	t.Run("拉黑成功后列表可见", func(t *testing.T) {
		tid := strconv.FormatInt(target, 10)
		status, payload, raw := f.do(t, http.MethodPost, "/api/users/"+tid+"/block", uid, "")
		if status != 200 || payload["blocked"] != true {
			t.Fatalf("拉黑失败: %d %s", status, raw)
		}
		status, listPayload, raw := f.do(t, http.MethodGet, "/api/blocks", uid, "")
		if status != 200 {
			t.Fatalf("拉黑列表状态码 = %d %s", status, raw)
		}
		payload = listPayload
		// /api/blocks 是 Nest 兼容分页结构：{items:[{blocked:{...},createdAt}],total,page,pageSize}
		if payload["total"] != float64(1) || payload["page"] != float64(1) || payload["pageSize"] != float64(1) {
			t.Fatalf("分页字段异常: %s", raw)
		}
		items, ok := payload["items"].([]any)
		if !ok || len(items) != 1 {
			t.Fatalf("items = %s", raw)
		}
		item := items[0].(map[string]any)
		blocked, ok := item["blocked"].(map[string]any)
		if !ok {
			t.Fatalf("blocked 结构异常: %v", item)
		}
		if blocked["id"] != strconv.FormatInt(target, 10) || blocked["nickname"] != "目标" {
			t.Fatalf("blocked = %v", blocked)
		}
		if _, ok := item["createdAt"].(string); !ok {
			t.Fatalf("createdAt 未格式化: %v", item["createdAt"])
		}
	})

	t.Run("重复取消拉黑返回404", func(t *testing.T) {
		tid := strconv.FormatInt(target, 10)
		if status, _, raw := f.do(t, http.MethodDelete, "/api/blocks/"+tid, uid, ""); status != 200 {
			t.Fatalf("首次取消失败: %d %s", status, raw)
		}
		status, payload, _ := f.do(t, http.MethodDelete, "/api/blocks/"+tid, uid, "")
		wantErrorBody(t, status, payload, 404, "NOT_FOUND", "", "操作对象不存在")
	})
}

// TestHTTPProfileVisibilityAfterBlock 覆盖「被拉黑方拿不到主页」的 404 文案。
func TestHTTPProfileVisibilityAfterBlock(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_profile")
	owner := int64(24001)
	viewer := int64(24002)
	f.seedUser(t, owner, "主页主")
	f.seedUser(t, viewer, "访客")
	ctx := context.Background()
	if err := f.service.Block(ctx, owner, viewer); err != nil {
		t.Fatal(err)
	}

	ownerID := strconv.FormatInt(owner, 10)
	viewerID := strconv.FormatInt(viewer, 10)

	status, payload, _ := f.do(t, http.MethodGet, "/api/users/"+ownerID, viewerID, "")
	wantErrorBody(t, status, payload, 404, "NOT_FOUND", "", "用户不存在或不可访问")

	// 拉黑方自己仍能打开，且 blockedByMe=true。
	status, payload, raw := f.do(t, http.MethodGet, "/api/users/"+viewerID, ownerID, "")
	if status != 200 {
		t.Fatalf("拉黑方打开主页失败: %d %s", status, raw)
	}
	if payload["blockedByMe"] != true {
		t.Fatalf("blockedByMe = %v（body=%s）", payload["blockedByMe"], raw)
	}
	if payload["id"] != viewerID {
		t.Fatalf("主页 id = %v，期望 %s", payload["id"], viewerID)
	}
}

// TestHTTPUpdateLocationValidation 覆盖定位参数越界与缺失。
func TestHTTPUpdateLocationValidation(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_location")
	userID := int64(25001)
	f.seedUser(t, userID, "定位用户")
	uid := strconv.FormatInt(userID, 10)

	cases := []struct {
		name        string
		body        string
		wantStatus  int
		wantReason  string
		wantMessage string
	}{
		{name: "缺纬度", body: `{"longitude":121.4}`, wantStatus: 400, wantReason: "LOCATION_INVALID", wantMessage: "定位坐标不合法"},
		{name: "缺经度", body: `{"latitude":31.2}`, wantStatus: 400, wantReason: "LOCATION_INVALID", wantMessage: "定位坐标不合法"},
		{name: "纬度91", body: `{"latitude":91,"longitude":121.4}`, wantStatus: 400, wantReason: "LOCATION_INVALID", wantMessage: "定位坐标不合法"},
		{name: "纬度-91", body: `{"latitude":-91,"longitude":121.4}`, wantStatus: 400, wantReason: "LOCATION_INVALID", wantMessage: "定位坐标不合法"},
		{name: "经度181", body: `{"latitude":31.2,"longitude":181}`, wantStatus: 400, wantReason: "LOCATION_INVALID", wantMessage: "定位坐标不合法"},
		{name: "经度-181", body: `{"latitude":31.2,"longitude":-181}`, wantStatus: 400, wantReason: "LOCATION_INVALID", wantMessage: "定位坐标不合法"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, payload, _ := f.do(t, http.MethodPost, "/api/users/me/location", uid, tc.body)
			wantErrorBody(t, status, payload, tc.wantStatus, "VALIDATION_ERROR", tc.wantReason, tc.wantMessage)
		})
	}

	// 边界值必须被接受（±90 / ±180 是合法坐标）。
	for _, body := range []string{
		`{"latitude":90,"longitude":180}`,
		`{"latitude":-90,"longitude":-180}`,
		`{"latitude":0,"longitude":0}`,
	} {
		status, _, raw := f.do(t, http.MethodPost, "/api/users/me/location", uid, body)
		if status != 200 {
			t.Fatalf("边界坐标 %s 被拒绝: %d %s", body, status, raw)
		}
	}
}

// TestHTTPMeDoesNotLeakEncryptedFields 覆盖 /me 不返回实名密文与内部字段。
func TestHTTPMeDoesNotLeakEncryptedFields(t *testing.T) {
	f := newHTTPFixture(t, "ugb_auth_test_user_http_me")
	userID := int64(26001)
	row := f.seedUser(t, userID, "实名用户")
	realName := "张三"
	idCard := "110101199001011234"
	row.RealNameEncrypted = &realName
	row.IDCardEncrypted = &idCard
	if err := f.db.Save(row).Error; err != nil {
		t.Fatal(err)
	}
	uid := strconv.FormatInt(userID, 10)

	status, payload, raw := f.do(t, http.MethodGet, "/api/users/me", uid, "")
	if status != 200 {
		t.Fatalf("状态码 = %d %s", status, raw)
	}
	data := payload
	if data["verified"] != true {
		t.Fatalf("实名用户 verified = %v", data["verified"])
	}
	for _, forbidden := range []string{"realNameEncrypted", "idCardEncrypted", "realName", "idCard"} {
		if _, ok := data[forbidden]; ok && data[forbidden] != nil {
			t.Fatalf("响应泄露了字段 %s = %v", forbidden, data[forbidden])
		}
	}
	if data["phone"] != "138****0001" && !strings.Contains(data["phone"].(string), "****") {
		t.Fatalf("手机号未脱敏: %v", data["phone"])
	}
}

// 保持 legacy/gorm 引用（夹具类型在另一文件，这里显式声明以免误删导入）。
var (
	_ = legacy.User{}
	_ = gorm.ErrRecordNotFound
	_ = geo.Config{}
	_ = mysqltest.Config
	_ = time.Now
)
