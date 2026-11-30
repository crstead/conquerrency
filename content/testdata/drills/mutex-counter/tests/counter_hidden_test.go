package counter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestCounterZeroValue(t *testing.T) {
	var c Counter
	if v := c.Value(); v != 0 {
		t.Errorf("a new Counter's Value = %d, want 0", v)
	}
	c.Inc()
	c.Inc()
	if v := c.Value(); v != 2 {
		t.Errorf("after two Incs, Value = %d, want 2", v)
	}
}

func TestCounterConcurrentInc(t *testing.T) {
	const goroutines, each = 50, 200
	var c Counter
	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range each {
				c.Inc()
			}
		})
	}
	wg.Wait()
	if v := c.Value(); v != goroutines*each {
		t.Errorf("after %d goroutines each called Inc %d times, Value = %d, want %d: increments were lost", goroutines, each, v, goroutines*each)
	}
}

func TestCounterValueWhileIncrementing(t *testing.T) {
	const n = 1000
	var c Counter
	var wg sync.WaitGroup
	wg.Go(func() {
		for range n {
			c.Inc()
		}
	})
	wg.Go(func() {
		last := 0
		for range n {
			v := c.Value()
			if v < last || v > n {
				t.Errorf("Value went from %d to %d while another goroutine only incremented it", last, v)
				return
			}
			last = v
		}
	})
	wg.Wait()
	if v := c.Value(); v != n {
		t.Errorf("Value = %d, want %d", v, n)
	}
}

func TestCounterUsesMutex(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	mutex := false
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync/atomic" {
				t.Error(`imports "sync/atomic": guard the count with a sync.Mutex instead`)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ChanType:
				t.Error("uses a channel: guard the count with a sync.Mutex instead")
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" {
					switch n.Sel.Name {
					case "Mutex":
						mutex = true
					case "RWMutex":
						t.Error("uses sync.RWMutex: this Drill is the plain sync.Mutex")
					}
				}
			}
			return true
		})
	}
	if !mutex {
		t.Error("no sync.Mutex: guard the count with a sync.Mutex field")
	}
}
