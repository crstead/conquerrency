package consume

import (
	"context"
	"errors"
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

func TestHandlesEveryValueUntilClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		go func() {
			defer close(in)
			for i := 1; i <= 5; i++ {
				in <- i
			}
		}()
		var got []int
		err := Consume(context.Background(), in, func(v int) { got = append(got, v) })
		if err != nil {
			t.Errorf("Consume returned %v after in was closed, want nil", err)
		}
		if want := []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
			t.Errorf("handle was called with %v, want %v", got, want)
		}
	})
}

// start runs Consume in its own goroutine and returns a channel that
// receives its result.
func start(ctx context.Context, in <-chan int, handle func(int)) <-chan error {
	errc := make(chan error, 1)
	go func() { errc <- Consume(ctx, in, handle) }()
	return errc
}

func TestStopsWhileWaitingWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		defer close(in) // releases a Consume that ignored the cancel
		ctx, cancel := context.WithCancel(context.Background())
		var got []int
		errc := start(ctx, in, func(v int) { got = append(got, v) })
		in <- 1
		in <- 2
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case err := <-errc:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("after cancel, Consume returned %v, want ctx.Err() (context.Canceled)", err)
			}
		default:
			t.Fatal("Consume kept waiting on in after ctx was cancelled, want it to return ctx.Err() at once")
		}
		if want := []int{1, 2}; !slices.Equal(got, want) {
			t.Errorf("handle was called with %v, want %v", got, want)
		}
	})
}

func TestStopsAtTheDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		defer close(in)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		errc := start(ctx, in, func(int) {})
		time.Sleep(2 * time.Second)
		synctest.Wait()
		select {
		case err := <-errc:
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("at the deadline, Consume returned %v, want ctx.Err() (context.DeadlineExceeded)", err)
			}
		default:
			t.Fatal("Consume kept waiting on in after ctx's deadline passed, want it to return ctx.Err() at once")
		}
	})
}

func TestConsumeSelectsOnDone(t *testing.T) {
	var sel, done, rangeIn, goStmt bool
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
			case *ast.SelectStmt:
				sel = true
			case *ast.CallExpr:
				if s, ok := n.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Done" {
					done = true
				}
			case *ast.RangeStmt:
				if id, ok := n.X.(*ast.Ident); ok && id.Name == "in" {
					rangeIn = true
				}
			case *ast.GoStmt:
				goStmt = true
			}
			return true
		})
	}
	if !sel || !done {
		t.Error("loop over a select that has a case receiving from ctx.Done()")
	}
	if rangeIn {
		t.Error("don't range over in: a range loop can't also watch ctx.Done()")
	}
	if goStmt {
		t.Error("Consume should loop in its own goroutine and start none")
	}
}
