package tee

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func recv(t *testing.T, out <-chan int, name, what string) (int, bool) {
	t.Helper()
	select {
	case v, ok := <-out:
		return v, ok
	case <-time.After(time.Minute):
		t.Fatalf("nothing on Tee's %s output for a minute while waiting for %s", name, what)
		return 0, false
	}
}

func send(t *testing.T, in chan<- int, v int) {
	t.Helper()
	select {
	case in <- v:
	case <-time.After(time.Minute):
		t.Fatalf("Tee didn't take %d from in within a minute", v)
	}
}

func start(t *testing.T, done <-chan struct{}, in <-chan int) (<-chan int, <-chan int) {
	t.Helper()
	out1, out2 := Tee(done, in)
	if out1 == nil || out2 == nil {
		t.Fatalf("Tee returned %v and %v; want two non-nil channels", out1, out2)
	}
	if out1 == out2 {
		t.Fatal("Tee returned the same channel twice: make two")
	}
	if cap(out1) != 0 || cap(out2) != 0 {
		t.Fatalf("Tee's outputs have buffers of %d and %d: make them unbuffered", cap(out1), cap(out2))
	}
	return out1, out2
}

// expectClosed checks, once every goroutine has settled, that both
// outputs are closed and send nothing more.
func expectClosed(t *testing.T, out1, out2 <-chan int, when string) {
	t.Helper()
	synctest.Wait()
	for i, out := range []<-chan int{out1, out2} {
		select {
		case v, ok := <-out:
			if ok {
				t.Errorf("Tee's output %d sent %d %s, instead of being closed", i+1, v, when)
			}
		default:
			t.Errorf("Tee's output %d wasn't closed %s", i+1, when)
		}
	}
}

func TestBothGetEveryValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		defer close(done)
		in := make(chan int)
		out1, out2 := start(t, done, in)
		values := []int{3, 0, 1, 4, 1, 5}
		go func() {
			defer close(in)
			for _, v := range values {
				in <- v
			}
		}()
		for i, want := range values {
			// Alternate which output is read first.
			first, second := out1, out2
			fn, sn := "first", "second"
			if i%2 == 1 {
				first, second, fn, sn = out2, out1, "second", "first"
			}
			for _, c := range []struct {
				out  <-chan int
				name string
			}{{first, fn}, {second, sn}} {
				v, ok := recv(t, c.out, c.name, strconv.Itoa(want)+
					" (each value goes to both outputs, whichever consumer is ready first)")
				if !ok || v != want {
					t.Fatalf("Tee's %s output gave %d, %v; want %d, true", c.name, v, ok, want)
				}
			}
		}
		for _, c := range []struct {
			out  <-chan int
			name string
		}{{out2, "second"}, {out1, "first"}} {
			if v, ok := recv(t, c.out, c.name, "the close after in closed"); ok {
				t.Fatalf("Tee's %s output gave %d after in closed, want it closed", c.name, v)
			}
		}
	})
}

func TestWaitsForBothBeforeTheNextValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		defer close(done)
		in := make(chan int)
		defer close(in)
		out1, out2 := start(t, done, in)
		send(t, in, 1)
		if v, ok := recv(t, out2, "second", "1"); !ok || v != 1 {
			t.Fatalf("Tee's second output gave %d, %v; want 1, true", v, ok)
		}
		synctest.Wait()
		select {
		case in <- 2:
			t.Fatal("Tee took the next value from in before its first output had taken 1: send each value to both outputs before taking the next")
		default:
		}
		if v, ok := recv(t, out1, "first", "1"); !ok || v != 1 {
			t.Fatalf("Tee's first output gave %d, %v; want 1, true", v, ok)
		}
	})
}

func TestStopsWhileWaitingForAValue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		in := make(chan int) // never closed
		out1, out2 := start(t, done, in)
		synctest.Wait()
		close(done)
		expectClosed(t, out1, out2, "after done was closed while Tee waited on in (which is never closed)")
	})
}

func TestStopsWhileWaitingForAConsumer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		in := make(chan int) // never closed
		out1, out2 := start(t, done, in)
		send(t, in, 1)
		if v, ok := recv(t, out1, "first", "1"); !ok || v != 1 {
			t.Fatalf("Tee's first output gave %d, %v; want 1, true", v, ok)
		}
		synctest.Wait() // Tee waits for the second consumer, who never comes
		close(done)
		expectClosed(t, out1, out2, "after done was closed while Tee waited for a consumer")
	})
}

func TestOneGoroutine(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	gos := 0
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync" || p == "sync/atomic" {
				t.Errorf("%s imports %s: one goroutine with select needs nothing from sync", e.Name(), p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if _, ok := n.(*ast.GoStmt); ok {
				gos++
			}
			return true
		})
	}
	if gos != 1 {
		t.Errorf("%d go statements, want exactly 1: a single goroutine does all the sending", gos)
	}
}
