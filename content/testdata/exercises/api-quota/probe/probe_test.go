package main

import (
	"testing"
	"testing/synctest"
)

// After Stop, both cases of Allow's select are ready whenever the buffer
// has room, and select picks at random: a request can land in the buffer
// after serve has returned. A late caller then waits on its reply forever.
func TestLateCallerStrandedAfterStop(t *testing.T) {
	stranded := 0
	for range 50 {
		synctest.Test(t, func(t *testing.T) {
			q := NewQuota(10)
			q.Stop()
			returned := make(chan struct{})
			go func() {
				defer close(returned)
				q.Allow("late")
			}()
			synctest.Wait()
			select {
			case <-returned:
			default:
				stranded++
				// Release it so this bubble can end: nothing else ever
				// will.
				(<-q.reqs).reply <- false
				<-returned
			}
		})
	}
	if stranded == 0 {
		t.Error("in 50 tries, no call after Stop was ever stranded")
	}
	t.Logf("%d of 50 calls after Stop were stranded", stranded)
}

// With an unbuffered request channel, a send can complete only while serve
// is receiving, so every request that is sent is answered, and run ends.
func TestUnbufferedRequestsWork(t *testing.T) {
	for range 20 {
		synctest.Test(t, func(t *testing.T) {
			q := &Quota{limit: 10, reqs: make(chan request), quit: make(chan struct{}), done: make(chan struct{})}
			go q.serve()
			for range 30 {
				q.Allow("admin")
			}
			q.Stop()
			for range 5 {
				if _, err := q.Allow("late"); err != ErrStopped {
					t.Fatalf("Allow after Stop = %v, want ErrStopped", err)
				}
			}
		})
	}
}

// In run, a client whose request was left in the buffer when serve
// returned waits on its reply forever, and main waits for it in wg.Wait:
// synctest reports "deadlock: all goroutines in bubble are blocked".
func TestRunDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
	})
}
