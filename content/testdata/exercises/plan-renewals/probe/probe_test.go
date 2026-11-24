package main

import (
	"runtime"
	"testing"
	"testing/synctest"
	"time"
)

// The renewal's callback and the test goroutine wake at the same fake
// instant; Gosched gives no ordering and no happens-before edge, so the
// read races with the callback's write (-race reports it), and the count
// seen can be either.
func TestSameInstantReadRaces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var charges int
		r := NewRenewals(Plan{Period: time.Hour, RetryAfter: time.Minute, Tries: 1},
			func(string) error { charges++; return nil },
			func(string) {})
		defer r.Stop()
		r.Subscribe("sub-1")
		time.Sleep(time.Hour)
		runtime.Gosched()
		_ = charges
	})
}
