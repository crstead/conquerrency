package rooms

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
// test, so checkHolds can be run against faulty Holders.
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

// runCheck runs checkHolds in a bubble of its own and reports whether it
// found a problem, and what it said.
func runCheck(t *testing.T, newH func(onRelease func(string)) Holder) (failed, skipped bool, msgs []string) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := &recorder{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			checkHolds(r, newH)
		}()
		<-done
		r.mu.Lock()
		defer r.mu.Unlock()
		failed, skipped, msgs = r.failed, r.skipped, r.msgs
	})
	return failed, skipped, msgs
}

// faulty is a Holder with one thing wrong, set by its fields.
type faulty struct {
	fromBooking bool          // holds for NoShowAfter from the booking
	late        time.Duration // releases this much after the hold ends
	lazy        bool          // works out "released" from the clock: not yet at the exact instant
	keepRelease bool          // CheckIn doesn't cancel the release
	acceptLate  bool          // CheckIn after the release succeeds
	twice       bool          // calls onRelease twice
	silent      bool          // never calls onRelease
	onRelease   func(string)

	mu       sync.Mutex
	bookings map[string]*fbooking
}

type fbooking struct {
	deadline  time.Time
	timer     *time.Timer
	checkedIn bool
	released  bool
}

func (f *faulty) Book(room string, start time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	deadline := start.Add(NoShowAfter + f.late)
	if f.fromBooking {
		deadline = time.Now().Add(NoShowAfter)
	}
	b := &fbooking{deadline: deadline}
	b.timer = time.AfterFunc(time.Until(deadline), func() {
		f.mu.Lock()
		if b.checkedIn && !f.keepRelease {
			f.mu.Unlock()
			return
		}
		b.released = true
		f.mu.Unlock()
		if !f.silent {
			f.onRelease(room)
			if f.twice {
				f.onRelease(room)
			}
		}
	})
	f.bookings[room] = b
}

func (f *faulty) isReleased(b *fbooking) bool {
	if f.lazy {
		return !b.checkedIn && time.Now().After(b.deadline)
	}
	return b.released
}

func (f *faulty) CheckIn(room string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	b := f.bookings[room]
	if b == nil || (f.isReleased(b) && !f.acceptLate) {
		return ErrReleased
	}
	b.checkedIn = true
	if !f.keepRelease {
		b.timer.Stop()
	}
	return nil
}

func (f *faulty) Free(room string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	b := f.bookings[room]
	return b == nil || f.isReleased(b)
}

func (f *faulty) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, b := range f.bookings {
		b.timer.Stop()
	}
}

func TestCheckPassesTheRealHolds(t *testing.T) {
	failed, skipped, msgs := runCheck(t, func(onRelease func(string)) Holder { return NewHolds(onRelease) })
	if failed || skipped {
		t.Errorf("checkHolds reports the real Holds, which is correct, as wrong (skipped: %v): %q", skipped, msgs)
	}
}

func TestCheckCatchesFaultyHolders(t *testing.T) {
	cases := []struct {
		what string
		f    faulty
	}{
		{"holds a room for 10 minutes from the booking, not from the meeting's start", faulty{fromBooking: true}},
		{"releases a room a second late", faulty{late: time.Second}},
		{"releases a room a minute late", faulty{late: time.Minute}},
		{"still shows the room as booked, and takes a check-in, at the instant its hold ends", faulty{lazy: true}},
		{"releases a room though someone checked in", faulty{keepRelease: true}},
		{"accepts a check-in after the room was released", faulty{acceptLate: true}},
		{"tells the wait list twice", faulty{twice: true}},
		{"never tells the wait list", faulty{silent: true}},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.what, " ", "_"), func(t *testing.T) {
			failed, skipped, _ := runCheck(t, func(onRelease func(string)) Holder {
				f := c.f
				f.onRelease = onRelease
				f.bookings = map[string]*fbooking{}
				return &f
			})
			if skipped {
				t.Errorf("checkHolds skipped instead of checking")
			} else if !failed {
				t.Errorf("checkHolds didn't report a Holder that %s", c.what)
			}
		})
	}
}
