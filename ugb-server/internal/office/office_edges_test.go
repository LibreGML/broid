package office

import (
	"strings"
	"testing"
	"time"
)

// 本文件覆盖 office 包的纯函数边界：去重指纹的窗口切分、字段敏感性、
// Unicode 计数与 IP 归一化。这些函数决定了「什么算重复提交」和「IP 记成什么」，
// 一旦偏离，线上表现是所有用户被判重复或同一用户被重复计数，且很难从日志看出来。

func TestContactFingerprintWindowBoundary(t *testing.T) {
	// 指纹按 10 分钟（600 秒）对齐取整，窗口是 [k*600, (k+1)*600)。
	// 边界必须精确：599 秒内同指纹（连点去重），600 秒跨界必须不同（真实二次提交）。
	in := validContact()
	base := time.Unix(1765000000, 0).UTC()             // 固定基准，避免依赖当前时间
	window := int64(contactDedupeWindow / time.Second) // 600
	// 把基准对齐到窗口起点。
	start := time.Unix(base.Unix()/window*window, 0).UTC()

	first := ContactFingerprint(in, start)
	if got := ContactFingerprint(in, start.Add(time.Duration(window-1)*time.Second)); got != first {
		t.Fatal("窗口内最后一秒的指纹应相同")
	}
	if got := ContactFingerprint(in, start.Add(time.Duration(window)*time.Second)); got == first {
		t.Fatal("跨窗口（正好 600 秒）的指纹必须不同")
	}
	if got := ContactFingerprint(in, start.Add(-time.Second)); got == first {
		t.Fatal("窗口前 1 秒属于上一个窗口，指纹必须不同")
	}
	// 同一窗口内任意偏移都相同。
	for _, offset := range []int64{0, 1, 300, 599} {
		if got := ContactFingerprint(in, start.Add(time.Duration(offset)*time.Second)); got != first {
			t.Fatalf("窗口内偏移 %d 秒的指纹应相同", offset)
		}
	}
	// 指纹长度固定为 sha256 hex。
	if len(first) != 64 {
		t.Fatalf("指纹长度=%d 期望 64", len(first))
	}
}

func TestContactFingerprintFieldSensitivity(t *testing.T) {
	// 每个参与指纹的字段都必须真的影响结果：漏掉任何一个，
	// 都会让「不同人/不同诉求」被误判成重复提交而丢失。
	at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	base := validContact()
	want := ContactFingerprint(base, at)

	variants := map[string]ContactInput{
		"IP变化":    {Name: base.Name, Email: base.Email, Subject: base.Subject, Message: base.Message, ClientIP: "198.51.100.1"},
		"邮箱变化":    {Name: base.Name, Email: "other@b.com", Subject: base.Subject, Message: base.Message, ClientIP: base.ClientIP},
		"主题变化":    {Name: base.Name, Email: base.Email, Subject: "别的主题", Message: base.Message, ClientIP: base.ClientIP},
		"正文变化":    {Name: base.Name, Email: base.Email, Subject: base.Subject, Message: "别的诉求", ClientIP: base.ClientIP},
		"正文加一个字符": {Name: base.Name, Email: base.Email, Subject: base.Subject, Message: base.Message + "!", ClientIP: base.ClientIP},
	}
	for name, v := range variants {
		if got := ContactFingerprint(v, at); got == want {
			t.Fatalf("%s 后指纹未变化，该字段未参与去重", name)
		}
	}

	// 邮箱大小写与首尾空格不敏感（提交时已归一），姓名不参与指纹——
	// 同一人换一种称呼再提交同一诉求仍应判重复。
	same := ContactInput{Name: "李四", Email: " A@B.COM ", Subject: base.Subject, Message: base.Message, ClientIP: base.ClientIP}
	if got := ContactFingerprint(same, at); got != want {
		t.Fatal("邮箱大小写/空格或姓名差异不应改变指纹")
	}
}

func TestNormalizeContactInputUnicodeCounts(t *testing.T) {
	// 长度按「字符（rune）」计，与 MySQL VARCHAR 的字符语义一致。
	// 如果误用 len() 按字节算，64 个汉字会被算成 192 而全部拒绝。
	cases := []struct {
		name    string
		input   ContactInput
		wantErr string
	}{
		{
			name:  "64个汉字",
			input: ContactInput{Name: strings.Repeat("名", 64), Email: "a@b.com", Message: "x"},
		},
		{
			name:    "65个汉字",
			input:   ContactInput{Name: strings.Repeat("名", 65), Email: "a@b.com", Message: "x"},
			wantErr: "称呼需为 1-64 个字",
		},
		{
			name:  "64个emoji",
			input: ContactInput{Name: strings.Repeat("😀", 64), Email: "a@b.com", Message: "x"},
		},
		{
			name:    "65个emoji",
			input:   ContactInput{Name: strings.Repeat("😀", 65), Email: "a@b.com", Message: "x"},
			wantErr: "称呼需为 1-64 个字",
		},
		{
			name:  "2000个汉字正文",
			input: ContactInput{Name: "张三", Email: "a@b.com", Message: strings.Repeat("文", 2000)},
		},
		{
			name:    "2001个汉字正文",
			input:   ContactInput{Name: "张三", Email: "a@b.com", Message: strings.Repeat("文", 2001)},
			wantErr: "留言需为 1-2000 个字",
		},
		{
			name:    "10KB正文",
			input:   ContactInput{Name: "张三", Email: "a@b.com", Message: strings.Repeat("a", 10*1024)},
			wantErr: "留言需为 1-2000 个字",
		},
		{
			// 现状记录：net/mail.ParseAddress 接受 UTF-8 本地部分，中文邮箱能通过校验
			// 并落进 VARCHAR(190)。下游发信大概率失败，但这里不拦——锁定现状，
			// 若产品要求「只收 ASCII 邮箱」，需要在校验里额外限制。
			name:  "邮箱含中文（当前放行）",
			input: ContactInput{Name: "张三", Email: "张三@例子.com", Message: "x"},
		},
		{
			name:    "邮箱带显示名",
			input:   ContactInput{Name: "张三", Email: "张三 <a@b.com>", Message: "x"},
			wantErr: "邮箱格式不正确",
		},
		{
			name:    "邮箱含换行",
			input:   ContactInput{Name: "张三", Email: "a@b.com\nBcc: x@y.com", Message: "x"},
			wantErr: "邮箱格式不正确",
		},
		{
			// 现状记录：net/mail 认为 a@b 合法（域名不要求含点），所以这类地址能提交成功。
			// 属于校验宽松点：真实用户极少这样填，但垃圾提交可以借此绕过格式过滤。
			name:  "邮箱缺域名点（当前放行）",
			input: ContactInput{Name: "张三", Email: "a@b", Message: "x"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := normalizeContactInput(tc.input)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("期望错误 %q，实际通过: %+v", tc.wantErr, out)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("错误=%q 期望包含 %q", err.Error(), tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("期望通过，实际 %v", err)
			}
		})
	}
}

func TestNormalizeContactInputTrimsAndLowercases(t *testing.T) {
	// 归一化结果直接进指纹与数据库：必须 trim 且邮箱小写，
	// 否则「 a@b.com」与「a@b.com」会被当成两次不同提交。
	out, err := normalizeContactInput(ContactInput{
		Name:     "  张三  ",
		Email:    "  A@B.Com  ",
		Subject:  "  合作  ",
		Message:  "  你好  ",
		ClientIP: " 203.0.113.9:8080 ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Name != "张三" {
		t.Fatalf("name=%q", out.Name)
	}
	if out.Email != "a@b.com" {
		t.Fatalf("email=%q", out.Email)
	}
	if out.Subject != "合作" {
		t.Fatalf("subject=%q", out.Subject)
	}
	if out.Message != "你好" {
		t.Fatalf("message=%q", out.Message)
	}
	if out.ClientIP != "203.0.113.9" {
		t.Fatalf("client_ip=%q", out.ClientIP)
	}
}

func TestNormalizeClientIPMore(t *testing.T) {
	// IP 归一的边界：IPv6 压缩形式、IPv4-mapped、注入串、超长串、空端口。
	cases := map[string]string{
		"203.0.113.9":       "203.0.113.9",
		"203.0.113.9:65535": "203.0.113.9",
		"0.0.0.0":           "0.0.0.0",
		"255.255.255.255":   "255.255.255.255",
		"256.1.1.1":         "",
		"-1.0.0.1":          "",
		"2001:db8::1":       "2001:db8::1",
		"2001:0db8:0000:0000:0000:0000:0000:0001": "2001:db8::1",
		"[2001:db8::1]:80":                        "2001:db8::1",
		"::1":                                     "::1",
		"::ffff:203.0.113.9":                      "203.0.113.9",
		"":                                        "",
		"   ":                                     "",
		"1.2.3.4.5":                               "",
		"'; DROP TABLE ugb_office_download_ip; --": "",
		strings.Repeat("9", 100):                   "",
	}
	for in, want := range cases {
		if got := NormalizeClientIP(in); got != want {
			t.Fatalf("NormalizeClientIP(%q)=%q 期望 %q", in, got, want)
		}
	}
}
