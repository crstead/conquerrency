package counter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestZeroValueCounts(t *testing.T) {
	var c Counter
	if v := c.Value(); v != 0 {
		t.Fatalf("a new Counter's Value() = %d, want 0", v)
	}
	c.Inc()
	c.Inc()
	if v := c.Value(); v != 2 {
		t.Fatalf("after 2 Incs, Value() = %d, want 2", v)
	}
	c.Add(10)
	c.Add(-5)
	if v := c.Value(); v != 7 {
		t.Fatalf("after Inc, Inc, Add(10), Add(-5), Value() = %d, want 7", v)
	}
}

func TestConcurrentUpdatesAreNotLost(t *testing.T) {
	const goroutines, each = 16, 1000
	var c Counter
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			for range each {
				if g%2 == 0 {
					c.Inc()
				} else {
					c.Add(3)
				}
				c.Value()
			}
		})
	}
	wg.Wait()
	want := int64(goroutines/2*each*1 + goroutines/2*each*3)
	if v := c.Value(); v != want {
		t.Errorf("after concurrent updates, Value() = %d, want %d: some updates were lost", v, want)
	}
}

func TestCounterUsesAtomicInt64(t *testing.T) {
	var typed bool
	inspect(t, func(name string, n ast.Node) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return
		}
		switch {
		case id.Name == "atomic" && sel.Sel.Name == "Int64":
			typed = true
		case id.Name == "atomic" && strings.HasSuffix(sel.Sel.Name, "Int64"):
			t.Errorf("%s calls atomic.%s: use the methods of an atomic.Int64 field instead", name, sel.Sel.Name)
		case id.Name == "sync" && (sel.Sel.Name == "Mutex" || sel.Sel.Name == "RWMutex"):
			t.Errorf("%s uses sync.%s: a single counter needs only an atomic.Int64", name, sel.Sel.Name)
		}
	})
	if !typed {
		t.Error("found no atomic.Int64: the spec asks for the count in an atomic.Int64 field")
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
