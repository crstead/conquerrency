package main

import (
	"testing"
	"testing/synctest"
)

// On the cancel, upload returns while batch blocks forever flushing [7],
// and run waits for it in wg.Wait: synctest reports that every goroutine in
// the bubble is blocked.
func TestShutdownDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
