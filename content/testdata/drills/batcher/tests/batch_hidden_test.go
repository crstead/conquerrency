package batch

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

type item struct {
	at time.Duration
	v  int
}

type flushed struct {
	at    time.Duration
	batch []int
}

func (f flushed) String() string { return fmt.Sprintf("%v at %v", f.batch, f.at) }

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

// run feeds items to Batch with maxWait = 1s, closes in at closeAt, and
// returns the flushes made before Batch returned, and when it returned.
// The flushed slices are kept as they were passed, not copied.
func run(t *testing.T, items []item, size int, closeAt time.Duration) (calls []flushed, returned time.Duration) {
	t.Helper()
	start := time.Now()
	in := make(chan int)
	quit := make(chan struct{})
	defer close(quit)
	go func() {
		for _, it := range items {
			select {
			case <-time.After(it.at - time.Since(start)):
			case <-quit:
				return
			}
			select {
			case in <- it.v:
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
		Batch(in, size, time.Second, func(b []int) {
			mu.Lock()
			defer mu.Unlock()
			calls = append(calls, flushed{time.Since(start), b})
		})
	}()
	select {
	case <-done:
	case <-time.After(time.Hour):
		t.Fatal("Batch still hadn't returned an hour after in was closed")
	}
	returned = time.Since(start)
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(calls), returned
}

func equal(a, b []flushed) bool {
	return slices.EqualFunc(a, b, func(x, y flushed) bool {
		return x.at == y.at && slices.Equal(x.batch, y.batch)
	})
}

func expect(t *testing.T, what string, items []item, size int, closeAt time.Duration, want []flushed) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		got, returned := run(t, items, size, closeAt)
		if !equal(got, want) {
			t.Errorf("%s, size = %d, maxWait = 1s: flush got %v, want %v", what, size, got, want)
		}
		if returned != closeAt {
			t.Errorf("%s: Batch returned at %v, want %v (when in was closed)", what, returned, closeAt)
		}
	})
}

// seq is n items numbered from 0, one every `every` from 0s.
func seq(n int, every time.Duration) []item {
	var items []item
	for i := range n {
		items = append(items, item{time.Duration(i) * every, i})
	}
	return items
}

func TestFullBatches(t *testing.T) {
	expect(t, "20 items at once", seq(20, 0), 10, 5*time.Second, []flushed{
		{0, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{0, []int{10, 11, 12, 13, 14, 15, 16, 17, 18, 19}},
	})
}

func TestFlushAfterMaxWait(t *testing.T) {
	expect(t, "items at 0s, 0.5s and 2s",
		[]item{{0, 1}, {ms(500), 2}, {ms(2000), 3}}, 10, 5*time.Second,
		[]flushed{{ms(1000), []int{1, 2}}, {ms(3000), []int{3}}})
}

func TestNothingBeforeTheFirstItem(t *testing.T) {
	expect(t, "a first item at 2.5s",
		[]item{{ms(2500), 1}}, 10, 5*time.Second,
		[]flushed{{ms(3500), []int{1}}})
}

// The wait counts from a batch's first item, so a steady trickle is still
// flushed every maxWait or so, not only once it stops.
func TestSteadyTrickle(t *testing.T) {
	expect(t, "an item every 0.4s from 0s to 4s", seq(11, ms(400)), 10, 10*time.Second, []flushed{
		{ms(1000), []int{0, 1, 2}},
		{ms(2200), []int{3, 4, 5}},
		{ms(3400), []int{6, 7, 8}},
		{ms(4600), []int{9, 10}},
	})
}

// After a batch is flushed for being full, the next batch gets its own
// maxWait from its own first item.
func TestFullBatchRestartsTheWait(t *testing.T) {
	expect(t, "items at 0s, 0.1s, 0.2s, then 0.9s",
		[]item{{0, 1}, {ms(100), 2}, {ms(200), 3}, {ms(900), 4}}, 3, 5*time.Second,
		[]flushed{{ms(200), []int{1, 2, 3}}, {ms(1900), []int{4}}})
}

func TestTailOnClose(t *testing.T) {
	expect(t, "items at 0s and 0.5s, closed at 0.7s",
		[]item{{0, 1}, {ms(500), 2}}, 10, ms(700),
		[]flushed{{ms(700), []int{1, 2}}})
}

func TestTailAfterFullBatches(t *testing.T) {
	expect(t, "7 items at once, closed at 0.1s", seq(7, 0), 3, ms(100), []flushed{
		{0, []int{0, 1, 2}},
		{0, []int{3, 4, 5}},
		{ms(100), []int{6}},
	})
}

func TestNoEmptyBatches(t *testing.T) {
	expect(t, "nothing, closed at 5s", nil, 10, 5*time.Second, nil)
	expect(t, "one item at 0s, closed at 5s", []item{{0, 1}}, 10, 5*time.Second,
		[]flushed{{ms(1000), []int{1}}})
	expect(t, "3 items at once, closed at 5s", seq(3, 0), 3, 5*time.Second,
		[]flushed{{0, []int{0, 1, 2}}})
}

func TestSizeOne(t *testing.T) {
	expect(t, "items at 0s and 0.5s", []item{{0, 1}, {ms(500), 2}}, 1, 2*time.Second,
		[]flushed{{0, []int{1}}, {ms(500), []int{2}}})
}

func TestUsesOneTimer(t *testing.T) {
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
		t.Error("start the timer with Reset when a batch gets its first item")
	}
	if !calls["Stop"] {
		t.Error("stop the timer when a batch is flushed early and when you return")
	}
	for _, bad := range []string{"time.After", "time.AfterFunc", "time.Sleep", "time.Tick", "time.NewTicker"} {
		if calls[bad] {
			t.Errorf("don't use %s: one timer, started by each batch's first item, inside Batch's own select loop", bad)
		}
	}
}
