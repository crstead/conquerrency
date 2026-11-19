package recv

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRecvValueInTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan string)
		go func() {
			time.Sleep(time.Second)
			ch <- "hello"
		}()
		start := time.Now()
		v, err := Recv(ch, 3*time.Second)
		if v != "hello" || err != nil {
			t.Errorf("Recv = %q, %v; want \"hello\", nil (the value arrived after 1s, within the 3s timeout)", v, err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("Recv returned after %v, want 1s: return as soon as the value arrives", d)
		}
	})
}

func TestRecvValueAlreadyWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int, 1)
		ch <- 0
		start := time.Now()
		v, err := Recv(ch, time.Hour)
		if v != 0 || err != nil {
			t.Errorf("Recv = %d, %v; want 0, nil (a 0 was already waiting)", v, err)
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("Recv returned after %v, want at once: a value was already waiting", d)
		}
	})
}

func TestRecvTimesOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		go func() {
			time.Sleep(5 * time.Second)
			ch <- 42
		}()
		start := time.Now()
		v, err := Recv(ch, 2*time.Second)
		if !errors.Is(err, ErrTimeout) {
			t.Errorf("Recv returned error %v, want ErrTimeout (nothing arrived within 2s)", err)
		}
		if v != 0 {
			t.Errorf("Recv returned %d on timeout, want the zero value", v)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("Recv timed out after %v, want exactly the 2s timeout", d)
		}
		select {
		case v := <-ch:
			if v != 42 {
				t.Errorf("the value sent after the timeout was %d, want 42", v)
			}
		case <-time.After(time.Minute):
			t.Error("the value sent after Recv timed out never reached the next receiver: a timed-out Recv must leave ch alone")
		}
	})
}

func TestRecvTimesOutRepeatedly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		start := time.Now()
		for i := range 3 {
			if _, err := Recv(ch, time.Second); !errors.Is(err, ErrTimeout) {
				t.Fatalf("Recv call %d on a silent channel returned error %v, want ErrTimeout", i+1, err)
			}
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("three 1s timeouts took %v, want 3s", d)
		}
	})
}
