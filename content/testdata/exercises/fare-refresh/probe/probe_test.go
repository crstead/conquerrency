package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// On a fake clock: the SDK's retries run inside each of refresh's tries.
func TestRetriesMultiply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{
			"calls while the API was down: 150",
			"most calls for one route: 12",
			"routes left stale: 10 of 60",
			"job done after 10.5s",
		}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
