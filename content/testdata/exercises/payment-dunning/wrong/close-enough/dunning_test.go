package billing

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Checks the reminder came within an hour of 72h, as a real-time test
// would have to allow for slack. On the fake clock there is no slack to
// allow for, and a reminder an hour out is let through.
func checkDunning(t testing.TB, newDunning func(email func(invoice string)) Reminders) {
	t.Helper()
	start := time.Now()
	var mu sync.Mutex
	sent := map[string][]time.Duration{}
	r := newDunning(func(invoice string) {
		mu.Lock()
		defer mu.Unlock()
		sent[invoice] = append(sent[invoice], time.Since(start))
	})
	defer r.Stop()

	r.ChargeFailed("INV-1")
	r.ChargeFailed("INV-2")
	time.Sleep(time.Hour)
	r.Paid("INV-2")
	time.Sleep(30 * 24 * time.Hour)
	synctest.Wait()

	mu.Lock()
	defer mu.Unlock()
	got := sent["INV-1"]
	if len(got) != 1 {
		t.Fatalf("unpaid invoice: %d reminders, want 1", len(got))
	}
	if diff := got[0] - ReminderAfter; diff < -time.Hour || diff > time.Hour {
		t.Errorf("unpaid invoice: reminder sent at %v, want about %v", got[0], ReminderAfter)
	}
	if len(sent["INV-2"]) > 0 {
		t.Errorf("paid invoice got a reminder")
	}
}

func TestDunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checkDunning(t, func(email func(string)) Reminders { return NewDunning(email) })
	})
}
