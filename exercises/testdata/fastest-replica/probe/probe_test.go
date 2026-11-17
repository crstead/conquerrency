package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// With two replicas, every goroutine finishes: one answer is received, the
// other fits in the buffer.
func TestTwoReplicasLeaveNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := fastest([]replica{
			{"eu", 10 * time.Millisecond},
			{"us", 60 * time.Millisecond},
		}, "alice")
		if got != "eu/alice" {
			t.Errorf("fastest = %q, want %q", got, "eu/alice")
		}
		time.Sleep(time.Second) // every replica has answered by now
	})
}

// With three, the slowest replica is still blocked sending when the bubble
// ends: synctest fails with "blocked goroutines remain".
func TestThreeReplicasLeak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if a, b := run(); a != "eu/alice" || b != "us/bob" {
			t.Errorf("run() = %q %q, want eu/alice us/bob", a, b)
		}
		time.Sleep(time.Second)
	})
}
