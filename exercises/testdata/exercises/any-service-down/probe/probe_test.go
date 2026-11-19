package main

import (
	"slices"
	"testing"
)

// The output is right, and the race detector still reports the two
// unsynchronised writes to anyDown.
func TestCheckAllRaces(t *testing.T) {
	up, anyDown := checkAll([]string{"db", "cache", "queue", "search"})
	if want := []bool{true, false, false, true}; !slices.Equal(up, want) || !anyDown {
		t.Errorf("checkAll = %v, %v; want %v, true", up, anyDown, want)
	}
}
