package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// On a fake clock: every charger draws the same "random" waits, so they
// come back in waves however much the waits vary.
func TestChargersComeBackTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{
			"at 0s: 300 tried, 0 accepted",
			"at 50ms: 300 tried, 40 accepted",
			"at 55ms: 260 tried, 0 accepted",
			"at 124ms: 260 tried, 40 accepted",
			"at 644ms: 220 tried, 40 accepted",
			"at 1.027s: 180 tried, 40 accepted",
			"at 3.387s: 140 tried, 40 accepted",
			"at 4.988s: 100 tried, 40 accepted",
			"at 13.968s: 60 tried, 40 accepted",
			"at 22.248s: 20 tried, 20 accepted",
			"all accepted after 22.268s",
		}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
