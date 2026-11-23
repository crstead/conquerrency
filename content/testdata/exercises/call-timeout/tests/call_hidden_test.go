package timeout

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestCallReturnsResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		f := func() int {
			time.Sleep(time.Second)
			return 7
		}
		v, err := Call(f, 3*time.Second)
		if v != 7 || err != nil {
			t.Fatalf("Call = %d, %v, want 7, nil", v, err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("Call took %v, want 1s", elapsed)
		}
	})
}

func TestCallInstantResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if v, err := Call(func() int { return 3 }, time.Second); v != 3 || err != nil {
			t.Fatalf("Call = %d, %v, want 3, nil", v, err)
		}
	})
}

func TestCallGivesUpOnTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		finished := make(chan struct{})
		start := time.Now()
		f := func() int {
			defer close(finished)
			time.Sleep(time.Hour)
			return 1
		}
		if _, err := Call(f, time.Second); !errors.Is(err, ErrTimeout) {
			t.Fatalf("Call with f taking 1h and a 1s deadline returned err %v, want ErrTimeout", err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("Call gave up after %v, want 1s", elapsed)
		}
		<-finished
		synctest.Wait()
	})
}

func TestManyTimeoutsLeaveNothingRunning(t *testing.T) {
	// Once every f has finished, anything still blocked when the bubble
	// ends fails the test with "blocked goroutines remain".
	synctest.Test(t, func(t *testing.T) {
		finished := make(chan struct{}, 10)
		for i := range 10 {
			f := func() int {
				defer func() { finished <- struct{}{} }()
				time.Sleep(time.Duration(i+2) * time.Second)
				return i
			}
			if _, err := Call(f, time.Second); !errors.Is(err, ErrTimeout) {
				t.Fatalf("call %d (f takes %v, deadline 1s): err = %v, want ErrTimeout", i, time.Duration(i+2)*time.Second, err)
			}
		}
		for range 10 {
			<-finished
		}
		synctest.Wait()
	})
}
