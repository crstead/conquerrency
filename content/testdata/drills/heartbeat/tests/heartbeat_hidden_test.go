package heartbeat

import (
	"context"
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

// work calls Work, failing the test if it doesn't return at once with
// two channels.
func work(t *testing.T, ctx context.Context, in <-chan int, do func(int) int) (<-chan struct{}, <-chan int) {
	t.Helper()
	start := time.Now()
	beats, results := Work(ctx, time.Second, in, do)
	if d := time.Since(start); d != 0 {
		t.Fatalf("Work took %v to return: start the worker goroutine and return at once", d)
	}
	if beats == nil || results == nil {
		t.Fatalf("Work returned beats = %v, results = %v; want two non-nil channels", beats, results)
	}
	return beats, results
}

// recv receives from ch, failing the test if nothing comes for a minute.
func recv[T any](t *testing.T, ch <-chan T, what string) (T, bool) {
	t.Helper()
	select {
	case v, ok := <-ch:
		return v, ok
	case <-time.After(time.Minute):
		t.Fatalf("nothing arrived for a minute while waiting for %s", what)
		var zero T
		return zero, false
	}
}

// send sends v on in, failing the test if the worker doesn't take it.
func send(t *testing.T, in chan<- int, v int) {
	t.Helper()
	select {
	case in <- v:
	case <-time.After(time.Minute):
		t.Fatalf("the worker didn't take job %d from in within a minute", v)
	}
}

// closed checks that ch is closed, after draining anything buffered.
func closed[T any](t *testing.T, ch <-chan T, name string) {
	t.Helper()
	for range 2 {
		if _, ok := recv(t, ch, name+" to be closed"); !ok {
			return
		}
	}
	t.Errorf("%s wasn't closed when the worker exited", name)
}

func id(x int) int { return x }

func TestBeatsWhileIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		start := time.Now()
		beats, results := work(t, ctx, make(chan int), id)
		for i := 1; i <= 3; i++ {
			recv(t, beats, "a heartbeat")
			if d, want := time.Since(start), time.Duration(i)*time.Second; d != want {
				t.Fatalf("heartbeat %d came at %v, want %v (every 1s interval)", i, d, want)
			}
		}
		cancel()
		closed(t, beats, "beats")
		closed(t, results, "results")
	})
}

func TestSlowListenerDoesNotBlockTheWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		in := make(chan int)
		start := time.Now()
		beats, results := work(t, ctx, in, func(x int) int { return x * 10 })
		if c := cap(beats); c != 1 {
			t.Errorf("beats has a buffer of %d, want 1", c)
		}
		time.Sleep(5500 * time.Millisecond) // nobody reads beats
		send(t, in, 4)
		if r, _ := recv(t, results, "the result of job 4"); r != 40 {
			t.Errorf("result = %d, want 40", r)
		}
		if d := time.Since(start); d != 5500*time.Millisecond {
			t.Errorf("with nobody reading beats, a job sent at 5.5s was done at %v, want 5.5s: a listener that never reads beats held up the worker", d)
		}
		select {
		case <-beats:
		default:
			t.Error("after 5.5s with nobody listening, beats held no heartbeat, want one waiting in its buffer")
		}
		select {
		case <-beats:
			t.Error("a second heartbeat was waiting right after the first: beats should hold at most one")
		default:
		}
		recv(t, beats, "the next heartbeat")
		if d := time.Since(start); d != 6*time.Second {
			t.Errorf("the next heartbeat came at %v, want 6s", d)
		}
	})
}

func TestBeatsWhileWaitingToSendAResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		in := make(chan int)
		start := time.Now()
		beats, results := work(t, ctx, in, func(x int) int { return x + 1 })
		send(t, in, 7)
		// Nobody takes the result for now; the heartbeats must go on.
		for i := 1; i <= 3; i++ {
			recv(t, beats, "a heartbeat while the result waited to be taken (the send of a result needs the ticker case too)")
			if d, want := time.Since(start), time.Duration(i)*time.Second; d != want {
				t.Fatalf("while the result waited, heartbeat %d came at %v, want %v", i, d, want)
			}
		}
		if r, _ := recv(t, results, "the result of job 7"); r != 8 {
			t.Errorf("result = %d, want 8", r)
		}
	})
}

func TestQuietWhileInsideDo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		in := make(chan int)
		start := time.Now()
		beats, results := work(t, ctx, in, func(x int) int {
			time.Sleep(5 * time.Second)
			return x
		})

		var mu sync.Mutex
		var at []time.Duration
		listened := make(chan struct{})
		go func() {
			defer close(listened)
			for range beats {
				mu.Lock()
				at = append(at, time.Since(start))
				mu.Unlock()
			}
		}()

		time.Sleep(500 * time.Millisecond)
		send(t, in, 1) // do runs from 0.5s to 5.5s
		time.Sleep(6 * time.Second)
		recv(t, results, "the result")
		cancel()
		<-listened

		mu.Lock()
		defer mu.Unlock()
		for _, d := range at {
			if d > 500*time.Millisecond && d < 5500*time.Millisecond {
				t.Errorf("heartbeats came at %v, some while do was running (0.5s to 5.5s); want none then: a worker stuck in do goes quiet", at)
				return
			}
		}
		if !slices.ContainsFunc(at, func(d time.Duration) bool { return d >= 5500*time.Millisecond }) {
			t.Errorf("heartbeats came at %v: none once do had returned at 5.5s", at)
		}
	})
}

func TestResultsInOrderThenClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		beats, results := work(t, context.Background(), in, func(x int) int {
			time.Sleep(300 * time.Millisecond)
			return x * 10
		})
		go func() {
			defer close(in)
			for i := 1; i <= 5; i++ {
				in <- i
			}
		}()
		var got []int
		for {
			r, ok := recv(t, results, "the next result, or results to be closed")
			if !ok {
				break
			}
			got = append(got, r)
		}
		if want := []int{10, 20, 30, 40, 50}; !slices.Equal(got, want) {
			t.Errorf("results = %v, want %v", got, want)
		}
		closed(t, beats, "beats")
	})
}

func TestCancelWhileWaitingToSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		in := make(chan int)
		beats, results := work(t, ctx, in, id)
		send(t, in, 1)
		time.Sleep(2 * time.Second) // nobody takes the result
		cancel()
		synctest.Wait()
		select {
		case _, ok := <-results:
			if ok {
				t.Error("ctx was cancelled while the worker waited to send a result, but it went on waiting to send it instead of exiting")
			}
		default:
			t.Error("ctx was cancelled while the worker waited to send a result, but results wasn't closed")
		}
		closed(t, beats, "beats")
	})
}

func TestUsesAStoppedTicker(t *testing.T) {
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
		t.Error("time the heartbeats with time.NewTicker")
	}
	if !calls["Stop"] {
		t.Error("stop the ticker (defer ticker.Stop()) when the worker exits")
	}
	for _, bad := range []string{"time.Tick", "time.Sleep", "time.After", "time.AfterFunc"} {
		if calls[bad] {
			t.Errorf("don't use %s: one ticker in the worker's selects times the heartbeats", bad)
		}
	}
}
