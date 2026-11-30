package cache

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// counter is a load function that counts its calls per key.
type counter struct {
	mu    sync.Mutex
	calls map[string]int
	delay time.Duration
}

func (c *counter) load(key string) string {
	c.mu.Lock()
	if c.calls == nil {
		c.calls = map[string]int{}
	}
	c.calls[key]++
	c.mu.Unlock()
	time.Sleep(c.delay)
	return "value of " + key
}

func (c *counter) n(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls[key]
}

func TestGetLoadsOnceThenCaches(t *testing.T) {
	var l counter
	c := New(l.load)
	for range 3 {
		if got := c.Get("a"); got != "value of a" {
			t.Fatalf("Get(\"a\") = %q, want %q", got, "value of a")
		}
	}
	if got := c.Get("b"); got != "value of b" {
		t.Fatalf("Get(\"b\") = %q, want %q", got, "value of b")
	}
	if n := l.n("a"); n != 1 {
		t.Errorf("3 Gets of \"a\" called load(\"a\") %d times, want once: later Gets should hit the cache", n)
	}
	if n := l.n("b"); n != 1 {
		t.Errorf("load(\"b\") was called %d times, want once", n)
	}
}

func TestConcurrentMissesLoadOnce(t *testing.T) {
	l := counter{delay: time.Millisecond}
	c := New(l.load)
	const rounds, n = 20, 20
	for r := range rounds {
		key := fmt.Sprint("k", r)
		var wg, start sync.WaitGroup
		start.Add(1)
		for range n {
			wg.Go(func() {
				start.Wait()
				if got := c.Get(key); got != "value of "+key {
					t.Errorf("Get(%q) = %q, want %q", key, got, "value of "+key)
				}
			})
		}
		start.Done()
		wg.Wait()
		if got := l.n(key); got != 1 {
			t.Fatalf("%d goroutines missing on the same key at once called load %d times, want once: look again after taking the write lock", n, got)
		}
	}
}

func TestConcurrentHitsAndMisses(t *testing.T) {
	var l counter
	c := New(l.load)
	keys := []string{"a", "b", "c", "d"}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				for _, k := range keys {
					if got := c.Get(k); got != "value of "+k {
						t.Errorf("Get(%q) = %q, want %q", k, got, "value of "+k)
						return
					}
				}
			}
		})
	}
	wg.Wait()
	for _, k := range keys {
		if n := l.n(k); n != 1 {
			t.Errorf("load(%q) was called %d times, want once", k, n)
		}
	}
}

func TestCacheUsesRWMutex(t *testing.T) {
	calls := map[string]bool{}
	inspect(t, func(name string, n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" && n.Sel.Name == "Map" {
				t.Errorf("%s uses sync.Map: guard a plain map with a sync.RWMutex", name)
			}
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok {
				calls[sel.Sel.Name] = true
			}
		case *ast.ChanType:
			t.Errorf("%s uses a channel: guard the map with a sync.RWMutex instead", name)
		}
	})
	if !calls["RLock"] || !calls["RUnlock"] {
		t.Error("found no call to RLock, or none to RUnlock: the spec asks for the read lock on cache hits")
	}
	if !calls["Lock"] {
		t.Error("found no call to Lock: the spec asks for the write lock to load and store a missing key")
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
