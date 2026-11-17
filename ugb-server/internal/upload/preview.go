package upload

import (
	"bytes"
	"container/list"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// 文件 ugb-server/internal/upload/preview.go — 派生预览（列表用小图，避免拉原图）。
// LOC: ugb-server/internal/upload/preview.go
// 搜: ugb_preview 48 360 720 列表缩略图
// API: （查询参数 ugb_preview）
// ERR: （本文件无直接 response.Error/Failure 码）

const (
	previewEdgeTiny   = 48
	previewEdgeFeed   = 360
	previewEdgeDetail = 720
)

// publicPreviewPath：公开媒体命名空间可派生预览。
func publicPreviewPath(rel string) bool {
	kind, _, found := strings.Cut(filepath.ToSlash(rel), "/")
	if !found {
		return false
	}
	switch kind {
	case KindTrend, KindAvatar, KindPhoto, KindBackground, KindRoomCover:
		return true
	default:
		return false
	}
}

// privatePreviewPath：已鉴权私聊图片也可派生预览（气泡列表加速）。
func privatePreviewPath(rel string) bool {
	kind, _, found := strings.Cut(filepath.ToSlash(rel), "/")
	if !found {
		return false
	}
	return kind == KindChatImage
}

// parsePreviewEdge：仅允许固定档位，防任意尺寸打爆 CPU。
func parsePreviewEdge(raw string) (int, bool) {
	switch raw {
	case "48":
		return previewEdgeTiny, true
	case "360":
		return previewEdgeFeed, true
	case "720":
		return previewEdgeDetail, true
	default:
		return 0, false
	}
}

// previewEntry 结构体：previewEntry（见实现）。
type previewEntry struct {
	key  string
	data []byte
}

// previewCache 结构体：previewCache（见实现）。
type previewCache struct {
	mu    sync.Mutex
	lru   *list.List
	items map[string]*list.Element
	slots chan struct{}
}

func newPreviewCache() *previewCache {
	return &previewCache{lru: list.New(), items: make(map[string]*list.Element), slots: make(chan struct{}, 4)}
}

var publicPreviews = newPreviewCache()

func (p *previewCache) get(key string) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	if item, ok := p.items[key]; ok {
		p.lru.MoveToFront(item)
		return item.Value.(previewEntry).data
	}
	return nil
}

func (p *previewCache) put(key string, data []byte) {
	if len(data) == 0 || len(data) > 32<<10 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if item, ok := p.items[key]; ok {
		p.lru.MoveToFront(item)
		item.Value = previewEntry{key: key, data: data}
		return
	}
	p.items[key] = p.lru.PushFront(previewEntry{key: key, data: data})
	for p.lru.Len() > 128 {
		old := p.lru.Back()
		if old == nil {
			break
		}
		p.lru.Remove(old)
		delete(p.items, old.Value.(previewEntry).key)
	}
}

// previewDimensions：previewDimensions（见实现）。
func previewDimensions(width, height int) bool {
	return width > 0 && height > 0 && width <= 4096 && height <= 4096 && int64(width)*int64(height) <= 12_000_000
}

// makePreview：按边长派生 JPEG。
func makePreview(file io.ReadSeeker, edge int) []byte {
	defer file.Seek(0, io.SeekStart)
	if edge < previewEdgeTiny {
		edge = previewEdgeTiny
	}
	config, format, err := image.DecodeConfig(io.LimitReader(file, maxUploadBytes+1))
	if err != nil || (format != "jpeg" && format != "png") || !previewDimensions(config.Width, config.Height) {
		return nil
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil
	}
	source, _, err := image.Decode(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return nil
	}
	bounds := source.Bounds()
	if !previewDimensions(bounds.Dx(), bounds.Dy()) {
		return nil
	}
	// 原图已小于目标边：仍重编码为较小 JPEG，避免列表拉 PNG 原图。
	w, h := edge, edge
	if bounds.Dx() >= bounds.Dy() {
		h = max(1, edge*bounds.Dy()/bounds.Dx())
		w = edge
		if bounds.Dx() < edge {
			w = bounds.Dx()
			h = max(1, bounds.Dy())
		}
	} else {
		w = max(1, edge*bounds.Dx()/bounds.Dy())
		h = edge
		if bounds.Dy() < edge {
			h = bounds.Dy()
			w = max(1, bounds.Dx())
		}
	}
	target := image.NewRGBA(image.Rect(0, 0, w, h))
	// Average a bounded 4x4 sample per source tile to preserve dominant tones
	// without a second full-image pass. Alpha uses the app's neutral surface.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, count uint64
			x0, x1 := x*bounds.Dx()/w, max(x*bounds.Dx()/w+1, (x+1)*bounds.Dx()/w)
			y0, y1 := y*bounds.Dy()/h, max(y*bounds.Dy()/h+1, (y+1)*bounds.Dy()/h)
			for sampleY := 0; sampleY < 4; sampleY++ {
				sy := y0 + min(y1-y0-1, (2*sampleY+1)*(y1-y0)/8)
				for sampleX := 0; sampleX < 4; sampleX++ {
					sx := x0 + min(x1-x0-1, (2*sampleX+1)*(x1-x0)/8)
					cr, cg, cb, ca := source.At(bounds.Min.X+sx, bounds.Min.Y+sy).RGBA()
					r += uint64(cr + (0xffff-ca)*244/255)
					g += uint64(cg + (0xffff-ca)*248/255)
					b += uint64(cb + (0xffff-ca)*251/255)
					count++
				}
			}
			target.SetRGBA(x, y, color.RGBA{uint8(r / count >> 8), uint8(g / count >> 8), uint8(b / count >> 8), 255})
		}
	}
	var encoded bytes.Buffer
	quality := 72
	if edge <= previewEdgeTiny {
		quality = 65
	}
	if jpeg.Encode(&encoded, target, &jpeg.Options{Quality: quality}) != nil {
		return nil
	}
	return encoded.Bytes()
}

// servePreview：servePreview（见实现）。
func (h *handler) servePreview(c *gin.Context, rel string, file *os.File, info os.FileInfo) bool {
	values, exists := c.GetQueryArray("ugb_preview")
	edge, edgeOK := 0, false
	if exists && len(values) == 1 {
		edge, edgeOK = parsePreviewEdge(values[0])
	}
	privateOK := c.GetBool("ugb.privateMedia") && privatePreviewPath(rel)
	publicOK := !c.GetBool("ugb.privateMedia") && publicPreviewPath(rel)
	if !edgeOK || (!privateOK && !publicOK) || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxUploadBytes {
		return false
	}
	ext := strings.ToLower(filepath.Ext(rel))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return false
	}
	key := h.baseDir + "\x00" + rel + "\x00" + strconv.Itoa(edge) + "\x00" + strconv.FormatInt(info.Size(), 10) + ":" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
	data := publicPreviews.get(key)
	if data == nil {
		select {
		case publicPreviews.slots <- struct{}{}:
			defer func() { <-publicPreviews.slots }()
		default:
			return false
		}
		data = makePreview(file, edge)
		if len(data) == 0 {
			return false
		}
		publicPreviews.put(key, data)
	}
	c.Header("Content-Type", "image/jpeg")
	if strings.HasPrefix(filepath.ToSlash(rel), KindAvatar+"/") {
		c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	}
	if !c.GetBool("ugb.privateMedia") {
		c.Header("Cache-Control", "public, max-age=604800")
	}
	// ServeContent honors HEAD, conditional requests and byte ranges consistently.
	http.ServeContent(c.Writer, c.Request, "preview.jpg", info.ModTime(), bytes.NewReader(data))
	return true
}
