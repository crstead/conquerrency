package merge

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// First, so that a loop spinning on a closed channel is reported before it
// can hang the tests below.
func TestMergeDisablesClosedInputsWithNil(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	selects, gos, nils := 0, 0, 0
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
				t.Errorf("imports %q: one goroutine with one select loop needs nothing from sync", p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectStmt:
				selects++
			case *ast.CommClause:
				if n.Comm == nil {
					t.Error("the select has a default case: it should block until an input is ready, not spin")
				}
			case *ast.GoStmt:
				gos++
			case *ast.AssignStmt:
				for _, r := range n.Rhs {
					if id, ok := r.(*ast.Ident); ok && id.Name == "nil" && n.Tok == token.ASSIGN {
						nils++
					}
				}
			}
			return true
		})
	}
	if selects == 0 {
		t.Error("no select statement: forward from both inputs in one select loop")
	}
	if gos != 1 {
		t.Errorf("%d go statements, want exactly 1: a single goroutine forwards from both inputs", gos)
	}
	if nils == 0 {
		t.Error("never sets a channel to nil: when an input closes, set its variable to nil so its select case drops out")
	}
}

func recv[T any](t *testing.T, out <-chan T, what string) (T, bool) {
	t.Helper()
	select {
	case v, ok := <-out:
		return v, ok
	case <-time.After(time.Minute):
		t.Fatalf("nothing on Merge's output within a minute while waiting for %s", what)
		var zero T
		return zero, false
	}
}

func send[T any](t *testing.T, ch chan<- T, v T, input string) {
	t.Helper()
	select {
	case ch <- v:
	case <-time.After(time.Minute):
		t.Fatalf("Merge didn't take %v from %s within a minute: it should wait on both inputs at once", v, input)
	}
}

// forward sends v on in and checks that it comes out of out.
func forward(t *testing.T, in chan<- int, out <-chan int, v int, input string) {
	t.Helper()
	send(t, in, v, input)
	got, ok := recv(t, out, strconv.Itoa(v)+" from "+input)
	if !ok {
		t.Fatalf("Merge's output was closed while %s was still open", input)
	}
	if got != v {
		t.Fatalf("Merge forwarded %d, want %d", got, v)
	}
}

func expectClosed(t *testing.T, out <-chan int) {
	t.Helper()
	if v, ok := recv(t, out, "the close after both inputs closed"); ok {
		t.Fatalf("Merge's output sent %d after both inputs were closed, want it closed", v)
	}
}

func TestMergeForwardsBothUntilBothClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int), make(chan int)
		out := Merge(a, b)
		if out == nil {
			t.Fatal("Merge returned a nil channel")
		}
		if c := cap(out); c != 0 {
			t.Errorf("Merge's output has a buffer of %d: make it unbuffered", c)
		}
		forward(t, a, out, 1, "a")
		forward(t, b, out, 2, "b")
		forward(t, a, out, 0, "a")
		forward(t, b, out, 3, "b")
		close(a)
		forward(t, b, out, 4, "b")
		forward(t, b, out, 0, "b")
		close(b)
		expectClosed(t, out)
	})
}

func TestMergeSecondInputClosesFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int), make(chan int)
		out := Merge(a, b)
		forward(t, b, out, 1, "b")
		close(b)
		forward(t, a, out, 2, "a")
		forward(t, a, out, 3, "a")
		close(a)
		expectClosed(t, out)
	})
}

func TestMergeInputClosedFromTheStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int), make(chan int)
		close(a)
		out := Merge(a, b)
		forward(t, b, out, 7, "b")
		close(b)
		expectClosed(t, out)
	})
}

func TestMergeBothClosedFromTheStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int), make(chan int)
		close(a)
		close(b)
		expectClosed(t, Merge(a, b))
	})
}
