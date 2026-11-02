package mall

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/request"
	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// AdminShopPatch is a partial update for one shop (ops / SQL 替身).
// 指针字段：nil = 不改；传空串可清空 URL。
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
}

func (s *Service) requireAdmin(token string) error {
	want := strings.TrimSpace(s.adminToken)
	got := strings.TrimSpace(token)
	wantHash, gotHash := sha256.Sum256([]byte(want)), sha256.Sum256([]byte(got))
	if len(want) < 32 || len(want) > 512 || len(got) > 512 || subtle.ConstantTimeCompare(wantHash[:], gotHash[:]) != 1 {
		return &serviceError{http.StatusForbidden, "ADMIN_FORBIDDEN", "无运营权限"}
	}
	return nil
}

func (s *Service) AdminPatchShop(ctx context.Context, idOrCode, adminToken string, patch AdminShopPatch) (*ShopDescriptor, error) {
	if err := s.requireAdmin(adminToken); err != nil {
		return nil, err
	}
	var shop *ugb.MallShop
	var err error
	if id, parseErr := strconv.ParseInt(idOrCode, 10, 64); parseErr == nil && id > 0 {
		shop, err = s.store.FindShopByID(ctx, id)
	} else {
		shop, err = s.store.FindShopByCode(ctx, strings.TrimSpace(idOrCode))
	}
	if err != nil {
		return nil, err
	}
	if shop == nil || shop.DeletedAt != nil {
		return nil, &serviceError{http.StatusNotFound, "SHOP_NOT_FOUND", "店铺不存在"}
	}

	fields := map[string]any{}
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" || len([]rune(name)) > 64 {
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "店名不合法"}
		}
		fields["name"] = name
	}
	if patch.Slogan != nil {
		slogan := strings.TrimSpace(*patch.Slogan)
		if len([]rune(slogan)) > 120 {
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "slogan 过长"}
		}
		fields["slogan"] = slogan
	}
	if patch.LogoURL != nil {
		u, ok := validateShopMediaURL(*patch.LogoURL)
		if !ok {
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "logoUrl 须为 http(s) 或 /api/ugb/media/file/ 路径"}
		}
		fields["logo_url"] = u
	}
	if patch.CoverURL != nil {
		u, ok := validateShopMediaURL(*patch.CoverURL)
		if !ok {
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "coverUrl 须为 http(s) 或 /api/ugb/media/file/ 路径"}
		}
		fields["cover_url"] = u
	}
	if patch.CategoryTags != nil {
		tags := normalizeTags(*patch.CategoryTags)
		b, _ := json.Marshal(tags)
		fields["category_tags"] = string(b)
	}
	if patch.ThemeColor != nil {
		color := strings.TrimSpace(*patch.ThemeColor)
		if color != "" && !isHexColor(color) {
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "themeColor 须为 #RRGGBB"}
		}
		if color == "" {
			color = "#C77BFF"
		}
		fields["theme_color"] = color
	}
	if patch.Status != nil {
		st := strings.ToUpper(strings.TrimSpace(*patch.Status))
		if st != shopStatusON && st != "OFF" {
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "status 仅 ON|OFF"}
		}
		fields["status"] = st
	}
	if patch.CollectMode != nil {
		mode := strings.ToUpper(strings.TrimSpace(*patch.CollectMode))
		switch mode {
		case collectWallet, collectSelf, collectPlatform, collectNone:
			fields["collect_mode"] = mode
		default:
			return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "collectMode 不合法"}
		}
	}
	if patch.SortOrder != nil {
		fields["sort_order"] = *patch.SortOrder
	}
	if len(fields) == 0 {
		return nil, &serviceError{http.StatusBadRequest, "VALIDATION_FAILED", "没有可更新字段"}
	}

	if err := s.store.UpdateShopFields(ctx, shop.ID, fields); err != nil {
		return nil, err
	}
	updated, err := s.store.FindShopByID(ctx, shop.ID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, &serviceError{http.StatusNotFound, "SHOP_NOT_FOUND", "店铺不存在"}
	}
	d := toDescriptor(updated)
	return &d, nil
}

// validateShopMediaURL accepts absolute http(s), file://, empty (clear), or UGB media path.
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
