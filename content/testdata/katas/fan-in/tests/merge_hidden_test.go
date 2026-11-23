package merge

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// step is one thing an input does: wait, then send v (or close, if last).
type step struct {
	after time.Duration
	v     int
	close bool
}

// input runs steps on a new channel. It gives up when quit is closed, so a
// broken Merge doesn't leave it blocked.
func input(quit <-chan struct{}, steps ...step) <-chan int {
	ch := make(chan int)
	go func() {
		for _, s := range steps {
			select {
			case <-time.After(s.after):
			case <-quit:
				return
			}
			if s.close {
				close(ch)
				return
			}
			select {
			case ch <- s.v:
			case <-quit:
				return
			}
		}
	}()
	return ch
}

type received struct {
	v  int
	at time.Duration
}

// drain receives from out until it's closed, giving up after a minute.
// It returns what arrived, and when out was closed (or -1 if it wasn't).
func drain(t *testing.T, out <-chan int) ([]received, time.Duration) {
	t.Helper()
	if out == nil {
		t.Error("Merge returned a nil channel")
		return nil, -1
	}
	start := time.Now()
	var got []received
	timeout := time.After(time.Minute)
	for {
		select {
		case v, ok := <-out:
			if !ok {
				return got, time.Since(start)
			}
			got = append(got, received{v, time.Since(start)})
		case <-timeout:
			t.Error("the merged channel still wasn't closed a minute after every input was")
			return got, -1
		}
	}
}

func TestMergeForwardsEverythingInOrderPerInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quit := make(chan struct{})
		defer close(quit)
		const inputs, each = 3, 100
		var ins []<-chan int
		for i := range inputs {
			var steps []step
			for k := range each {
				steps = append(steps, step{v: i*1000 + k})
			}
			ins = append(ins, input(quit, append(steps, step{close: true})...))
		}
		got, _ := drain(t, Merge(ins...))
		next := make([]int, inputs)
		for _, r := range got {
			i, k := r.v/1000, r.v%1000
			if k != next[i] {
				t.Fatalf("from input %d, got value %d after %d: values from one input must come out in the order sent", i, k, next[i]-1)
			}
			next[i]++
		}
		for i, n := range next {
			if n != each {
				t.Errorf("got %d of the %d values sent on input %d", n, each, i)
			}
		}
	})
}

func TestMergeClosesAfterTheLastInputCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quit := make(chan struct{})
		defer close(quit)
		a := input(quit, step{v: 1}, step{after: time.Second, close: true})
		b := input(quit, step{after: 2 * time.Second, v: 2}, step{after: time.Second, close: true})
		got, closedAt := drain(t, Merge(a, b))
		if len(got) != 2 {
			t.Errorf("got %d values, want 2: one from each input", len(got))
		}
		if closedAt >= 0 && closedAt != 3*time.Second {
			t.Errorf("the merged channel was closed at %v, want 3s, when the last input closed", closedAt)
		}
	})
}

func TestMergeForwardsWhileOtherInputsAreIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		quit := make(chan struct{})
		defer close(quit)
		idle := input(quit, step{after: 5 * time.Second, close: true})
		busy := input(quit, step{after: time.Second, v: 7}, step{close: true})
		got, _ := drain(t, Merge(idle, busy))
		if len(got) != 1 || got[0].v != 7 {
			t.Fatalf("got %v, want just the value 7", got)
		}
		if got[0].at != time.Second {
			t.Errorf("a value sent at 1s on the second input came out at %v, while the first input was idle: forward from every input at the same time", got[0].at)
		}
	})
}

func TestMergeOfNothingIsClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, closedAt := drain(t, Merge[int]())
		if len(got) != 0 || closedAt != 0 {
			t.Errorf("Merge() gave %d values and was closed after %v (-1: not within a minute); want no values and a channel already closed", len(got), closedAt)
		}
	})
}

func TestMergeReturnsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int), make(chan int)
		var returned atomic.Bool
		go func() {
			out := Merge[int](a, b)
			returned.Store(true)
			if out != nil {
				for range out {
				}
			}
		}()
		synctest.Wait()
		if !returned.Load() {
			t.Error("Merge didn't return at once: it should hand back the channel and forward in the background")
		}
		close(a)
		close(b)
	})
}

func TestMergeClosesAfterAWaitGroup(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	calls := map[string]bool{}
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
				switch fn := c.Fun.(type) {
				case *ast.SelectorExpr:
					calls[fn.Sel.Name] = true
				case *ast.Ident:
					calls[fn.Name] = true
				}
			}
			return true
		})
	}
	if !calls["Wait"] || !calls["close"] {
		t.Error("track the forwarders with a sync.WaitGroup, and close the output once Wait returns")
	}
}
