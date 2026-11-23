package flight

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// holdsUp is set once Do is seen making a call wait for another key's fn.
// The fake-clock tests below would then hang, since the fake clock can't
// move while a goroutine waits on a mutex, so they stop at once instead.
var holdsUp atomic.Bool

func notHeldUp(t *testing.T) {
	t.Helper()
	if holdsUp.Load() {
		t.Fatal("not run: Do makes a call wait while another key's fn runs (see TestDifferentKeysDontWaitForEachOther)")
	}
}

func TestDifferentKeysDontWaitForEachOther(t *testing.T) {
	notHeldUp(t)
	var g Group[string, string]
	keys := []string{"a", "b", "c"}
	started := make(chan string, len(keys))
	release := make(chan struct{})
	var wg sync.WaitGroup
	defer wg.Wait()
	defer close(release)
	for _, key := range keys {
		wg.Go(func() {
			v, _ := g.Do(key, func() (string, error) {
				started <- key
				<-release
				return "value of " + key, nil
			})
			if v != "value of "+key {
				t.Errorf("Do(%q) = %q, want %q", key, v, "value of "+key)
			}
		})
	}
	returned := make(chan struct{})
	go func() {
		wg.Wait()
		close(returned)
	}()
	timeout := time.After(2 * time.Second)
	for range keys {
		select {
		case <-started:
		case <-returned:
			t.Error("Do returned without calling fn")
			return
		case <-timeout:
			holdsUp.Store(true)
			t.Error("Do for one key waited while fn for another key was still running, want their fns to run at the same time")
			return
		}
	}
}

func TestConcurrentCallsShareOneCall(t *testing.T) {
	notHeldUp(t)
	synctest.Test(t, func(t *testing.T) {
		var g Group[string, string]
		var calls, wrong, early atomic.Int32
		start := time.Now()
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				v, err := g.Do("a", func() (string, error) {
					calls.Add(1)
					time.Sleep(time.Second)
					return "value of a", nil
				})
				if v != "value of a" || err != nil {
					wrong.Add(1)
				}
				if time.Since(start) != time.Second {
					early.Add(1)
				}
			})
		}
		wg.Wait()
		if n := wrong.Load(); n > 0 {
			t.Errorf("%d of 10 concurrent callers didn't get fn's result, %q", n, "value of a")
		}
		if n := early.Load(); n > 0 {
			t.Errorf("%d of 10 concurrent callers didn't return when the shared 1s call finished", n)
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("10 concurrent Do calls for the same key called fn %d times, want once", n)
		}
	})
}

func TestTheErrorIsSharedToo(t *testing.T) {
	notHeldUp(t)
	synctest.Test(t, func(t *testing.T) {
		var g Group[string, int]
		errBoom := errors.New("boom")
		var calls, wrong atomic.Int32
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() {
				_, err := g.Do("k", func() (int, error) {
					calls.Add(1)
					time.Sleep(time.Second)
					return 0, errBoom
				})
				if !errors.Is(err, errBoom) {
					wrong.Add(1)
				}
			})
		}
		wg.Wait()
		if n := wrong.Load(); n > 0 {
			t.Errorf("%d of 5 concurrent callers didn't get the shared call's error %v", n, errBoom)
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("5 concurrent Do calls for the same key called fn %d times, want once", n)
		}
	})
}

func TestALateCallerJoinsTheCallInFlight(t *testing.T) {
	notHeldUp(t)
	synctest.Test(t, func(t *testing.T) {
		var g Group[string, int]
		var calls atomic.Int32
		fn := func() (int, error) {
			n := calls.Add(1)
			time.Sleep(2 * time.Second)
			return int(n), nil
		}
		start := time.Now()
		go g.Do("k", fn)
		time.Sleep(time.Second)
		v, _ := g.Do("k", fn)
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("a Do that arrived at 1s, while a 2s call was in flight, returned at %v, want 2s", d)
		}
		if v != 1 || calls.Load() != 1 {
			t.Errorf("a Do that arrived while a call for its key was in flight called fn itself (fn was called %d times), want it to share the call in flight", calls.Load())
		}
		synctest.Wait()
	})
}

func TestNothingIsCached(t *testing.T) {
	var g Group[string, string]
	calls := 0
	fn := func() (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("first call fails")
		}
		return fmt.Sprint("call ", calls), nil
	}
	for i, want := range []string{"", "call 2", "call 3"} {
		v, err := g.Do("k", fn)
		if v != want || (err == nil) != (i > 0) {
			t.Errorf("Do number %d, after the earlier ones finished, = %q, %v; want %q: each Do after a call has finished should call fn again", i+1, v, err, want)
		}
	}
	if calls != 3 {
		t.Errorf("3 Do calls one after another called fn %d times, want 3", calls)
	}
}
