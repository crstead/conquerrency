package debounce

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
	"time"
)

type event struct {
	at time.Duration
	v  string
}

type call struct {
	at time.Duration
	v  string
}

func (c call) String() string { return fmt.Sprintf("%q at %v", c.v, c.at) }

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

// run feeds events to Debounce with quiet = 1s, closes in at closeAt, and
// returns the calls of f made before Debounce returned, and when it did.
func run(t *testing.T, events []event, closeAt time.Duration) (calls []call, returned time.Duration) {
	t.Helper()
	start := time.Now()
	in := make(chan string)
	quit := make(chan struct{})
	defer close(quit)
	go func() {
		for _, e := range events {
			select {
			case <-time.After(e.at - time.Since(start)):
			case <-quit:
				return
			}
			select {
			case in <- e.v:
			case <-quit:
				return
			}
		}
		select {
		case <-time.After(closeAt - time.Since(start)):
			close(in)
		case <-quit:
		}
	}()

	var mu sync.Mutex
	done := make(chan struct{})
	go func() {
		defer close(done)
		Debounce(in, time.Second, func(v string) {
			mu.Lock()
			defer mu.Unlock()
			calls = append(calls, call{time.Since(start), v})
		})
	}()
	select {
	case <-done:
	case <-time.After(time.Hour):
		t.Fatal("Debounce still hadn't returned an hour after in was closed")
	}
	returned = time.Since(start)
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(calls), returned
}

func expect(t *testing.T, what string, events []event, closeAt time.Duration, want []call) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		got, returned := run(t, events, closeAt)
		if !slices.Equal(got, want) {
			t.Errorf("%s, quiet = 1s: f was called with %v, want %v", what, got, want)
		}
		if returned != closeAt {
			t.Errorf("%s: Debounce returned at %v, want %v (when in was closed)", what, returned, closeAt)
		}
	})
}

func TestOneBurst(t *testing.T) {
	expect(t, "events at 0s, 0.5s, 1s",
		[]event{{0, "a"}, {ms(500), "b"}, {ms(1000), "c"}}, 10*time.Second,
		[]call{{ms(2000), "c"}})
}

func TestTwoBursts(t *testing.T) {
	expect(t, "events at 0s, 0.5s, then 3s, 3.2s",
		[]event{{0, "a"}, {ms(500), "b"}, {ms(3000), "c"}, {ms(3200), "d"}}, 10*time.Second,
		[]call{{ms(1500), "b"}, {ms(4200), "d"}})
}

func TestSpacedEvents(t *testing.T) {
	expect(t, "events at 0s, 2s, 4s",
		[]event{{0, "a"}, {ms(2000), "b"}, {ms(4000), "c"}}, 10*time.Second,
		[]call{{ms(1000), "a"}, {ms(3000), "b"}, {ms(5000), "c"}})
}

func TestLongBurst(t *testing.T) {
	var events []event
	for i := range 11 {
		events = append(events, event{ms(500 * i), fmt.Sprint(i)})
	}
	expect(t, "events every 0.5s from 0s to 5s",
		events, 10*time.Second,
		[]call{{ms(6000), "10"}})
}

func TestNothingBeforeTheFirstEvent(t *testing.T) {
	expect(t, "a first event at 3s",
		[]event{{ms(3000), "a"}}, 10*time.Second,
		[]call{{ms(4000), "a"}})
}

func TestFlushOnClose(t *testing.T) {
	expect(t, "events at 0s, 0.5s, closed at 1s (call f at once for an event still waiting)",
		[]event{{0, "a"}, {ms(500), "b"}}, time.Second,
		[]call{{ms(1000), "b"}})
}

func TestCloseWithNothingWaiting(t *testing.T) {
	expect(t, "an event at 0s, closed at 5s",
		[]event{{0, "a"}}, 5*time.Second,
		[]call{{ms(1000), "a"}})
}

func TestCloseStraightAway(t *testing.T) {
	expect(t, "no events, closed at once", nil, 0, nil)
}

func TestUsesOneResetTimer(t *testing.T) {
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
			if c, ok := n.(*ast.CallExpr); ok {
				if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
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
	if !calls["time.NewTimer"] {
		t.Error("make one timer with time.NewTimer")
	}
	if !calls["Reset"] {
		t.Error("Reset the timer on each event")
	}
	if !calls["Stop"] {
		t.Error("stop the timer when you return")
	}
	for _, bad := range []string{"time.After", "time.AfterFunc", "time.Sleep", "time.Tick", "time.NewTicker"} {
		if calls[bad] {
			t.Errorf("don't use %s: one timer, Reset on each event, inside Debounce's own select loop", bad)
		}
	}
}
