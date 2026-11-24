package billing

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// recorder is a testing.TB that records failures instead of failing the
// test, so checkDunning can be run against faulty Reminders.
type recorder struct {
	testing.TB
	mu      sync.Mutex
	failed  bool
	skipped bool
	msgs    []string
}

func (r *recorder) Helper() {}
func (r *recorder) Fail() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed = true
}
func (r *recorder) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failed
}
func (r *recorder) FailNow() { r.Fail(); runtime.Goexit() }
func (r *recorder) note(s string) {
	r.mu.Lock()
	r.msgs = append(r.msgs, strings.TrimSpace(s))
	r.mu.Unlock()
}
func (r *recorder) Error(args ...any)            { r.note(fmt.Sprint(args...)); r.Fail() }
func (r *recorder) Errorf(f string, args ...any) { r.note(fmt.Sprintf(f, args...)); r.Fail() }
func (r *recorder) Fatal(args ...any)            { r.note(fmt.Sprint(args...)); r.FailNow() }
func (r *recorder) Fatalf(f string, args ...any) { r.note(fmt.Sprintf(f, args...)); r.FailNow() }
func (r *recorder) Log(args ...any)              {}
func (r *recorder) Logf(f string, args ...any)   {}
func (r *recorder) SkipNow()                     { r.mu.Lock(); r.skipped = true; r.mu.Unlock(); runtime.Goexit() }
func (r *recorder) Skip(args ...any)             { r.SkipNow() }
func (r *recorder) Skipf(f string, args ...any)  { r.SkipNow() }
func (r *recorder) Skipped() bool                { r.mu.Lock(); defer r.mu.Unlock(); return r.skipped }

// runCheck runs checkDunning in a bubble of its own and reports whether
// it found a problem, and what it said.
func runCheck(t *testing.T, newR func(email func(string)) Reminders) (failed, skipped bool, msgs []string) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := &recorder{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			checkDunning(r, newR)
		}()
		<-done
		r.mu.Lock()
		defer r.mu.Unlock()
		failed, skipped, msgs = r.failed, r.skipped, r.msgs
	})
	return failed, skipped, msgs
}

// faulty is a Reminders with one thing wrong, set by its fields.
type faulty struct {
	after      time.Duration
	repeat     bool // sends every after, not once
	ignorePaid bool
	never      bool
	email      func(string)

	mu      sync.Mutex
	pending map[string]*time.Timer
}

func (f *faulty) ChargeFailed(invoice string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pending[invoice] != nil {
		return
	}
	var fire func()
	fire = func() {
		f.mu.Lock()
		if f.pending[invoice] == nil {
			f.mu.Unlock()
			return
		}
		if f.repeat {
			f.pending[invoice] = time.AfterFunc(f.after, fire)
		} else {
			delete(f.pending, invoice)
		}
		f.mu.Unlock()
		if !f.never {
			f.email(invoice)
		}
	}
	f.pending[invoice] = time.AfterFunc(f.after, fire)
}

func (f *faulty) Paid(invoice string) {
	if f.ignorePaid {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if t := f.pending[invoice]; t != nil {
		t.Stop()
		delete(f.pending, invoice)
	}
}

func (f *faulty) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for k, t := range f.pending {
		t.Stop()
		delete(f.pending, k)
	}
}

func TestCheckPassesTheRealDunning(t *testing.T) {
	failed, skipped, msgs := runCheck(t, func(email func(string)) Reminders { return NewDunning(email) })
	if failed || skipped {
		t.Errorf("checkDunning reports the real Dunning, which is correct, as wrong (skipped: %v): %q", skipped, msgs)
	}
}

func TestCheckCatchesFaultyReminders(t *testing.T) {
	cases := []struct {
		what string
		f    faulty
	}{
		{"emails the reminder after 72 minutes instead of 72 hours", faulty{after: 72 * time.Minute}},
		{"emails the reminder an hour late", faulty{after: ReminderAfter + time.Hour}},
		{"emails the reminder an hour early", faulty{after: ReminderAfter - time.Hour}},
		{"emails the reminder a second late", faulty{after: ReminderAfter + time.Second}},
		{"emails a reminder every 72 hours until paid", faulty{after: ReminderAfter, repeat: true}},
		{"emails a reminder even when the invoice was paid", faulty{after: ReminderAfter, ignorePaid: true}},
		{"never emails a reminder", faulty{after: ReminderAfter, never: true}},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.what, " ", "_"), func(t *testing.T) {
			failed, skipped, _ := runCheck(t, func(email func(string)) Reminders {
				f := c.f
				f.email = email
				f.pending = map[string]*time.Timer{}
				return &f
			})
			if skipped {
				t.Errorf("checkDunning skipped instead of checking")
			} else if !failed {
				t.Errorf("checkDunning didn't report a Reminders that %s", c.what)
			}
		})
	}
}
