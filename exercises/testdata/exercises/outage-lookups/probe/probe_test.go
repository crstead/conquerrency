package main

import (
	"testing"
	"testing/synctest"
)

// Every lookup times out, and once the backend is back, all 100 lookup
// goroutines are blocked sending answers no one will receive: synctest
// fails with "blocked goroutines remain".
func TestRunLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if failed, _ := run(); failed != 100 {
			t.Errorf("%d lookups failed, want 100", failed)
		}
	})
}
