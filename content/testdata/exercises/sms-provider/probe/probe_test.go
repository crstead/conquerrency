package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// A send that started while the breaker was closed succeeds after the
// breaker has opened. Call records the success against whatever the state
// is now, so the breaker closes with no trial, and the next sends go
// straight to the provider, which is still down.
func TestLateSuccessClosesOpenBreaker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &Breaker{threshold: 3, coolDown: time.Minute}
		done := make(chan struct{})
		go func() {
			defer close(done)
			b.Call(func() error { time.Sleep(time.Second); return nil })
		}()
		time.Sleep(10 * time.Millisecond)
		down := errors.New("503")
		for range 3 {
			b.Call(func() error { return down })
		}
		if s := b.State(); s != open {
			t.Fatalf("after 3 failures: %v, want open", s)
		}
		<-done
		if s := b.State(); s != closed {
			t.Fatalf("after the late success: %v; the probe expected closed", s)
		}
		calls := 0
		for range 3 {
			b.Call(func() error { calls++; return down })
		}
		if calls != 3 {
			t.Errorf("%d of 3 sends reached the provider, the probe expected all 3", calls)
		}
	})
}

// The program prints what the probe above shows.
func TestRun(t *testing.T) {
	run()
}
