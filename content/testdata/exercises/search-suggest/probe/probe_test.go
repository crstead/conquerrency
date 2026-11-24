package main

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// On a fake clock: the bucket is full after the quiet spell, so ten calls
// go at once and the refill lets ten more through in the same second.
func TestBurstAfterQuietSpell(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{"busiest second: 20 calls", "all 30 done after 1.95s"}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}

// With no quiet spell first, the bucket is empty and the calls are spaced
// a tenth of a second apart: ten in a second.
func TestNoBurstWhenBusy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBucket(10)
		defer b.Close()
		start := time.Now()
		var calls []time.Duration
		for range 30 {
			b.wait(context.Background())
			calls = append(calls, time.Since(start))
		}
		if n := busiest(calls); n != 10 {
			t.Errorf("busiest second with an empty bucket: %d calls, want 10", n)
		}
		if !slices.IsSorted(calls) || calls[0] != 100*time.Millisecond {
			t.Errorf("first call at %v, want 100ms", calls[0])
		}
	})
}
