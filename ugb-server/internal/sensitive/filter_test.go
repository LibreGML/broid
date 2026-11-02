package sensitive

import "testing"

func TestDetectAndMask(t *testing.T) {
	e := Build([]string{"毛泽东", "江泽民", "下台", "AV", "法轮功"})
	if !e.Contains("今天说毛泽东如何") {
		t.Fatal("expected hit")
	}
	if e.Contains("今天天气不错") {
		t.Fatal("false positive")
	}
	if !e.Contains("毛 泽 东") || !e.Contains("毛.泽.东") {
		t.Fatal("evasion should hit")
	}
	if got := e.Mask("今天说毛泽东如何"); got != "今天说***如何" {
		t.Fatalf("mask=%q", got)
	}
	if !e.Contains("看AV盘") || e.Contains("have") {
		t.Fatal("ascii boundary")
	}
	soft := Build([]string{"买", "卖", "党", "下台"})
	if soft.Contains("我去买菜") {
		t.Fatal("single-char must be ignored")
	}
	if !soft.Contains("领导班子下台") {
		t.Fatal("expected 下台")
	}
}

func TestDefaultLoads(t *testing.T) {
	e := Default()
	if e == nil || !e.Contains("法轮功") {
		t.Fatal("embedded dictionary missing expected word")
	}
}
