package rooms

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// checkHolds checks that the Holder made by newHolds releases rooms at
// the right moment, and reports with t.Errorf (or t.Fatalf) every way it
// doesn't. Each release is a call of the onRelease func it's given. It
// runs inside a synctest bubble.
func checkHolds(t testing.TB, newHolds func(onRelease func(room string)) Holder) {
	t.Helper()
	start := time.Now()
	var mu sync.Mutex
	released := map[string][]time.Duration{}
	h := newHolds(func(room string) {
		mu.Lock()
		defer mu.Unlock()
		released[room] = append(released[room], time.Since(start))
	})
	defer h.Stop()
	releases := func() map[string][]time.Duration {
		mu.Lock()
		defer mu.Unlock()
		return maps.Clone(released)
	}

	// Booked now, for a meeting an hour from now: the hold counts from
	// the meeting's start, not from the booking.
	meeting := start.Add(time.Hour)
	due := time.Hour + NoShowAfter
	h.Book("everest", meeting) // nobody comes
	h.Book("fuji", meeting)    // someone comes just before the release
	h.Book("denali", meeting)  // someone comes just as it's released

	// The last moment before the release.
	time.Sleep(due - time.Nanosecond)
	synctest.Wait()
	for _, room := range []string{"everest", "fuji", "denali"} {
		if h.Free(room) {
			t.Errorf("%s is free %v after booking, before its hold ends at %v", room, due-time.Nanosecond, due)
		}
	}
	if got := releases(); len(got) > 0 {
		t.Errorf("rooms released before the hold ended: %v", got)
	}
	if err := h.CheckIn("fuji"); err != nil {
		t.Errorf("CheckIn just before the hold ends = %v, want nil", err)
	}

	// The release instant. Its timer fires now, at the same fake moment
	// as this goroutine wakes up: Wait until it has done its work.
	time.Sleep(time.Nanosecond)
	synctest.Wait()
	if !h.Free("everest") {
		t.Errorf("everest isn't free at %v, the instant its hold ends", due)
	}
	if err := h.CheckIn("denali"); !errors.Is(err, ErrReleased) {
		t.Errorf("CheckIn at the instant the hold ends = %v, want ErrReleased", err)
	}

	// Long after: nothing else happens.
	time.Sleep(24 * time.Hour)
	synctest.Wait()
	if h.Free("fuji") {
		t.Error("fuji is free, though someone checked in")
	}
	got := releases()
	want := map[string][]time.Duration{"everest": {due}, "denali": {due}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("released %v, want everest and denali, each once, at %v", got, due)
	}
}

func TestHolds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checkHolds(t, func(onRelease func(string)) Holder { return NewHolds(onRelease) })
	})
}
