package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// mergeAll returns after fast's close is counted twice. The bubble then ends
// with slow's goroutine blocked forever sending 10: synctest fails with
// "blocked goroutines remain".
func TestRunLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got := run(); !slices.Equal(got, []int{1, 2, 3}) {
			t.Errorf("run() = %v, want [1 2 3]", got)
		}
	})
}
