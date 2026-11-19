package wait

import (
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// workers starts one goroutine per duration on wg, each finishing after
// its duration.
func workers(wg *sync.WaitGroup, ds ...time.Duration) {
	for _, d := range ds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(d)
		}()
	}
}

// This test comes first: if the waiting goroutine leaks, the synctest
// bubble panics at the end of the test that leaked it.
func TestAbandonedWaiterExits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		workers(&wg, 5*time.Second)
		if WaitTimeout(&wg, time.Second) {
			t.Error("WaitTimeout = true, but the worker runs for 5s and the timeout is 1s")
		}
		// Let the worker finish; the goroutine waiting on wg must then exit.
		time.Sleep(time.Minute)
		synctest.Wait()
		if stuck() {
			t.Error("after WaitTimeout gave up and wg later finished, the goroutine that waited on wg is stuck for ever " +
				"signalling a WaitTimeout that has already returned: close a channel instead of sending on it")
		}
	})
}

func TestFinishesInTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		workers(&wg, time.Second, 2*time.Second, 3*time.Second)
		start := time.Now()
		if !WaitTimeout(&wg, 10*time.Second) {
			t.Error("WaitTimeout = false, but the workers all finished after 3s, well within the 10s timeout")
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("WaitTimeout returned after %v, want 3s: as soon as the last worker finished", d)
		}
	})
}

func TestTimesOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		workers(&wg, time.Second, 5*time.Second)
		start := time.Now()
		if WaitTimeout(&wg, 2*time.Second) {
			t.Error("WaitTimeout = true, but a worker was still running when the 2s timeout passed")
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("WaitTimeout gave up after %v, want exactly the 2s timeout", d)
		}
		wg.Wait()
	})
}

func TestAlreadyDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		start := time.Now()
		if !WaitTimeout(&wg, time.Hour) {
			t.Error("WaitTimeout = false on a WaitGroup with nothing to wait for, want true")
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("WaitTimeout on a WaitGroup with nothing to wait for took %v, want no time at all", d)
		}
	})
}

func TestRepeatedTimeouts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		workers(&wg, 10*time.Second)
		start := time.Now()
		for i := range 3 {
			if WaitTimeout(&wg, time.Second) {
				t.Fatalf("WaitTimeout call %d = true, but the worker runs for 10s", i+1)
			}
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("three 1s timeouts took %v, want 3s", d)
		}
		if !WaitTimeout(&wg, time.Minute) {
			t.Error("WaitTimeout = false after earlier timeouts, but the worker finished within the 1-minute timeout")
		}
		if d := time.Since(start); d != 10*time.Second {
			t.Errorf("the last WaitTimeout returned at %v, want 10s: when the worker finished", d)
		}
	})
}

// stuck reports whether some goroutine started by WaitTimeout is blocked
// on a channel send.
func stuck() bool {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		if strings.Contains(g, "[chan send") && strings.Contains(g, ".WaitTimeout.func") {
			return true
		}
	}
	return false
}
