package main

import (
	"testing"
	"testing/synctest"
)

// The three workers are blocked sending results, renderAll is blocked
// sending the fourth invoice, and the closer is blocked in wg.Wait:
// synctest reports that every goroutine in the bubble is blocked.
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
