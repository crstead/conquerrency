package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// On a fake clock: the tills all fail together and wait the same time, so
// they come back in waves, and each wave overloads the hub again.
func TestTillsComeBackInWaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{
			"at 0s: 200 tried, 0 connected",
			"at 100ms: 200 tried, 50 connected",
			"at 300ms: 150 tried, 50 connected",
			"at 700ms: 100 tried, 50 connected",
			"at 1.5s: 50 tried, 50 connected",
			"all connected after 1.52s",
		}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
