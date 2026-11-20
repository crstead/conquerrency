package tracking

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// script returns a status func that returns each of statuses in turn, then
// keeps returning the last one.
func script(statuses ...string) func() string {
	i := 0
	return func() string {
		s := statuses[min(i, len(statuses)-1)]
		i++
		return s
	}
}

func TestWatchSendsEachChangeOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		status := script("label created", "label created", "in transit", "in transit", "in transit", "delivered")
		var got []string
		var at []time.Duration
		for s := range Watch(ctx, status, time.Second) {
			got = append(got, s)
			at = append(at, time.Since(start))
			if s == "delivered" {
				cancel()
			}
		}
		if want := []string{"label created", "in transit", "delivered"}; !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
		if want := []time.Duration{time.Second, 3 * time.Second, 6 * time.Second}; !slices.Equal(at, want) {
			t.Errorf("updates arrived at %v, want %v", at, want)
		}
	})
}

func TestWatchClosesStraightAwayOnCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithCancel(context.Background())
		updates := Watch(ctx, script("label created"), time.Hour)
		time.AfterFunc(30*time.Minute, cancel)
		for s := range updates {
			t.Errorf("got %q before the first poll", s)
		}
		if elapsed := time.Since(start); elapsed != 30*time.Minute {
			t.Errorf("channel closed %v after Watch, want 30m (when ctx was cancelled)", elapsed)
		}
	})
}

func TestWatchClosesBetweenPolls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		updates := Watch(ctx, script("a", "b", "c"), 10*time.Minute)
		if s := <-updates; s != "a" {
			t.Fatalf("first update = %q, want a", s)
		}
		time.Sleep(time.Minute)
		cancel()
		cancelled := time.Now()
		for range updates {
		}
		if d := time.Since(cancelled); d != 0 {
			t.Errorf("channel closed %v after cancel, want straight away", d)
		}
	})
}

func TestWatchUnreadAfterCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for range 10 {
			ctx, cancel := context.WithCancel(context.Background())
			n := 0
			status := func() string { n++; return string(rune('a' + n%26)) }
			updates := Watch(ctx, status, time.Second)
			<-updates
			time.Sleep(2500 * time.Millisecond)
			cancel()
		}
		time.Sleep(time.Hour)
		synctest.Wait()
	})
}

func TestWatchAlreadyCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		start := time.Now()
		for s := range Watch(ctx, script("x"), time.Second) {
			t.Errorf("got %q from a cancelled Watch", s)
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("channel closed after %v, want straight away", d)
		}
	})
}
