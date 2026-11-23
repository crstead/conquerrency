package store

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.uber.org/goleak"
)

func TestAddAndGet(t *testing.T) {
	s := New()
	defer s.Close()
	if got := s.Get("a"); got != 0 {
		t.Errorf("Get of a new counter = %d, want 0", got)
	}
	if got := s.Add("a", 2); got != 2 {
		t.Errorf("Add(a, 2) on a new counter = %d, want 2", got)
	}
	if got := s.Add("a", 3); got != 5 {
		t.Errorf("Add(a, 3) after Add(a, 2) = %d, want 5", got)
	}
	if got := s.Add("b", -1); got != -1 {
		t.Errorf("Add(b, -1) on a new counter = %d, want -1", got)
	}
	if got := s.Get("a"); got != 5 {
		t.Errorf("Get(a) = %d, want 5", got)
	}
}

func TestConcurrentAddsAreAppliedWhole(t *testing.T) {
	s := New()
	defer s.Close()
	const callers, each = 20, 50
	var mu sync.Mutex
	var returned []int
	var wg sync.WaitGroup
	for range callers {
		wg.Go(func() {
			for range each {
				n := s.Add("k", 1)
				mu.Lock()
				returned = append(returned, n)
				mu.Unlock()
			}
		})
		wg.Go(func() {
			for range each {
				if n := s.Get("k"); n < 0 || n > callers*each {
					t.Errorf("Get(k) = %d while adding 1s, want 0 to %d", n, callers*each)
					return
				}
			}
		})
	}
	wg.Wait()
	slices.Sort(returned)
	for i, n := range returned {
		if n != i+1 {
			t.Errorf("%d concurrent Add(k, 1) calls didn't return each of 1 to %d once (%d is missing or repeated): each Add must be applied whole", callers*each, callers*each, i+1)
			break
		}
	}
	if got := s.Get("k"); got != callers*each {
		t.Errorf("after %d concurrent Add(k, 1) calls, Get(k) = %d, want %d", callers*each, got, callers*each)
	}
}

func TestCloseStopsTheOwner(t *testing.T) {
	before := goleak.IgnoreCurrent()
	s := New()
	s.Add("a", 1)
	s.Close()
	if err := goleak.Find(before); err != nil {
		t.Errorf("a goroutine New started is still running after Close:\n%v", err)
	}
}

func TestOneOwnerGoroutineAndNoLocks(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	goStmt := false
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
				t.Errorf("%s imports %s: the owner goroutine is the only synchronisation needed", e.Name(), p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if _, ok := n.(*ast.GoStmt); ok {
				goStmt = true
			}
			return true
		})
	}
	if !goStmt {
		t.Error("no go statement: New should start the goroutine that owns the map")
	}
}
