package main

import (
	"testing"
	"testing/synctest"
)

// Each unknown address ends the worker that took it, so after the third the
// pool is empty: exactly the first 7 addresses are looked up, the results
// channel is closed, and the feeder is left blocked sending the eighth.
// synctest fails with "blocked goroutines remain".
func TestRunLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if found, failed, _ := run(); found != 4 || failed != 3 {
			t.Errorf("found %d, failed %d; want 4 and 3", found, failed)
		}
	})
}
