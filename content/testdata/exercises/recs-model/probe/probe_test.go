package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// The owner goroutine answers each allow on its own, and nothing changes
// its state until a report arrives. Every caller that asks between the end
// of the cool-down and the trial's report is let through as a trial.
func TestEveryCallerAfterCoolDownIsLetThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBreaker(3, time.Minute)
		defer b.Close()
		for range 3 {
			b.Call(func() error { return errors.New("down") })
		}
		if err := b.Call(func() error { return nil }); !errors.Is(err, ErrOpen) {
			t.Fatalf("Call while open = %v, the probe expected ErrOpen", err)
		}
		time.Sleep(time.Minute)
		var calls atomic.Int32
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				b.Call(func() error {
					calls.Add(1)
					time.Sleep(time.Second)
					return nil
				})
			})
		}
		wg.Wait()
		if n := calls.Load(); n != 20 {
			t.Errorf("%d of 20 calls were let through, the probe expected all 20", n)
		}
	})
}

func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
	})
}
