package main

import (
	"testing"
	"testing/synctest"
)

// Every line is sent and received, but the writer is blocked in its range and
// run is blocked in wg.Wait, which also counts the writer: synctest reports
// that every goroutine in the bubble is blocked.
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
