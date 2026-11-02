package minigame

import (
	"testing"
	"time"
)

func TestRevisionIsMonotonicWithinOneMillisecond(t *testing.T) {
	previous := time.Now().UTC().Add(time.Second).Truncate(time.Millisecond)
	first := NextRevision(previous)
	second := NextRevision(first)
	if !first.Equal(previous.Add(time.Millisecond)) || !second.Equal(first.Add(time.Millisecond)) {
		t.Fatal("game revision did not increase")
	}
}
