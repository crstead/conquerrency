package runall

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunAllCallsEveryIndexOnce(t *testing.T) {
	const n = 100
	var mu sync.Mutex
	calls := map[int]int{}
	RunAll(n, func(i int) {
		mu.Lock()
		calls[i]++
		mu.Unlock()
	})
	for i := range n {
		if calls[i] != 1 {
			t.Errorf("work(%d) was called %d times, want once", i, calls[i])
		}
	}
	if len(calls) != n {
		t.Errorf("work was called with %d different indexes, want %d", len(calls), n)
	}
}

func TestRunAllRunsTheCallsAtTheSameTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		RunAll(10, func(int) { time.Sleep(time.Second) })
		if d := time.Since(start); d != time.Second {
			t.Errorf("10 calls of 1s each took %v, want 1s: they should all run at once", d)
		}
	})
}

func TestRunAllWaitsForEveryCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 5
		var finished atomic.Int32
		start := time.Now()
		RunAll(n, func(i int) {
			time.Sleep(time.Duration(i+1) * time.Second)
			finished.Add(1)
		})
		if got := finished.Load(); got != n {
			t.Errorf("RunAll returned after %d of %d calls finished", got, n)
		}
		if d := time.Since(start); d != n*time.Second {
			t.Errorf("RunAll returned after %v, want %v (when the slowest call finished)", d, n*time.Second)
		}
	})
}

func TestRunAllWithNoWork(t *testing.T) {
	RunAll(0, func(i int) { t.Errorf("work(%d) called with n = 0", i) })
}

func TestRunAllUsesGoAddDoneWait(t *testing.T) {
	src := sourceUse(t)
	if !src.goStmt {
		t.Error("found no go statement: start each goroutine with one")
	}
	for _, m := range []string{"Add", "Done", "Wait"} {
		if !src.calls[m] {
			t.Errorf("found no call to %s: the spec asks for a sync.WaitGroup's Add, Done and Wait", m)
		}
	}
	if src.calls["Go"] {
		t.Error("found a call to WaitGroup.Go: this Drill uses go with Add and Done instead")
	}
}

// use is what the package's own (non-test) code contains.
type use struct {
	goStmt bool
	calls  map[string]bool // names of methods called, like "Wait"
}

func sourceUse(t *testing.T) use {
	t.Helper()
	u := use{calls: map[string]bool{}}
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
			case *ast.GoStmt:
				u.goStmt = true
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
					u.calls[sel.Sel.Name] = true
				}
			}
			return true
		})
	}
	return u
}
