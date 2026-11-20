package main

import (
	"testing"
	"testing/synctest"
)

// songs returns on the deadline without closing its output, so onlyShort
// waits on it forever and run waits on onlyShort forever: synctest reports
// that every goroutine in the bubble is blocked.
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
