package safemap

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestGetAndSet(t *testing.T) {
	m := New()
	if v, ok := m.Get("a"); ok || v != 0 {
		t.Errorf("Get on an empty map = %d, %v; want 0, false", v, ok)
	}
	m.Set("a", 1)
	m.Set("b", 2)
	if v, ok := m.Get("a"); !ok || v != 1 {
		t.Errorf("after Set(\"a\", 1), Get(\"a\") = %d, %v; want 1, true", v, ok)
	}
	m.Set("a", 3)
	if v, ok := m.Get("a"); !ok || v != 3 {
		t.Errorf("after Set(\"a\", 3) on an existing key, Get(\"a\") = %d, %v; want 3, true", v, ok)
	}
	if v, ok := m.Get("b"); !ok || v != 2 {
		t.Errorf("Get(\"b\") = %d, %v; want 2, true", v, ok)
	}
	m.Set("zero", 0)
	if v, ok := m.Get("zero"); !ok || v != 0 {
		t.Errorf("after Set(\"zero\", 0), Get(\"zero\") = %d, %v; want 0, true: a stored 0 is still present", v, ok)
	}
}

func TestConcurrentGetAndSet(t *testing.T) {
	const writers, keys = 8, 100
	m := New()
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for k := range keys {
				key := fmt.Sprintf("w%d-k%d", w, k)
				m.Set(key, k)
				if v, ok := m.Get(key); !ok || v != k {
					t.Errorf("Get(%q) right after Set(%q, %d) = %d, %v; want %d, true", key, key, k, v, ok, k)
				}
				m.Get("shared")
				m.Set("shared", k)
			}
		})
	}
	wg.Wait()
	for w := range writers {
		for k := range keys {
			key := fmt.Sprintf("w%d-k%d", w, k)
			if v, ok := m.Get(key); !ok || v != k {
				t.Fatalf("after concurrent Sets, Get(%q) = %d, %v; want %d, true", key, v, ok, k)
			}
		}
	}
}

func TestMapUsesAMutex(t *testing.T) {
	var mutex, lock bool
	inspect(t, func(name string, n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" {
				switch n.Sel.Name {
				case "Mutex":
					mutex = true
				case "RWMutex", "Map":
					t.Errorf("%s uses sync.%s: guard a plain map with a sync.Mutex", name, n.Sel.Name)
				}
			}
			if n.Sel.Name == "Lock" {
				lock = true
			}
		case *ast.ChanType:
			t.Errorf("%s uses a channel: guard the map with a sync.Mutex instead", name)
		}
	})
	if !mutex || !lock {
		t.Error("found no sync.Mutex, or no call to Lock: the spec asks for a sync.Mutex that every method takes")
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
