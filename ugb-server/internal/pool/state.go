package pool

import (
	"encoding/json"
	"errors"
	"strings"
)

// 文件 ugb-server/internal/pool/state.go — 状态机或桌面状态。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/pool/state.go
// 搜: 台球 ClientSettledState
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
const stateSchema = 2

var errInvalidState = errors.New("invalid pool state")

// Live phases for realtime cue/ball sync (opaque physics stays on clients).
const (
	phaseIdle    = "IDLE"
	phaseAiming  = "AIMING"
	phaseRolling = "ROLLING"
	phaseSettled = "SETTLED"
)

// ClientSettledState 结构体：ClientSettledState（见实现）。
type ClientSettledState struct {
	Schema      int             `json:"schema"`
	CurrentSeat int             `json:"currentSeat"`
	Finished    bool            `json:"finished"`
	WinnerSeat  int             `json:"winnerSeat"`
	IsBreak     bool            `json:"isBreak"`
	BallInHand  bool            `json:"ballInHand"`
	CuePlaced   bool            `json:"cuePlaced"`
	HasBroken   bool            `json:"hasBroken"`
	GroupA      string          `json:"groupA,omitempty"`
	GroupB      string          `json:"groupB,omitempty"`
	FoulPlayer  int             `json:"foulPlayer"`
	FoulReason  string          `json:"foulReason,omitempty"`
	FoulUntilMs int64           `json:"foulUntilMs"`
	Balls       json.RawMessage `json:"balls"`
	LastAimDeg  float64         `json:"lastAimDeg,omitempty"`
	LastPower   float64         `json:"lastPower,omitempty"`
	LastSpinX   float64         `json:"lastSpinX,omitempty"`
	LastSpinY   float64         `json:"lastSpinY,omitempty"`
	LastShooter int64           `json:"lastShooterUserId,omitempty"`
	// Step is the physics sub-step index of a ROLLING frame (0 = pre-strike snapshot);
	// ShotNo increments per strike so receivers can drop frames from an older shot.
	Step      int64  `json:"step,omitempty"`
	ShotNo    int64  `json:"shotNo,omitempty"`
	EndReason string `json:"endReason,omitempty"`
}

// gameState 结构体：游戏State。
type gameState struct {
	Schema        int     `json:"schema"`
	Phase         string  `json:"phase,omitempty"`
	LiveSeq       int64   `json:"liveSeq,omitempty"`
	AimDx         float64 `json:"aimDx,omitempty"`
	AimDy         float64 `json:"aimDy,omitempty"`
	AimOffsetDeg  float64 `json:"aimOffsetDeg,omitempty"`
	Power         float64 `json:"power,omitempty"`
	SpinX         float64 `json:"spinX,omitempty"`
	SpinY         float64 `json:"spinY,omitempty"`
	ShooterUserID int64   `json:"shooterUserId,omitempty"`
	// Ball-in-hand placement preview (table-normalised 0..1) so the opponent sees the cue ball move.
	Placing bool                `json:"placing,omitempty"`
	CueNx   float64             `json:"cueNx,omitempty"`
	CueNy   float64             `json:"cueNy,omitempty"`
	Table   *ClientSettledState `json:"table,omitempty"`
}

// emptyState：emptyState（见实现）。
func emptyState() gameState {
	return gameState{Schema: stateSchema, Phase: phaseIdle}
}

// marshalState：marshalState（见实现）。
func marshalState(st gameState) string {
	if st.Schema == 0 {
		st.Schema = stateSchema
	}
	b, err := json.Marshal(st)
	if err != nil {
		return `{"schema":2,"phase":"IDLE"}`
	}
	return string(b)
}

// parseState：解析State。
func parseState(raw string) gameState {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return emptyState()
	}
	var st gameState
	if err := json.Unmarshal([]byte(raw), &st); err != nil || st.Schema == 0 {
		return emptyState()
	}
	if st.Phase == "" {
		if st.Table != nil {
			st.Phase = phaseSettled
		} else {
			st.Phase = phaseIdle
		}
	}
	return st
}

// parseClientTable：解析Client表名。
func parseClientTable(raw string) (*ClientSettledState, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errInvalidState
	}
	var table ClientSettledState
	if err := json.Unmarshal([]byte(raw), &table); err != nil {
		return nil, err
	}
	if table.Schema == 0 {
		table.Schema = 1
	}
	if table.CurrentSeat != 0 && table.CurrentSeat != 1 {
		return nil, errInvalidState
	}
	if table.WinnerSeat < -1 || table.WinnerSeat > 1 {
		return nil, errInvalidState
	}
	return &table, nil
}
