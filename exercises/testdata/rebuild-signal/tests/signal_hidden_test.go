package rebuild

import (
	"sync"
	"testing"
	"testing/synctest"
)

// waitInBackground starts a goroutine that calls Wait and returns a channel
// that is closed when Wait returns.
func waitInBackground(s *Signal) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		s.Wait()
		close(done)
	}()
	return done
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestRequestNeverBlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		for range 100 {
			s.Request()
		}
	})
}

func TestRequestBeforeWaitIsKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		s.Request()
		s.Wait() // the worker wasn't waiting yet, but the request must not be lost
	})
}

func TestRequestsCoalesce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		for range 3 {
			s.Request()
		}
		s.Wait()
		// The three requests were one rebuild: nothing is pending now.
		done := waitInBackground(s)
		synctest.Wait()
		if isClosed(done) {
			t.Fatal("a second Wait returned after three Requests and one Wait; the requests should collapse into one")
		}
		s.Request()
		<-done
	})
}

func TestRequestWakesBlockedWaiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		done := waitInBackground(s)
		synctest.Wait()
		if isClosed(done) {
			t.Fatal("Wait returned with no request pending")
		}
		s.Request()
		<-done
	})
}

func TestConcurrentRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(s.Request)
		}
		wg.Wait()
		s.Wait()
		done := waitInBackground(s)
		synctest.Wait()
		if isClosed(done) {
			t.Fatal("a second Wait returned after concurrent Requests and one Wait; the requests should collapse into one")
		}
		s.Request()
		<-done
	})
}
