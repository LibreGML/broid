package engine

import (
	"math/rand/v2"
	"time"
)

// 托管（auto-play hosting）：玩家一键挂起，或连续 AutoHostAfterTimeouts 次
// 超时后由服务端机器人代打。状态写在 State 里，四个座位都能在 SeatView
// 看到谁在托管（头像 bot 角标）。
const (
	// AutoHostAfterTimeouts consecutive turn timeouts switch a seat to hosting.
	AutoHostAfterTimeouts = 2
	// HostedThinkDelay keeps a hosted seat's turn visible briefly before the
	// bot acts, so every client can paint「出牌中」.
	HostedThinkDelay = 1200 * time.Millisecond
)

// SetHosted turns hosting on or off for seat. Turning it off also clears the
// consecutive-timeout counter so the player gets two fresh chances.
func (st *State) SetHosted(seat int, on bool) error {
	if seat < 0 || seat >= PlayersPerGame {
		return ruleErr("INVALID_MOVE", "座位不合法")
	}
	if st.Phase == PhaseFinished {
		return ruleErr("GAME_NOT_PLAYING", "对局已结束")
	}
	st.Hosted[seat] = on
	if !on {
		st.Timeouts[seat] = 0
	}
	return nil
}

// StepHosted lets the bot act for the current seat when it is hosted and the
// short think delay has elapsed. Returns true when the bot acted.
func (st *State) StepHosted(rng *rand.Rand, now time.Time) bool {
	if st.Phase != PhasePlaying || !st.Hosted[st.Turn] {
		return false
	}
	elapsed := TurnTimeout - time.Duration(st.DeadlineMs-now.UnixMilli())*time.Millisecond
	if elapsed < HostedThinkDelay {
		return false
	}
	before, phase := st.Turn, st.Phase
	st.BotActForced(rng, now)
	return st.Turn != before || st.Phase != phase
}

// noteTimeout counts a turn timeout for seat and reports whether the seat is
// (now) hosted.
func (st *State) noteTimeout(seat int) bool {
	st.Timeouts[seat]++
	if st.Timeouts[seat] >= AutoHostAfterTimeouts {
		st.Hosted[seat] = true
	}
	return st.Hosted[seat]
}
