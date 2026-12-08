package upload

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"net/url"
	"strings"
	"testing"
)

// 为什么单独测嗅探：文件类型判断是上传链路的第一道安全闸。
// 客户端声明的 Content-Type 不可信（安卓常见 application/octet-stream），
// 服务端必须按 magic bytes 复核；错判一个字节，HEIC 就会被当成 audio/mp4 存下来，
// 或者把 HTML 当图片发到公开静态路由上。这里把每个分支的边界都钉死。

// jpegMagic 返回带 12 字节头的 JPEG 前缀（sniffMedia 要求 len>=12）。
func jpegMagic() []byte {
	return append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}, bytes.Repeat([]byte{0x00}, 4)...)
}

func pngMagic() []byte {
	return append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}, bytes.Repeat([]byte{0x00}, 4)...)
}

func webpMagic() []byte {
	// RIFF....WEBP
	data := make([]byte, 20)
	copy(data[0:4], "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	copy(data[8:12], "WEBP")
	copy(data[12:16], "VP8 ")
	return data
}

func wavMagic() []byte {
	data := make([]byte, 20)
	copy(data[0:4], "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	copy(data[8:12], "WAVE")
	return data
}

// TestSniffMediaMagicBytesMatrix 覆盖每种格式的 magic bytes 与近似但不该命中的样本。
func TestSniffMediaMagicBytesMatrix(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"JPEG SOI", jpegMagic(), "image/jpeg"},
		{"PNG 签名", pngMagic(), "image/png"},
		{"WebP RIFF/WEBP", webpMagic(), "image/webp"},
		{"WAV RIFF/WAVE", wavMagic(), "audio/wav"},
		{"MP3 ID3", append([]byte{'I', 'D', '3'}, bytes.Repeat([]byte{0}, 20)...), "audio/mpeg"},
		{"AMR", append([]byte("#!AMR"), bytes.Repeat([]byte{0}, 16)...), "audio/amr"},
		{"AAC ADTS", append([]byte{0xFF, 0xF1}, bytes.Repeat([]byte{0}, 18)...), "audio/aac"},
		{"M4A ftyp", ftypBytes("M4A "), "audio/mp4"},
		{"MP4 视频轨", trackMP4("vide"), "video/mp4"},
		{"HEIC major brand", ftypBytes("heic"), "image/heic"},
		{"HEIF mif1", ftypBytes("mif1"), "image/heic"},
		// 近似样本：RIFF 但既不是 WEBP 也不是 WAVE → 无法识别。
		{"RIFF 未知子类型", func() []byte {
			d := make([]byte, 20)
			copy(d[0:4], "RIFF")
			copy(d[8:12], "AVI ")
			return d
		}(), ""},
		// PNG 少了第 4 个字节就只是「0x89 P N G」前缀，不能误判。
		{"PNG 缺尾字节", []byte{0x89, 0x50, 0x4E, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, ""},
		{"全零", bytes.Repeat([]byte{0x00}, 32), ""},
		{"随机字节", bytes.Repeat([]byte{0x5A}, 32), ""},
		{"HTML", []byte("<html><body>hi</body></html>"), ""},
		{"短于12字节", []byte{0xFF, 0xD8, 0xFF}, ""},
		{"空", nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sniffMedia(tc.data); got != tc.want {
				t.Fatalf("sniffMedia = %q，期望 %q", got, tc.want)
			}
		})
	}
}

// TestSniffMediaHeifBrandVariants 覆盖 HEIF 的全部 brand 与 compatible brand 位置。
func TestSniffMediaHeifBrandVariants(t *testing.T) {
	majors := []string{"heic", "heix", "hevc", "hevx", "heim", "heis", "mif1", "msf1", "HEIC", "MIF1"}
	for _, brand := range majors {
		t.Run("major_"+brand, func(t *testing.T) {
			if got := sniffMedia(ftypBytes(brand)); got != "image/heic" {
				t.Fatalf("brand %q → %q", brand, got)
			}
		})
	}
	// compatible brand 出现在第 3、4 位也要识别（三星/小米的写法）。
	for _, compat := range [][]string{
		{"mp42", "heic"},
		{"isom", "mp42", "mif1"},
		{"msf1"},
	} {
		t.Run("compatible_"+strings.Join(compat, "_"), func(t *testing.T) {
			if got := sniffMedia(ftypBytes("mp42", compat...)); got != "image/heic" {
				t.Fatalf("compatible %v → %q", compat, got)
			}
		})
	}
	// 纯 MP4 品牌不能被误判成 HEIC。
	for _, brand := range []string{"mp42", "isom", "avc1", "M4A "} {
		if got := sniffMedia(ftypBytes(brand)); got == "image/heic" {
			t.Fatalf("brand %q 被误判成 HEIC", brand)
		}
	}
}

// TestSniffMediaVideoTrackDetection 覆盖 MP4 视频轨识别的边界：
// 只有 hdlr=vide 才算视频，mdat 里出现 "vide" 字符串不算。
func TestSniffMediaVideoTrackDetection(t *testing.T) {
	cases := []struct {
		name  string
		data  []byte
		video bool
		mime  string
	}{
		{"vide 轨", trackMP4("vide"), true, "video/mp4"},
		{"soun 轨", trackMP4("soun"), false, "audio/mp4"},
		{"mdat 里伪造 vide", append(mp4Box("ftyp", []byte("isom0000")), mp4Box("mdat", []byte("moovtrakmdiahdlr00000000vide"))...), false, "audio/mp4"},
		{"截断 box", []byte{0, 0, 0, 32, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, false, "audio/mp4"},
		{"不是 BMFF", bytes.Repeat([]byte{'x'}, 32), false, ""},
		{"16 字节以下", []byte{0, 0, 0, 8, 'f', 't', 'y', 'p'}, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasMP4VideoTrack(tc.data); got != tc.video {
				t.Fatalf("hasMP4VideoTrack = %v，期望 %v", got, tc.video)
			}
			if got := sniffMedia(tc.data); got != tc.mime {
				t.Fatalf("sniffMedia = %q，期望 %q", got, tc.mime)
			}
		})
	}
	// box size 溢出（^uint32(0)）必须被拒绝，不能触发越界读。
	bad := trackMP4("vide")
	binary.BigEndian.PutUint32(bad[:4], ^uint32(0))
	if hasMP4VideoTrack(bad) {
		t.Fatal("超大 box 被接受")
	}
}

// TestUploadLimitMatrix 覆盖各 kind/类型的大小上限矩阵与提示文案。
func TestUploadLimitMatrix(t *testing.T) {
	cases := []struct {
		name     string
		kind     string
		mime     string
		filename string
		want     int64
		message  string
	}{
		{"动态MP4", KindTrend, "video/mp4", "a.mp4", 64 << 20, "视频不能超过 64MB"},
		{"动态MP4后缀但octet", KindTrend, "application/octet-stream", "a.MP4", 64 << 20, "视频不能超过 64MB"},
		{"私聊视频", KindChatVideo, "video/mp4", "a.mp4", 64 << 20, "视频不能超过 64MB"},
		{"动态图片", KindTrend, "image/jpeg", "a.jpg", 8 << 20, "图片或语音不能超过 8MB"},
		{"头像MP4后缀但kind不对", KindAvatar, "video/mp4", "a.mp4", 8 << 20, "图片或语音不能超过 8MB"},
		{"照片", KindPhoto, "image/png", "a.png", 8 << 20, "图片或语音不能超过 8MB"},
		{"聊天图片", KindChatImage, "image/webp", "a.webp", 8 << 20, "图片或语音不能超过 8MB"},
		{"语音", KindChatVoice, "audio/amr", "a.amr", 8 << 20, "图片或语音不能超过 8MB"},
		{"背景", KindBackground, "image/jpeg", "a.jpg", 8 << 20, "图片或语音不能超过 8MB"},
		{"房间封面", KindRoomCover, "image/jpeg", "a.jpg", 8 << 20, "图片或语音不能超过 8MB"},
		{"商城封面", KindMallCover, "image/jpeg", "a.jpg", 8 << 20, "图片或语音不能超过 8MB"},
		{"空文件名", KindTrend, "", "", 8 << 20, "图片或语音不能超过 8MB"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := uploadLimit(tc.kind, tc.mime, tc.filename); got != tc.want {
				t.Fatalf("上限 = %d，期望 %d", got, tc.want)
			}
			if got := uploadLimitMessage(tc.want); got != tc.message {
				t.Fatalf("文案 = %q，期望 %q", got, tc.message)
			}
		})
	}
	// 上限常量本身：8MB / 64MB，改这里必须同步客户端。
	if maxUploadBytes != 8<<20 || maxTrendVideoBytes != 64<<20 {
		t.Fatalf("上限常量被改动: image=%d video=%d", maxUploadBytes, maxTrendVideoBytes)
	}
}

// TestExtByFilenameAndMimeMapping 覆盖后缀兜底识别与扩展名→MIME 映射。
func TestExtByFilenameAndMimeMapping(t *testing.T) {
	cases := []struct {
		name     string
		filename string
		wantExt  string
		wantOK   bool
		wantMime string
	}{
		{"大写JPG", "photo.JPG", ".jpg", true, "image/jpeg"},
		{"jpeg后缀", "photo.jpeg", ".jpeg", true, "image/jpeg"},
		{"png", "a.png", ".png", true, "image/png"},
		{"webp", "a.webp", ".webp", true, "image/webp"},
		{"mp4", "a.mp4", ".mp4", true, "video/mp4"},
		{"m4a", "a.m4a", ".m4a", true, "audio/mp4"},
		{"wav", "a.wav", ".wav", true, "audio/wav"},
		{"heic 不在白名单", "a.heic", ".heic", false, ""},
		{"gif 不在白名单", "a.gif", ".gif", false, ""},
		{"html 不在白名单", "a.html", ".html", false, ""},
		{"无后缀", "noext", "", false, ""},
		// path.Ext(".") 返回 "."，但它不在 MIME 白名单里，所以 ok=false；
		// 断言真实返回值，避免把「扩展名是点」当成「无扩展名」。
		{"只有点", ".", ".", false, ""},
		{"路径穿越式文件名", "../../etc/passwd.jpg", ".jpg", true, "image/jpeg"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ext, ok := extByFilename(tc.filename)
			if ok != tc.wantOK || ext != tc.wantExt {
				t.Fatalf("extByFilename(%q) = (%q,%v)，期望 (%q,%v)", tc.filename, ext, ok, tc.wantExt, tc.wantOK)
			}
			if ok && mimeByExt(ext) != tc.wantMime {
				t.Fatalf("mimeByExt(%q) = %q", ext, mimeByExt(ext))
			}
		})
	}
}

// TestReferencePathRejectsTraversalAndEncoding 覆盖引用路径的穿越/编码攻击面。
// ReferencePath 决定「这个 URL 能不能换回一个库里的媒体行」，一旦放过
// ../ 或 %2e%2e 就能把任意文件引用进聊天/动态。
func TestReferencePathRejectsTraversalAndEncoding(t *testing.T) {
	prefix := PublicURL("")
	cases := []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{"正常相对路径", prefix + "trend/2026/12/08/abc.jpg", "trend/2026/12/08/abc.jpg", true},
		{"兼容老前缀", "/api/ugb/media/file/avatar/x.png", "avatar/x.png", true},
		{"生产域名前缀", "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/photo/x.png", "photo/x.png", true},
		{"路径穿越", prefix + "trend/../../../etc/passwd", "", false},
		{"编码穿越", prefix + "trend/%2e%2e%2f%2e%2e%2fetc/passwd", "", false},
		{"双斜杠开头", prefix + "/etc/passwd", "", false},
		{"反斜杠", prefix + "trend\\..\\etc", "", false},
		{"冒号", prefix + "trend/a:b.jpg", "", false},
		{"NUL", prefix + "trend/a\x00.jpg", "", false},
		{"空串", "", "", false},
		{"超长", prefix + strings.Repeat("a", 5000), "", false},
		{"带 query", prefix + "trend/a.jpg?x=1", "", false},
		{"带 fragment", prefix + "trend/a.jpg#frag", "", false},
		{"带 userinfo", "https://u:p@host/api/ugb/media/file/trend/a.jpg", "", false},
		{"非前缀域名", "https://evil.com/api/ugb/media/file/trend/a.jpg", "", false},
		{"相对形式", "trend/a.jpg", "", false},
		{"点路径", prefix + "trend/./a.jpg", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ReferencePath(tc.raw)
			if ok != tc.ok {
				t.Fatalf("ReferencePath(%q) ok = %v，期望 %v（got=%q）", tc.raw, ok, tc.ok, got)
			}
			if ok && got != tc.want {
				t.Fatalf("ReferencePath(%q) = %q，期望 %q", tc.raw, got, tc.want)
			}
		})
	}
}

// TestResolveFileRejectsTraversalAndUnknownExt 覆盖静态路由的路径穿越与扩展名白名单。
// 这是「未鉴权公开路由」，必须挡住 ../、绝对路径、URL 编码与任意扩展名。
func TestResolveFileRejectsTraversalAndUnknownExt(t *testing.T) {
	ginSetTestMode()
	h := handler{baseDir: t.TempDir()}
	cases := []struct {
		name string
		rel  string
		ok   bool
	}{
		{"正常图片", "avatar/2026/12/08/a.jpg", true},
		{"正常视频", "trend/2026/12/08/a.mp4", true},
		{"穿越", "../etc/passwd.jpg", false},
		{"深层穿越", "avatar/../../etc/passwd.jpg", false},
		{"编码穿越", "avatar/%2e%2e/%2e%2e/etc/passwd.jpg", false},
		// 前导斜杠会被 TrimPrefix 掉，解析成 baseDir 下的相对路径——
		// 这仍是安全的（落在媒体根内），但必须确认没被当成宿主绝对路径。
		{"前导斜杠", "/etc/passwd.jpg", true},
		{"空路径", "", false},
		{"未知扩展名", "avatar/a.html", false},
		{"无扩展名", "avatar/a", false},
		{"双点文件名", "avatar/..jpg", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rel, _, _, ok := h.resolveFileForTest(tc.rel)
			if ok != tc.ok {
				t.Fatalf("resolveFile(%q) ok = %v，期望 %v（rel=%q）", tc.rel, ok, tc.ok, rel)
			}
		})
	}
}

// TestGatedAndAuditableKinds 覆盖「哪些 kind 必须过审」这张白名单。
func TestGatedAndAuditableKinds(t *testing.T) {
	gated := map[string]bool{
		KindTrend: true, KindAvatar: true, KindPhoto: true, KindBackground: true, KindChatImage: true,
		KindTrendVoice: false, KindChatVoice: false, KindChatVideo: false,
		KindRoomCover: false, KindMallCover: false, KindMallLogo: false,
	}
	for kind, want := range gated {
		if got := GatedImageKind(kind); got != want {
			t.Fatalf("GatedImageKind(%s) = %v，期望 %v", kind, got, want)
		}
	}
	auditable := map[string]bool{
		KindTrend: true, KindAvatar: true, KindPhoto: true, KindBackground: true,
		KindRoomCover: true, KindChatImage: true, KindMallCover: true, KindMallLogo: true,
		KindChatVoice: false, KindTrendVoice: false, KindChatVideo: false,
	}
	for kind, want := range auditable {
		if got := auditableImageKind(kind); got != want {
			t.Fatalf("auditableImageKind(%s) = %v，期望 %v", kind, got, want)
		}
	}
}

// TestPrivateKindClassification 覆盖私聊命名空间判定（决定是否必须鉴权）。
func TestPrivateKindClassification(t *testing.T) {
	cases := map[string]bool{
		"chat_image/a.jpg":    true,
		"chat_voice/a.amr":    true,
		"chat_video/a.mp4":    true,
		"avatar/a.jpg":        false,
		"photo/a.jpg":         false,
		"trend/a.jpg":         false,
		"chat_image":          false,
		"chat_imagex/a.jpg":   false,
		"prefix/chat_image/a": false,
		"":                    false,
	}
	for rel, want := range cases {
		if got := privateKind(rel); got != want {
			t.Fatalf("privateKind(%q) = %v，期望 %v", rel, got, want)
		}
	}
}

// TestPublicURLComposition 覆盖公共地址拼接与 base 配置。
func TestPublicURLComposition(t *testing.T) {
	t.Setenv("UGB_MEDIA_PUBLIC_BASE_URL", "")
	if got := PublicURL("trend/a.jpg"); got != "/api/ugb/media/file/trend/a.jpg" {
		t.Fatalf("默认地址 = %q", got)
	}
	t.Setenv("UGB_MEDIA_PUBLIC_BASE_URL", "https://cdn.example.com/")
	if got := PublicURL("trend/a.jpg"); got != "https://cdn.example.com/trend/a.jpg" {
		t.Fatalf("自定义地址 = %q", got)
	}
	// 结尾斜杠必须被裁掉，否则会出现 // 双斜杠。
	t.Setenv("UGB_MEDIA_PUBLIC_BASE_URL", "https://cdn.example.com///")
	if got := PublicURL("x.jpg"); got != "https://cdn.example.com/x.jpg" {
		t.Fatalf("多斜杠未裁剪: %q", got)
	}
}

// TestRandHexUniqueness 覆盖随机文件名的长度与碰撞风险。
func TestRandHexUniqueness(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		name := randHex(16)
		if len(name) != 32 {
			t.Fatalf("长度 = %d，期望 32", len(name))
		}
		for _, r := range name {
			if !strings.ContainsRune("0123456789abcdef", r) {
				t.Fatalf("非 hex 字符: %q", name)
			}
		}
		if seen[name] {
			t.Fatalf("1000 次内出现碰撞: %s", name)
		}
		seen[name] = true
	}
}

// TestPreviewEdgeWhitelist 覆盖预览尺寸白名单，防止任意尺寸打爆 CPU。
func TestPreviewEdgeWhitelist(t *testing.T) {
	cases := map[string]int{"48": 48, "360": 360, "720": 720}
	for raw, want := range cases {
		edge, ok := parsePreviewEdge(raw)
		if !ok || edge != want {
			t.Fatalf("parsePreviewEdge(%q) = (%d,%v)", raw, edge, ok)
		}
	}
	for _, raw := range []string{"", "0", "-1", "1024", "720.0", " 720", "48,360"} {
		if _, ok := parsePreviewEdge(raw); ok {
			t.Fatalf("非法尺寸 %q 被接受", raw)
		}
	}
}

// TestPreviewDimensionsGuard 覆盖解码前的尺寸守卫（防解压炸弹）。
func TestPreviewDimensionsGuard(t *testing.T) {
	cases := []struct {
		w, h int
		ok   bool
	}{
		{1, 1, true},
		{4096, 4096, false}, // 4096*4096 = 16M > 12M 像素上限
		{3000, 4000, true},  // 12M 正好等于上限
		{3001, 4000, false}, // 超过 12M
		{0, 100, false},
		{100, 0, false},
		{-1, 100, false},
		{4097, 1, false},
	}
	for _, tc := range cases {
		if got := previewDimensions(tc.w, tc.h); got != tc.ok {
			t.Fatalf("previewDimensions(%d,%d) = %v，期望 %v", tc.w, tc.h, got, tc.ok)
		}
	}
}

// TestMakePreviewRejectsNonImage 覆盖派生预览对非图片/超限输入的拒绝。
func TestMakePreviewRejectsNonImage(t *testing.T) {
	if got := makePreview(bytes.NewReader([]byte("not-an-image")), 360); len(got) != 0 {
		t.Fatalf("非图片被解码: %d 字节", len(got))
	}
	// 合法 PNG 能派生预览，且输出是 JPEG。
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	out := makePreview(bytes.NewReader(buf.Bytes()), 360)
	if len(out) < 2 || out[0] != 0xFF || out[1] != 0xD8 {
		t.Fatalf("派生结果不是 JPEG: %d 字节", len(out))
	}
}

// TestReferencePathEncodedForms 单独覆盖 URL 编码在 url.Parse 后的形态，
// 确保 %2e%2e 之类不会被解码成 .. 后放过。
func TestReferencePathEncodedForms(t *testing.T) {
	raw := PublicURL("trend/a%2e%2e/b.jpg")
	if _, ok := ReferencePath(raw); ok {
		u, _ := url.Parse(raw)
		t.Fatalf("编码路径被接受: path=%q rawpath=%q", u.Path, u.RawPath)
	}
}
