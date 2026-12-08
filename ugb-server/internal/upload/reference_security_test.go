package upload

// reference_security_test.go — 媒体引用路径的安全边界测试。
//
// 为什么需要这个文件：ReferencePath 决定「服务端接受哪个媒体 URL 作为引用」。
// 它是路径穿越（../、编码绕过、空字节、盘符）的唯一防线。放过去就意味着
// 攻击者可以让任意文件被当作已审核媒体引用。此前只有 sniff_test 覆盖类型嗅探。
//
// 覆盖维度：
//   - 正常：三种合法前缀（PublicURL、/api/ugb/media/file/、完整域名前缀）
//   - 穿越：../ 各种深度、编码 %2e%2e、反斜杠、绝对路径
//   - 非法字符：% : \ 空字节
//   - URL 结构：userInfo、query、fragment、RawPath 必须拒绝
//   - 边界：空串、超长（>4096）、只有前缀没有路径

import (
	"strings"
	"testing"
)

func TestReferencePathAcceptsValidPaths(t *testing.T) {
	pub := PublicURL("")
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"public_url_prefix", pub + "avatar/2026/10/abc.jpg", "avatar/2026/10/abc.jpg"},
		{"api_prefix", "/api/ugb/media/file/avatar/2026/10/abc.jpg", "avatar/2026/10/abc.jpg"},
		{"full_domain_prefix", "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/avatar/2026/10/abc.jpg", "avatar/2026/10/abc.jpg"},
		{"flat_hash_file", "/api/ugb/media/file/" + strings.Repeat("a", 48) + ".jpg", strings.Repeat("a", 48) + ".jpg"},
		{"deep_path", "/api/ugb/media/file/a/b/c/d/e.png", "a/b/c/d/e.png"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ReferencePath(tc.raw)
			if !ok {
				t.Fatalf("应接受: %q", tc.raw)
			}
			if got != tc.want {
				t.Fatalf("路径=%q want=%q", got, tc.want)
			}
		})
	}
}

func TestReferencePathRejectsTraversal(t *testing.T) {
	base := "/api/ugb/media/file/"
	cases := []string{
		base + "../etc/passwd",
		base + "../../../etc/passwd",
		base + "a/../../b",
		base + "./a",
		base + "a/./b",
		base + "..",
		base + "../",
		base + "a/..",
	}
	for _, raw := range cases {
		t.Run(strings.ReplaceAll(raw, "/", "_"), func(t *testing.T) {
			if _, ok := ReferencePath(raw); ok {
				t.Fatalf("路径穿越必须拒绝: %q", raw)
			}
		})
	}
}

func TestReferencePathRejectsEncodedTraversal(t *testing.T) {
	base := "/api/ugb/media/file/"
	// % 出现在路径里直接拒绝（防止 %2e%2e 编码绕过）。
	cases := []string{
		base + "%2e%2e/etc/passwd",
		base + "..%2fetc",
		base + "a%00b",
		base + "a%2Fb",
	}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			if _, ok := ReferencePath(raw); ok {
				t.Fatalf("编码绕过必须拒绝: %q", raw)
			}
		})
	}
}

func TestReferencePathRejectsIllegalChars(t *testing.T) {
	base := "/api/ugb/media/file/"
	cases := []string{
		base + "a\\b",        // 反斜杠
		base + "a:b",         // 冒号（Windows 盘符）
		base + "C:\\Windows", // 盘符
		base + "a\x00b",     // 空字节
	}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			if _, ok := ReferencePath(raw); ok {
				t.Fatalf("非法字符必须拒绝: %q", raw)
			}
		})
	}
}

func TestReferencePathRejectsAbsoluteAndLeadingSlash(t *testing.T) {
	base := "/api/ugb/media/file/"
	// 前缀之后又以 / 开头 → 绝对路径，拒绝。
	if _, ok := ReferencePath(base + "/etc/passwd"); ok {
		t.Fatal("前缀后带前导斜杠必须拒绝")
	}
}

func TestReferencePathRejectsUrlStructure(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"userinfo", "https://user:pass@minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.jpg"},
		{"query", "/api/ugb/media/file/a.jpg?x=1"},
		{"fragment", "/api/ugb/media/file/a.jpg#frag"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := ReferencePath(tc.raw); ok {
				t.Fatalf("URL 结构非法必须拒绝: %q", tc.raw)
			}
		})
	}
}

func TestReferencePathRejectsBoundaryInputs(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"too_long", "/api/ugb/media/file/" + strings.Repeat("a", 4100)},
		{"prefix_only", "/api/ugb/media/file/"},
		{"unknown_prefix", "https://evil.example.com/a.jpg"},
		{"no_prefix", "avatar/2026/10/a.jpg"},
		{"malformed_url", "://bad"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if p, ok := ReferencePath(tc.raw); ok {
				t.Fatalf("应拒绝: %q，但返回了 %q", truncateStr(tc.raw), p)
			}
		})
	}
}

func TestReferencePathLengthBoundary(t *testing.T) {
	base := "/api/ugb/media/file/"
	// 正好 4096 字节应接受，4097 应拒绝。
	prefixLen := len(base)
	validPath := strings.Repeat("a", 4096-prefixLen)
	if _, ok := ReferencePath(base + validPath); !ok {
		t.Fatalf("正好 4096 字节应接受（实际 path 长度 %d）", len(base+validPath))
	}
	tooLong := base + validPath + "a"
	if _, ok := ReferencePath(tooLong); ok {
		t.Fatal("4097 字节应拒绝")
	}
}

func truncateStr(s string) string {
	if len(s) > 50 {
		return s[:50] + "..."
	}
	return s
}
