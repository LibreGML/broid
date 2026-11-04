package fight

import (
	"encoding/json"
	"math"
	"time"
)

const (
	schemaVersionV4 = 4
	startHP         = 100
	matchDuration   = 5 * time.Minute
	// Personal reload only — not a turn. Blocks spam, allows true simultaneous throws.
	throwReload = 450 * time.Millisecond

	worldW = 1000.0
	// Gap origin→peer ≈ 630. y@x=target must land in fighter band (~204–304).
	// Too little v → falls short; too much v → still ascending / flies over the head.
	// Similar transform of prior sweet-spot (g=400,v=280..500): scale time by 1/k.
	// k=2 → same parabola shape, ~2× muzzle speed, half the flight time.
	gravity = 1600.0
	// Gap origin→peer ≈ 630 world units, so range ≈ v²·sin2θ/g needs v≈1000 at 40°.
	// 650..1250 puts the hit band mid-pull (≈0.45–0.75 power across 18°–50°):
	// too weak falls short, too strong flies over the head — a real aiming window.
	// Android FightArenaView preview mirrors these constants.
	vMin     = 650.0
	vMax     = 1250.0
	dtSim    = 1.0 / 120.0
	maxSteps = 720

	leftFootX  = 180.0
	rightFootX = 820.0
	footY      = 210.0
	fighterH   = 88.0
)

type phase string

const (
	phaseAiming   phase = "AIMING"
	phaseFinished phase = "FINISHED"
)

type hitZone string

const (
	hitNone hitZone = "NONE"
	hitHead hitZone = "HEAD"
	hitBody hitZone = "BODY"
	hitLegs hitZone = "LEGS"
)

type pathPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type lastThrow struct {
	ThrowerUserID int64       `json:"throwerUserId"`
	AngleDeg      float64     `json:"angleDeg"`
	Power         float64     `json:"power"`
	HitZone       hitZone     `json:"hitZone"`
	Damage        int         `json:"damage"`
	Path          []pathPoint `json:"path"`
	FlightMs      int64       `json:"flightMs"`
	ThrownAt      time.Time   `json:"thrownAt"`
}

type gameState struct {
	SchemaVersion  int        `json:"schemaVersion"`
	HostHP         int        `json:"hostHp"`
	GuestHP        int        `json:"guestHp"`
	Round          int        `json:"round"`
	Phase          phase      `json:"phase"`
	MatchDeadline  time.Time  `json:"matchDeadline"`
	LastHostThrow  *lastThrow `json:"lastHostThrow,omitempty"`
	LastGuestThrow *lastThrow `json:"lastGuestThrow,omitempty"`
	LastThrow      *lastThrow `json:"lastThrow,omitempty"`
	Started        bool       `json:"started"`
	// Legacy fields ignored in v4 (kept so old JSON still unmarshals).
	AimDeadline time.Time `json:"aimDeadline"`
	HostThrown  bool      `json:"hostThrown"`
	GuestThrown bool      `json:"guestThrown"`
	TurnUserID  int64     `json:"turnUserId,omitempty"`
}

func emptyState() gameState {
	return gameState{
		SchemaVersion: schemaVersionV4,
		HostHP:        startHP,
		GuestHP:       startHP,
		Round:         1,
		Phase:         phaseAiming,
	}
}

func parseState(raw string) gameState {
	if raw == "" {
		return emptyState()
	}
	var st gameState
	if json.Unmarshal([]byte(raw), &st) != nil {
		return emptyState()
	}
	if st.SchemaVersion != schemaVersionV4 {
		out := emptyState()
		out.SchemaVersion = st.SchemaVersion
		if st.SchemaVersion == 0 {
			out.SchemaVersion = 0
		}
		out.HostHP = st.HostHP
		out.GuestHP = st.GuestHP
		out.Started = st.Started
		return out
	}
	if st.HostHP == 0 && st.GuestHP == 0 && !st.Started {
		st.HostHP = startHP
		st.GuestHP = startHP
	}
	return st
}

func isV4(st gameState) bool { return st.SchemaVersion == schemaVersionV4 }

// isV2 / isV3 aliases: service treats "current realtime schema" as playable.
func isV3(st gameState) bool { return isV4(st) }
func isV2(st gameState) bool { return isV4(st) }

func marshalState(st gameState) string {
	b, _ := json.Marshal(st)
	return string(b)
}

func beginMatch(st gameState, hostUserID, guestUserID int64, now time.Time) gameState {
	_ = hostUserID
	_ = guestUserID
	st.SchemaVersion = schemaVersionV4
	st.HostHP = startHP
	st.GuestHP = startHP
	st.Round = 1
	st.Started = true
	st.TurnUserID = 0
	st.HostThrown = false
	st.GuestThrown = false
	st.Phase = phaseAiming
	st.AimDeadline = time.Time{}
	st.MatchDeadline = now.Add(matchDuration)
	st.LastThrow = nil
	st.LastHostThrow = nil
	st.LastGuestThrow = nil
	return st
}

func clampThrow(angleDeg, power float64, throwerIsHost bool) (float64, float64) {
	power = math.Max(0.15, math.Min(1.0, power))
	// Keep launches in an athletics window — near-vertical arcs never reach.
	if throwerIsHost {
		angleDeg = math.Max(18, math.Min(50, angleDeg))
	} else {
		if angleDeg < 90 {
			angleDeg = 180 - angleDeg
		}
		angleDeg = math.Max(130, math.Min(162, angleDeg))
	}
	return angleDeg, power
}

func fighterBoxes(throwerIsHost bool) (head, body, legs [4]float64) {
	cx := rightFootX
	if !throwerIsHost {
		cx = leftFootX
	}
	top := footY + fighterH
	// Generous stick-figure volumes so a correct arc registers (still aim-sensitive).
	head = [4]float64{cx - 22, top - 30, cx + 22, top + 10}
	body = [4]float64{cx - 30, footY + 14, cx + 30, top - 14}
	legs = [4]float64{cx - 32, footY - 8, cx + 32, footY + 36}
	return
}

func originOf(throwerIsHost bool) (x, y float64) {
	if throwerIsHost {
		return leftFootX + 10, footY + 70
	}
	return rightFootX - 10, footY + 70
}

// damageFor: pull power scales zone damage (weak chip → full pull heavy hit).
func damageFor(zone hitZone, power float64) int {
	base := 0
	switch zone {
	case hitHead:
		base = 42
	case hitBody:
		base = 28
	case hitLegs:
		base = 16
	default:
		return 0
	}
	// power 0.15→1.0 maps to ~0.40→1.0 of base
	mul := 0.40 + 0.60*power
	d := int(math.Round(float64(base) * mul))
	if d < 1 {
		d = 1
	}
	return d
}

func simulateThrow(angleDeg, power float64, throwerIsHost bool) (path []pathPoint, zone hitZone, damage int, flightMs int64) {
	angleDeg, power = clampThrow(angleDeg, power, throwerIsHost)
	rad := angleDeg * math.Pi / 180
	// Linear pull→muzzle velocity (distance scales with v² under gravity).
	v := vMin + power*(vMax-vMin)
	ox, oy := originOf(throwerIsHost)
	vx := v * math.Cos(rad)
	vy := v * math.Sin(rad)
	head, body, legs := fighterBoxes(throwerIsHost)

	x, y := ox, oy
	prevX, prevY := x, y
	path = make([]pathPoint, 0, 160)
	path = append(path, pathPoint{X: x, Y: y})
	zone = hitNone
	stepsLived := 0
	for step := 0; step < maxSteps; step++ {
		// Semi-implicit Euler under constant g — classic projectile parabola.
		vy -= gravity * dtSim
		x += vx * dtSim
		y += vy * dtSim
		stepsLived++
		if step%3 == 0 {
			path = append(path, pathPoint{X: x, Y: y})
		}
		if y < 0 || x < -40 || x > worldW+40 {
			break
		}
		// Segment vs AABB so we don't tunnel through thin stick hitboxes.
		if segHits(prevX, prevY, x, y, head) {
			zone = hitHead
			damage = damageFor(zone, power)
			path = append(path, pathPoint{X: x, Y: y})
			break
		}
		if segHits(prevX, prevY, x, y, body) {
			zone = hitBody
			damage = damageFor(zone, power)
			path = append(path, pathPoint{X: x, Y: y})
			break
		}
		if segHits(prevX, prevY, x, y, legs) {
			zone = hitLegs
			damage = damageFor(zone, power)
			path = append(path, pathPoint{X: x, Y: y})
			break
		}
		prevX, prevY = x, y
	}
	flightMs = int64(float64(stepsLived) * dtSim * 1000)
	// Playback follows real sim time; keep snappy bounds by power.
	if flightMs < 220 {
		flightMs = 220
	}
	if flightMs > 1200 {
		flightMs = 1200
	}
	return path, zone, damage, flightMs
}

func pointIn(x, y float64, box [4]float64) bool {
	return x >= box[0] && x <= box[2] && y >= box[1] && y <= box[3]
}

func segHits(x0, y0, x1, y1 float64, box [4]float64) bool {
	if pointIn(x0, y0, box) || pointIn(x1, y1, box) {
		return true
	}
	// Liang–Barsky style coarse reject + sample midpoints (dt already fine).
	minX, maxX := math.Min(x0, x1), math.Max(x0, x1)
	minY, maxY := math.Min(y0, y1), math.Max(y0, y1)
	if maxX < box[0] || minX > box[2] || maxY < box[1] || minY > box[3] {
		return false
	}
	for i := 1; i <= 4; i++ {
		t := float64(i) / 5.0
		if pointIn(x0+(x1-x0)*t, y0+(y1-y0)*t, box) {
			return true
		}
	}
	return false
}

type throwResult struct {
	State       gameState
	Finished    bool
	WinnerHost  bool
	WinnerGuest bool
	Draw        bool
}

func lastThrowOf(st gameState, thrower, host int64) *lastThrow {
	if thrower == host {
		return st.LastHostThrow
	}
	return st.LastGuestThrow
}

func onPersonalReload(st gameState, thrower, host int64, now time.Time) bool {
	lt := lastThrowOf(st, thrower, host)
	if lt == nil {
		return false
	}
	return now.Sub(lt.ThrownAt) < throwReload
}

func applyThrow(st gameState, thrower, host, guest int64, angleDeg, power float64, now time.Time) (throwResult, bool) {
	if !isV4(st) || !st.Started || st.Phase == phaseFinished {
		return throwResult{State: st}, false
	}
	if thrower != host && thrower != guest {
		return throwResult{State: st}, false
	}
	if onPersonalReload(st, thrower, host, now) {
		return throwResult{State: st}, false
	}

	throwerIsHost := thrower == host
	path, zone, dmg, flightMs := simulateThrow(angleDeg, power, throwerIsHost)
	angleDeg, power = clampThrow(angleDeg, power, throwerIsHost)

	if throwerIsHost {
		st.GuestHP -= dmg
		if st.GuestHP < 0 {
			st.GuestHP = 0
		}
	} else {
		st.HostHP -= dmg
		if st.HostHP < 0 {
			st.HostHP = 0
		}
	}

	lt := &lastThrow{
		ThrowerUserID: thrower,
		AngleDeg:      angleDeg,
		Power:         power,
		HitZone:       zone,
		Damage:        dmg,
		Path:          path,
		FlightMs:      flightMs,
		ThrownAt:      now,
	}
	if throwerIsHost {
		st.LastHostThrow = lt
	} else {
		st.LastGuestThrow = lt
	}
	st.LastThrow = lt
	st.Round++
	st.Phase = phaseAiming

	res := throwResult{State: st}
	if st.HostHP <= 0 || st.GuestHP <= 0 {
		res.Finished = true
		st.Phase = phaseFinished
		if st.HostHP <= 0 && st.GuestHP <= 0 {
			res.Draw = true
		} else if st.GuestHP <= 0 {
			res.WinnerHost = true
		} else {
			res.WinnerGuest = true
		}
		res.State = st
		return res, true
	}

	res.State = st
	return res, true
}

func matchTimedOut(st gameState, now time.Time) bool {
	return isV4(st) && st.Started && st.Phase != phaseFinished && !st.MatchDeadline.IsZero() && now.After(st.MatchDeadline)
}

func resolveMatchTimeout(st gameState) throwResult {
	st.Phase = phaseFinished
	res := throwResult{State: st, Finished: true}
	if st.HostHP == st.GuestHP {
		res.Draw = true
	} else if st.HostHP > st.GuestHP {
		res.WinnerHost = true
	} else {
		res.WinnerGuest = true
	}
	return res
}

// needsAimTimeout / autoThrowPending removed: realtime has no aim volley.
func needsAimTimeout(st gameState, now time.Time) bool {
	_ = st
	_ = now
	return false
}

func autoThrowPending(st gameState, host, guest int64, now time.Time) (gameState, *throwResult) {
	_ = host
	_ = guest
	_ = now
	return st, nil
}
