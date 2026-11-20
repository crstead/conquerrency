package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// The files come out in playlist order whatever the download times, and
// with ahead = 2 four downloads run at once: two waiting in pending, one
// whose file the forwarder is waiting for, and one whose goroutine was
// started before the feeder blocked on the full pending.
func TestRunOrderAndMostAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		played, most := run()
		want := []string{"intro.mp3", "overture.mp3", "aria.mp3", "march.mp3", "finale.mp3", "encore.mp3"}
		if !slices.Equal(played, want) {
			t.Errorf("played %q, want %q", played, want)
		}
		if most != 4 {
			t.Errorf("at most %d downloads at once, want 4", most)
		}
	})
}
