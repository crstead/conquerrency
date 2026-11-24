package billing

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// checkDunning checks that the Reminders made by newDunning send their
// reminders at the right times, and reports with t.Errorf (or t.Fatalf)
// every way they don't. Each reminder newDunning's Reminders sends is a
// call of the email func it's given. It runs inside a synctest bubble.
func checkDunning(t testing.TB, newDunning func(email func(invoice string)) Reminders) {
	t.Helper()
	// In the bubble, time.Now is the fake clock: record when each
	// reminder is sent, to the nanosecond.
	start := time.Now()
	var mu sync.Mutex
	sent := map[string][]time.Duration{}
	r := newDunning(func(invoice string) {
		mu.Lock()
		defer mu.Unlock()
		sent[invoice] = append(sent[invoice], time.Since(start))
	})
	defer r.Stop()

	r.ChargeFailed("INV-1") // never paid
	r.ChargeFailed("INV-2") // paid after an hour
	time.Sleep(time.Hour)
	r.Paid("INV-2")

	// A month on the fake clock takes no real time; every timer due in it
	// fires on the way, in order. Wait for any reminder still being sent.
	time.Sleep(30 * 24 * time.Hour)
	synctest.Wait()

	mu.Lock()
	defer mu.Unlock()
	if got, want := sent["INV-1"], []time.Duration{ReminderAfter}; !slices.Equal(got, want) {
		t.Errorf("unpaid invoice: reminders sent at %v after the failed charge, want exactly one, at %v", got, want[0])
	}
	if got := sent["INV-2"]; len(got) > 0 {
		t.Errorf("invoice paid an hour after the failed charge: reminders sent at %v, want none", got)
	}
}

func TestDunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checkDunning(t, func(email func(string)) Reminders { return NewDunning(email) })
	})
}
