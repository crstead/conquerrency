package future

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// start calls Start, failing the test if Start doesn't return at once.
func start[T any](t *testing.T, f func() (T, error)) <-chan Result[T] {
	t.Helper()
	begin := time.Now()
	ch := Start(f)
	if d := time.Since(begin); d != 0 {
		t.Fatalf("Start took %v to return: run f in a goroutine and return the channel at once", d)
	}
	if ch == nil {
		t.Fatal("Start returned a nil channel")
	}
	return ch
}

// recv receives from ch, failing the test if nothing arrives for a minute.
func recv[T any](t *testing.T, ch <-chan Result[T]) Result[T] {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(time.Minute):
		t.Fatal("no Result arrived on Start's channel within a minute, though f had returned")
		return Result[T]{}
	}
}

func TestResultArrivesWhenFReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		begin := time.Now()
		ch := start(t, func() (string, error) {
			time.Sleep(2 * time.Second)
			return "done", nil
		})
		r := recv(t, ch)
		if r.Val != "done" || r.Err != nil {
			t.Errorf("Result = %+v, want {Val: done, Err: nil}", r)
		}
		if d := time.Since(begin); d != 2*time.Second {
			t.Errorf("the Result arrived after %v, want 2s (when f returned)", d)
		}
	})
}

func TestErrorIsDelivered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		boom := errors.New("boom")
		r := recv(t, start(t, func() (int, error) { return 7, boom }))
		if r.Val != 7 || r.Err != boom {
			t.Errorf("Result = %+v, want f's own value and error: {Val: 7, Err: boom}", r)
		}
	})
}

func TestFuturesRunAtTheSameTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		begin := time.Now()
		var chs []<-chan Result[int]
		for i := range 3 {
			chs = append(chs, start(t, func() (int, error) {
				time.Sleep(time.Second)
				return i, nil
			}))
		}
		for i, ch := range chs {
			if r := recv(t, ch); r.Val != i {
				t.Errorf("future %d delivered %d, want %d", i, r.Val, i)
			}
		}
		if d := time.Since(begin); d != time.Second {
			t.Errorf("three 1s futures took %v in all, want 1s: they should run at the same time", d)
		}
	})
}

func TestChannelHasABufferOfOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := start(t, func() (int, error) { return 0, nil })
		if c := cap(ch); c != 1 {
			t.Errorf("the channel has a buffer of %d, want 1: room for the one Result, so the send never blocks", c)
		}
		recv(t, ch)
	})
}

func TestAbandonedFutureDoesNotLeak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := start(t, func() (int, error) {
			time.Sleep(time.Second)
			return 42, nil
		})
		// Nobody receives; once f has returned, the goroutine must exit.
		time.Sleep(time.Minute)
		synctest.Wait()
		if stuckSending() {
			t.Error("nobody received the Result, and the goroutine running f is stuck for ever sending it: " +
				"give the channel a buffer of 1")
			<-ch // let it exit so the test can end
		}
	})
}

// stuckSending reports whether some goroutine started by Start is blocked
// on a channel send.
func stuckSending() bool {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		if strings.Contains(g, "[chan send") && strings.Contains(g, ".Start[") {
			return true
		}
	}
	return false
}
