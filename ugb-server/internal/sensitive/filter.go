// Package sensitive — 敏感词过滤。
//
// 【Java对照】敏感词过滤器。
// 【路由】—
// 【入口】filter.go
// 【表】ugb_sensitive_word
// 【排查】误杀/漏杀：词库 level/status。
package sensitive

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// 文件 ugb-server/internal/sensitive/filter.go — 本文件职责：filter（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/sensitive/filter.go
// 搜: 敏感词 Build Contains ContainsDefault Default Engine Find Mask MaskDefault
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// 词库为 XOR+gzip 混淆的嵌入文件（避免二进制明文被杀软误报）。
//
//go:embed words.bin
var wordsBlob []byte

var wordsKey = []byte("ugb-sw-2026")

const TipBlocked = "含有敏感词"

// node 结构体：node（见实现）。
type node struct {
	next       map[rune]*node
	fail       *node
	out        *node
	wordLen    int
	asciiShort bool
}

// Engine 结构体：Engine（见实现）。
type Engine struct {
	root *node
}

var (
	defaultOnce sync.Once
	defaultEng  *Engine
)

// Default：Default（见实现）。
func Default() *Engine {
	defaultOnce.Do(func() {
		defaultEng = Build(strings.Split(decodeWords(), "\n"))
	})
	return defaultEng
}

// decodeWords：解码Words。
func decodeWords() string {
	if len(wordsBlob) == 0 {
		return ""
	}
	raw := make([]byte, len(wordsBlob))
	for i, b := range wordsBlob {
		raw[i] = b ^ wordsKey[i%len(wordsKey)]
	}
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	defer gr.Close()
	plain, err := io.ReadAll(gr)
	if err != nil {
		return ""
	}
	return string(plain)
}

// Build：组装。
func Build(words []string) *Engine {
	root := &node{next: map[rune]*node{}}
	for _, raw := range words {
		chars, asciiShort, ok := normalizeWord(raw)
		if !ok {
			continue
		}
		n := root
		for _, ch := range chars {
			child := n.next[ch]
			if child == nil {
				child = &node{next: map[rune]*node{}}
				n.next[ch] = child
			}
			n = child
		}
		if len(chars) > n.wordLen {
			n.wordLen = len(chars)
			n.asciiShort = asciiShort
		} else if len(chars) == n.wordLen {
			n.asciiShort = n.asciiShort || asciiShort
		}
	}
	buildFail(root)
	return &Engine{root: root}
}

// Contains：Contains（见实现）。
func (e *Engine) Contains(text string) bool {
	return len(e.Find(text)) > 0
}

// Mask：Mask（见实现）。
func (e *Engine) Mask(text string) string {
	hits := e.Find(text)
	if len(hits) == 0 {
		return text
	}
	runes := []rune(text)
	for _, h := range hits {
		for i := h[0]; i <= h[1] && i < len(runes); i++ {
			runes[i] = '*'
		}
	}
	return string(runes)
}

// Find：Find（见实现）。
func (e *Engine) Find(text string) [][2]int {
	if e == nil || e.root == nil || text == "" {
		return nil
	}
	chars, origin := compress(text)
	if len(chars) == 0 {
		return nil
	}
	runes := []rune(text)
	var raw [][2]int
	n := e.root
	for i, ch := range chars {
		for n != e.root && n.next[ch] == nil {
			n = n.fail
			if n == nil {
				n = e.root
				break
			}
		}
		if next := n.next[ch]; next != nil {
			n = next
		} else {
			n = e.root
		}
		for emit := n; emit != nil; emit = emit.out {
			if emit.wordLen == 0 {
				continue
			}
			startSig := i - emit.wordLen + 1
			if startSig < 0 {
				continue
			}
			if emit.asciiShort && !asciiBoundaryOK(runes, origin, startSig, i) {
				continue
			}
			raw = append(raw, [2]int{origin[startSig], origin[i]})
		}
	}
	return mergeRanges(raw)
}

// buildFail：组装失败构造。
func buildFail(root *node) {
	q := make([]*node, 0, 64)
	for _, child := range root.next {
		child.fail = root
		q = append(q, child)
	}
	for len(q) > 0 {
		current := q[0]
		q = q[1:]
		for ch, next := range current.next {
			q = append(q, next)
			f := current.fail
			for f != nil && f != root && f.next[ch] == nil {
				f = f.fail
			}
			if f == nil {
				next.fail = root
			} else if child := f.next[ch]; child != nil && child != next {
				next.fail = child
			} else {
				next.fail = root
			}
			fail := next.fail
			switch {
			case fail == nil || fail == root:
				next.out = nil
			case fail.wordLen > 0:
				next.out = fail
			default:
				next.out = fail.out
			}
		}
	}
}

// normalizeWord：normalizeWord（见实现）。
func normalizeWord(raw string) ([]rune, bool, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false, false
	}
	var out []rune
	for _, r := range foldRunes(raw) {
		if isNoise(r) {
			continue
		}
		out = append(out, r)
	}
	if len(out) < 2 {
		return nil, false, false
	}
	asciiShort := len(out) <= 3
	if asciiShort {
		for _, r := range out {
			if r > 127 || !isASCIIAlnum(r) {
				asciiShort = false
				break
			}
		}
	}
	return out, asciiShort, true
}

// compress：compress（见实现）。
func compress(text string) (chars []rune, origin []int) {
	runes := []rune(text)
	for i, r := range runes {
		r = foldRune(r)
		if isNoise(r) {
			continue
		}
		chars = append(chars, r)
		origin = append(origin, i)
	}
	return chars, origin
}

// foldRunes：foldRunes（见实现）。
func foldRunes(s string) []rune {
	out := make([]rune, 0, utf8.RuneCountInString(s))
	for _, r := range s {
		out = append(out, foldRune(r))
	}
	return out
}

// foldRune：foldRune（见实现）。
func foldRune(r rune) rune {
	if r >= 0xFF01 && r <= 0xFF5E {
		r = r - 0xFEE0
	}
	if r >= 'A' && r <= 'Z' {
		r = r + ('a' - 'A')
	}
	return r
}

// isNoise：归一化时要丢弃的字符。
// 攻击者用「零宽字符/格式控制符/变体选择符」把词拆开，肉眼仍是同一个词：
// 只看空白与标点会漏掉这些不可见字符，所以按 Unicode 类别 + 显式区间兜住。
func isNoise(r rune) bool {
	switch r {
	case 0, '\u200B', '\u200C', '\u200D', '\uFEFF', '\u00AD', '\u2060', '\u061C',
		'\u180E', '\u200E', '\u200F':
		return true
	}
	switch {
	case r >= 0x2061 && r <= 0x2064: // invisible operators
		return true
	case r >= 0x2066 && r <= 0x206F: // bidi isolates + deprecated format chars
		return true
	case r >= 0x202A && r <= 0x202E: // bidi embedding/override
		return true
	case r >= 0x180B && r <= 0x180D: // Mongolian free variation selectors
		return true
	case r >= 0xFE00 && r <= 0xFE0F: // variation selectors
		return true
	case r >= 0xE0100 && r <= 0xE01EF: // variation selectors supplement
		return true
	case r >= 0xE0020 && r <= 0xE007F: // tag characters
		return true
	case r >= 0xFFF9 && r <= 0xFFFB: // interlinear annotation
		return true
	}
	// Cf 覆盖上面没列到的所有「不可见格式字符」。
	if unicode.Is(unicode.Cf, r) {
		return true
	}
	if unicode.IsSpace(r) || unicode.IsControl(r) {
		return true
	}
	if unicode.IsPunct(r) || unicode.IsSymbol(r) {
		return true
	}
	return false
}

// isASCIIAlnum：isASCIIAlnum（见实现）。
func isASCIIAlnum(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// asciiBoundaryOK：asciiBoundaryOK（见实现）。
func asciiBoundaryOK(runes []rune, origin []int, startSig, endSig int) bool {
	leftOK := origin[startSig] == 0 || !isASCIIAlnum(runes[origin[startSig]-1])
	rightIdx := origin[endSig] + 1
	rightOK := rightIdx >= len(runes) || !isASCIIAlnum(runes[rightIdx])
	return leftOK && rightOK
}

// mergeRanges：mergeRanges（见实现）。
func mergeRanges(in [][2]int) [][2]int {
	if len(in) == 0 {
		return nil
	}
	// insertion sort by start then end desc
	for i := 1; i < len(in); i++ {
		j := i
		for j > 0 && (in[j][0] < in[j-1][0] || (in[j][0] == in[j-1][0] && in[j][1] > in[j-1][1])) {
			in[j], in[j-1] = in[j-1], in[j]
			j--
		}
	}
	out := make([][2]int, 0, len(in))
	cur := in[0]
	for i := 1; i < len(in); i++ {
		n := in[i]
		if n[0] <= cur[1]+1 {
			if n[1] > cur[1] {
				cur[1] = n[1]
			}
		} else {
			out = append(out, cur)
			cur = n
		}
	}
	out = append(out, cur)
	return out
}

// ContainsDefault：ContainsDefault（见实现）。
func ContainsDefault(text string) bool { return Default().Contains(text) }

// MaskDefault：MaskDefault（见实现）。
func MaskDefault(text string) string { return Default().Mask(text) }
