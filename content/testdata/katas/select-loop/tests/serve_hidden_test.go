package serve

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

// First, so that a busy-waiting loop is reported before it hangs the
// timing tests below.
func TestServeBlocksInOneSelect(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	selects := 0
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectStmt:
				selects++
			case *ast.CommClause:
				if n.Comm == nil {
					t.Error("the select has a default case: the loop should block until an input or quit is ready, not spin")
				}
			case *ast.GoStmt:
				t.Error("starts a goroutine: one loop on the calling goroutine handles every input")
			}
			return true
		})
	}
	if selects == 0 {
		t.Error("no select statement: wait on nums, words and quit at once with select")
	}
}

type result struct {
	sum int
	got []string
}

type server struct {
	nums  chan int
	words chan string
	quit  chan struct{}
	done  chan result
}

// startServe runs Serve on its own goroutine.
func startServe() *server {
	s := &server{make(chan int), make(chan string), make(chan struct{}), make(chan result, 1)}
	go func() {
		sum, got := Serve(s.nums, s.words, s.quit)
		s.done <- result{sum, got}
	}()
	return s
}

func send[T any](t *testing.T, ch chan<- T, v T, input string) {
	t.Helper()
	select {
	case ch <- v:
	case <-time.After(time.Minute):
		t.Fatalf("Serve didn't take %v from %s within a minute: it should wait on every input at once", v, input)
	}
}

// stop closes quit and returns Serve's results.
func (s *server) stop(t *testing.T) result {
	t.Helper()
	close(s.quit)
	select {
	case r := <-s.done:
		return r
	case <-time.After(time.Minute):
		t.Fatal("Serve didn't return within a minute of quit being closed")
		return result{}
	}
}

func TestServeHandlesInputsInAnyOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := startServe()
		send(t, s.words, "a", "words")
		send(t, s.nums, 1, "nums")
		send(t, s.nums, 2, "nums")
		send(t, s.words, "b", "words")
		send(t, s.words, "", "words")
		send(t, s.words, "c", "words")
		send(t, s.nums, 39, "nums")
		r := s.stop(t)
		if r.sum != 42 {
			t.Errorf("sum = %d, want 42 (1 + 2 + 39)", r.sum)
		}
		if want := []string{"a", "b", "", "c"}; !slices.Equal(r.got, want) {
			t.Errorf("words = %q, want %q", r.got, want)
		}
	})
}

func TestServeOnlyWords(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := startServe()
		for _, w := range []string{"x", "y", "z"} {
			send(t, s.words, w, "words")
		}
		r := s.stop(t)
		if r.sum != 0 || !slices.Equal(r.got, []string{"x", "y", "z"}) {
			t.Errorf("Serve = %d, %q; want 0, [\"x\" \"y\" \"z\"]", r.sum, r.got)
		}
	})
}

func TestServeQuitsWhenIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := startServe()
		send(t, s.nums, 5, "nums")
		time.Sleep(10 * time.Second)
		start := time.Now()
		r := s.stop(t)
		if d := time.Since(start); d != 0 {
			t.Errorf("Serve returned %v after quit was closed, want at once", d)
		}
		if r.sum != 5 || len(r.got) != 0 {
			t.Errorf("Serve = %d, %q; want 5 and no words", r.sum, r.got)
		}
	})
}

func TestServeQuitsWithNoInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := startServe().stop(t)
		if r.sum != 0 || len(r.got) != 0 {
			t.Errorf("Serve with no input = %d, %q; want 0 and no words", r.sum, r.got)
		}
	})
}
