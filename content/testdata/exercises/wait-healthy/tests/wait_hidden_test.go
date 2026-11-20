package deploy

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// poll runs WaitReady with a service that reports healthy on call number
// upOn. An upOn of 0 means a service that's down: it comes up only on call
// 1000, far later than any timeout here, so that a WaitReady that never
// gives up still returns and the test can report it. poll returns the
// error, how many calls were made and the fake time WaitReady took.
func poll(t *testing.T, upOn int, interval, timeout time.Duration) (err error, calls int, took time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		if upOn == 0 {
			upOn = 1000
		}
		start := time.Now()
		err = WaitReady(func() bool {
			calls++
			return calls == upOn
		}, interval, timeout)
		took = time.Since(start)
		n := calls
		time.Sleep(time.Minute)
		if calls != n {
			t.Errorf("%d more health checks after WaitReady returned", calls-n)
		}
	})
	return err, calls, took
}

func TestGivesUpAtTimeout(t *testing.T) {
	err, calls, took := poll(t, 0, time.Second, 4500*time.Millisecond)
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("service never healthy: WaitReady = %v after %v and %d checks, want ErrNotReady after 4.5s", err, took, calls)
	}
	if took != 4500*time.Millisecond {
		t.Errorf("gave up after %v, want 4.5s", took)
	}
	if calls != 5 {
		t.Errorf("%d health checks, want 5 (at 0s, 1s, 2s, 3s and 4s)", calls)
	}
}

func TestTimeoutShorterThanInterval(t *testing.T) {
	err, calls, took := poll(t, 0, 10*time.Second, 3*time.Second)
	if !errors.Is(err, ErrNotReady) || took != 3*time.Second || calls != 1 {
		t.Errorf("interval 10s, timeout 3s: got %v after %v and %d checks, want ErrNotReady after 3s and 1 check", err, took, calls)
	}
}

func TestHealthyAtOnce(t *testing.T) {
	err, calls, took := poll(t, 1, time.Second, 5*time.Second)
	if err != nil || took != 0 || calls != 1 {
		t.Errorf("healthy at once: got %v after %v and %d checks, want nil at once after 1 check", err, took, calls)
	}
}

func TestHealthyJustInTime(t *testing.T) {
	err, calls, took := poll(t, 5, time.Second, 4500*time.Millisecond)
	if err != nil || took != 4*time.Second || calls != 5 {
		t.Errorf("healthy on the check at 4s, timeout 4.5s: got %v after %v and %d checks, want nil after 4s", err, took, calls)
	}
}

func TestSlowToComeUp(t *testing.T) {
	err, calls, took := poll(t, 30, time.Second, time.Minute)
	if err != nil || took != 29*time.Second || calls != 30 {
		t.Errorf("healthy on check 30, timeout 1m: got %v after %v and %d checks, want nil after 29s", err, took, calls)
	}
}
