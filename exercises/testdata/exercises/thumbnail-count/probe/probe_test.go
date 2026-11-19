package main

import "testing"

// wg.Wait can return before any goroutine has called wg.Add, and the close
// that follows isn't ordered before the producers' sends: the race detector
// reports it (and the run often ends early or panics).
func TestRunRaces(t *testing.T) {
	if n := run(); n != 4 {
		t.Errorf("run() = %d, want 4", n)
	}
}
