package main

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// With every entry balanced, the export finishes, in order.
func TestBalancedEntriesExport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		balanced := slices.Delete(slices.Clone(entries), 2, 3)
		postAll(NewSequencer(), balanced, &b, &b)
		want := "JE-0411 posted: 2 lines, 1500.00\nJE-0412 posted: 3 lines, 360.00\n" +
			"JE-0414 posted: 2 lines, 980.00\nJE-0415 posted: 4 lines, 240.00\n"
		if b.String() != want {
			t.Errorf("got %q, want %q", b.String(), want)
		}
	})
}

// signalTurn is InTurn with Signal in place of Broadcast.
func signalTurn(s *Sequencer, i int, post func()) {
	s.mu.Lock()
	for s.next != i {
		s.cond.Wait()
	}
	post()
	s.next++
	s.mu.Unlock()
	s.cond.Signal()
}

// signalCanStrandTheNextTurn shows that with Signal, a turn can be left
// waiting for ever even when every worker takes its turn: turns 2 and 1
// are waiting, in that order, when turn 0 finishes, and Signal wakes turn
// 2 (Go's Cond wakes waiters in the order they started waiting), which
// waits again. Turn 1 is never woken. The test then wakes everyone itself,
// so that it can go on.
func signalCanStrandTheNextTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSequencer()
		var mu sync.Mutex
		var posted []int
		post := func(i int) func() {
			return func() {
				mu.Lock()
				posted = append(posted, i)
				mu.Unlock()
			}
		}
		var wg sync.WaitGroup
		wg.Go(func() { signalTurn(s, 2, post(2)) })
		synctest.Wait()
		wg.Go(func() { signalTurn(s, 1, post(1)) })
		synctest.Wait()
		signalTurn(s, 0, post(0))
		synctest.Wait()
		mu.Lock()
		stranded := slices.Equal(posted, []int{0})
		mu.Unlock()
		if !stranded {
			t.Fatalf("with Signal, turns posted %v; expected only turn 0, with turn 1 stranded", posted)
		}
		s.mu.Lock()
		s.cond.Broadcast()
		s.mu.Unlock()
		wg.Wait()
	})
}

// JE-0413 doesn't balance, so its worker returns without taking turn 2.
// JE-0411 and JE-0412 are posted, and the workers for JE-0414 and JE-0415
// wait in InTurn for a turn that never comes, while run waits in postAll
// for them. The test checks what was printed, then waits for run to
// finish: every goroutine in the bubble is blocked for good, so synctest
// reports a deadlock. (Before that, it checks the claim about Signal.)
func TestRejectedEntryStallsTheExport(t *testing.T) {
	signalCanStrandTheNextTurn(t)
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		done := make(chan struct{})
		go func() {
			defer close(done)
			run(&b)
		}()
		time.Sleep(time.Hour)
		want := "JE-0413 rejected: debits 1200.00, credits 1120.00\n" +
			"JE-0411 posted: 2 lines, 1500.00\nJE-0412 posted: 3 lines, 360.00\n"
		if b.String() != want {
			t.Fatalf("printed %q, want %q", b.String(), want)
		}
		<-done
	})
}
