package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// However long the overlapping traffic goes on, the update gets in only
// after the last request: every request routes with the old table.
func TestUpdateWaitsForAQuietMoment(t *testing.T) {
	var b strings.Builder
	run(&b, 300)
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != 303 {
		t.Fatalf("got %d lines, want 303", len(lines))
	}
	for i, l := range lines[2:301] {
		if want := fmt.Sprintf("request %d: fra-1 via v1", i+2); l != want {
			t.Fatalf("line %d is %q, want %q", i+3, l, want)
		}
	}
	if lines[301] != "table updated to v2" || lines[302] != "after the update: ams-2 via v2" {
		t.Fatalf("last lines are %q", lines[301:])
	}
}

// A reader that waits while a writer is waiting, not only while one is
// writing: the fix proposed in the explanation.
type fairLock struct{ RWLock }

func (l *fairLock) RLock() {
	l.mu.Lock()
	for l.writing || l.writersWaiting > 0 {
		l.cond.Wait()
	}
	l.readers++
	l.mu.Unlock()
}

// With the fix, a request that arrives while the update waits waits too.
// The update goes in once the requests already in flight are done, and
// the new request then routes with the new table.
func TestFixLetsTheUpdateIn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &fairLock{RWLock{}}
		l.cond = sync.NewCond(&l.mu)
		version := 1
		l.RLock() // request 1, in flight

		var updated atomic.Bool
		var wg sync.WaitGroup
		wg.Go(func() {
			l.Lock()
			version = 2
			updated.Store(true)
			l.Unlock()
		})
		synctest.Wait()

		var saw atomic.Int32
		wg.Go(func() { // request 2
			l.RLock()
			saw.Store(int32(version))
			l.RUnlock()
		})
		synctest.Wait()
		if saw.Load() != 0 || updated.Load() {
			t.Fatalf("with request 1 in flight and the update waiting: request 2 saw v%d, update done %v; want request 2 waiting, no update yet", saw.Load(), updated.Load())
		}
		l.RUnlock() // request 1 finishes
		wg.Wait()
		if !updated.Load() || saw.Load() != 2 {
			t.Fatalf("after request 1 finished: update done %v, request 2 saw v%d; want the update, then request 2 on v2", updated.Load(), saw.Load())
		}
	})
}

// With the fix, steady writes starve the readers instead: while a write
// is always waiting, no new reader gets in.
func TestFixCanStarveReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &fairLock{RWLock{}}
		l.cond = sync.NewCond(&l.mu)
		stop := time.Now().Add(100 * time.Millisecond)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				for time.Now().Before(stop) {
					l.Lock()
					time.Sleep(time.Millisecond)
					l.Unlock()
				}
			})
		}
		time.Sleep(time.Microsecond)
		start := time.Now()
		l.RLock()
		waited := time.Since(start)
		l.RUnlock()
		wg.Wait()
		if waited < 90*time.Millisecond {
			t.Fatalf("a reader got in after %v while two writers took turns", waited)
		}
	})
}

// sync.RWMutex: once Lock is waiting, new read locks are held back, so the
// writer waits only for the readers already in.
func TestRWMutexHoldsBackNewReaders(t *testing.T) {
	var mu sync.RWMutex
	mu.RLock() // request 1, in flight
	var updated atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		mu.Lock()
		updated.Store(true)
		mu.Unlock()
	})
	deadline := time.Now().Add(5 * time.Second)
	for mu.TryRLock() {
		mu.RUnlock()
		if time.Now().After(deadline) {
			t.Fatal("read locks still granted 5s after Lock was called")
		}
		time.Sleep(10 * time.Microsecond)
	}
	if updated.Load() {
		t.Fatal("the writer got in with a reader still holding the lock")
	}
	got := make(chan bool)
	go func() { // request 2 arrives while the writer waits
		mu.RLock()
		got <- updated.Load()
		mu.RUnlock()
	}()
	mu.RUnlock() // request 1 finishes
	if !<-got {
		t.Fatal("a reader that arrived while the writer waited got in before it")
	}
	wg.Wait()
}
