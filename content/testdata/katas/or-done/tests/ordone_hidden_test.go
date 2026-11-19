package ordone

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func recv(t *testing.T, out <-chan int, what string) (int, bool) {
	t.Helper()
	select {
	case v, ok := <-out:
		return v, ok
	case <-time.After(time.Minute):
		t.Fatalf("nothing on OrDone's output while waiting for %s", what)
		return 0, false
	}
}

func send(t *testing.T, c chan<- int, v int) {
	t.Helper()
	select {
	case c <- v:
	case <-time.After(time.Minute):
		t.Fatalf("OrDone didn't take %d from c", v)
	}
}

func start(t *testing.T, done <-chan struct{}, c <-chan int) <-chan int {
	t.Helper()
	out := OrDone(done, c)
	if out == nil {
		t.Fatal("OrDone returned a nil channel")
	}
	if n := cap(out); n != 0 {
		t.Fatalf("OrDone's output has a buffer of %d: make it unbuffered", n)
	}
	return out
}

// expectClosed checks, once every goroutine has settled, that out is
// closed and sends nothing more.
func expectClosed(t *testing.T, out <-chan int, when, hint string) {
	t.Helper()
	synctest.Wait()
	select {
	case v, ok := <-out:
		if ok {
			t.Errorf("OrDone sent %d %s, instead of closing its output%s", v, when, hint)
		}
	default:
		t.Errorf("OrDone's output wasn't closed %s%s", when, hint)
	}
}

func TestForwardsUntilCClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		defer close(done)
		c := make(chan int)
		out := start(t, done, c)
		go func() {
			defer close(c)
			for _, v := range []int{5, 0, 7} {
				c <- v
			}
		}()
		var got []int
		for {
			v, ok := recv(t, out, "the values from c, then the close")
			if !ok {
				break
			}
			got = append(got, v)
		}
		if !slices.Equal(got, []int{5, 0, 7}) {
			t.Errorf("c sent 5, 0, 7 and closed; OrDone's output gave %v, want [5 0 7] then close", got)
		}
	})
}

func TestStopsWhileWaitingForAValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		c := make(chan int) // never closed
		out := start(t, done, c)
		send(t, c, 1)
		if v, ok := recv(t, out, "1"); !ok || v != 1 {
			t.Fatalf("OrDone forwarded %d, %v; want 1, true", v, ok)
		}
		synctest.Wait() // OrDone is waiting for c's next value
		close(done)
		expectClosed(t, out, "after done was closed while it waited on c (which is never closed)", ": watch done while receiving, too")
	})
}

func TestStopsWhileWaitingToSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		c := make(chan int) // never closed
		out := start(t, done, c)
		send(t, c, 1)
		synctest.Wait() // OrDone holds 1, and nobody reads its output
		close(done)
		expectClosed(t, out, "after done was closed while it waited for the consumer to take a value", ": select on done when sending, too")
	})
}

func TestDoneClosedFromTheStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		close(done)
		out := start(t, done, make(chan int))
		expectClosed(t, out, "when done was closed from the start", "")
	})
}
