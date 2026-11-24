package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// A trial whose caller gives up is never recorded: the breaker stays
// half-open, refusing every call, long after the service has recovered.
func TestAbandonedTrialLeavesItHalfOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &Breaker{threshold: 2, coolDown: time.Minute}
		bg := context.Background()
		for range 2 {
			b.Call(bg, func() error { return errors.New("down") })
		}
		time.Sleep(time.Minute)
		ctx, cancel := context.WithTimeout(bg, time.Second)
		err := b.Call(ctx, func() error { time.Sleep(5 * time.Second); return nil })
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("trial = %v, the probe expected a deadline error", err)
		}
		time.Sleep(time.Hour)
		if err := b.Call(bg, func() error { return nil }); !errors.Is(err, ErrOpen) {
			t.Errorf("an hour later, Call = %v; the probe expected ErrOpen", err)
		}
		if b.state != halfOpen {
			t.Errorf("state = %v, the probe expected half-open", b.state)
		}
	})
}

// Calls that time out while closed aren't counted either: a service that
// hangs instead of failing never opens the breaker.
func TestHungServiceNeverOpens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &Breaker{threshold: 2, coolDown: time.Minute}
		for range 10 {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			b.Call(ctx, func() error { time.Sleep(time.Minute); return errors.New("timed out") })
			cancel()
		}
		if b.state != closed {
			t.Errorf("after 10 timeouts, state = %v; the probe expected closed", b.state)
		}
		time.Sleep(2 * time.Minute) // let the hung calls finish
	})
}

func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
	})
}
