package main

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// On a fake clock: the queue fills at the bank's rate while the workers
// hang, and when the bank comes back the workers drain it as fast as they
// can.
func TestBurstWhenTheBankComesBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{"busiest second: 40 calls", "all fetched after 19.2s"}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}

// With an unbuffered queue the burst is smaller, but it's still there:
// the scheduler took its token long before the call is made.
func TestUnbufferedQueueStillBursts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var customers []int
		for i := range 100 {
			customers = append(customers, i)
		}
		b := &bank{start: time.Now(), upAt: 10 * time.Second}
		fetchAll(customers, b, 0)
		if got := fmt.Sprintf("busiest second: %d calls", busiest(b.calls)); got != "busiest second: 6 calls" {
			t.Errorf("unbuffered queue: %s, want 6", got)
		}
	})
}

// When the bank is up the whole time, the workers keep up with the
// scheduler and the limit holds.
func TestNoBurstWhenTheBankIsUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var customers []int
		for i := range 100 {
			customers = append(customers, i)
		}
		b := &bank{start: time.Now()}
		fetchAll(customers, b, 50)
		if n := busiest(b.calls); n != 5 {
			t.Errorf("bank up: busiest second %d calls, want 5", n)
		}
	})
}
