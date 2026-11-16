package mall

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yougeban/ugb-server/internal/server/response"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
)

// 文件 ugb-server/internal/mall/hub.go — 本文件职责：hub（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/mall/hub.go
// 搜: 商城 订单 发货 退款 结算 UGB_MALL_ADMIN_TOKEN commission payable ClearDemoShops ConnectorDesc ConnectorParams Hub HubResponse HubSection HubTab OfficialShopID ShopDescriptor ShopDetail /api/ugb/media/file/ AUTH_UNAUTHORIZED INT...
// API: /api/ugb/media/file/
// ERR: AUTH_UNAUTHORIZED INTERNAL_ERROR PAY_CHANNEL_UNAVAILABLE
const (
	kindOfficial   = "OFFICIAL"
	kindDemo       = "DEMO"
	kindMerchant   = "MERCHANT"
	kindComingSoon = "COMING_SOON"

	shopStatusON = "ON"

	collectWallet   = "WALLET"
	collectSelf     = "SELF"
	collectPlatform = "PLATFORM"
	collectNone     = "NONE"

	connNativeShelf = "NATIVE_SHELF"
	connPlatformH5  = "PLATFORM_H5"
	connExternalH5  = "EXTERNAL_H5"
	connExternalBr  = "EXTERNAL_BROWSER"
	connNone        = "NONE"

	// openIn 原语：客户端只认这五种；新 connector.type 由服务端映射到其一，免发版。
	openNativeShelf = "NATIVE_SHELF"
	openShellWeb    = "SHELL_WEBVIEW"
	openPlainWeb    = "PLAIN_WEBVIEW"
	openBrowser     = "SYSTEM_BROWSER"
	openNone        = "NONE"

	jsBridgeNone   = "none"
	jsBridgeWallet = "mall_wallet"

	officialCode = "ugb_official"
	schemaVer    = 3

	hubTabAllKey   = "__all__"
	hubTabAllTitle = "全部"
	maxTagRunes    = 8
	maxTagsPerShop = 5
)

// ConnectorParams is the JSON blob inside Shop.connector.params.
// 客户端打开店时只读本结构；禁止按 shop_code 分支。
// ConnectorParams 结构体：ConnectorParams（见实现）。
type ConnectorParams struct {
	EntryURL    string `json:"entryUrl,omitempty"`
	ShelfShopID string `json:"shelfShopId,omitempty"`
	OpenIn      string `json:"openIn,omitempty"`      // NATIVE_SHELF|SHELL_WEBVIEW|PLAIN_WEBVIEW|SYSTEM_BROWSER|NONE
	JsBridge    string `json:"jsBridge,omitempty"`    // none|mall_wallet
	BannerText  string `json:"bannerText,omitempty"`  // 非空则店壳展示提示条
	AccentColor string `json:"accentColor,omitempty"` // 封面渐变辅色；空则客户端由 themeColor 推算
}

// ConnectorDesc 结构体：ConnectorDesc（见实现）。
type ConnectorDesc struct {
	Type   string          `json:"type"`
	Params ConnectorParams `json:"params"`
}

// ShopDescriptor 结构体：店铺Descriptor。
type ShopDescriptor struct {
	SchemaVersion int           `json:"schemaVersion"`
	ID            string        `json:"id"`
	Code          string        `json:"code"`
	Kind          string        `json:"kind"`
	Name          string        `json:"name"`
	Slogan        string        `json:"slogan"`
	LogoURL       string        `json:"logoUrl"`
	CoverURL      string        `json:"coverUrl"`
	CategoryTags  []string      `json:"categoryTags"`
	Badge         string        `json:"badge"`
	ThemeColor    string        `json:"themeColor"`
	Status        string        `json:"status"`
	SortOrder     int           `json:"sortOrder"`
	CollectMode   string        `json:"collectMode"`
	CollectLabel  string        `json:"collectLabel"`
	Connector     ConnectorDesc `json:"connector"`
}

// HubTab 结构体：HubTab（见实现）。
type HubTab struct {
	Key   string `json:"key"`   // "__all__" or tag text
	Title string `json:"title"` // display label
}

// HubSection 结构体：HubSection（见实现）。
type HubSection struct {
	Key   string           `json:"key"`
	Title string           `json:"title"`
	Shops []ShopDescriptor `json:"shops"`
}

// HubResponse 结构体：HubResponse（见实现）。
type HubResponse struct {
	SchemaVersion int              `json:"schemaVersion"`
	Tabs          []HubTab         `json:"tabs"`
	Shops         []ShopDescriptor `json:"shops"`
	Sections      []HubSection     `json:"sections,omitempty"`
}

// OfficialShopID：Official店铺ID。
func (s *Service) OfficialShopID(ctx context.Context) (int64, error) {
	shop, err := s.store.FindShopByCode(ctx, officialCode)
	if err != nil {
		return 0, err
	}
	if shop == nil {
		return 0, nil
	}
	return shop.ID, nil
}

// Hub：Hub（见实现）。
func (s *Service) Hub(ctx context.Context) (HubResponse, error) {
	rows, err := s.store.ListHubShops(ctx)
	if err != nil {
		return HubResponse{}, err
	}
	// Official store is legacy/placeholder — never surface on Hub.
	shops := make([]ShopDescriptor, 0, len(rows))
	for i := range rows {
		if rows[i].Kind == kindOfficial {
			continue
		}
		shops = append(shops, toDescriptor(&rows[i]))
	}
	tabs := buildHubTabs(shops)
	// Transitional sections: single "brands" bucket so old clients still show a grid.
	return HubResponse{
		SchemaVersion: schemaVer,
		Tabs:          tabs,
		Shops:         shops,
		Sections: []HubSection{
			{Key: "brands", Title: "入驻商店", Shops: shops},
		},
	}, nil
}

// tagStat 结构体：tagStat（见实现）。
type tagStat struct {
	count     int
	firstRank int // lower = earlier in hub order (sort_order then id)
}

// buildHubTabs：组装HubTabs。
func buildHubTabs(shops []ShopDescriptor) []HubTab {
	stats := make(map[string]*tagStat)
	order := make([]string, 0)
	for i := range shops {
		rank := shops[i].SortOrder*1_000_000 + i
		for _, tag := range shops[i].CategoryTags {
			st, ok := stats[tag]
			if !ok {
				stats[tag] = &tagStat{count: 1, firstRank: rank}
				order = append(order, tag)
				continue
			}
			st.count++
			if rank < st.firstRank {
				st.firstRank = rank
			}
		}
	}
	// Sort by frequency desc, then first appearance rank asc.
	sorted := append([]string(nil), order...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := stats[sorted[i]], stats[sorted[j]]
		if a.count != b.count {
			return a.count > b.count
		}
		return a.firstRank < b.firstRank
	})
	tabs := make([]HubTab, 0, 1+len(sorted))
	tabs = append(tabs, HubTab{Key: hubTabAllKey, Title: hubTabAllTitle})
	for _, tag := range sorted {
		tabs = append(tabs, HubTab{Key: tag, Title: tag})
	}
	return tabs
}

// ShopDetail：店铺Detail。
func (s *Service) ShopDetail(ctx context.Context, idOrCode string) (*ShopDescriptor, error) {
	var shop *ugb.MallShop
	var err error
	if id, parseErr := strconv.ParseInt(idOrCode, 10, 64); parseErr == nil && id > 0 {
		shop, err = s.store.FindShopByID(ctx, id)
	} else {
		shop, err = s.store.FindShopByCode(ctx, idOrCode)
	}
	if err != nil {
		return nil, err
	}
	if shop == nil || shop.DeletedAt != nil || shop.Status != shopStatusON {
		return nil, &serviceError{http.StatusNotFound, "SHOP_NOT_FOUND", "店铺不存在或已下架"}
	}
	d := toDescriptor(shop)
	return &d, nil
}

// ClearDemoShops：清空Demo店铺。
func (s *Service) ClearDemoShops(ctx context.Context) (int64, error) {
	return s.store.SoftDeleteDemoShops(ctx)
}

// toDescriptor：toDescriptor（见实现）。
func toDescriptor(shop *ugb.MallShop) ShopDescriptor {
	params := ConnectorParams{}
	if len(shop.ConnectorParams) > 0 {
		_ = json.Unmarshal(shop.ConnectorParams, &params)
	}
	params = normalizeConnectorParams(shop, params)
	tags := parseTags(shop.CategoryTags)
	badge, collectLabel := badgesFor(shop)
	return ShopDescriptor{
		SchemaVersion: schemaVer,
		ID:            strconv.FormatInt(shop.ID, 10),
		Code:          shop.ShopCode,
		Kind:          shop.Kind,
		Name:          shop.Name,
		Slogan:        shop.Slogan,
		LogoURL:       normalizeShopMediaURL(shop.LogoURL),
		CoverURL:      normalizeShopMediaURL(shop.CoverURL),
		CategoryTags:  tags,
		Badge:         badge,
		ThemeColor:    shop.ThemeColor,
		Status:        shop.Status,
		SortOrder:     shop.SortOrder,
		CollectMode:   shop.CollectMode,
		CollectLabel:  collectLabel,
		Connector: ConnectorDesc{
			Type:   shop.ConnectorType,
			Params: params,
		},
	}
}

// normalizeConnectorParams 把任意 connector.type 收敛为客户端已知的 openIn 原语，
// 保证「只改库/只改后端」即可接入新店与新类型，无需发 App。
func normalizeConnectorParams(shop *ugb.MallShop, params ConnectorParams) ConnectorParams {
	// 原生货架：UGB 商城与入驻商家（MERCHANT + NATIVE_SHELF）都按 shopId 打开平台内货架。
	if params.ShelfShopID == "" && (shop.Kind == kindOfficial || shop.ConnectorType == connNativeShelf) {
		params.ShelfShopID = strconv.FormatInt(shop.ID, 10)
	}
	if params.EntryURL == "" && shop.ConnectorType == connNativeShelf && shop.Kind == kindOfficial {
		params.EntryURL = "file:///android_asset/h5/mall.html"
	}
	openIn := strings.ToUpper(strings.TrimSpace(params.OpenIn))
	if openIn == "" {
		openIn = defaultOpenIn(shop.ConnectorType, params.EntryURL)
	}
	switch openIn {
	case openNativeShelf, openShellWeb, openPlainWeb, openBrowser, openNone:
		params.OpenIn = openIn
	default:
		// 未知 openIn：有 URL 走系统浏览器，否则不打开（老客户端可安全降级）
		if strings.TrimSpace(params.EntryURL) != "" {
			params.OpenIn = openBrowser
		} else {
			params.OpenIn = openNone
		}
	}
	js := strings.ToLower(strings.TrimSpace(params.JsBridge))
	if js == "" {
		if params.OpenIn == openNativeShelf {
			js = jsBridgeWallet
		} else {
			js = jsBridgeNone
		}
	}
	params.JsBridge = js
	params.BannerText = ""
	if strings.TrimSpace(params.AccentColor) == "" {
		params.AccentColor = deriveAccentColor(shop.ThemeColor)
	}
	return params
}

// defaultOpenIn：default打开In。
func defaultOpenIn(connectorType, entryURL string) string {
	switch strings.ToUpper(strings.TrimSpace(connectorType)) {
	case connNativeShelf:
		return openNativeShelf
	case connPlatformH5:
		return openShellWeb
	case connExternalH5:
		// 外链商家页默认带店壳（切店/顶栏）；可用 params.openIn 覆盖为 PLAIN_WEBVIEW
		return openShellWeb
	case connExternalBr:
		return openBrowser
	case connNone:
		return openNone
	default:
		// MINI_PROGRAM / LIVE_ROOM / 未来类型：有入口 URL 先浏览器打开，待客户端原生能力再改 openIn
		if strings.TrimSpace(entryURL) != "" {
			return openBrowser
		}
		return openNone
	}
}

// deriveAccentColor：deriveAccent颜色。
func deriveAccentColor(theme string) string {
	theme = strings.TrimSpace(theme)
	if theme == "" {
		return "#8B7CFF"
	}
	raw := strings.TrimPrefix(theme, "#")
	if len(raw) != 6 {
		return theme
	}
	var r, g, b int
	if _, err := fmt.Sscanf(raw, "%02x%02x%02x", &r, &g, &b); err != nil {
		return theme
	}
	r = min(255, r+36)
	g = min(255, g+18)
	b = min(255, b+28)
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

// badgesFor：badgesFor（见实现）。
func badgesFor(shop *ugb.MallShop) (badge, collectLabel string) {
	switch shop.Kind {
	case kindDemo:
		badge = "实例"
	case kindComingSoon:
		badge = "即将开业"
	case kindMerchant:
		badge = "入驻商家"
	}
	switch shop.CollectMode {
	case collectWallet:
		collectLabel = "U币兑换"
	case collectSelf:
		collectLabel = "品牌直营"
	case collectPlatform:
		collectLabel = "平台担保"
	}
	return badge, collectLabel
}

// normalizeShopMediaURL 把相对媒体路径收成客户端可加载的形式（Hub 下发即用）。
func normalizeShopMediaURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "file://") {
		return u
	}
	if strings.HasPrefix(u, "/api/ugb/media/file/") {
		return u
	}
	if strings.HasPrefix(u, "mall_cover/") || strings.HasPrefix(u, "mall_logo/") {
		return "/api/ugb/media/file/" + strings.TrimPrefix(u, "/")
	}
	return u
}

// parseTags：解析Tags。
func parseTags(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var arr []string
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		return normalizeTags(arr)
	}
	parts := strings.Split(raw, ",")
	return normalizeTags(parts)
}

// normalizeTags：normalizeTags（见实现）。
func normalizeTags(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, p := range in {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		runes := []rune(p)
		if len(runes) > maxTagRunes {
			p = string(runes[:maxTagRunes])
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
		if len(out) >= maxTagsPerShop {
			break
		}
	}
	return out
}

// hub：hub（见实现）。
func (h handler) hub(c *gin.Context) {
	if _, ok := h.currentUser(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	data, err := h.service.Hub(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, data)
}

// shopDetail：店铺Detail。
func (h handler) shopDetail(c *gin.Context) {
	if _, ok := h.currentUser(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	data, err := h.service.ShopDetail(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.Data(c, http.StatusOK, data)
}

// clearDemos：清空Demos。
func (h handler) clearDemos(c *gin.Context) {
	token := strings.TrimSpace(c.GetHeader("X-Ugb-Mall-Admin"))
	if err := h.service.requireAdmin(token); err != nil {
		writeServiceError(c, err)
		return
	}
	n, err := h.service.ClearDemoShops(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
		return
	}
	response.Data(c, http.StatusOK, map[string]any{"cleared": n})
}

// platformPayCreate：平台Pay创建。
func (h handler) platformPayCreate(c *gin.Context) {
	if _, ok := h.currentUser(c); !ok {
		response.Error(c, http.StatusUnauthorized, "AUTH_UNAUTHORIZED", "请先登录")
		return
	}
	response.Error(c, http.StatusServiceUnavailable, "PAY_CHANNEL_UNAVAILABLE", "平台代收渠道尚未开通")
}
