package main

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// When the rating engine takes longer than the page, as in the team's
// tests, Result is already waiting when the price is broadcast.
func TestSlowRatingWorks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		quotePage(&b, Driver{Name: "Tom Osei"})
		if got, want := b.String(), "Tom Osei: £612.40 a year\n"; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

// The first quote page is printed; the second is never finished. The
// returning customer is priced at once, so the Broadcast comes 20ms before
// Result starts waiting, wakes nobody, and Result then waits for a
// Broadcast that never comes. The test checks what was printed, then waits
// for run to finish: every goroutine in the bubble is blocked for good, so
// synctest reports a deadlock.
func TestReturningCustomerNeverGetsAQuote(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		done := make(chan struct{})
		go func() {
			defer close(done)
			run(&b)
		}()
		time.Sleep(time.Hour)
		if got, want := b.String(), "Tom Osei: £612.40 a year\n"; got != want {
			t.Fatalf("printed %q, want %q", got, want)
		}
		<-done
	})
}
