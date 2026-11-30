package collect

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunJoinsErrorsInTaskOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Task i takes 5-i seconds, so they finish in reverse order.
		errs := []error{nil, errors.New("e1"), nil, errors.New("e3"), errors.New("e4")}
		var done atomic.Int32
		tasks := make([]func() error, len(errs))
		for i, e := range errs {
			tasks[i] = func() error {
				time.Sleep(time.Duration(5-i) * time.Second)
				done.Add(1)
				return e
			}
		}
		start := time.Now()
		err := Run(tasks)
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("Run took %v, want 5s: run the tasks at the same time and wait for the slowest", d)
		}
		if n := done.Load(); n != int32(len(tasks)) {
			t.Errorf("Run returned after %d of %d tasks finished: wait for all of them", n, len(tasks))
		}
		if err == nil {
			t.Fatal("Run returned nil, but three tasks failed")
		}
		for _, e := range errs {
			if e != nil && !errors.Is(err, e) {
				t.Errorf("the returned error doesn't wrap %q: join every task's error, not just one", e)
			}
		}
		if got, want := err.Error(), "e1\ne3\ne4"; got != want {
			t.Errorf("Run's error reads %q, want %q: join with errors.Join, in task order", got, want)
		}
		u, ok := err.(interface{ Unwrap() []error })
		if !ok {
			t.Fatalf("Run's error is a %T, want the result of errors.Join", err)
		}
		if got := u.Unwrap(); len(got) != 3 {
			t.Errorf("the joined error holds %d errors, want 3: leave out the tasks that returned nil", len(got))
		}
	})
}

func TestRunWaitsAfterAnEarlyFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var slowDone atomic.Bool
		boom := errors.New("boom")
		err := Run([]func() error{
			func() error { return boom },
			func() error { time.Sleep(time.Hour); slowDone.Store(true); return nil },
		})
		if !slowDone.Load() {
			t.Error("Run returned before the slow task finished: an early failure shouldn't stop it waiting for the rest")
		}
		if !errors.Is(err, boom) {
			t.Errorf("Run = %v, want the failing task's error", err)
		}
	})
}

func TestRunWithNoFailures(t *testing.T) {
	var calls atomic.Int32
	tasks := make([]func() error, 50)
	for i := range tasks {
		tasks[i] = func() error { calls.Add(1); return nil }
	}
	if err := Run(tasks); err != nil {
		t.Errorf("Run = %#v with no failing task, want nil", err)
	}
	if c := calls.Load(); c != 50 {
		t.Errorf("%d task calls for 50 tasks, want every task run exactly once", c)
	}
	if err := Run(nil); err != nil {
		t.Errorf("Run(nil) = %#v, want nil", err)
	}
}

func TestRunUsesNoMutexOrChannel(t *testing.T) {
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
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ChanType:
				t.Errorf("%s uses a channel: give each task its own error slot instead", e.Name())
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" && (n.Sel.Name == "Mutex" || n.Sel.Name == "RWMutex") {
					t.Errorf("%s uses sync.%s: give each task its own error slot, which needs no lock", e.Name(), n.Sel.Name)
				}
			}
			return true
		})
	}
}
