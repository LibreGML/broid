package fight

import (
	"testing"
	"time"
)

func TestSimulateThrowHitsOrMissesStable(t *testing.T) {
	path, zone, dmg, ms := simulateThrow(42, 0.85, true)
	if len(path) < 5 {
		t.Fatalf("path too short: %d", len(path))
	}
	if ms < 350 {
		t.Fatalf("flightMs=%d", ms)
	}
	switch zone {
	case hitNone, hitHead, hitBody, hitLegs:
	default:
		t.Fatalf("bad zone %q", zone)
	}
	if zone != hitNone && dmg <= 0 {
		t.Fatalf("hit with 0 damage")
	}
	if zone == hitNone && dmg != 0 {
		t.Fatalf("miss with damage %d", dmg)
	}
}

func TestRealtimeBothCanThrowAnytime(t *testing.T) {
	now := time.Now().UTC()
	st := beginMatch(emptyState(), 1, 2, now)
	res1, ok := applyThrow(st, 1, 1, 2, 40, 0.85, now)
	if !ok {
		t.Fatal("host throw failed")
	}
	st = res1.State
	res2, ok := applyThrow(st, 2, 1, 2, 140, 0.85, now) // same instant OK (different players)
	if !ok {
		t.Fatal("guest throw failed")
	}
	st = res2.State
	if st.Phase == phaseFinished {
		return
	}
	if st.LastHostThrow == nil || st.LastGuestThrow == nil {
		t.Fatal("both last throws should be set")
	}
	// host may throw again after reload
	_, ok = applyThrow(st, 1, 1, 2, 40, 0.7, now.Add(throwReload+time.Millisecond))
	if !ok {
		t.Fatal("host rethrow after reload should work")
	}
}

func TestPersonalReloadBlocksSpam(t *testing.T) {
	now := time.Now().UTC()
	st := beginMatch(emptyState(), 1, 2, now)
	res, ok := applyThrow(st, 1, 1, 2, 40, 0.7, now)
	if !ok {
		t.Fatal("first throw")
	}
	_, ok = applyThrow(res.State, 1, 1, 2, 40, 0.7, now.Add(50*time.Millisecond))
	if ok {
		t.Fatal("same-player spam within reload should fail")
	}
}

func TestMatchTimeoutDraw(t *testing.T) {
	st := beginMatch(emptyState(), 1, 2, time.Now().UTC())
	st.HostHP = 40
	st.GuestHP = 40
	st.MatchDeadline = time.Now().UTC().Add(-time.Second)
	res := resolveMatchTimeout(st)
	if !res.Finished || !res.Draw {
		t.Fatalf("want draw finished %+v", res)
	}
}

func TestLegacySchemaNotV4(t *testing.T) {
	raw := `{"schemaVersion":3,"hostHp":100,"guestHp":100,"round":1,"started":true}`
	st := parseState(raw)
	if isV4(st) {
		t.Fatal("v3 should not be v4")
	}
}

// Every launch angle in the clamp window must have a power that hits, and the
// hit band must sit mid-pull: weak falls short, max power at steep angles flies
// over the head (projectile physics, not a "full pull always wins" button).
func TestEveryAngleHasAHitBand(t *testing.T) {
	for ang := 18.0; ang <= 50; ang += 4 {
		var hits int
		var ms int64
		for p := 0.15; p <= 1.0001; p += 0.01 {
			_, zone, dmg, flightMs := simulateThrow(ang, p, true)
			if zone != hitNone {
				hits++
				ms = flightMs
				if dmg < 1 {
					t.Fatalf("hit without damage at %.0f° p=%.2f", ang, p)
				}
			}
		}
		if hits < 10 {
			t.Fatalf("%.0f°: hit band too narrow (%d of 86 power steps)", ang, hits)
		}
		if ms > 1100 {
			t.Fatalf("%.0f°: flight too slow %dms", ang, ms)
		}
	}
	if _, zone, _, _ := simulateThrow(50, 1.0, true); zone != hitNone {
		t.Fatalf("max power at 50° should fly over, got %s", zone)
	}
}

func TestGuestThrowIsMirrored(t *testing.T) {
	for _, c := range []struct{ a, p float64 }{{22, 0.7}, {34, 0.55}, {46, 0.6}} {
		_, zh, dh, _ := simulateThrow(c.a, c.p, true)
		_, zg, dg, _ := simulateThrow(c.a, c.p, false)
		if zh != zg || dh != dg {
			t.Fatalf("%.0f° p=%.2f host=%s/%d guest=%s/%d", c.a, c.p, zh, dh, zg, dg)
		}
	}
}

func TestWeakPowerUsuallyMisses(t *testing.T) {
	_, zone, _, _ := simulateThrow(40, 0.22, true)
	if zone != hitNone {
		t.Fatalf("weak throw should fall short, got %s", zone)
	}
}

func TestDamageScalesWithPullPower(t *testing.T) {
	fullHead := damageFor(hitHead, 1.0)
	chipHead := damageFor(hitHead, 0.2)
	if chipHead >= fullHead || chipHead < 1 {
		t.Fatalf("damageFor must scale: chip=%d full=%d", chipHead, fullHead)
	}
	// Flat full-power throw still connects and hits harder than a soft lob.
	_, zStrong, dStrong, _ := simulateThrow(18, 1.0, true)
	if zStrong == hitNone || dStrong < damageFor(zStrong, 0.9) {
		t.Fatalf("flat full pull should hit hard: zone=%s dmg=%d", zStrong, dStrong)
	}
}
