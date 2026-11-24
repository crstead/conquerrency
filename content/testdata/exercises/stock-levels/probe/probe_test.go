package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// A Syncer that isn't closed leaves its goroutine waiting on the ticker
// when the bubble's function returns: synctest fails the test with
// "blocked goroutines remain", whatever the assertions said.
func TestUnclosedSyncerOutlivesTheBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSyncer(5*time.Minute, func() map[string]int { return map[string]int{"mug-blue": 1} })
		time.Sleep(12 * time.Minute)
		if s.Level("mug-blue") != 1 {
			t.Error("Level isn't the fetched level")
		}
	})
}
