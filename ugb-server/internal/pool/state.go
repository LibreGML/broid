package pool

import (
	"encoding/json"
	"errors"
	"strings"
)

const stateSchema = 1

var errInvalidState = errors.New("invalid pool state")


// ClientSettledState is the table snapshot uploaded after a local physics settle.
// Server stores it opaquely (no collision simulation).
type ClientSettledState struct {
	Schema       int             `json:"schema"`
	CurrentSeat  int             `json:"currentSeat"`
	Finished     bool            `json:"finished"`
	WinnerSeat   int             `json:"winnerSeat"`
	IsBreak      bool            `json:"isBreak"`
	BallInHand   bool            `json:"ballInHand"`
	CuePlaced    bool            `json:"cuePlaced"`
	HasBroken    bool            `json:"hasBroken"`
	GroupA       string          `json:"groupA,omitempty"`
	GroupB       string          `json:"groupB,omitempty"`
	FoulPlayer   int             `json:"foulPlayer"`
	FoulReason   string          `json:"foulReason,omitempty"`
	FoulUntilMs  int64           `json:"foulUntilMs"`
	Balls        json.RawMessage `json:"balls"`
	LastAimDeg   float64         `json:"lastAimDeg,omitempty"`
	LastPower    float64         `json:"lastPower,omitempty"`
	LastSpinX    float64         `json:"lastSpinX,omitempty"`
	LastSpinY    float64         `json:"lastSpinY,omitempty"`
	LastShooter  int64           `json:"lastShooterUserId,omitempty"`
}

type gameState struct {
	Schema int                 `json:"schema"`
	Table  *ClientSettledState `json:"table,omitempty"`
}

func emptyState() gameState {
	return gameState{Schema: stateSchema}
}

func marshalState(st gameState) string {
	b, err := json.Marshal(st)
	if err != nil {
		return `{"schema":1}`
	}
	return string(b)
}

func parseState(raw string) gameState {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return emptyState()
	}
	var st gameState
	if err := json.Unmarshal([]byte(raw), &st); err != nil || st.Schema == 0 {
		return emptyState()
	}
	return st
}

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
		table.Schema = stateSchema
	}
	if table.CurrentSeat != 0 && table.CurrentSeat != 1 {
		return nil, errInvalidState
	}
	if table.WinnerSeat < -1 || table.WinnerSeat > 1 {
		return nil, errInvalidState
	}
	return &table, nil
}
