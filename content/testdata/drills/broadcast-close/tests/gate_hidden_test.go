package gate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// startWaiters starts n goroutines that each call g.Wait, and returns a
// count of how many have returned.
func startWaiters(g *Gate, n int) *atomic.Int32 {
	var returned atomic.Int32
	for range n {
		go func() {
			g.Wait()
			returned.Add(1)
		}()
	}
	return &returned
}

// unstick tries to free waiters that a wrong Gate left blocked, so the
// test can end: it calls Open again, once per stuck waiter, ignoring
// panics, then lets the bubble's clock run. stuck is how many waiters were
// not released.
func unstick(g *Gate, stuck int) {
	for range stuck {
		go func() {
			defer func() { recover() }()
			g.Open()
		}()
		synctest.Wait()
	}
	time.Sleep(time.Minute)
	synctest.Wait()
}

// open calls g.Open, reporting a panic as a test failure. It returns
// false if Open panicked.
func open(t *testing.T, g *Gate) (ok bool) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Errorf("Open panicked: %v, want it to open the gate", p)
		}
	}()
	g.Open()
	return true
}

func TestWaitBlocksUntilOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 10
		g := NewGate()
		returned := startWaiters(g, n)
		synctest.Wait()
		if r := returned.Load(); r != 0 {
			t.Fatalf("%d of %d Wait calls returned before Open: Wait should block until the gate is opened", r, n)
		}
		if !open(t, g) {
			return
		}
		synctest.Wait()
		if r := returned.Load(); r != n {
			t.Errorf("after Open, %d of %d waiting goroutines were released, want all of them", r, n)
			unstick(g, n-int(r))
		}
	})
}

func TestWaitAfterOpenReturnsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewGate()
		opened := make(chan struct{})
		go func() {
			if open(t, g) {
				close(opened)
			}
		}()
		synctest.Wait()
		select {
		case <-opened:
		default:
			if t.Failed() {
				return
			}
			t.Error("Open blocked with nobody waiting: it should never block")
			go g.Wait()
			synctest.Wait()
			return
		}
		returned := startWaiters(g, 3)
		synctest.Wait()
		if r := returned.Load(); r != 3 {
			t.Errorf("%d of 3 Wait calls made after Open returned, want all: an open gate stays open", r)
			unstick(g, 3-int(r))
		}
	})
}

func TestGatesAreIndependent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := NewGate(), NewGate()
		ra, rb := startWaiters(a, 2), startWaiters(b, 2)
		synctest.Wait()
		if r := ra.Load() + rb.Load(); r != 0 {
			t.Fatalf("%d of 4 Wait calls returned before either Gate was opened, want 0: Wait should block until the gate is opened", r)
		}
		if !open(t, a) {
			return
		}
		synctest.Wait()
		if r := rb.Load(); r != 0 {
			t.Errorf("opening one Gate released %d goroutines waiting on another, want 0: two Gates should be independent", r)
		}
		if r := ra.Load(); r != 2 {
			t.Errorf("after Open, %d of 2 waiters were released, want both", r)
			unstick(a, 2-int(r))
		}
		if !open(t, b) {
			return
		}
		synctest.Wait()
		if r := rb.Load(); r != 2 {
			t.Errorf("after opening the second Gate, %d of 2 of its waiters were released, want both", r)
			unstick(b, 2-int(r))
		}
	})
}

func TestGateClosesAChannel(t *testing.T) {
	var closes, chans int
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
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync" || p == "sync/atomic" || p == "context" {
				t.Errorf("%s imports %q: signal by closing a channel alone", e.Name(), p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SendStmt:
				t.Errorf("%s sends on a channel: the spec allows no sends", e.Name())
			case *ast.ChanType:
				chans++
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "close" {
					closes++
				}
			}
			return true
		})
	}
	if chans == 0 {
		t.Error("found no channel: the spec asks Open to close a channel that Wait receives from")
	}
	if closes == 0 {
		t.Error("found no close: the spec asks Open to close a channel that Wait receives from")
	}
}
