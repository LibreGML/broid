package mall

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/request"
	"github.com/yougeban/ugb-server/internal/server/response"
)

// 文件 ugb-server/internal/mall/admin.go — 本文件职责：管理员（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/admin.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable AdminPatchShop AdminShopPatch /api/ugb/media/file/ VALIDATION_FAILED
// API: /api/ugb/media/file/
// ERR: VALIDATION_FAILED
// AdminShopPatch is a partial update for one shop (ops / SQL 替身).
// 指针字段：nil = 不改；传空串可清空 URL。
// AdminShopPatch 结构体：管理员店铺部分更新。
type AdminShopPatch struct {
	Name         *string   `json:"name"`
	Slogan       *string   `json:"slogan"`
	LogoURL      *string   `json:"logoUrl"`
	CoverURL     *string   `json:"coverUrl"`
	CategoryTags *[]string `json:"categoryTags"`
	ThemeColor   *string   `json:"themeColor"`
	Status       *string   `json:"status"`
	CollectMode  *string   `json:"collectMode"`
	SortOrder    *int      `json:"sortOrder"`
	// 佣金基点（0-10000）；只影响之后的新订单，历史订单以下单快照为准。
	CommissionBps *int `json:"commissionBps"`
	// 是否允许福利 U币（仅 OFFICIAL 生效；MERCHANT 恒为仅充值）。
	AllowWelfare *bool `json:"allowWelfare"`
}

// requireAdmin：要求管理员。
func (s *Service) requireAdmin(token string) error {
	want := strings.TrimSpace(s.adminToken)
	got := strings.TrimSpace(token)
	wantHash, gotHash := sha256.Sum256([]byte(want)), sha256.Sum256([]byte(got))
	if len(want) < 32 || len(want) > 512 || len(got) > 512 || subtle.ConstantTimeCompare(wantHash[:], gotHash[:]) != 1 {
		return &serviceError{http.StatusForbidden, "ADMIN_FORBIDDEN", "无运营权限"}
	}
	return nil
}

// AdminPatchShop：管理员部分更新店铺。
func (s *Service) AdminPatchShop(ctx context.Context, idOrCode, adminToken string, patch AdminShopPatch) (*ShopDescriptor, error) {
	if err := s.requireAdmin(adminToken); err != nil {
		return nil, err
	}
	return s.PatchShop(ctx, idOrCode, patch)
}

// validateShopMediaURL：校验店铺媒体URL。
func validateShopMediaURL(raw string) (string, bool) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", true
	}
	lower := strings.ToLower(u)
	switch {
	case strings.HasPrefix(lower, "https://"), strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "file://"):
		if len(u) > 512 {
			return "", false
		}
		return u, true
	case strings.HasPrefix(u, "/api/ugb/media/file/"):
		if len(u) > 512 || strings.Contains(u, "..") {
			return "", false
		}
		return u, true
	case strings.HasPrefix(u, "mall_cover/") || strings.HasPrefix(u, "mall_logo/"):
		// 上传落盘相对路径 → 规范成可被客户端 MediaUrl 解析的 API 路径
		if strings.Contains(u, "..") || len(u) > 480 {
			return "", false
		}
		return "/api/ugb/media/file/" + strings.TrimPrefix(u, "/"), true
	default:
		return "", false
	}
}

// isHexColor：isHex颜色。
func isHexColor(s string) bool {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// adminPatchShop：管理员部分更新店铺。
func (h handler) adminPatchShop(c *gin.Context) {
	token := strings.TrimSpace(c.GetHeader("X-Ugb-Mall-Admin"))
	if err := h.service.requireAdmin(token); err != nil {
		writeServiceError(c, err)
		return
	}
	var body AdminShopPatch
	if err := request.DecodeJSON(c, &body, 16<<10); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_FAILED", "请求体不合法")
		return
	}
	data, err := h.service.AdminPatchShop(c.Request.Context(), c.Param("id"), token, body)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}
