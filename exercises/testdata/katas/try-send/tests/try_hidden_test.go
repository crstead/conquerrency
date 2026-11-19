package try

import (
	"testing"
	"testing/synctest"
	"time"
)

// trySend calls TrySend, failing the test if it blocks.
func trySend[T any](t *testing.T, ch chan<- T, v T, what string) bool {
	t.Helper()
	res := make(chan bool, 1)
	go func() { res <- TrySend(ch, v) }()
	select {
	case ok := <-res:
		return ok
	case <-time.After(time.Minute):
		t.Fatalf("TrySend blocked on %s: it must never block", what)
		return false
	}
}

type recvResult[T any] struct {
	v  T
	ok bool
}

// tryRecv calls TryRecv, failing the test if it blocks.
func tryRecv[T any](t *testing.T, ch <-chan T, what string) (T, bool) {
	t.Helper()
	res := make(chan recvResult[T], 1)
	go func() {
		v, ok := TryRecv(ch)
		res <- recvResult[T]{v, ok}
	}()
	select {
	case r := <-res:
		return r.v, r.ok
	case <-time.After(time.Minute):
		t.Fatalf("TryRecv blocked on %s: it must never block", what)
		var zero T
		return zero, false
	}
}

func TestBufferedChannel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int, 2)
		if !trySend(t, ch, 0, "an empty buffer") || !trySend(t, ch, 1, "a half-full buffer") {
			t.Fatal("TrySend returned false with room in the buffer, want true")
		}
		if trySend(t, ch, 2, "a full buffer") {
			t.Fatal("TrySend returned true on a full buffer, want false (drop the value)")
		}
		if len(ch) != 2 {
			t.Fatalf("after two sends that fit and one that didn't, the buffer holds %d values, want 2", len(ch))
		}
		for _, want := range []int{0, 1} {
			v, ok := tryRecv(t, ch, "a buffer with values in it")
			if !ok || v != want {
				t.Fatalf("TryRecv = %d, %v; want %d, true", v, ok, want)
			}
		}
		if v, ok := tryRecv(t, ch, "an empty buffer"); ok {
			t.Fatalf("TryRecv on an empty buffer = %d, true; want 0, false", v)
		}
	})
}

func TestUnbufferedChannelAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan string)
		if trySend(t, ch, "x", "an unbuffered channel with no receiver") {
			t.Error("TrySend on an unbuffered channel with no receiver waiting returned true, want false")
		}
		if v, ok := tryRecv(t, ch, "an unbuffered channel with no sender"); ok || v != "" {
			t.Errorf("TryRecv on an unbuffered channel with no sender waiting = %q, %v; want \"\", false", v, ok)
		}
	})
}

func TestUnbufferedChannelWithReceiverWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		got := make(chan int, 1)
		go func() { got <- <-ch }()
		synctest.Wait() // the receiver is now waiting
		if !trySend(t, ch, 7, "an unbuffered channel with a receiver waiting") {
			t.Error("TrySend on an unbuffered channel with a receiver waiting returned false, want true: the send can happen right now")
			ch <- 7 // release the receiver
		}
		if v := <-got; v != 7 {
			t.Errorf("the waiting receiver got %d, want 7", v)
		}
	})
}

func TestUnbufferedChannelWithSenderWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		go func() { ch <- 9 }()
		synctest.Wait() // the sender is now waiting
		v, ok := tryRecv(t, ch, "an unbuffered channel with a sender waiting")
		if !ok || v != 9 {
			t.Errorf("TryRecv on an unbuffered channel with a sender waiting = %d, %v; want 9, true", v, ok)
		}
		if !ok {
			<-ch // release the sender
		}
	})
}

func TestNilChannel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var ch chan int
		if trySend(t, ch, 1, "a nil channel") {
			t.Error("TrySend on a nil channel returned true, want false")
		}
		if _, ok := tryRecv(t, ch, "a nil channel"); ok {
			t.Error("TryRecv on a nil channel returned true, want false")
		}
	})
}
