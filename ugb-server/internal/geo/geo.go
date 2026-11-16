// Package geo — 地理距离等。
//
// 【Java对照】Geo 工具。
// 【路由】（用户资料等会调用）
// 【入口】geo.go
// 【表】—
// 【排查】距离异常：坐标字段与单位。
package geo

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// 文件 ugb-server/internal/geo/geo.go — 本文件职责：geo（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/geo/geo.go
// 搜: 距离 城市 Cities CityCatalog Config DistanceMeters FeedCityMatch HotCities LocationResult NormalizeCity ProvinceCities Region ReverseGeocode SanitizeTrendCity
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
//go:embed cities.json
var citiesJSON []byte

// ProvinceCities 结构体：ProvinceCities（见实现）。
type ProvinceCities struct {
	Province string   `json:"province"`
	Cities   []string `json:"cities"`
}

// CityCatalog 结构体：City目录。
type CityCatalog struct {
	Hot       []string         `json:"hot"`
	Provinces []ProvinceCities `json:"provinces"`
}

// LocationResult 结构体：LocationResult（见实现）。
type LocationResult struct {
	Province       *string `json:"province"`
	City           *string `json:"city"`
	District       *string `json:"district"`
	Adcode         *string `json:"adcode"`
	RegionResolved bool    `json:"regionResolved"`
}

// Region 结构体：Region（见实现）。
type Region struct {
	Province string
	City     string
	District string
	Adcode   string
	Resolved bool
	Source   string
}

// Config 结构体：配置。
type Config struct {
	Provider   string
	MapKey     string
	Timeout    time.Duration
	HTTPClient *http.Client
}

var (
	catalogOnce sync.Once
	catalog     []ProvinceCities
	catalogErr  error
)

// Cities：Cities（见实现）。
func Cities() ([]ProvinceCities, error) {
	catalogOnce.Do(func() {
		catalogErr = json.Unmarshal(citiesJSON, &catalog)
	})
	return catalog, catalogErr
}

// HotCities：HotCities（见实现）。
func HotCities() []string {
	return []string{"北京", "上海", "广州", "深圳", "杭州", "成都", "重庆", "武汉", "西安", "南京", "苏州", "长沙", "郑州", "天津", "青岛"}
}

// NormalizeCity：NormalizeCity（见实现）。
func NormalizeCity(city string) string {
	city = strings.TrimSpace(city)
	suffixes := []string{"特别行政区", "壮族自治区", "回族自治区", "维吾尔自治区", "自治区", "市", "地区", "盟"}
	for {
		matched := false
		for _, suffix := range suffixes {
			if strings.HasSuffix(city, suffix) && len([]rune(city)) > len([]rune(suffix)) {
				city = strings.TrimSuffix(city, suffix)
				matched = true
				break
			}
		}
		if !matched {
			break
		}
	}
	return city
}

// SanitizeTrendCity：Sanitize动态City。
func SanitizeTrendCity(city string) string {
	city = NormalizeCity(city)
	if city == "" {
		return ""
	}
	if utf8.RuneCountInString(city) > 32 {
		return ""
	}
	for _, r := range city {
		if unicode.IsLetter(r) || unicode.Is(unicode.Han, r) || r == '·' || r == '-' || r == '—' {
			continue
		}
		return ""
	}
	return city
}

// FeedCityMatch mirrors ugb_trend feed SQL after SanitizeTrendCity on the filter:
// both sides NormalizeCity so legacy「市 / 自治区」rows still match.
// FeedCityMatch：FeedCity匹配。
func FeedCityMatch(stored, filter string) bool {
	stored = strings.TrimSpace(stored)
	filter = strings.TrimSpace(filter)
	if stored == "" || filter == "" {
		return false
	}
	return NormalizeCity(stored) == NormalizeCity(filter)
}

// DistanceMeters：DistanceMeters（见实现）。
func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earth = 6371000.0
	p1 := lat1 * math.Pi / 180
	p2 := lat2 * math.Pi / 180
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(p1)*math.Cos(p2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earth * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// ReverseGeocode：ReverseGeocode（见实现）。
func ReverseGeocode(ctx context.Context, cfg Config, latitude, longitude float64, cityHint string) (Region, error) {
	hint := strings.TrimSpace(cityHint)
	if !strings.EqualFold(cfg.Provider, "tencent") || len(cfg.MapKey) < 16 {
		if hint == "" {
			return Region{Source: "UNRESOLVED"}, nil
		}
		return Region{City: hint, Source: "CITY_HINT", Resolved: false}, nil
	}
	client := cfg.HTTPClient
	if client == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = 3 * time.Second
		}
		client = &http.Client{Timeout: timeout}
	}
	q := url.Values{}
	q.Set("location", fmt.Sprintf("%f,%f", latitude, longitude))
	q.Set("key", cfg.MapKey)
	endpoint := "https://apis.map.qq.com/ws/geocoder/v1/?" + q.Encode()

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return Region{}, err
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		if resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504 {
			lastErr = fmt.Errorf("tencent map http %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			if hint != "" {
				return Region{City: hint, Source: "CITY_HINT"}, nil
			}
			return Region{Source: "UNRESOLVED"}, nil
		}
		var payload struct {
			Status int `json:"status"`
			Result struct {
				AddressComponent struct {
					Province string `json:"province"`
					City     string `json:"city"`
					District string `json:"district"`
				} `json:"address_component"`
				AdInfo struct {
					Adcode string `json:"adcode"`
				} `json:"ad_info"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			lastErr = err
			continue
		}
		if payload.Status == 120 || payload.Status == 121 {
			lastErr = fmt.Errorf("tencent map quota status %d", payload.Status)
			continue
		}
		if payload.Status != 0 {
			if hint != "" {
				return Region{City: hint, Source: "CITY_HINT"}, nil
			}
			return Region{Source: "UNRESOLVED"}, nil
		}
		city := strings.TrimSpace(payload.Result.AddressComponent.City)
		if city == "" {
			city = strings.TrimSpace(payload.Result.AddressComponent.Province)
		}
		city = NormalizeCity(city)
		return Region{
			Province: strings.TrimSpace(payload.Result.AddressComponent.Province),
			City:     city,
			District: strings.TrimSpace(payload.Result.AddressComponent.District),
			Adcode:   strings.TrimSpace(payload.Result.AdInfo.Adcode),
			Resolved: city != "",
			Source:   "TENCENT_MAP",
		}, nil
	}
	if hint != "" {
		return Region{City: hint, Source: "CITY_HINT"}, nil
	}
	if lastErr != nil {
		return Region{Source: "UNRESOLVED"}, lastErr
	}
	return Region{Source: "UNRESOLVED"}, nil
}

// ToLocationResult：ToLocationResult（见实现）。
func ToLocationResult(region Region) LocationResult {
	out := LocationResult{RegionResolved: region.Resolved}
	if region.Province != "" {
		p := region.Province
		out.Province = &p
	}
	if region.City != "" {
		c := region.City
		out.City = &c
	}
	if region.District != "" {
		d := region.District
		out.District = &d
	}
	if region.Adcode != "" {
		a := region.Adcode
		out.Adcode = &a
	}
	return out
}
