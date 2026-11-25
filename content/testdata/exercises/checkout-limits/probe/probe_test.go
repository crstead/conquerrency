package main

import (
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// One caller runs load and panics; the callers waiting in Do return
// without running it, and every later call sees the half-built map.
func TestOnePanicThenPartialRules(t *testing.T) {
	before := fetches.Load()
	r := &Rules{}
	var failed, allowed atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := handle(func() {
				if r.Allow("DE", 9000) {
					allowed.Add(1)
				}
			}); err != nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	if failed.Load() != 1 || allowed.Load() != 19 {
		t.Errorf("%d failed, %d allowed; want 1 failed, 19 allowed", failed.Load(), allowed.Load())
	}
	if n := fetches.Load() - before; n != 1 {
		t.Errorf("rule file fetched %d times, want 1", n)
	}
	if len(r.limits) != 2 || r.limits["GB"] != 5000 || r.limits["FR"] != 4000 {
		t.Errorf("limits after the panic = %v, want only GB and FR", r.limits)
	}
}

// Callers that are waiting in Do while load runs also get past it once it
// panics; none of them runs load.
func TestWaitersDontRetry(t *testing.T) {
	var runs atomic.Int32
	var once sync.Once
	started := make(chan struct{})
	release := make(chan struct{})
	f := func() {
		runs.Add(1)
		close(started)
		<-release
		panic("bad rule file")
	}
	var panics atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if handle(func() { once.Do(f) }) != nil {
				panics.Add(1)
			}
		})
	}
	<-started
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if runs.Load() != 1 || panics.Load() != 1 {
		t.Errorf("f ran %d times and %d callers panicked, want 1 and 1", runs.Load(), panics.Load())
	}
}

func parse(raw string) map[string]int {
	limits := map[string]int{}
	for line := range strings.Lines(raw) {
		f := strings.Fields(line)
		limit, _ := strconv.Atoi(f[1])
		limits[f[0]] = limit
	}
	return limits
}

// With sync.OnceValue the panic is kept and every call panics with it, and
// no half-built map is ever handed out; the file is still fetched once.
func TestOnceValueRepanics(t *testing.T) {
	before := fetches.Load()
	limits := sync.OnceValue(func() map[string]int { return parse(fetchRuleFile()) })
	var mu sync.Mutex
	var msgs []string
	call := func() {
		err := handle(func() { limits() })
		if err == nil {
			t.Error("a call of the OnceValue didn't panic")
			return
		}
		mu.Lock()
		msgs = append(msgs, err.Error())
		mu.Unlock()
	}
	var wg sync.WaitGroup
	for range 3 { // the first checkouts, at once
		wg.Go(call)
	}
	wg.Wait()
	for range 4 {
		call()
	}
	if len(msgs) != 7 {
		t.Fatalf("%d of 7 calls panicked, want all 7", len(msgs))
	}
	for _, m := range msgs[1:] {
		if m != msgs[0] {
			t.Errorf("panics differ: %q and %q", msgs[0], m)
		}
	}
	if !strings.Contains(msgs[0], "index out of range") {
		t.Errorf("panic = %q, want index out of range", msgs[0])
	}
	if n := fetches.Load() - before; n != 1 {
		t.Errorf("rule file fetched %d times, want 1", n)
	}
}
