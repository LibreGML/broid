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
