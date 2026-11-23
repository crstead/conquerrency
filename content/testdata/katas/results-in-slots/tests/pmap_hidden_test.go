package pmap

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestMapKeepsInputOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Later elements finish first, so finishing order is the reverse
		// of input order.
		in := []int{5, 4, 3, 2, 1}
		start := time.Now()
		got := Map(in, func(n int) string {
			time.Sleep(time.Duration(n) * time.Second)
			return fmt.Sprint(n * n)
		})
		if want := []string{"25", "16", "9", "4", "1"}; !slices.Equal(got, want) {
			t.Errorf("Map = %q, want %q (in input order)", got, want)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("took %v, want 5s: the calls should run at the same time, and Map return when the slowest is done", d)
		}
	})
}

func TestMapCallsEachElementOnce(t *testing.T) {
	in := make([]int, 200)
	for i := range in {
		in[i] = i
	}
	var calls atomic.Int32
	got := Map(in, func(n int) int { calls.Add(1); return n + 1 })
	if c := calls.Load(); c != int32(len(in)) {
		t.Errorf("f was called %d times, want %d", c, len(in))
	}
	if len(got) != len(in) {
		t.Fatalf("len(Map) = %d, want %d", len(got), len(in))
	}
	for i, v := range got {
		if v != i+1 {
			t.Fatalf("out[%d] = %d, want f(%d) = %d", i, v, i, i+1)
		}
	}
}

func TestMapEmpty(t *testing.T) {
	got := Map([]string{}, func(s string) int { t.Errorf("f(%q) called on empty input", s); return 0 })
	if got == nil || len(got) != 0 {
		t.Errorf("Map of an empty slice = %#v, want an empty, non-nil slice", got)
	}
}

func TestMapUsesNoMutexOrChannel(t *testing.T) {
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
				t.Errorf("%s uses a channel: each goroutine should write its own slot instead", e.Name())
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" && (n.Sel.Name == "Mutex" || n.Sel.Name == "RWMutex") {
					t.Errorf("%s uses sync.%s: each goroutine should write its own slot, which needs no lock", e.Name(), n.Sel.Name)
				}
			}
			return true
		})
	}
}
