package main

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// Four widgets share the first, failing call, all retry at 400ms and share
// a second call: two backend calls in all, every widget on its second try.
func TestTwoBackendCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		backendCalls = 0
		lookups = &group{calls: map[string]*call{}}
		start := time.Now()
		lines := run()
		want := []string{
			"header: 1250 points after 2 tries",
			"basket: 1250 points after 2 tries",
			"rewards banner: 1250 points after 2 tries",
			"checkout: 1250 points after 2 tries",
		}
		if !slices.Equal(lines, want) {
			t.Errorf("run() = %q, want %q", lines, want)
		}
		if backendCalls != 2 {
			t.Errorf("backend calls = %d, want 2", backendCalls)
		}
		if d := time.Since(start); d != 700*time.Millisecond {
			t.Errorf("run() took %v, want 700ms", d)
		}
	})
}
