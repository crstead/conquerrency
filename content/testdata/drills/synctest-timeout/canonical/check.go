// Package timeout has a test helper for timeout wrappers.
package timeout

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Call runs op with a context that is done d after the call. If op
// returns first, Call returns op's error at once. Otherwise, at exactly d,
// op's context is done and Call returns an error that errors.Is
// context.DeadlineExceeded (it may or may not wait for op to return).
type Call func(d time.Duration, op func(ctx context.Context) error) error

// CheckTimeout checks that call keeps the Call contract, with exact times,
// and reports through t every way it doesn't. It runs inside a synctest
// bubble, and returns once every op it started has returned.
func CheckTimeout(t testing.TB, call Call) {
	t.Helper()
	const d = 5 * time.Second

	// A quick op: its result, at once.
	start := time.Now()
	err := call(d, func(context.Context) error {
		time.Sleep(time.Second)
		return nil
	})
	if took := time.Since(start); err != nil || took != time.Second {
		t.Errorf("op returning nil after 1s: call returned %v after %v, want nil after 1s", err, took)
	}

	// A failing op: its error, at once.
	errBoom := errors.New("boom")
	start = time.Now()
	err = call(d, func(context.Context) error {
		time.Sleep(2 * time.Second)
		return errBoom
	})
	if took := time.Since(start); !errors.Is(err, errBoom) || took != 2*time.Second {
		t.Errorf("op failing after 2s: call returned %v after %v, want the op's error after 2s", err, took)
	}

	// A slow op: the timeout, exactly at d, and op's context done then.
	start = time.Now()
	doneAt := time.Duration(-1)
	opReturned := make(chan struct{})
	err = call(d, func(ctx context.Context) error {
		defer close(opReturned)
		select {
		case <-ctx.Done():
			doneAt = time.Since(start)
			return ctx.Err()
		case <-time.After(time.Hour): // a faulty call may never cancel us
			return nil
		}
	})
	took := time.Since(start)
	<-opReturned // call may not wait for op; we must, and it orders doneAt
	if !errors.Is(err, context.DeadlineExceeded) || took != d {
		t.Errorf("op waiting for its context: call returned %v after %v, want context.DeadlineExceeded after %v", err, took, d)
	}
	if doneAt != d {
		t.Errorf("op waiting for its context: its context was done at %v, want at %v (-1ns: never)", doneAt, d)
	}
}
