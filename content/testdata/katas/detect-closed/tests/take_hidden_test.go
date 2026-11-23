package take

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func buffered[T any](vs ...T) chan T {
	ch := make(chan T, len(vs))
	for _, v := range vs {
		ch <- v
	}
	return ch
}

func TestTakeStopsAtN(t *testing.T) {
	ch := buffered(1, 0, 2, 0, 3)
	got, ok := Take(ch, 3)
	if want := []int{1, 0, 2}; !slices.Equal(got, want) || !ok {
		t.Errorf("Take(1 0 2 0 3, 3) = %v, %v; want %v, true", got, ok, want)
	}
	if len(ch) != 2 {
		t.Errorf("Take(ch, 3) left %d values in ch, want 2: receive exactly n, no more", len(ch))
	}
}

func TestTakeZeroValuesAreValues(t *testing.T) {
	ch := buffered("", "", "x", "")
	close(ch)
	got, ok := Take(ch, 4)
	if want := []string{"", "", "x", ""}; !slices.Equal(got, want) || !ok {
		t.Errorf("Take of four values, three of them \"\", = %q, %v; want %q, true: a zero value isn't the end, only !ok is", got, ok, want)
	}
}

func TestTakeClosedEarly(t *testing.T) {
	ch := buffered(0, 5)
	close(ch)
	got, ok := Take(ch, 4)
	if want := []int{0, 5}; !slices.Equal(got, want) || ok {
		t.Errorf("Take(ch, 4) with ch holding 0 5 then closed = %v, %v; want %v, false", got, ok, want)
	}
	got, ok = Take(ch, 3)
	if len(got) != 0 || ok {
		t.Errorf("Take(ch, 3) on a closed, drained ch = %v, %v; want no values, false", got, ok)
	}
}

func TestTakeNothing(t *testing.T) {
	ch := buffered(7)
	got, ok := Take(ch, 0)
	if len(got) != 0 || !ok {
		t.Errorf("Take(ch, 0) = %v, %v; want no values, true", got, ok)
	}
	if len(ch) != 1 {
		t.Error("Take(ch, 0) received a value: with n = 0 it shouldn't receive at all")
	}
}

func TestTakeWaitsForValuesAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		go func() {
			for i := range 3 {
				time.Sleep(time.Second)
				ch <- i
			}
		}()
		start := time.Now()
		got, ok := Take(ch, 3)
		if want := []int{0, 1, 2}; !slices.Equal(got, want) || !ok {
			t.Errorf("Take(ch, 3) = %v, %v; want %v, true", got, ok, want)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("Take(ch, 3) returned after %v, want 3s: when the third value arrived", d)
		}

		ch2 := make(chan int)
		go func() {
			time.Sleep(time.Second)
			ch2 <- 9
			time.Sleep(time.Second)
			close(ch2)
		}()
		start = time.Now()
		got, ok = Take(ch2, 3)
		if want := []int{9}; !slices.Equal(got, want) || ok {
			t.Errorf("Take(ch, 3) with one value then a close = %v, %v; want %v, false", got, ok, want)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("Take returned after %v, want 2s: when ch was closed", d)
		}
	})
}

func TestTakeUsesTwoValueReceive(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	commaOK := false
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		// Names of channel-typed parameters and variables.
		chans := map[string]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Field:
				if _, ok := n.Type.(*ast.ChanType); ok {
					for _, id := range n.Names {
						chans[id.Name] = true
					}
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == 2 && len(n.Rhs) == 1 && isRecv(n.Rhs[0]) {
					commaOK = true
				}
			case *ast.ValueSpec:
				if len(n.Names) == 2 && len(n.Values) == 1 && isRecv(n.Values[0]) {
					commaOK = true
				}
			}
			return true
		})
		ast.Inspect(f, func(n ast.Node) bool {
			if r, ok := n.(*ast.RangeStmt); ok {
				if id, ok := r.X.(*ast.Ident); ok && chans[id.Name] {
					t.Errorf("%s ranges over the channel %s: receive with v, ok := <-%s instead", e.Name(), id.Name, id.Name)
				}
			}
			return true
		})
	}
	if !commaOK {
		t.Error("no two-value receive: detect the close with v, ok := <-ch")
	}
}

func isRecv(e ast.Expr) bool {
	u, ok := ast.Unparen(e).(*ast.UnaryExpr)
	return ok && u.Op == token.ARROW
}
