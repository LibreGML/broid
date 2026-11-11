package pool

import "testing"

func TestClientTableKeepsSyncMeta(t *testing.T) {
	table, err := parseClientTable(`{"schema":1,"currentSeat":1,"winnerSeat":-1,"step":42,"shotNo":3,"endReason":"打进 8 号·胜","balls":[{"n":0,"nx":0.5,"ny":0.5,"vx":0.1}]}`)
	if err != nil {
		t.Fatal(err)
	}
	st := gameState{Schema: stateSchema, Phase: phaseRolling, Placing: true, CueNx: 0.25, CueNy: 0.75, Table: table}
	back := parseState(marshalState(st))
	if back.Table == nil || back.Table.Step != 42 || back.Table.ShotNo != 3 || back.Table.EndReason != "打进 8 号·胜" {
		t.Fatalf("sync meta lost: %+v", back.Table)
	}
	if !back.Placing || back.CueNx != 0.25 || back.CueNy != 0.75 {
		t.Fatalf("placement lost: %+v", back)
	}
	if string(back.Table.Balls) != `[{"n":0,"nx":0.5,"ny":0.5,"vx":0.1}]` {
		t.Fatalf("balls must pass through verbatim: %s", back.Table.Balls)
	}
}

func TestClamp01(t *testing.T) {
	nan := 0.0
	nan = nan / nan
	for in, want := range map[float64]float64{-1: 0, 0.4: 0.4, 3: 1} {
		if got := clamp01(in); got != want {
			t.Fatalf("clamp01(%v)=%v", in, got)
		}
	}
	if clamp01(nan) != 0 {
		t.Fatal("NaN must clamp to 0")
	}
}
