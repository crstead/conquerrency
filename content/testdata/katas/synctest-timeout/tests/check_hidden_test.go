package timeout

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// recorder is a testing.TB that records failures instead of failing the
// test, so CheckTimeout can be run against faulty Calls.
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

func runCheck(t *testing.T, call Call) (failed, skipped bool, msgs []string) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := &recorder{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			CheckTimeout(r, call)
		}()
		<-done
		r.mu.Lock()
		defer r.mu.Unlock()
		failed, skipped, msgs = r.failed, r.skipped, r.msgs
	})
	return failed, skipped, msgs
}

// options describe a Call, correct or with one thing wrong.
type options struct {
	waitForOp    bool          // after the timeout, wait for op to return (correct either way)
	noCancel     bool          // op's context is never done
	late         time.Duration // the timeout fires this much late
	nilOnTimeout bool
	plainError   bool // a timeout error that isn't context.DeadlineExceeded
	swallowErr   bool // returns nil when op fails
	fullWait     bool // returns op's result, but never before d
}

func makeCall(o options) Call {
	return func(d time.Duration, op func(ctx context.Context) error) error {
		ctx, cancel := context.WithTimeout(context.Background(), d+o.late)
		defer cancel()
		opCtx := ctx
		if o.noCancel {
			opCtx = context.Background()
		}
		start := time.Now()
		res := make(chan error, 1)
		go func() { res <- op(opCtx) }()
		select {
		case err := <-res:
			if o.fullWait {
				time.Sleep(d - time.Since(start))
			}
			if o.swallowErr {
				return nil
			}
			return err
		case <-ctx.Done():
			if o.waitForOp {
				<-res
			}
			switch {
			case o.nilOnTimeout:
				return nil
			case o.plainError:
				return errors.New("timed out")
			}
			return fmt.Errorf("call timed out: %w", ctx.Err())
		}
	}
}

func TestCheckPassesCorrectCalls(t *testing.T) {
	for name, o := range map[string]options{"returning at the timeout": {}, "waiting for op after the timeout": {waitForOp: true}} {
		t.Run(strings.ReplaceAll(name, " ", "_"), func(t *testing.T) {
			failed, skipped, msgs := runCheck(t, makeCall(o))
			if failed || skipped {
				t.Errorf("CheckTimeout reports a correct Call (%s) as wrong (skipped: %v): %q", name, skipped, msgs)
			}
		})
	}
}

func TestCheckCatchesFaultyCalls(t *testing.T) {
	cases := []struct {
		what string
		o    options
	}{
		{"never cancels op's context", options{noCancel: true}},
		{"times out a second late", options{late: time.Second}},
		{"returns nil on a timeout", options{nilOnTimeout: true}},
		{"returns a timeout error that isn't context.DeadlineExceeded", options{plainError: true}},
		{"drops op's error", options{swallowErr: true}},
		{"always takes the full timeout, even when op is quick", options{fullWait: true}},
	}
	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.what, " ", "_"), func(t *testing.T) {
			failed, skipped, _ := runCheck(t, makeCall(c.o))
			if skipped {
				t.Errorf("CheckTimeout skipped instead of checking")
			} else if !failed {
				t.Errorf("CheckTimeout didn't report a Call that %s", c.what)
			}
		})
	}
}
