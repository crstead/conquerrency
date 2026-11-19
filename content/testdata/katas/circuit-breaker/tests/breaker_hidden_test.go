package breaker

import (
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var errBoom = errors.New("boom")

// try calls b.Call with an f that returns err, and reports whether f ran
// and what Call returned.
func try(b *Breaker, err error) (ran bool, got error) {
	got = b.Call(func() error {
		ran = true
		return err
	})
	return ran, got
}

// expect calls b.Call with an f returning err and checks whether f ran.
func expect(t *testing.T, b *Breaker, err error, wantRun bool, when string) {
	t.Helper()
	ran, got := try(b, err)
	switch {
	case wantRun && !ran:
		t.Fatalf("%s, Call didn't run f (it returned %v): the breaker should let it through", when, got)
	case wantRun && got != err:
		t.Fatalf("%s, Call ran f, which returned %v, but Call returned %v: return f's error unchanged", when, err, got)
	case !wantRun && ran:
		t.Fatalf("%s, Call ran f: the breaker should refuse with ErrOpen without running f", when)
	case !wantRun && got != ErrOpen:
		t.Fatalf("%s, Call returned %v without running f, want ErrOpen", when, got)
	}
}

// First: if Call holds the mutex while f runs, the synctest tests below
// hang rather than fail.
func TestCallsRunAtTheSameTime(t *testing.T) {
	// Not in a synctest bubble: a goroutine waiting on a sync.Mutex isn't
	// durably blocked, so this yields with runtime.Gosched instead.
	b := New(3, 10*time.Second)
	release := make(chan struct{})
	entered := make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- b.Call(func() error {
			close(entered)
			<-release
			return nil
		})
	}()
	for i := 0; i < 100_000 && !isClosed(entered); i++ {
		runtime.Gosched()
	}
	if !isClosed(entered) {
		t.Fatal("Call on a new breaker didn't run f")
	}
	var secondRan atomic.Bool
	second := make(chan error, 1)
	go func() {
		second <- b.Call(func() error {
			secondRan.Store(true)
			return nil
		})
	}()
	for i := 0; i < 100_000 && !secondRan.Load(); i++ {
		runtime.Gosched()
	}
	if !secondRan.Load() {
		t.Error("a second Call didn't run f while the first was still running: don't hold the mutex while f runs")
	}
	close(release)
	if err := <-first; err != nil {
		t.Errorf("the first Call returned %v, want nil", err)
	}
	if err := <-second; err != nil {
		t.Errorf("the second Call returned %v, want nil", err)
	}
}

func TestClosedPassesCallsThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(3, 10*time.Second)
		expect(t, b, nil, true, "on a new breaker")
		expect(t, b, errBoom, true, "on a new breaker")
		expect(t, b, nil, true, "after one failure, with threshold 3")
	})
}

func TestOpensAfterThresholdFailuresInARow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(3, 10*time.Second)
		expect(t, b, errBoom, true, "on a new breaker")
		expect(t, b, errBoom, true, "after 1 failure, with threshold 3")
		expect(t, b, nil, true, "after 2 failures, with threshold 3")
		expect(t, b, errBoom, true, "after fail, fail, succeed")
		expect(t, b, errBoom, true, "after fail, fail, succeed, fail (only 1 in a row)")
		expect(t, b, errBoom, true, "after fail, fail, succeed, fail, fail (2 in a row)")
		expect(t, b, nil, false, "after 3 failures in a row, with threshold 3")
		expect(t, b, errBoom, false, "while open")
	})
}

func TestTrialAfterCoolDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(2, 10*time.Second)
		expect(t, b, errBoom, true, "on a new breaker")
		expect(t, b, errBoom, true, "after 1 failure, with threshold 2")
		time.Sleep(10*time.Second - time.Millisecond)
		expect(t, b, nil, false, "1ms before the 10s cool-down is over")
		time.Sleep(time.Millisecond)
		expect(t, b, nil, true, "once the 10s cool-down is over (a trial call)")
		expect(t, b, errBoom, true, "after a successful trial (closed again)")
		expect(t, b, nil, true, "after a successful trial and 1 failure, with threshold 2 (the count starts again from 0)")
	})
}

func TestFailedTrialReopens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(1, 10*time.Second)
		expect(t, b, errBoom, true, "on a new breaker")
		time.Sleep(10 * time.Second)
		// The trial takes 2s and fails, at 12s.
		ran := false
		if err := b.Call(func() error {
			ran = true
			time.Sleep(2 * time.Second)
			return errBoom
		}); !ran || err != errBoom {
			t.Fatalf("the trial call after the cool-down returned %v (f ran: %v), want f to run and its error back", err, ran)
		}
		expect(t, b, nil, false, "right after a failed trial")
		time.Sleep(10*time.Second - time.Millisecond)
		expect(t, b, nil, false, "9.999s after a failed trial ended, with a 10s cool-down")
		time.Sleep(time.Millisecond)
		expect(t, b, nil, true, "10s after a failed trial ended (the cool-down starts over when the trial fails)")
	})
}

func TestOneTrialAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(1, 10*time.Second)
		expect(t, b, errBoom, true, "on a new breaker")
		time.Sleep(10 * time.Second)
		release := make(chan struct{})
		trialDone := make(chan error, 1)
		var trialRan atomic.Bool
		go func() {
			trialDone <- b.Call(func() error {
				trialRan.Store(true)
				<-release
				return nil
			})
		}()
		synctest.Wait()
		if !trialRan.Load() {
			t.Fatal("after the cool-down, Call didn't run f as a trial")
		}
		expect(t, b, nil, false, "while the trial call is still running")
		close(release)
		if err := <-trialDone; err != nil {
			t.Fatalf("the trial returned %v, want nil", err)
		}
		expect(t, b, nil, true, "after a successful trial")
	})
}

func TestStaleResultIsIgnored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(2, 10*time.Second)
		slow := make(chan error, 1)
		go func() {
			slow <- b.Call(func() error {
				time.Sleep(5 * time.Second)
				return errBoom
			})
		}()
		synctest.Wait()
		expect(t, b, errBoom, true, "while another call is running, on a new breaker")
		expect(t, b, errBoom, true, "after 1 failure, with threshold 2")
		// Open since 0s. The slow call, started while closed, fails at 5s.
		if err := <-slow; err != errBoom {
			t.Fatalf("the slow call returned %v, want its own error", err)
		}
		time.Sleep(5 * time.Second)
		expect(t, b, nil, true, "10s after opening, even though a call that started while closed failed at 5s (it mustn't restart the cool-down)")
	})
}

func isClosed(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}
