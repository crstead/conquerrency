package gateway

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// result is when a Do returned, with what, and when its call was made.
type result struct {
	err      error
	calledAt time.Duration // -1 if never called
	returned time.Duration
}

// doAt starts a Do after delay and returns a channel with its result.
func doAt(ctx context.Context, c *Client, start time.Time, delay time.Duration) <-chan result {
	ch := make(chan result, 1)
	go func() {
		time.Sleep(delay)
		r := result{calledAt: -1}
		r.err = c.Do(ctx, func(context.Context) error {
			r.calledAt = time.Since(start)
			return nil
		})
		r.returned = time.Since(start)
		ch <- r
	}()
	return ch
}

func TestCallsWaitForTheEndOfTheWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		c.Maintenance(30 * time.Minute)
		if d := time.Since(start); d != 0 {
			t.Errorf("Maintenance took %v to return, want at once", d)
		}
		var results []<-chan result
		for _, at := range []time.Duration{0, time.Minute, 29 * time.Minute} {
			results = append(results, doAt(context.Background(), &c, start, at))
		}
		for i, ch := range results {
			if r := <-ch; r.err != nil || r.calledAt != 30*time.Minute {
				t.Errorf("Do %d during a 30m window: err %v, call made at %v; want nil, at 30m", i, r.err, r.calledAt)
			}
		}
	})
}

func TestOutsideAWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		if r := <-doAt(context.Background(), &c, start, 0); r.calledAt != 0 {
			t.Errorf("Do with no window: call made at %v, want at once", r.calledAt)
		}
		c.Maintenance(10 * time.Minute)
		time.Sleep(10 * time.Minute)
		if c.InMaintenance() {
			t.Error("InMaintenance is true at the instant a 10m window ends")
		}
		if r := <-doAt(context.Background(), &c, start, 0); r.calledAt != 10*time.Minute {
			t.Errorf("Do at the instant the window ends: call made at %v, want at once (10m)", r.calledAt)
		}
	})
}

func TestInMaintenanceAnswersAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		if c.InMaintenance() {
			t.Error("InMaintenance is true before any window")
		}
		c.Maintenance(time.Hour)
		waiting := doAt(context.Background(), &c, start, 0)
		time.Sleep(time.Minute)
		before := time.Now()
		in := c.InMaintenance()
		if !in {
			t.Error("InMaintenance is false during a window")
		}
		if d := time.Since(before); d != 0 {
			t.Errorf("InMaintenance took %v while a call was waiting, want at once", d)
		}
		<-waiting
	})
}

func TestWaitingCallGivesUpWithItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		c.Maintenance(time.Hour)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		r := <-doAt(ctx, &c, start, 0)
		if !errors.Is(r.err, context.DeadlineExceeded) {
			t.Errorf("Do with a 5m ctx in a 1h window = %v, want context.DeadlineExceeded", r.err)
		}
		if r.returned != 5*time.Minute {
			t.Errorf("Do returned at %v, want at 5m, when its ctx was done", r.returned)
		}
		if r.calledAt != -1 {
			t.Errorf("the call was made at %v, though its ctx was done first", r.calledAt)
		}
		// Other calls still wait for the window.
		if r := <-doAt(context.Background(), &c, start, 0); r.calledAt != time.Hour {
			t.Errorf("a later call was made at %v, want at 1h", r.calledAt)
		}
	})
}

func TestOverlappingWindows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		c.Maintenance(30 * time.Minute)
		waiting := doAt(context.Background(), &c, start, 5*time.Minute)

		time.Sleep(10 * time.Minute)
		before := time.Now()
		c.Maintenance(40 * time.Minute) // now down until 50m
		if d := time.Since(before); d != 0 {
			t.Errorf("Maintenance during a window took %v to return, want at once", d)
		}
		time.Sleep(10 * time.Minute)
		c.Maintenance(5 * time.Minute) // ends at 25m: doesn't shorten the window

		if r := <-waiting; r.calledAt != 50*time.Minute {
			t.Errorf("windows to 30m, 50m and 25m: waiting call made at %v, want at 50m", r.calledAt)
		}
		if c.InMaintenance() {
			t.Error("InMaintenance is true after every window has ended")
		}
	})
}

func TestManyWaitingCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		c.Maintenance(time.Hour)
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				if r := <-doAt(context.Background(), &c, start, time.Duration(i)*time.Minute); r.calledAt != time.Hour {
					t.Errorf("call %d made at %v, want at 1h", i, r.calledAt)
				}
			})
		}
		wg.Wait()
	})
}
