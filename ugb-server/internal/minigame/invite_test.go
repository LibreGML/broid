package minigame

import "testing"

func TestParseLittleGo(t *testing.T) {
	text := InviteText(LittleGo, 42)
	p, ok := Parse(text)
	if !ok || p.Type != LittleGo || p.GameID != 42 {
		t.Fatalf("parse failed: %+v ok=%v", p, ok)
	}
	label, ok := PreviewOfText(text)
	if !ok || label != PreviewLabel(LittleGo) {
		t.Fatalf("preview %q ok=%v", label, ok)
	}
}

func TestParseGuandanMarkers(t *testing.T) {
	room := InviteText(Guandan, 7)
	p, ok := Parse(room)
	if !ok || p.Type != Guandan || p.GameID != 7 {
		t.Fatalf("room parse: %+v ok=%v text=%q", p, ok, room)
	}
	party := InviteText(GuandanParty, 99)
	p, ok = Parse(party)
	if !ok || p.Type != GuandanParty || p.GameID != 99 {
		t.Fatalf("party parse: %+v ok=%v", p, ok)
	}
	if label, ok := PreviewOfText(party); !ok || label != "[掼蛋组队邀请]" {
		t.Fatalf("party preview %q", label)
	}
}
