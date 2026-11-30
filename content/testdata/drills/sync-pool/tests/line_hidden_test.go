package line

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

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

// freshPool swaps bufPool for a new, empty pool with the given New until
// the test ends. Nothing is in it until Line puts something back, so every
// Get before then calls New.
func freshPool(t *testing.T, newFn func() any) {
	t.Helper()
	saved := bufPool.New
	if saved == nil {
		t.Fatal("bufPool has no New: give it one that returns a new *bytes.Buffer")
	}
	bufPool = sync.Pool{New: newFn}
	t.Cleanup(func() { bufPool = sync.Pool{New: saved} })
}

func TestLineResetsTheBuffer(t *testing.T) {
	freshPool(t, func() any {
		b := new(bytes.Buffer)
		b.WriteString("LEFTOVER ")
		return b
	})
	if got := string(Line([]string{"a"})); got != "a\n" {
		t.Fatalf("Line([a]) = %q when the pool handed it a buffer holding %q, want \"a\\n\": Reset a buffer from the pool before writing to it", got, "LEFTOVER ")
	}
}

func TestLineReusesBuffers(t *testing.T) {
	learnerNew := bufPool.New
	news := 0
	freshPool(t, func() any { news++; return learnerNew() })
	// No GC during the calls: it may empty the pool.
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	// The race detector drops a quarter of all Puts on purpose, so about a
	// quarter of the calls make a new buffer even when every call puts its
	// buffer back. More than half is far out of reach unless some don't.
	const calls = 1000
	for range calls {
		Line([]string{"a", "b", "c"})
	}
	if news > calls/2 {
		t.Errorf("%d calls of Line made %d new buffers: Put each buffer back when done, so later calls reuse it", calls, news)
	}
}

// within reports whether p points into the memory backing b.
func within(p *byte, b *bytes.Buffer) bool {
	s := b.Bytes()
	s = s[:cap(s)]
	if len(s) == 0 {
		return false
	}
	lo := uintptr(unsafe.Pointer(&s[0]))
	hi := uintptr(unsafe.Pointer(&s[len(s)-1]))
	at := uintptr(unsafe.Pointer(p))
	return lo <= at && at <= hi
}

func TestResultBelongsToTheCaller(t *testing.T) {
	learnerNew := bufPool.New
	var made []*bytes.Buffer
	freshPool(t, func() any {
		b, _ := learnerNew().(*bytes.Buffer)
		made = append(made, b)
		return b
	})
	for range 3 {
		got := Line([]string{"first", "line"})
		if len(got) == 0 {
			t.Fatal(`Line([first line]) returned an empty slice, want "first, line\n"`)
		}
		for _, b := range made {
			if b != nil && within(&got[0], b) {
				t.Fatal("the slice Line returned is the pooled buffer's own memory, which the next call to take that buffer overwrites: " +
					"copy the bytes out before putting the buffer back")
			}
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
