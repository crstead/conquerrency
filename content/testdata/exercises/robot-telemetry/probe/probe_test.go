package main

import "testing"

// After every panel is closed, each panel's goroutine is still blocked in
// `range ch`: unsubscribe never closes the channel. The leak check reports
// them when the tests end.
func TestClosedPanelsLeaveGoroutines(t *testing.T) {
	run()
}
