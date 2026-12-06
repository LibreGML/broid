package sticker

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 文件 ugb-server/internal/sticker/builtin.go — 平台内置表情清单。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/sticker/builtin.go
// 搜: 内置表情 免审核 builtin 平台预置
// API: /api/ugb/stickers/builtin
// ERR: （本文件无直接 response.Error/Failure 码）
//
// 为什么需要：客户端「每次添加先上传再收藏」会让内置表情也走一遍上传+机器审核，
// 既慢又可能因为审核把平台预置图打成 QUARANTINE。内置表情是平台预置资源，
// 直接返回 id/url，不写 ugb_chat_sticker、不进审核队列。

// builtinCDNBase：平台预置表情在 CDN 上的目录（与热门表情同一前缀约定）。
const builtinCDNBase = "https://pic.jsxzygb.com/platform-stickers/"

// builtinExts：客户端能渲染的内置表情格式。
var builtinExts = map[string]bool{
	".png": true, ".webp": true, ".jpg": true, ".jpeg": true, ".gif": true,
}

// SetBuiltinDir：内置表情目录（默认 assets/stickers）；测试用临时目录。
func (s *Service) SetBuiltinDir(dir string) {
	if strings.TrimSpace(dir) != "" {
		s.builtinDir = dir
	}
}

// Builtin：返回平台内置表情。目录不存在时返回空列表而不是错误：
// 未部署预置图不等于接口不可用。
func (s *Service) Builtin(ctx context.Context) ([]Item, error) {
	dir := s.builtinDir
	if dir == "" {
		dir = "assets/stickers"
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []Item{}, nil
		}
		return nil, err
	}
	items := make([]Item, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !builtinExts[ext] {
			continue
		}
		id := strings.TrimSuffix(name, filepath.Ext(name))
		if id == "" {
			continue
		}
		items = append(items, Item{ID: id, URL: builtinCDNBase + name})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items, nil
}
