package lossy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// put calls q.Put(v), failing the test if it blocks.
func put(t *testing.T, q *Queue, v int) bool {
	t.Helper()
	res := make(chan bool, 1)
	go func() { res <- q.Put(v) }()
	select {
	case d := <-res:
		return d
	case <-time.After(time.Minute):
		t.Fatalf("Put(%d) blocked: Put must never block", v)
		return false
	}
}

// get calls q.Get(), failing the test if nothing arrives.
func get(t *testing.T, q *Queue, what string) int {
	t.Helper()
	res := make(chan int, 1)
	go func() { res <- q.Get() }()
	select {
	case v := <-res:
		return v
	case <-time.After(time.Minute):
		t.Fatalf("Get blocked while waiting for %s", what)
		return 0
	}
}

func TestPutKeepsTheNewestItems(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(3)
		for v := 1; v <= 5; v++ {
			dropped := put(t, q, v)
			if want := v > 3; dropped != want {
				t.Errorf("Put(%d) on a queue of capacity 3 holding %d items returned %v, want %v", v, min(v-1, 3), dropped, want)
			}
		}
		for _, want := range []int{3, 4, 5} {
			if got := get(t, q, strconv.Itoa(want)); got != want {
				t.Fatalf("after Put(1) … Put(5) on a queue of capacity 3, Get() = %d, want %d: drop the oldest items and keep the newest, in order", got, want)
			}
		}
		if dropped := put(t, q, 6); dropped {
			t.Error("Put(6) on an emptied queue returned true, want false")
		}
		if got := get(t, q, "6"); got != 6 {
			t.Errorf("Get() = %d, want 6", got)
		}
	})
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
		if dropped := put(t, q, 7); dropped {
			t.Error("Put(7) on an empty queue returned true, want false")
		}
		synctest.Wait()
		select {
		case v := <-got:
			if v != 7 {
				t.Errorf("the waiting Get returned %d, want 7", v)
			}
		default:
			t.Fatal("Put(7) didn't reach the Get waiting on the empty queue")
		}
	})
}

func TestManyPuttersNeverBlock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const putters, each, capacity = 8, 100, 4
		q := New(capacity)
		var finished atomic.Int32
		for p := range putters {
			go func() {
				for i := range each {
					q.Put(p*each + i)
				}
				finished.Add(1)
			}()
		}
		synctest.Wait()
		if f := finished.Load(); f != putters {
			t.Fatalf("%d of %d goroutines calling Put at once got stuck: Put must never block", putters-f, putters)
		}
		var got []int
		for range capacity {
			got = append(got, get(t, q, "an item left by the putters"))
		}
		for _, v := range got {
			if v < 0 || v >= putters*each {
				t.Errorf("Get returned %d, which was never Put", v)
			}
		}
		slices.Sort(got)
		if len(slices.Compact(got)) != capacity {
			t.Errorf("after the putters finished, the queue of capacity %d held repeated items", capacity)
		}
	})
}

func TestPutAndGetAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const putters, getters, each = 4, 2, 200
		q := New(1)
		var finished atomic.Int32
		stop := make(chan struct{})
		for range getters {
			go func() {
				for range putters * each {
					select {
					case <-stop:
						return
					default:
					}
					q.Get()
				}
			}()
		}
		for p := range putters {
			go func() {
				for i := range each {
					q.Put(p*each + i)
				}
				finished.Add(1)
			}()
		}
		synctest.Wait()
		if f := finished.Load(); f != putters {
			t.Fatalf("with getters running too, %d of %d goroutines calling Put got stuck: Put must never block", putters-f, putters)
		}
		// Let the getters, now waiting in Get, see stop.
		close(stop)
		for range getters {
			q.Put(0)
			synctest.Wait()
		}
	})
}

func TestPutUsesSelectWithDefault(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	var chanType, put, defaults bool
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
				t.Errorf("%s imports %s: build the queue from a buffered channel and select with default", e.Name(), p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ChanType:
				chanType = true
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && (id.Name == "len" || id.Name == "cap") {
					t.Errorf("%s calls %s: whether the queue is full can change before you act on it; try the send in a select with default instead", e.Name(), id.Name)
				}
			case *ast.FuncDecl:
				if n.Name.Name == "Put" && n.Body != nil {
					put = true
					if checkPut(t, n.Body) {
						defaults = true
					}
				}
			}
			return true
		})
	}
	if !chanType {
		t.Error("no channel: keep the items in a buffered channel")
	}
	if !put {
		t.Error("no Put method found")
	} else if !defaults {
		t.Error("Put has no select with a default case: it must try to send, and try to drop, without blocking")
	}
}

// checkPut reports any channel operation in Put that isn't a case of a
// select with a default, and whether Put has such a select at all.
func checkPut(t *testing.T, body *ast.BlockStmt) (hasDefault bool) {
	t.Helper()
	ok := map[ast.Node]bool{} // channel operations that are cases of a select with default
	ast.Inspect(body, func(n ast.Node) bool {
		sel, isSel := n.(*ast.SelectStmt)
		if !isSel {
			return true
		}
		def := false
		for _, c := range sel.Body.List {
			if c.(*ast.CommClause).Comm == nil {
				def = true
			}
		}
		if !def {
			return true
		}
		hasDefault = true
		for _, c := range sel.Body.List {
			switch s := c.(*ast.CommClause).Comm.(type) {
			case *ast.SendStmt:
				ok[s] = true
			case *ast.ExprStmt:
				ok[s.X] = true
			case *ast.AssignStmt:
				ok[s.Rhs[0]] = true
			}
		}
		return true
	})
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SendStmt:
			if !ok[n] {
				t.Error("Put has a channel send outside a select with default: it can block if another goroutine fills the queue first")
			}
		case *ast.UnaryExpr:
			if n.Op == token.ARROW && !ok[n] {
				t.Error("Put has a channel receive outside a select with default: it can block if another goroutine empties the queue first")
			}
		}
		return true
	})
	return hasDefault
}
