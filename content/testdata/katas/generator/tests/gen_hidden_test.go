package gen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// emit calls Emit, failing the test if Emit doesn't return at once.
func emit[T any](t *testing.T, items []T) <-chan T {
	t.Helper()
	got := make(chan (<-chan T))
	go func() { got <- Emit(items) }()
	select {
	case ch := <-got:
		if ch == nil {
			t.Fatal("Emit returned a nil channel")
		}
		return ch
	case <-time.After(time.Minute):
		t.Fatal("Emit didn't return until something received: return the channel at once and do the sends in the goroutine")
		return nil
	}
}

// recv receives from ch, failing the test if nothing happens for a minute.
func recv[T any](t *testing.T, ch <-chan T, what string) (T, bool) {
	t.Helper()
	select {
	case v, ok := <-ch:
		return v, ok
	case <-time.After(time.Minute):
		t.Fatalf("nothing arrived on Emit's channel while waiting for %s", what)
		var zero T
		return zero, false
	}
}

func TestEmitSendsInOrderThenCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := []int{3, 0, 7}
		ch := emit(t, in)
		if c := cap(ch); c != 0 {
			t.Errorf("Emit's channel has a buffer of %d: make it unbuffered", c)
		}
		for i, want := range in {
			v, ok := recv(t, ch, "item "+strconv.Itoa(i))
			if !ok {
				t.Fatalf("Emit's channel was closed after %d of %d items", i, len(in))
			}
			if v != want {
				t.Fatalf("item %d = %d, want %d", i, v, want)
			}
		}
		if v, ok := recv(t, ch, "the close after the last item"); ok {
			t.Fatalf("got an extra value %d after the last item, want the channel closed", v)
		}
	})
}

func TestEmitThenCollect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := []string{"a", "b", "c", "d"}
		if got := Collect(Emit(in)); !slices.Equal(got, in) {
			t.Errorf("Collect(Emit(%q)) = %q, want the items in order", in, got)
		}
	})
}

func TestEmitNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := emit(t, []int{})
		if v, ok := recv(t, ch, "the close"); ok {
			t.Fatalf("Emit of no items sent %d, want the channel closed straight away", v)
		}
		if got := Collect(emit(t, []int(nil))); len(got) != 0 {
			t.Errorf("Collect(Emit(nil)) = %v, want nothing", got)
		}
	})
}

func TestCollectReceivesUntilClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan string)
		go func() {
			for _, s := range []string{"x", "", "z"} {
				time.Sleep(time.Second)
				ch <- s
			}
			time.Sleep(time.Second)
			close(ch)
		}()
		start := time.Now()
		got := Collect(ch)
		if want := []string{"x", "", "z"}; !slices.Equal(got, want) {
			t.Errorf("Collect = %q, want %q", got, want)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("Collect returned after %v, want 4s: when the channel was closed", d)
		}
	})
}

func TestCollectUsesRange(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	found, ranges := false, false
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "Collect" || fn.Recv != nil || fn.Body == nil {
				continue
			}
			found = true
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if _, ok := n.(*ast.RangeStmt); ok {
					ranges = true
				}
				return true
			})
		}
	}
	if found && !ranges {
		t.Error("Collect has no for … range loop: range over the channel, which ends when it's closed")
	}
}
