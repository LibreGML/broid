package sticker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBuiltinListsPlatformStickers：内置表情只读目录、只返回 id/url，不写库也不进审核。
func TestBuiltinListsPlatformStickers(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.png", "a.webp", "note.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 直接构造：与 #67 的 NewService(store, db) 签名变更无关，两 PR 任意顺序合并都能编译。
	service := &Service{}
	service.SetBuiltinDir(dir)
	items, err := service.Builtin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items=%d want=2", len(items))
	}
	if items[0].ID != "a" || items[1].ID != "b" {
		t.Fatalf("order/ids=%v,%v", items[0].ID, items[1].ID)
	}
	for _, item := range items {
		if !strings.HasPrefix(item.URL, builtinCDNBase) {
			t.Fatalf("url=%q", item.URL)
		}
	}
}

// TestBuiltinMissingDir：目录未部署时返回空列表，不是 500。
func TestBuiltinMissingDir(t *testing.T) {
	// 直接构造：与 #67 的 NewService(store, db) 签名变更无关，两 PR 任意顺序合并都能编译。
	service := &Service{}
	service.SetBuiltinDir(filepath.Join(t.TempDir(), "absent"))
	items, err := service.Builtin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("items=%d want=0", len(items))
	}
}
