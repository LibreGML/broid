package mall

import "testing"

func TestBuildHubTabs(t *testing.T) {
	shops := []ShopDescriptor{
		{Name: "a", SortOrder: 10, CategoryTags: []string{"潮玩", "手办"}},
		{Name: "b", SortOrder: 20, CategoryTags: []string{"国货", "礼盒"}},
		{Name: "c", SortOrder: 30, CategoryTags: []string{"酒水", "礼盒"}},
		{Name: "d", SortOrder: 40, CategoryTags: []string{"潮玩", "家居"}},
		{Name: "e", SortOrder: 100, CategoryTags: []string{"即将开业"}},
	}
	tabs := buildHubTabs(shops)
	if tabs[0].Key != hubTabAllKey || tabs[0].Title != hubTabAllTitle {
		t.Fatalf("first tab want __all__/全部, got %+v", tabs[0])
	}
	if len(tabs) != 8 {
		t.Fatalf("want 8 tabs (all+7 tags), got %d %#v", len(tabs), tabs)
	}
	// 潮玩 and 礼盒 both count=2; 潮玩 appears first in hub order → earlier firstRank
	if tabs[1].Key != "潮玩" {
		t.Fatalf("second tab want 潮玩, got %s", tabs[1].Key)
	}
	if tabs[2].Key != "礼盒" {
		t.Fatalf("third tab want 礼盒, got %s", tabs[2].Key)
	}
}

func TestNormalizeTags(t *testing.T) {
	got := normalizeTags([]string{" 潮玩 ", "", "潮玩", "手办"})
	if len(got) != 2 || got[0] != "潮玩" || got[1] != "手办" {
		t.Fatalf("normalizeTags got %#v", got)
	}
}
