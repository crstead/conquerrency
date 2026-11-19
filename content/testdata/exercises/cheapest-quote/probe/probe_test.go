package main

import (
	"testing"
	"testing/synctest"
)

// Every shop's goroutine is blocked sending its offer, and run is blocked in
// wg.Wait: synctest reports that every goroutine in the bubble is blocked.
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
