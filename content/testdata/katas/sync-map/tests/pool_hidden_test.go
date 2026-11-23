package pool

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
)

// builder is a build function that counts its calls per address.
type builder struct {
	mu    sync.Mutex
	calls map[string]int
}

func (b *builder) build(addr string) *Conn {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.calls == nil {
		b.calls = map[string]int{}
	}
	b.calls[addr]++
	return &Conn{Addr: addr}
}

func (b *builder) n(addr string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.calls[addr]
}

func TestGetBuildsOnceThenHits(t *testing.T) {
	var b builder
	p := New(b.build)
	first := p.Get("db:5432")
	if first == nil || first.Addr != "db:5432" {
		t.Fatalf("Get(\"db:5432\") = %v, want the connection build made", first)
	}
	for range 3 {
		if c := p.Get("db:5432"); c != first {
			t.Fatalf("a later Get returned %p, the first returned %p: every Get should share the stored connection", c, first)
		}
	}
	if n := b.n("db:5432"); n != 1 {
		t.Errorf("4 Gets of one address called build %d times, want once: Load first, and don't build on a hit", n)
	}
	other := p.Get("cache:6379")
	if other == nil || other == first || other.Addr != "cache:6379" {
		t.Errorf("Get(\"cache:6379\") = %v, want its own new connection", other)
	}
}

func TestRacingGetsShareTheFirstStored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Each build call blocks until the test releases it.
		var (
			mu       sync.Mutex
			releases []chan struct{}
			racing   = true
		)
		p := New(func(addr string) *Conn {
			mu.Lock()
			r := racing
			mu.Unlock()
			if !r {
				return &Conn{Addr: addr}
			}
			release := make(chan struct{})
			mu.Lock()
			releases = append(releases, release)
			mu.Unlock()
			<-release
			return &Conn{Addr: addr}
		})
		builds := func() int { mu.Lock(); defer mu.Unlock(); return len(releases) }
		release := func(i int) { mu.Lock(); defer mu.Unlock(); close(releases[i]) }

		var a, b *Conn
		aDone, bDone := make(chan struct{}), make(chan struct{})
		go func() { a = p.Get("db"); close(aDone) }()
		synctest.Wait()
		go func() { b = p.Get("db"); close(bDone) }()
		synctest.Wait()

		switch builds() {
		case 2:
			// Both missed and are building: let the first one store.
			release(0)
			<-aDone
			release(1)
			<-bDone
		case 1:
			release(0)
			<-aDone
			<-bDone
		default:
			t.Fatalf("build called %d times for two Gets, want 1 or 2", builds())
		}
		mu.Lock()
		racing = false // later builds don't block
		mu.Unlock()
		if a == nil || a.Addr != "db" {
			t.Fatalf("Get(\"db\") = %v, want the connection build made", a)
		}
		if b != a {
			t.Fatal("two Gets that missed at the same time returned different connections: offer yours with LoadOrStore and return what it gives back, so the first one stored wins")
		}
		if c := p.Get("db"); c != a {
			t.Error("a later Get returned a different connection from the racing ones: the first one stored should stay")
		}
	})
}

func TestManyGoroutinesShareOneConn(t *testing.T) {
	var b builder
	p := New(b.build)
	const n = 50
	got := make([]*Conn, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { got[i] = p.Get(fmt.Sprint("host", i%5)) })
	}
	wg.Wait()
	for i, c := range got {
		if want := p.Get(fmt.Sprint("host", i%5)); c != want {
			t.Fatalf("Get(%q) in goroutine %d returned a different connection from the one stored", c.Addr, i)
		}
	}
}

func TestAddrs(t *testing.T) {
	var b builder
	p := New(b.build)
	if a := p.Addrs(); len(a) != 0 {
		t.Errorf("Addrs of an empty Pool = %q, want none", a)
	}
	for _, addr := range []string{"c", "a", "b", "a"} {
		p.Get(addr)
	}
	if got, want := p.Addrs(), []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("Addrs = %q, want %q (each stored address once, sorted)", got, want)
	}
}

func TestPoolUsesSyncMap(t *testing.T) {
	var syncMap, loadOrStore, rng bool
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
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "sync" {
				switch sel.Sel.Name {
				case "Map":
					syncMap = true
				case "Mutex", "RWMutex":
					t.Errorf("%s uses sync.%s: let sync.Map do the locking", e.Name(), sel.Sel.Name)
				}
			}
			switch sel.Sel.Name {
			case "LoadOrStore":
				loadOrStore = true
			case "Range":
				rng = true
			}
			return true
		})
	}
	if !syncMap {
		t.Error("no sync.Map: keep the connections in a sync.Map field")
	}
	if !loadOrStore {
		t.Error("no LoadOrStore: on a miss, offer the new connection with LoadOrStore")
	}
	if !rng {
		t.Error("no Range: Addrs should walk the map with Range")
	}
}
