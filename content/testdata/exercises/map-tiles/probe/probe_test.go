package main

import (
	"fmt"
	"slices"
	"testing"
)

// Every tile is written by its renderer and read by the polling loop with
// nothing ordering the two: the race detector reports it, though the tiles
// are usually shown correctly.
func TestRunRaces(t *testing.T) {
	var want []string
	for i := range 6 {
		want = append(want, fmt.Sprintf("tile-%d.png", i))
	}
	if got := run(); !slices.Equal(got, want) {
		t.Errorf("run() = %q, want %q", got, want)
	}
}
