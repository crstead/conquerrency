package hotconfig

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
)

func load(t *testing.T, h *Holder) *Config {
	t.Helper()
	c := h.Load()
	if c == nil {
		t.Fatal("Load returned nil: New should store a pointer to the config")
	}
	return c
}

func TestLoadAndStore(t *testing.T) {
	h := New(Config{Name: "a", Limit: 1})
	old := load(t, h)
	if *old != (Config{Name: "a", Limit: 1}) {
		t.Fatalf("Load = %+v, want the config given to New", *old)
	}
	if load(t, h) != old {
		t.Error("two Loads with no change in between returned different pointers, want the same one")
	}
	h.Store(Config{Name: "b", Limit: 2})
	if c := load(t, h); *c != (Config{Name: "b", Limit: 2}) {
		t.Errorf("after Store, Load = %+v, want the stored config", *c)
	}
	if *old != (Config{Name: "a", Limit: 1}) {
		t.Errorf("Store changed the config an earlier Load returned (now %+v): store a pointer to a new Config instead", *old)
	}
}

func TestUpdateAppliesToACopy(t *testing.T) {
	h := New(Config{Name: "a", Limit: 1})
	old := load(t, h)
	h.Update(func(c Config) Config { c.Limit *= 10; return c })
	if c := load(t, h); *c != (Config{Name: "a", Limit: 10}) {
		t.Errorf("after Update, Load = %+v, want {Name:a Limit:10}", *c)
	}
	if *old != (Config{Name: "a", Limit: 1}) {
		t.Errorf("Update changed the config an earlier Load returned (now %+v): swap in a pointer to a new Config", *old)
	}
}

func TestUpdateRetriesWhenSomeoneElseGotIn(t *testing.T) {
	if usesLock(t) {
		t.Fatal("Holder uses a mutex, so this test can't run (it would block): use atomic.Pointer and CompareAndSwap")
	}
	synctest.Test(t, func(t *testing.T) {
		h := New(Config{Name: "a", Limit: 1})
		entered, release := make(chan struct{}), make(chan struct{})
		var calls atomic.Int32
		updated := make(chan struct{})
		go func() {
			defer close(updated)
			h.Update(func(c Config) Config {
				if calls.Add(1) == 1 {
					close(entered)
					<-release
				}
				c.Limit++
				return c
			})
		}()
		select {
		case <-entered:
		case <-updated:
			t.Fatal("Update returned without calling f")
		}
		// The slow Update is inside f; Load must not wait for it.
		if c := load(t, h); *c != (Config{Name: "a", Limit: 1}) {
			t.Errorf("Load during an Update = %+v, want the current config {Name:a Limit:1}", *c)
		}
		h.Update(func(c Config) Config { c.Name = "b"; return c })
		close(release)
		<-updated
		if c := load(t, h); *c != (Config{Name: "b", Limit: 2}) {
			t.Errorf("after two overlapping Updates (Name to b, then Limit+1), Load = %+v, want {Name:b Limit:2}: when the CompareAndSwap fails, call f again on the new current config", *c)
		}
		if n := calls.Load(); n != 2 {
			t.Errorf("the overlapped Update called f %d times, want 2: once on the stale config, once more after the other Update won", n)
		}
	})
}

func TestConcurrentUpdatesLoseNothing(t *testing.T) {
	h := New(Config{})
	const n = 200
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			h.Update(func(c Config) Config { c.Limit++; return c })
			if c := h.Load(); c != nil {
				_ = c.Limit // races with any Update that modifies in place
			}
		})
	}
	wg.Wait()
	if c := load(t, h); c.Limit != n {
		t.Errorf("after %d concurrent increments, Limit = %d: some updates were lost", n, c.Limit)
	}
}

func TestHolderUsesAtomicPointer(t *testing.T) {
	var pointer, cas bool
	inspect(t, func(name string, n ast.Node) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "atomic" && sel.Sel.Name == "Pointer" {
			pointer = true
		}
		if sel.Sel.Name == "CompareAndSwap" {
			cas = true
		}
	})
	if usesLock(t) {
		t.Error("Holder uses a mutex: readers and updaters should only touch the atomic.Pointer")
	}
	if !pointer {
		t.Error("no atomic.Pointer: keep the current config in an atomic.Pointer[Config] field")
	}
	if !cas {
		t.Error("no CompareAndSwap: Update should install its result with CompareAndSwap, retrying if it fails")
	}
}

func usesLock(t *testing.T) bool {
	t.Helper()
	lock := false
	inspect(t, func(name string, n ast.Node) {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "sync" && (sel.Sel.Name == "Mutex" || sel.Sel.Name == "RWMutex") {
				lock = true
			}
		}
	})
	return lock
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
