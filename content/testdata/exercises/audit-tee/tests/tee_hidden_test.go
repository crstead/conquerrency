package audit

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func events(n int) []Event {
	var es []Event
	for i := range n {
		es = append(es, Event{i + 1, fmt.Sprint("action-", i)})
	}
	return es
}

// closedWithin reports whether ch is closed within d, discarding anything
// still sent on it.
func closedWithin(ch <-chan Event, d time.Duration) bool {
	deadline := time.After(d)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return true
			}
		case <-deadline:
			return false
		}
	}
}

func TestTeeKeepsOrderWithUnevenReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan Event)
		want := events(50)
		go func() {
			defer close(in)
			for _, e := range want {
				in <- e
			}
		}()
		store, monitor := Tee(context.Background(), in)
		var wg sync.WaitGroup
		var stored, monitored []Event
		wg.Go(func() {
			for e := range store {
				time.Sleep(time.Duration(e.ID%3) * time.Millisecond)
				stored = append(stored, e)
			}
		})
		wg.Go(func() {
			for e := range monitor {
				time.Sleep(time.Duration(e.ID%5) * time.Millisecond)
				monitored = append(monitored, e)
			}
		})
		wg.Wait()
		if !slices.Equal(stored, want) || !slices.Equal(monitored, want) {
			t.Errorf("store got %d events (all in order: %t), monitor %d (all in order: %t); want all %d, in order, on each",
				len(stored), slices.Equal(stored, want), len(monitored), slices.Equal(monitored, want), len(want))
		}
	})
}

func TestTeeOffersToBothAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan Event, 2)
		in <- Event{1, "login"}
		in <- Event{2, "logout"}
		close(in)
		store, monitor := Tee(context.Background(), in)
		start := time.Now()

		// The store is slow to start reading; the monitor must not wait for it.
		if e := <-monitor; e.ID != 1 {
			t.Fatalf("monitor got %v first, want event 1", e)
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("monitor waited %v for event 1, want 0", d)
		}
		time.Sleep(time.Hour)
		if e := <-store; e.ID != 1 {
			t.Fatalf("store got %v first, want event 1", e)
		}
		if e := <-store; e.ID != 2 {
			t.Fatalf("store got %v second, want event 2", e)
		}
		if e := <-monitor; e.ID != 2 {
			t.Fatalf("monitor got %v second, want event 2", e)
		}
		if !closedWithin(store, time.Second) || !closedWithin(monitor, time.Second) {
			t.Fatal("outputs not closed after in was closed")
		}
	})
}

func TestTeeCancelWithQuietInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan Event) // open, and nothing arrives
		ctx, cancel := context.WithCancel(context.Background())
		store, monitor := Tee(ctx, in)
		time.AfterFunc(time.Minute, cancel)
		start := time.Now()
		if !closedWithin(store, time.Hour) || !closedWithin(monitor, time.Hour) {
			t.Fatal("outputs still open an hour after ctx was cancelled")
		}
		if d := time.Since(start); d != time.Minute {
			t.Errorf("outputs closed after %v, want 1m", d)
		}
	})
}

// A busy trail: in always has more, and both readers stop after a few.
func TestTeeCancelWhenReadersStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for range 20 {
			in := make(chan Event, 100)
			for _, e := range events(100) {
				in <- e
			}
			ctx, cancel := context.WithCancel(context.Background())
			store, monitor := Tee(ctx, in)
			for range 3 {
				<-store
				<-monitor
			}
			synctest.Wait() // Tee gets on with the next event, which nobody takes
			cancel()
			if !closedWithin(store, time.Hour) || !closedWithin(monitor, time.Hour) {
				t.Fatal("outputs still open an hour after ctx was cancelled")
			}
		}
		synctest.Wait()
	})
}

func TestTeeCancelledFromTheStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan Event)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		store, monitor := Tee(ctx, in)
		if !closedWithin(store, time.Hour) || !closedWithin(monitor, time.Hour) {
			t.Fatal("with ctx already cancelled, outputs still open after an hour")
		}
	})
}
