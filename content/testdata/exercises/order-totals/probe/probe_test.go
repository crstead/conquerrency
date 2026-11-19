package main

import (
	"testing"
	"testing/synctest"
)

// The bubble ends with Tuesday's stream goroutine still blocked sending 4:
// synctest fails with "blocked goroutines remain".
func TestRunLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if monday, tuesday := run(); monday != 7 || tuesday != 3 {
			t.Errorf("run() = %d %d, want 7 3", monday, tuesday)
		}
	})
}
