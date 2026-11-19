package latch

import (
	"sync"
	"testing"
	"testing/synctest"
)

func TestOpenWithNoWaitersDoesNotBlock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New()
		l.Open()
		l.Wait() // already open: must return at once
	})
}

func TestWaitBlocksUntilOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New()
		released := make(chan struct{})
		go func() {
			l.Wait()
			close(released)
		}()
		synctest.Wait()
		select {
		case <-released:
			t.Fatal("Wait returned before Open")
		default:
		}
		l.Open()
		<-released
	})
}

func TestOpenReleasesManyWaiters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New()
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(l.Wait)
		}
		synctest.Wait() // every waiter is blocked in Wait
		l.Open()
		wg.Wait()
		wg.Go(l.Wait) // a late waiter is released too
		wg.Wait()
	})
}

func TestOpenTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New()
		l.Open()
		l.Open()
		l.Wait()
	})
}

func TestConcurrentOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New()
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(l.Wait)
			wg.Go(l.Open)
		}
		wg.Wait()
	})
}
