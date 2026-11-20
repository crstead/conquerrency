package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// With fake time the translations finish strictly by line length, and the
// range collects them in the order they finish.
func TestRunCollectsInFinishingOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{"Dehors.", "Dehors avec qui ?", "Est-ce que ça compte ?", "Où étais-tu hier soir ?"}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
