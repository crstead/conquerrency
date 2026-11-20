package main

import (
	"testing"
	"testing/synctest"
)

// checker is blocked sending the second count when the editor closes, and
// cancelling doesn't reach it there: synctest fails with "blocked
// goroutines remain".
func TestCheckerLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if first, _ := run(); first != 1 {
			t.Errorf("first count = %d, want 1", first)
		}
	})
}
