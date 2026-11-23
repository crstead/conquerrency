package idle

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

// feed sends 1, 2, 3, … on the returned channel at the given times after
// now, then closes it at closeAt (if closeAt > 0). It gives up sending
// once the test ends.
func feed(t *testing.T, at []time.Duration, closeAt time.Duration) <-chan int {
	in := make(chan int)
	quit := make(chan struct{})
	t.Cleanup(func() { close(quit) })
	start := time.Now()
	sleep := func(until time.Duration) bool {
		select {
		case <-time.After(until - time.Since(start)):
			return true
		case <-quit:
			return false
		}
	}
	go func() {
		for i, d := range at {
			if !sleep(d) {
				return
			}
			select {
			case in <- i + 1:
			case <-quit:
				return
			}
		}
		if closeAt > 0 && sleep(closeAt) {
			close(in)
		}
	}()
	return in
}

func secs(ss ...float64) []time.Duration {
	var ds []time.Duration
	for _, s := range ss {
		ds = append(ds, time.Duration(s*float64(time.Second)))
	}
	return ds
}

func check(t *testing.T, in <-chan int, idle time.Duration, want []int, wantTimedOut bool, wantAfter time.Duration, what string) {
	t.Helper()
	start := time.Now()
	got, timedOut := ReadUntilIdle(in, idle)
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
	if timedOut != wantTimedOut {
		t.Errorf("%s: timedOut = %v, want %v", what, timedOut, wantTimedOut)
	}
	if d := time.Since(start); d != wantAfter {
		t.Errorf("%s: ReadUntilIdle returned after %v, want %v", what, d, wantAfter)
	}
}

func TestEachValueRestartsTheIdlePeriod(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := feed(t, secs(1, 2, 3), 0)
		check(t, in, 2*time.Second, []int{1, 2, 3}, true, 5*time.Second,
			"values at 1s, 2s, 3s with idle = 2s (Reset the timer after each value)")
	})
}

func TestManyResets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var at []float64
		var want []int
		for i := range 10 {
			at = append(at, 1.5*float64(i+1))
			want = append(want, i+1)
		}
		in := feed(t, secs(at...), 0)
		check(t, in, 2*time.Second, want, true, 17*time.Second,
			"10 values 1.5s apart with idle = 2s")
	})
}

func TestStopsAtFirstGap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := feed(t, secs(1, 4), 0)
		check(t, in, 2*time.Second, []int{1}, true, 3*time.Second,
			"values at 1s and 4s with idle = 2s")
	})
}

func TestClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := feed(t, secs(1, 2), 3*time.Second)
		check(t, in, 2*time.Second, []int{1, 2}, false, 3*time.Second,
			"values at 1s and 2s, closed at 3s, idle = 2s")
	})
}

func TestIdleStraightAway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := feed(t, nil, 0)
		check(t, in, time.Second, nil, true, time.Second, "no values, idle = 1s")
	})
}

func TestUsesOneResetTimer(t *testing.T) {
	calls := map[string]bool{}
	newTimerInLoop := false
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
		var visit func(n ast.Node, inLoop bool)
		visit = func(n ast.Node, inLoop bool) {
			ast.Inspect(n, func(m ast.Node) bool {
				switch m := m.(type) {
				case *ast.ForStmt:
					if m != n {
						visit(m.Body, true)
						return false
					}
				case *ast.RangeStmt:
					if m != n {
						visit(m.Body, true)
						return false
					}
				case *ast.CallExpr:
					if sel, ok := m.Fun.(*ast.SelectorExpr); ok {
						name := sel.Sel.Name
						if id, ok := sel.X.(*ast.Ident); ok && id.Name == "time" {
							name = "time." + name
							if name == "time.NewTimer" && inLoop {
								newTimerInLoop = true
							}
						}
						calls[name] = true
					}
				}
				return true
			})
		}
		visit(f, false)
	}
	if !calls["time.NewTimer"] {
		t.Error("make the timer with time.NewTimer, once, before the loop")
	}
	if newTimerInLoop {
		t.Error("time.NewTimer is called inside the loop: make one timer before the loop and Reset it")
	}
	if !calls["Reset"] {
		t.Error("Reset the timer after each value")
	}
	if !calls["Stop"] {
		t.Error("stop the timer when you return (defer t.Stop())")
	}
	for _, bad := range []string{"time.After", "time.Sleep", "time.AfterFunc", "time.Tick", "time.NewTicker"} {
		if calls[bad] {
			t.Errorf("don't use %s: one timer, Reset after each value, is the whole mechanism", bad)
		}
	}
}
