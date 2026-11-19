package line

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"testing"
)

// The pool may drop items at any time (and under the race detector drops
// a quarter of them on purpose), so the reuse checks below repeat until
// reuse has had plenty of chances to happen.

func TestLineFormats(t *testing.T) {
	for _, tc := range []struct {
		fields []string
		want   string
	}{
		{[]string{"a", "b"}, "a, b\n"},
		{[]string{"only"}, "only\n"},
		{nil, "\n"},
		{[]string{"x", "", "z"}, "x, , z\n"},
	} {
		if got := string(Line(tc.fields)); got != tc.want {
			t.Errorf("Line(%q) = %q, want %q", tc.fields, got, tc.want)
		}
	}
}

func TestPoolHasNew(t *testing.T) {
	if bufPool.New == nil {
		t.Fatal("bufPool has no New: give it one that returns a new *bytes.Buffer")
	}
	b, ok := bufPool.New().(*bytes.Buffer)
	if !ok || b == nil {
		t.Fatalf("bufPool.New returned %T, want a non-nil *bytes.Buffer", bufPool.New())
	}
	if b.Len() != 0 {
		t.Error("bufPool.New returned a buffer that isn't empty")
	}
}

// drain empties bufPool, as far as this goroutine can see.
func drain() {
	saved := bufPool.New
	bufPool.New = nil
	for bufPool.Get() != nil {
	}
	bufPool.New = saved
}

func TestLineResetsTheBuffer(t *testing.T) {
	for range 50 {
		drain()
		junk := new(bytes.Buffer)
		junk.WriteString("LEFTOVER ")
		bufPool.Put(junk)
		if got := string(Line([]string{"a"})); got != "a\n" {
			t.Fatalf("Line([a]) = %q after a buffer holding %q was put in the pool, want \"a\\n\": Reset a buffer from the pool before writing to it", got, "LEFTOVER ")
		}
	}
}

func TestLineReusesBuffers(t *testing.T) {
	saved := bufPool.New
	if saved == nil {
		t.Fatal("bufPool has no New")
	}
	defer func() { bufPool.New = saved }()
	news := 0
	bufPool.New = func() any { news++; return saved() }
	const calls = 100
	for range calls {
		Line([]string{"a", "b", "c"})
	}
	if news > calls*9/10 {
		t.Errorf("%d calls of Line made %d new buffers: Put each buffer back when done, so later calls reuse it", calls, news)
	}
}

func TestResultBelongsToTheCaller(t *testing.T) {
	for range 50 {
		first := Line([]string{"first", "line"})
		Line([]string{"second"})
		if string(first) != "first, line\n" {
			t.Fatalf("a result of Line changed to %q after a later call: copy the bytes out before putting the buffer back", first)
		}
	}
}

func TestConcurrentLines(t *testing.T) {
	const n = 100
	got := make([][]byte, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			got[i] = Line([]string{fmt.Sprint(i), "x"})
			got[i] = append(got[i], '!') // the caller owns the slice
		})
	}
	wg.Wait()
	for i, g := range got {
		if want := fmt.Sprint(i, ", x\n!"); string(g) != want {
			t.Fatalf("concurrent call %d returned %q, want %q", i, g, want)
		}
	}
}

func TestLineUsesThePool(t *testing.T) {
	var get, put, reset bool
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				switch sel.Sel.Name {
				case "Get":
					get = true
				case "Put":
					put = true
				case "Reset":
					reset = true
				}
			}
			return true
		})
	}
	if !get || !put {
		t.Error("Line should take its buffer from bufPool with Get and give it back with Put")
	}
	if !reset {
		t.Error("no Reset: reset the buffer from the pool before writing to it")
	}
}
