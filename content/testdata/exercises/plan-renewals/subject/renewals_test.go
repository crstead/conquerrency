package main

import (
	"runtime"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

const day = 24 * time.Hour

// A card that's always declined is charged at 30, 31 and 32 days, then
// the subscription is cancelled. The fake clock makes every time exact.
func TestDeclinedCardIsRetriedThenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var charges []time.Duration
		cancelled := false
		r := NewRenewals(Plan{Period: 30 * day, RetryAfter: day, Tries: 3},
			func(id string) error {
				charges = append(charges, time.Since(start))
				return errDeclined
			},
			func(id string) { cancelled = true })
		defer r.Stop()
		r.Subscribe("sub-1")

		time.Sleep(30 * day)
		runtime.Gosched() // let the renewal run
		if len(charges) != 1 {
			t.Errorf("at 30 days: %d charges, want 1", len(charges))
		}

		time.Sleep(day)
		runtime.Gosched()
		if len(charges) != 2 {
			t.Errorf("at 31 days: %d charges, want 2", len(charges))
		}

		time.Sleep(day)
		runtime.Gosched()
		if want := []time.Duration{30 * day, 31 * day, 32 * day}; !slices.Equal(charges, want) || !cancelled {
			t.Errorf("at 32 days: charges at %v, cancelled %v; want %v and cancelled", charges, cancelled, want)
		}
	})
}
