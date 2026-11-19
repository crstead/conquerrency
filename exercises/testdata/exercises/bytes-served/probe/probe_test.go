package main

import "testing"

// Even with short logs, where updates are rarely lost, the race detector
// reports the unsynchronised writes to total.
func TestBytesServedRaces(t *testing.T) {
	logs := [][]int{{100, 200}, {300}, {400, 500}}
	if got := bytesServed(logs); got != 1500 {
		t.Errorf("bytesServed = %d, want 1500", got)
	}
}
