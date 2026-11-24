package main

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// Every ping arrives within maxWait of the last, so the fresh time.After
// never fires: everything goes in one batch when the channel closes.
func TestOneBatchAtTheEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got, want := run(), []string{"sent 15 pings at 6s"}; !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}

// Once the pings are further apart than maxWait, the timeout does fire,
// a second after the latest ping.
func TestSparsePings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		pings := make(chan Ping)
		go func() {
			for range 2 {
				pings <- Ping{}
				time.Sleep(3 * time.Second)
			}
			close(pings)
		}()
		var at []time.Duration
		forward(pings, func(b []Ping) { at = append(at, time.Since(start)) })
		if want := []time.Duration{time.Second, 4 * time.Second}; !slices.Equal(at, want) {
			t.Errorf("pings at 0s and 3s: sent at %v, want %v", at, want)
		}
	})
}
