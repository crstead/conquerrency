package or

import (
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
)

func inputs(n int) ([]chan struct{}, []<-chan struct{}) {
	cs := make([]chan struct{}, n)
	ro := make([]<-chan struct{}, n)
	for i := range cs {
		cs[i] = make(chan struct{})
		ro[i] = cs[i]
	}
	return cs, ro
}

func isClosed(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}

// inBubble counts the goroutines in the caller's synctest bubble.
// runtime.NumGoroutine counts the whole process, and goroutines outside the
// bubble may start or end at any moment.
func inBubble() int {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	n := 0
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		header, _, _ := strings.Cut(g, "\n")
		if strings.Contains(header, "synctest bubble") {
			n++
		}
	}
	return n
}

// First, so that goroutines left behind are reported in plain words before
// a later test's bubble panics over them.
func TestGoroutinesEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		before := inBubble()
		cs, ro := inputs(20)
		out := Or(ro...)
		if out == nil {
			t.Fatal("Or with 20 inputs returned a nil channel")
		}
		close(cs[7])
		synctest.Wait()
		if !isClosed(out) {
			t.Fatal("closing one of 20 inputs didn't close Or's result")
		}
		if left := inBubble() - before; left > 0 {
			t.Errorf("one of 20 inputs closed, the rest never will, and %d goroutines Or started are still running: "+
				"once the result is closed, every one of them must end", left)
		}
	})
}

func TestOpenUntilAnInputCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cs, ro := inputs(3)
		out := Or(ro...)
		if out == nil {
			t.Fatal("Or with 3 inputs returned a nil channel")
		}
		synctest.Wait()
		if isClosed(out) {
			t.Fatal("Or's result was closed before any input was")
		}
		close(cs[2])
		synctest.Wait()
		if !isClosed(out) {
			t.Fatal("Or's result stayed open after one of its inputs was closed")
		}
	})
}

func TestAnyInputClosesIt(t *testing.T) {
	for n := 1; n <= 5; n++ {
		for i := range n {
			synctest.Test(t, func(t *testing.T) {
				cs, ro := inputs(n)
				out := Or(ro...)
				if out == nil {
					t.Fatalf("Or with %d inputs returned a nil channel", n)
				}
				close(cs[i])
				synctest.Wait()
				if !isClosed(out) {
					t.Fatalf("with %d inputs, closing input %d didn't close Or's result", n, i)
				}
			})
		}
	}
}

func TestSeveralCloseAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cs, ro := inputs(8)
		out := Or(ro...)
		if out == nil {
			t.Fatal("Or with 8 inputs returned a nil channel")
		}
		for _, c := range cs {
			close(c)
		}
		synctest.Wait()
		if !isClosed(out) {
			t.Fatal("closing all 8 inputs at once didn't close Or's result")
		}
	})
}

func TestNoInputs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		out := Or()
		synctest.Wait()
		if isClosed(out) {
			t.Error("Or() with no inputs returned a closed channel, want one that is never closed")
		}
	})
}
