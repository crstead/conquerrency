package workers

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type key struct{}

// tally records which workers have started and which have returned.
type tally struct {
	mu      sync.Mutex
	started map[int]int
	ended   int
	errs    []error // each worker's ctx.Err() once it was done
	values  []any   // each worker's ctx.Value(key{})
}

// worker waits for ctx to be done, then takes linger to wind down.
func (tl *tally) worker(linger time.Duration) func(ctx context.Context, i int) {
	return func(ctx context.Context, i int) {
		tl.mu.Lock()
		if tl.started == nil {
			tl.started = map[int]int{}
		}
		tl.started[i]++
		tl.values = append(tl.values, ctx.Value(key{}))
		tl.mu.Unlock()
		<-ctx.Done()
		time.Sleep(linger)
		tl.mu.Lock()
		tl.ended++
		tl.errs = append(tl.errs, ctx.Err())
		tl.mu.Unlock()
	}
}

func (tl *tally) counts() (started, ended int) {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	return len(tl.started), tl.ended
}

func TestWorkersRunUntilStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 5
		var tl tally
		parent := context.WithValue(context.Background(), key{}, "from parent")
		begin := time.Now()
		stop := Start(parent, n, tl.worker(0))
		if d := time.Since(begin); d != 0 {
			t.Errorf("Start took %v: it should start the workers and return at once", d)
		}
		time.Sleep(time.Hour)
		synctest.Wait()
		started, ended := tl.counts()
		if started != n || ended != 0 {
			t.Fatalf("an hour after Start(%d) and before stop: %d workers started and %d returned; want %d running and none returned", n, started, ended, n)
		}
		tl.mu.Lock()
		for i := range n {
			if tl.started[i] != 1 {
				t.Errorf("worker(ctx, %d) was called %d times, want once", i, tl.started[i])
			}
		}
		for _, v := range tl.values {
			if v != "from parent" {
				t.Errorf("a worker's ctx.Value = %v, want the parent's value: derive ctx from parent", v)
				break
			}
		}
		tl.mu.Unlock()
		stop()
		if _, ended := tl.counts(); ended != n {
			t.Errorf("stop returned with %d of %d workers returned", ended, n)
		}
		if parent.Err() != nil {
			t.Error("stop cancelled the parent context: it should cancel only its own child")
		}
		stop() // a second stop is fine
	})
}

func TestStopWaitsForEveryWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 4
		var tl tally
		stop := Start(context.Background(), n, tl.worker(time.Second))
		synctest.Wait()
		begin := time.Now()
		stop()
		if _, ended := tl.counts(); ended != n {
			t.Errorf("stop returned with %d of %d workers returned: cancel, then wait for them", ended, n)
		}
		if d := time.Since(begin); d != time.Second {
			t.Errorf("workers take 1s to wind down, but stop returned after %v, want 1s", d)
		}
	})
}

func TestCancellingParentStopsEveryWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 5
		var tl tally
		parent, cancel := context.WithCancel(context.Background())
		stop := Start(parent, n, tl.worker(0))
		synctest.Wait()
		cancel()
		synctest.Wait()
		if _, ended := tl.counts(); ended != n {
			t.Errorf("after the parent was cancelled, %d of %d workers returned; want all: derive their ctx from parent", ended, n)
		}
		tl.mu.Lock()
		for _, err := range tl.errs {
			if !errors.Is(err, context.Canceled) {
				t.Errorf("a worker's ctx.Err() = %v, want context.Canceled", err)
				break
			}
		}
		tl.mu.Unlock()
		stop()
	})
}

func TestNoWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stop := Start(context.Background(), 0, func(ctx context.Context, i int) {
			t.Errorf("worker(ctx, %d) called with n = 0", i)
		})
		stop()
	})
}

func TestStartUsesWithCancel(t *testing.T) {
	var withCancel bool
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
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "context" && sel.Sel.Name == "WithCancel" {
					withCancel = true
				}
			}
			return true
		})
	}
	if !withCancel {
		t.Error("derive the workers' context from parent with context.WithCancel")
	}
}
