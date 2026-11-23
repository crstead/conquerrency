package guard

import (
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

func TestTryRunRunsWhenIdle(t *testing.T) {
	var g Guard
	for i := range 3 {
		ran := false
		if ok := g.TryRun(func() { ran = true }); !ok || !ran {
			t.Fatalf("TryRun number %d on an idle Guard returned %v and ran f: %v; want true and f called", i+1, ok, ran)
		}
	}
}

func TestTryRunRefusesWhileRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Guard
		go g.TryRun(func() { time.Sleep(time.Second) })
		synctest.Wait()

		start := time.Now()
		called := false
		if ok := g.TryRun(func() { called = true }); ok || called {
			t.Errorf("TryRun while another is running returned %v and called f: %v; want false, f not called", ok, called)
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("a refused TryRun took %v: it should return at once, not wait its turn", d)
		}

		time.Sleep(time.Second)
		synctest.Wait()
		if ok := g.TryRun(func() {}); !ok {
			t.Error("TryRun after the running call finished returned false: clear the flag when f returns")
		}
	})
}

func TestOnlyOneOfManyRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Guard
		const n = 20
		release := make(chan struct{})
		var ran, refused atomic.Int32
		start := make(chan struct{})
		for range n {
			go func() {
				<-start
				if !g.TryRun(func() { ran.Add(1); <-release }) {
					refused.Add(1)
				}
			}()
		}
		close(start)
		synctest.Wait()
		if r, f := ran.Load(), refused.Load(); r != 1 || f != n-1 {
			t.Errorf("%d simultaneous TryRuns: %d ran and %d were refused; want 1 and %d", n, r, f, n-1)
		}
		close(release)
	})
}

func TestPanicClearsTheFlag(t *testing.T) {
	var g Guard
	func() {
		defer func() { recover() }()
		g.TryRun(func() { panic("boom") })
	}()
	if ok := g.TryRun(func() {}); !ok {
		t.Error("after f panicked, the next TryRun returned false, want true")
	}
}

func TestGuardUsesCompareAndSwap(t *testing.T) {
	var cas, atomicBool bool
	inspect(t, func(name string, n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok {
				if id.Name == "atomic" && n.Sel.Name == "Bool" {
					atomicBool = true
				}
				if id.Name == "sync" && (n.Sel.Name == "Mutex" || n.Sel.Name == "RWMutex") {
					t.Errorf("%s uses sync.%s: claim an atomic.Bool flag with CompareAndSwap instead", name, n.Sel.Name)
				}
			}
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "CompareAndSwap" {
				cas = true
			}
		case *ast.ChanType:
			t.Errorf("%s uses a channel: claim an atomic.Bool flag with CompareAndSwap instead", name)
		}
	})
	if !atomicBool || !cas {
		t.Error("found no atomic.Bool, or no call to CompareAndSwap: the spec asks for both")
	}
}

// inspect walks the package's own (non-test) source files.
func inspect(t *testing.T, visit func(file string, n ast.Node)) {
	t.Helper()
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
			if n != nil {
				visit(e.Name(), n)
			}
			return true
		})
	}
}
