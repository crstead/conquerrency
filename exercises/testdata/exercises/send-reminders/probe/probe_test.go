package main

import (
	"testing"
	"testing/synctest"
)

// Every reminder goes out, then the sender goroutine waits in its range and
// remind waits on done: synctest reports that the bubble is deadlocked.
func TestRemindDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		remind([]string{"ana@example.com", "ben@example.com", "cy@example.com"})
	})
}
