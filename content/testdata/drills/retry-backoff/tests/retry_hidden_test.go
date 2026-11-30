package retry

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// failing returns an op that fails until its call number succeedOn (from 1;
// 0 means never), recording when each call was made relative to start.
func failing(start time.Time, succeedOn int, calls *[]time.Duration) func(context.Context) error {
	return func(context.Context) error {
		*calls = append(*calls, time.Since(start))
		if n := len(*calls); n != succeedOn {
			return fmt.Errorf("failure %d", n)
		}
		return nil
	}
}

func TestRetryBacksOffUntilSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var calls []time.Duration
		err := Retry(t.Context(), 10, time.Second, failing(start, 4, &calls))
		if err != nil {
			t.Errorf("Retry returned %v after op succeeded, want nil", err)
		}
		if want := []time.Duration{0, 1e9, 3e9, 7e9}; !slices.Equal(calls, want) {
			t.Errorf("with base 1s, op was called at %v, want %v (waits of 1s, 2s, 4s)", calls, want)
		}
		if d := time.Since(start); d != 7*time.Second {
			t.Errorf("op succeeded at 7s, but Retry returned at %v, want 7s", d)
		}
	})
}

func TestRetrySucceedingAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var calls []time.Duration
		if err := Retry(t.Context(), 3, time.Second, failing(start, 1, &calls)); err != nil {
			t.Errorf("Retry returned %v, want nil", err)
		}
		if len(calls) != 1 || time.Since(start) != 0 {
			t.Errorf("op succeeded on the first call, but was called %d times and Retry returned at %v; want 1 call and a return at 0s", len(calls), time.Since(start))
		}
	})
}

func TestRetryGivesUpWithTheLastError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var calls []time.Duration
		err := Retry(t.Context(), 3, time.Second, failing(start, 0, &calls))
		if err == nil || err.Error() != "failure 3" {
			t.Errorf("after 3 failed attempts Retry returned %v, want the last error from op, %q", err, "failure 3")
		}
		if want := []time.Duration{0, 1e9, 3e9}; !slices.Equal(calls, want) {
			t.Errorf("with 3 attempts and base 1s, op was called at %v, want %v", calls, want)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("the last attempt failed at 3s, but Retry returned at %v, want 3s: no wait after the last attempt", d)
		}
	})
}

func TestRetryStopsWhenCancelledWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(2*time.Second, cancel)
		start := time.Now()
		var calls []time.Duration
		err := Retry(ctx, 10, time.Second, failing(start, 0, &calls))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Retry returned %v after ctx was cancelled, want context.Canceled", err)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("ctx was cancelled at 2s, during the wait before the third attempt, but Retry returned at %v, want 2s", d)
		}
		if want := []time.Duration{0, 1e9}; !slices.Equal(calls, want) {
			t.Errorf("op was called at %v, want %v: no attempt after ctx is done", calls, want)
		}
	})
}

func TestRetryStopsAtTheDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		start := time.Now()
		var calls []time.Duration
		err := Retry(ctx, 10, time.Second, failing(start, 0, &calls))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Retry returned %v when ctx timed out, want context.DeadlineExceeded", err)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("ctx timed out at 5s, but Retry returned at %v, want 5s", d)
		}
	})
}

type key struct{}

func TestRetryPassesCtxToOp(t *testing.T) {
	ctx := context.WithValue(t.Context(), key{}, "mine")
	err := Retry(ctx, 1, time.Second, func(ctx context.Context) error {
		if ctx.Value(key{}) != "mine" {
			t.Error("op wasn't given the ctx passed to Retry")
		}
		return nil
	})
	if err != nil {
		t.Errorf("Retry returned %v, want nil", err)
	}
}
