package lazy

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewIsLazy(t *testing.T) {
	New(
		func() *Conn { t.Error("New called dial: wait for the first Conn call"); return nil },
		func() map[string]string { t.Error("New called loadConfig: wait for the first Config call"); return nil },
	)
}

// gate is a slow setup function: it counts its calls, closes entered on
// the first, and blocks until release is closed.
type gate struct {
	calls            atomic.Int32
	entered, release chan struct{}
}

func newGate() *gate {
	return &gate{entered: make(chan struct{}), release: make(chan struct{})}
}

func (g *gate) enter() {
	if g.calls.Add(1) == 1 {
		close(g.entered)
	}
	<-g.release
}

// waitEntered waits for the first call of the setup function, named
// what; first is closed if the first caller returns before calling it.
func (g *gate) waitEntered(t *testing.T, what string, first <-chan struct{}) {
	t.Helper()
	select {
	case <-g.entered:
	case <-first:
		t.Fatalf("the first call returned without calling %s", what)
	case <-time.After(5 * time.Second):
		t.Fatalf("the first call never called %s", what)
	}
}

// concurrently calls get once, waits until it is inside the setup
// function, then calls it n-1 more times while the setup is still
// running. It checks that none of those calls return before the setup
// does, then releases it and returns all n results.
func concurrently[T any](t *testing.T, g *gate, what string, n int, get func() T) []T {
	t.Helper()
	got := make([]T, n)
	var wg sync.WaitGroup
	defer wg.Wait()
	first := make(chan struct{})
	wg.Go(func() { got[0] = get(); close(first) })
	g.waitEntered(t, what, first)
	var returned atomic.Int32
	for i := 1; i < n; i++ {
		wg.Go(func() { got[i] = get(); returned.Add(1) })
	}
	time.Sleep(20 * time.Millisecond)
	if r := returned.Load(); r != 0 {
		t.Errorf("%d calls returned while the first %s was still running: they should wait for it", r, what)
	}
	close(g.release)
	wg.Wait()
	return got
}

func TestConnDialsOnceForConcurrentCallers(t *testing.T) {
	g := newGate()
	c := New(func() *Conn {
		g.enter()
		return &Conn{Addr: "db:5432"}
	}, func() map[string]string { return nil })

	const n = 10
	conns := concurrently(t, g, "dial", n, c.Conn)
	if d := g.calls.Load(); d != 1 {
		t.Fatalf("%d overlapping Conn calls called dial %d times, want once", n, d)
	}
	if conns[0] == nil || conns[0].Addr != "db:5432" {
		t.Fatalf("Conn() = %v, want the connection dial returned", conns[0])
	}
	for i, conn := range conns {
		if conn != conns[0] {
			t.Fatalf("Conn call %d returned %p, call 0 returned %p: every caller should get the same connection", i, conn, conns[0])
		}
	}
	if conn := c.Conn(); conn != conns[0] || g.calls.Load() != 1 {
		t.Errorf("a later Conn call returned %p (earlier calls: %p), with dial called %d times in all; want the same connection and dial called once",
			conn, conns[0], g.calls.Load())
	}
}

func TestConfigLoadsOnceForConcurrentCallers(t *testing.T) {
	g := newGate()
	c := New(func() *Conn { return nil }, func() map[string]string {
		g.enter()
		return map[string]string{"region": "eu"}
	})

	const n = 10
	got := concurrently(t, g, "loadConfig", n, c.Config)
	if l := g.calls.Load(); l != 1 {
		t.Fatalf("%d overlapping Config calls called loadConfig %d times, want once", n, l)
	}
	for i, cfg := range got {
		if cfg["region"] != "eu" {
			t.Fatalf("Config call %d returned %v, want the settings loadConfig returned", i, cfg)
		}
	}
	c.Config()
	if l := g.calls.Load(); l != 1 {
		t.Error("a later Config call called loadConfig again")
	}
}

func TestClientsAreIndependent(t *testing.T) {
	var dials, loads atomic.Int32
	mk := func() *Client {
		return New(
			func() *Conn { dials.Add(1); return &Conn{} },
			func() map[string]string { loads.Add(1); return map[string]string{} },
		)
	}
	a, b := mk(), mk()
	a.Conn()
	a.Config()
	b.Conn()
	b.Config()
	if d, l := dials.Load(), loads.Load(); d != 2 || l != 2 {
		t.Errorf("two Clients dialled %d times and loaded %d times, want 2 each: each Client should dial and load for itself", d, l)
	}
}

func TestClientUsesOnceAndOnceValue(t *testing.T) {
	var once, onceValue, do bool
	inspect(t, func(name string, n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" {
				switch n.Sel.Name {
				case "Once":
					once = true
				case "OnceValue":
					onceValue = true
				case "Mutex", "RWMutex":
					t.Errorf("%s uses sync.%s: let sync.Once and sync.OnceValue do the locking", name, n.Sel.Name)
				}
			}
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Do" {
				do = true
			}
		}
	})
	if !once || !do {
		t.Error("found no sync.Once, or no call to Do: the spec asks Conn to use a sync.Once field and its Do method")
	}
	if !onceValue {
		t.Error("found no sync.OnceValue: the spec asks Config to use a function made by it")
	}
}

// inspect walks the package's own (non-test) source files.
func inspect(t *testing.T, visit func(file string, n ast.Node)) {
	t.Helper()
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
			if n != nil {
				visit(e.Name(), n)
			}
			return true
		})
	}
}
