package stopall

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestStopStopsEveryGoroutine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 5
		var calls [n]atomic.Int32
		var active atomic.Int32
		var abandoned atomic.Bool // set if stop hangs, to end the goroutines
		stop := Start(n, func(i int) {
			if abandoned.Load() {
				runtime.Goexit()
			}
			if i < 0 || i >= n {
				t.Errorf("work(%d) called; want indexes 0 to %d", i, n-1)
				runtime.Goexit()
			}
			active.Add(1)
			time.Sleep(time.Second)
			calls[i].Add(1)
			active.Add(-1)
		})
		// Each goroutine starts its 4th call at 3s; stop comes mid-call.
		time.Sleep(3500 * time.Millisecond)
		start := time.Now()
		stopped := make(chan struct{})
		go func() {
			stop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(time.Minute):
			t.Error("stop didn't return within a minute: closing done should reach every goroutine, and stop should wait for them")
			// End the goroutines from inside work so the test can finish.
			abandoned.Store(true)
			select {
			case <-stopped:
			case <-time.After(time.Minute):
			}
			t.FailNow()
		}
		if a := active.Load(); a != 0 {
			t.Errorf("stop returned while %d work calls were still running: wait for every goroutine to return", a)
		}
		if d := time.Since(start); d != 500*time.Millisecond {
			t.Errorf("stop took %v, want 500ms: the goroutines should stop as soon as their current call ends", d)
		}
		var before [n]int32
		for i := range n {
			before[i] = calls[i].Load()
			if before[i] != 4 {
				t.Errorf("work(%d) was called %d times by the time stop returned, want 4 (at 0s, 1s, 2s and 3s)", i, before[i])
			}
		}
		time.Sleep(10 * time.Second)
		for i := range n {
			if c := calls[i].Load(); c != before[i] {
				t.Errorf("work(%d) was called %d more times after stop returned", i, c-before[i])
			}
		}
	})
}

func TestStopWithNoGoroutines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stop := Start(0, func(i int) { t.Errorf("work(%d) called with n = 0", i) })
		if stop == nil {
			t.Fatal("Start returned a nil stop function")
		}
		stopped := make(chan struct{})
		go func() {
			stop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(time.Minute):
			t.Fatal("with n = 0, stop didn't return within a minute: closing done never blocks, even with no one watching")
		}
	})
}

func TestStopClosesDone(t *testing.T) {
	closes := 0
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync/atomic" || p == "context" {
				t.Errorf("imports %q: signal the stop by closing a done channel alone", p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SendStmt:
				t.Error("found a channel send: the spec allows no sends on done")
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "close" {
					closes++
				}
			}
			return true
		})
	}
	if closes == 0 {
		t.Error("no close: stop should close the done channel")
	}
}
