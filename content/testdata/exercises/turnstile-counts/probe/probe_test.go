package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// TakeCount's plain read and write of entries race with Scan's atomic
// adds: the race detector reports a race between an atomic and a plain
// access.
func TestRunRaces(t *testing.T) {
	t.Logf("visitors counted: %d of 400000", run())
}

// Making the read and the reset atomic separately still leaves a gap: a
// scan between the Load and the Store is wiped out.
func TestLoadThenStoreLosesAScan(t *testing.T) {
	g := &Gate{}
	g.Scan()
	n := atomic.LoadInt64(&g.entries) // the reporter reads 1
	g.Scan()                          // a turnstile scans in the gap
	atomic.StoreInt64(&g.entries, 0)  // the reporter resets
	if total := n + atomic.LoadInt64(&g.entries); total != 1 {
		t.Fatalf("counted %d of 2 scans, want 1 (the second is lost)", total)
	}
}

// Swap reads and resets in one step: every scan is counted exactly once,
// with no race.
func TestSwapCountsEveryScan(t *testing.T) {
	var entries atomic.Int64
	var reported int64
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
				reported += entries.Swap(0)
			}
		}
	}()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50_000 {
				entries.Add(1)
			}
		})
	}
	wg.Wait()
	close(stop)
	<-done
	reported += entries.Swap(0)
	if reported != 400_000 {
		t.Errorf("counted %d of 400000", reported)
	}
}
