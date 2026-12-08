package sensitive

// sensitive_boundary_test.go — 敏感词引擎的边界与并发测试。
//
// 为什么需要这个文件：现有测试覆盖了归一化绕过与掩码区间，但没覆盖：
//   - 极端输入（空串、超长文本、纯符号、emoji、生僻字）
//   - 词表边界（空词表、单字符词、超长词、重复词、空白词）
//   - Find 的区间正确性（重叠词、相邻词、首尾命中）
//   - 并发安全（Engine 是全站共享的，多请求并发调用必须无竞态）
//   - Mask 的幂等（对已掩码文本再掩码不应变化）
//
// 这些是内容安全链路的最后一道闸，出错要么漏放违规内容，要么误杀正常发言。

import (
	"strings"
	"sync"
	"testing"
)

// ── 极端输入 ─────────────────────────────────────────────────────

func TestContainsExtremeInputs(t *testing.T) {
	e := Build([]string{"赌博", "porn"})

	cases := []struct {
		name string
		text string
		want bool
	}{
		{"empty", "", false},
		{"only_space", "     ", false},
		{"only_newlines", "\n\n\n", false},
		{"only_punctuation", "！？。，、；：", false},
		{"only_emoji", "😀😁😂🤣", false},
		{"only_symbols", "!@#$%^&*()", false},
		{"single_char", "赌", false},          // 词是「赌博」，单字不该命中
		{"half_word", "赌", false},
		{"full_word", "赌博", true},
		{"word_at_start", "赌博害人", true},
		{"word_at_end", "不要赌博", true},
		{"word_in_middle", "我反对赌博行为", true},
		{"very_long_no_hit", strings.Repeat("好", 100000), false},
		{"very_long_with_hit", strings.Repeat("好", 50000) + "赌博" + strings.Repeat("好", 50000), true},
		{"zero_width_only", "\u200B\u200B\u200B", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := e.Contains(tc.text); got != tc.want {
				t.Fatalf("Contains(%q)=%v want %v", truncate(tc.text), got, tc.want)
			}
		})
	}
}

func truncate(s string) string {
	if len(s) > 40 {
		return s[:40] + "..."
	}
	return s
}

// ── 词表边界 ─────────────────────────────────────────────────────

func TestBuildEdgeCases(t *testing.T) {
	t.Run("empty_word_list", func(t *testing.T) {
		e := Build(nil)
		if e == nil {
			t.Fatal("空词表不应返回 nil")
		}
		if e.Contains("赌博") {
			t.Fatal("空词表不应命中任何内容")
		}
	})

	t.Run("empty_string_word_ignored", func(t *testing.T) {
		e := Build([]string{"", "  ", "赌博"})
		if e.Contains("今天天气不错") {
			t.Fatal("空词不应导致误杀")
		}
		if !e.Contains("赌博") {
			t.Fatal("有效词应生效")
		}
	})

	t.Run("single_char_word_ignored", func(t *testing.T) {
		// 单字符词会误杀正常文本，必须被忽略。
		e := Build([]string{"买", "卖", "的"})
		if e.Contains("我去买菜") {
			t.Fatal("单字符词应被忽略")
		}
	})

	t.Run("duplicate_words_ok", func(t *testing.T) {
		e := Build([]string{"赌博", "赌博", "赌博"})
		if !e.Contains("赌博") {
			t.Fatal("重复词仍应命中")
		}
	})

	t.Run("very_long_word", func(t *testing.T) {
		long := strings.Repeat("长", 500)
		e := Build([]string{long})
		if !e.Contains(long) {
			t.Fatal("超长词应能命中自身")
		}
		if e.Contains(strings.Repeat("长", 499)) {
			t.Fatal("不完整的超长词不应命中")
		}
	})

	t.Run("whitespace_in_word_trimmed", func(t *testing.T) {
		e := Build([]string{"  赌博  "})
		if !e.Contains("赌博") {
			t.Fatal("词前后空白应被 trim")
		}
	})
}

// ── Find 区间正确性 ──────────────────────────────────────────────

func TestFindRanges(t *testing.T) {
	e := Build([]string{"赌博", "porn"})

	t.Run("no_hit", func(t *testing.T) {
		if got := e.Find("今天天气不错"); len(got) != 0 {
			t.Fatalf("不应有命中，实际 %v", got)
		}
	})

	t.Run("single_hit_range", func(t *testing.T) {
		text := "不要赌博"
		got := e.Find(text)
		if len(got) == 0 {
			t.Fatal("应有一处命中")
		}
		// Find 返回的是【rune 下标区间】（Mask 直接按它改 []rune），不是字节偏移。
		first := got[0]
		runes := []rune(text)
		if first[0] < 0 || first[1] >= len(runes) || first[0] > first[1] {
			t.Fatalf("区间非法: %v (rune 长度=%d)", first, len(runes))
		}
		if got := string(runes[first[0] : first[1]+1]); got != "赌博" {
			t.Fatalf("区间切出的内容不是词: %q", got)
		}
	})

	t.Run("multiple_hits", func(t *testing.T) {
		text := "赌博和porn都不好"
		got := e.Find(text)
		if len(got) < 2 {
			t.Fatalf("应至少两处命中，实际 %d: %v", len(got), got)
		}
	})

	t.Run("hit_at_start", func(t *testing.T) {
		text := "赌博害人"
		got := e.Find(text)
		if len(got) == 0 || got[0][0] != 0 {
			t.Fatalf("命中应在开头: %v", got)
		}
	})

	t.Run("hit_at_end", func(t *testing.T) {
		text := "不要赌博"
		got := e.Find(text)
		if len(got) == 0 {
			t.Fatal("应有命中")
		}
		// rune 区间：结尾命中的 end 必须是最后一个 rune 的下标。
		last := got[len(got)-1]
		runes := []rune(text)
		if last[1] != len(runes)-1 {
			t.Fatalf("命中应在结尾: %v rune 长度=%d", last, len(runes))
		}
		if s := string(runes[last[0] : last[1]+1]); s != "赌博" {
			t.Fatalf("结尾区间切出内容不对: %q", s)
		}
	})
}

// ── Mask 边界 ───────────────────────────────────────────────────

func TestMaskBoundaries(t *testing.T) {
	e := Build([]string{"赌博", "porn"})

	t.Run("no_hit_unchanged", func(t *testing.T) {
		text := "今天天气不错"
		if got := e.Mask(text); got != text {
			t.Fatalf("无命中应原样返回，got=%q", got)
		}
	})

	t.Run("empty_unchanged", func(t *testing.T) {
		if got := e.Mask(""); got != "" {
			t.Fatalf("空串应原样返回，got=%q", got)
		}
	})

	t.Run("hit_replaced_with_stars", func(t *testing.T) {
		got := e.Mask("不要赌博")
		if strings.Contains(got, "赌博") {
			t.Fatalf("命中词应被掩码，got=%q", got)
		}
		if !strings.Contains(got, "*") {
			t.Fatalf("应出现掩码字符，got=%q", got)
		}
	})

	t.Run("mask_preserves_length", func(t *testing.T) {
		// 按 rune 计数：掩码后字符数应与原文一致（每个命中字符换成一个 *）。
		text := "不要赌博"
		got := e.Mask(text)
		if len([]rune(got)) != len([]rune(text)) {
			t.Fatalf("掩码应保持字符数: %d vs %d (%q)", len([]rune(got)), len([]rune(text)), got)
		}
	})

	t.Run("mask_is_idempotent", func(t *testing.T) {
		once := e.Mask("不要赌博")
		twice := e.Mask(once)
		if once != twice {
			t.Fatalf("对已掩码文本再掩码应不变: %q -> %q", once, twice)
		}
	})

	t.Run("multiple_hits_all_masked", func(t *testing.T) {
		got := e.Mask("赌博和porn都不好")
		if strings.Contains(got, "赌博") || strings.Contains(strings.ToLower(got), "porn") {
			t.Fatalf("所有命中都应被掩码，got=%q", got)
		}
	})
}

// ── 并发安全 ────────────────────────────────────────────────────

func TestConcurrentAccess(t *testing.T) {
	// Engine 是全站共享实例，HTTP handler 会并发调用。必须无竞态。
	e := Default()
	var wg sync.WaitGroup
	const workers = 16
	const iterations = 200

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				switch i % 3 {
				case 0:
					_ = e.Contains("这是一段正常的测试文本")
				case 1:
					_ = e.Mask("这是一段正常的测试文本")
				default:
					_ = e.Find("这是一段正常的测试文本")
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestConcurrentBuildIsolation(t *testing.T) {
	// 各自 Build 的引擎互不影响：一个引擎的词不应出现在另一个引擎里。
	var wg sync.WaitGroup
	wg.Add(2)
	var e1, e2 *Engine
	go func() { defer wg.Done(); e1 = Build([]string{"词甲甲"}) }()
	go func() { defer wg.Done(); e2 = Build([]string{"词乙乙"}) }()
	wg.Wait()

	if !e1.Contains("词甲甲") {
		t.Fatal("e1 应命中自己的词")
	}
	if e1.Contains("词乙乙") {
		t.Fatal("e1 不应命中 e2 的词")
	}
	if !e2.Contains("词乙乙") {
		t.Fatal("e2 应命中自己的词")
	}
}

// ── 默认字典 ────────────────────────────────────────────────────

func TestDefaultEngineReusable(t *testing.T) {
	// Default() 多次调用应返回可用引擎（内部可能缓存）。
	for i := 0; i < 3; i++ {
		e := Default()
		if e == nil {
			t.Fatal("Default() 不应返回 nil")
		}
	}
	// 便捷函数与引擎结果一致。
	text := "今天天气不错"
	if ContainsDefault(text) != Default().Contains(text) {
		t.Fatal("ContainsDefault 应与 Default().Contains 一致")
	}
	if MaskDefault(text) != Default().Mask(text) {
		t.Fatal("MaskDefault 应与 Default().Mask 一致")
	}
}
