package ticker

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// ticks records when each tick happened, relative to start.
type ticks struct {
	mu    sync.Mutex
	start time.Time
	at    []time.Duration
}

func (tk *ticks) tick() {
	tk.mu.Lock()
	defer tk.mu.Unlock()
	tk.at = append(tk.at, time.Since(tk.start))
}

func (tk *ticks) times() []time.Duration {
	tk.mu.Lock()
	defer tk.mu.Unlock()
	return slices.Clone(tk.at)
}

func TestTicksEveryInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tk := ticks{start: time.Now()}
		stop := Every(time.Second, tk.tick)
		if d := time.Since(tk.start); d != 0 {
			t.Errorf("Every took %v to return: it should start the loop and return at once", d)
		}
		time.Sleep(3500 * time.Millisecond)
		stop()
		want := []time.Duration{time.Second, 2 * time.Second, 3 * time.Second}
		if got := tk.times(); !slices.Equal(got, want) {
			t.Errorf("with d = 1s, stopped at 3.5s, ticks came at %v; want %v", got, want)
		}
	})
}

func TestNoTickAfterStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tk := ticks{start: time.Now()}
		stop := Every(time.Second, tk.tick)
		time.Sleep(2500 * time.Millisecond)
		stop()
		n := len(tk.times())
		time.Sleep(time.Minute)
		synctest.Wait()
		if got := tk.times(); len(got) != n {
			t.Errorf("%d ticks ran after stop returned (at %v): the loop should have ended", len(got)-n, got[n:])
		}
	})
}

func TestStopWaitsForATickInProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		running := false
		stop := Every(10*time.Second, func() {
			mu.Lock()
			running = true
			mu.Unlock()
			time.Sleep(time.Second)
			mu.Lock()
			running = false
			mu.Unlock()
		})
		time.Sleep(10500 * time.Millisecond) // halfway through the first tick
		begin := time.Now()
		stop()
		mu.Lock()
		r := running
		mu.Unlock()
		if r {
			t.Error("stop returned while a tick was still running: wait until the loop has exited")
		}
		if d := time.Since(begin); d != 500*time.Millisecond {
			t.Errorf("stop, called halfway through a 1s tick, returned after %v; want 500ms (when the tick finished)", d)
		}
	})
}

func TestEveryUsesAStoppedTicker(t *testing.T) {
	calls := map[string]bool{}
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
			if call, ok := n.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					name := sel.Sel.Name
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "time" {
						name = "time." + name
					}
					calls[name] = true
				}
			}
			return true
		})
	}
	if !calls["time.NewTicker"] {
		t.Error("make the loop's ticks with time.NewTicker")
	}
	if !calls["Stop"] {
		t.Error("stop the ticker (defer ticker.Stop()) when the loop exits")
	}
	for _, bad := range []string{"time.Tick", "time.Sleep", "time.After"} {
		if calls[bad] {
			t.Errorf("don't use %s: a ticker plus a done channel lets stop end the loop at once", bad)
		}
	}
}
