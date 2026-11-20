package main

import (
	"testing"
	"testing/synctest"
)

// firstValid returns as soon as it has its answer; the workers are then
// blocked sending verdicts nobody receives, the feeder is blocked sending
// codes nobody takes, and the closer waits for workers that never return:
// synctest fails with "blocked goroutines remain".
func TestRunLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if code, _ := run(); code != "SPRING25" {
			t.Errorf("first valid code = %q, want SPRING25", code)
		}
	})
}
