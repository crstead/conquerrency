package main

import (
	"testing"
	"testing/synctest"
)

// recipes returns on the deadline without closing its output, so onlyQuick
// waits on it forever and run waits on onlyQuick forever: synctest reports
// that every goroutine in the bubble is blocked.
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
