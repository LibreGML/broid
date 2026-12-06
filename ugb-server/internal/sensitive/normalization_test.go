package sensitive

import "testing"

// TestNormalizationEvades：大小写/全角/零宽/格式控制符都必须归一化后再匹配。
func TestNormalizationEvades(t *testing.T) {
	engine := Build([]string{"赌博", "porn"})
	cases := []string{
		"赌博",                     // 原样
		"赌\u200B博",               // 零宽空格
		"赌\uFEFF博",               // BOM/零宽不换行
		"赌\u2060博",               // word joiner
		"赌\u202E博",               // bidi override
		"赌\uFE0F博",               // 变体选择符
		"赌\U000E0041博",           // tag 字符（补充私用区）
		"ＰＯＲＮ",                   // 全角大写
		"PoRn",                   // 大小写混写
		"p\u200Bo\u200Br\u200Bn", // 零宽拆字母
		"ｐｏｒｎ",                   // 全角小写
	}
	for _, text := range cases {
		if !engine.Contains(text) {
			t.Fatalf("should detect %q", text)
		}
	}
	// 正常文本不能被误杀。
	if engine.Contains("今天天气不错") {
		t.Fatal("false positive")
	}
}

// TestMaskKeepsOrigin：屏蔽必须按原文区间替换，不能把归一化后的错位写到原文。
func TestMaskKeepsOrigin(t *testing.T) {
	engine := Build([]string{"porn"})
	got := engine.Mask("看p\u200Bo\u200Br\u200Bn了")
	// 掩码按原文区间覆盖：p + ZWSP + o + ZWSP + r + ZWSP + n 共 7 个字符。
	want := "看*******了"
	if got != want {
		t.Fatalf("mask=%q want=%q", got, want)
	}
}
