package queue

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestFirstInFirstOut(t *testing.T) {
	q := New(3)
	q.Put(1)
	q.Put(2)
	q.Put(3)
	for _, want := range []int{1, 2, 3} {
		if got := q.Get(); got != want {
			t.Fatalf("after Put(1), Put(2), Put(3), Get() = %d, want %d (first in, first out)", got, want)
		}
	}
	q.Put(4)
	if got := q.Get(); got != 4 {
		t.Fatalf("after emptying the queue, Put(4) then Get() = %d, want 4", got)
	}
}

func TestGetWaitsWhileEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(2)
		got := make(chan int, 1)
		go func() { got <- q.Get() }()
		synctest.Wait()
		select {
		case v := <-got:
			t.Fatalf("Get on an empty queue returned %d instead of waiting for a Put", v)
		default:
		}
		q.Put(7)
		synctest.Wait()
		select {
		case v := <-got:
			if v != 7 {
				t.Errorf("the waiting Get returned %d, want 7", v)
			}
		default:
			t.Fatal("Put(7) didn't wake the Get waiting on the empty queue")
		}
	})
}

func TestPutWaitsWhileFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(2)
		q.Put(1)
		q.Put(2)
		var put atomic.Bool
		go func() { q.Put(3); put.Store(true) }()
		synctest.Wait()
		if put.Load() {
			t.Fatal("Put on a full queue (capacity 2, holding 2) returned instead of waiting for a Get")
		}
		if got := q.Get(); got != 1 {
			t.Fatalf("Get() = %d, want 1", got)
		}
		synctest.Wait()
		if !put.Load() {
			t.Fatal("a Get on the full queue didn't wake the waiting Put")
		}
		for _, want := range []int{2, 3} {
			if got := q.Get(); got != want {
				t.Fatalf("Get() = %d, want %d", got, want)
			}
		}
	})
}

func TestManyPuttersAndGetters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const workers, each = 8, 200
		q := New(1)
		var sum atomic.Int64
		var finished atomic.Int32
		for w := range workers {
			go func() {
				for i := range each {
					q.Put(w*each + i)
				}
				finished.Add(1)
			}()
			go func() {
				for range each {
					sum.Add(int64(q.Get()))
				}
				finished.Add(1)
			}()
		}
		synctest.Wait()
		if f := finished.Load(); f != 2*workers {
			t.Fatalf("%d putters and %d getters on a queue of capacity 1: %d got stuck waiting for good; "+
				"a wake-up went to the wrong kind of waiter, or was never sent", workers, workers, 2*workers-f)
		}
		n := int64(workers * each)
		if s, want := sum.Load(), n*(n-1)/2; s != want {
			t.Errorf("the getters' values add up to %d, want %d: items were lost or duplicated", s, want)
		}
	})
}

func TestQueueUsesCondInALoop(t *testing.T) {
	var cond, wait, waitOutsideFor bool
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
		// walk tracks how many for loops enclose each node.
		var walk func(n ast.Node, inFor int)
		walk = func(n ast.Node, inFor int) {
			ast.Inspect(n, func(c ast.Node) bool {
				switch c := c.(type) {
				case *ast.ForStmt:
					if c != n {
						walk(c.Body, inFor+1)
						return false
					}
				case *ast.RangeStmt:
					if c != n {
						walk(c.Body, inFor+1)
						return false
					}
				case *ast.FuncLit:
					if c != n {
						walk(c.Body, 0)
						return false
					}
				case *ast.SelectorExpr:
					if id, ok := c.X.(*ast.Ident); ok && id.Name == "sync" && (c.Sel.Name == "Cond" || c.Sel.Name == "NewCond") {
						cond = true
					}
				case *ast.CallExpr:
					if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Wait" && len(c.Args) == 0 {
						wait = true
						if inFor == 0 {
							waitOutsideFor = true
						}
					}
				case *ast.ChanType:
					t.Errorf("%s uses a channel: build the queue from a mutex and sync.Cond", e.Name())
				}
				return true
			})
		}
		walk(f, 0)
	}
	if !cond || !wait {
		t.Error("make Put and Get wait with a sync.Cond's Wait method")
	}
	if waitOutsideFor {
		t.Error("call Wait inside a for loop that rechecks the condition: when Wait returns, another goroutine may already have taken the item or the space")
	}
}
