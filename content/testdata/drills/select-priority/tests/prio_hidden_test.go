package prio

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// next calls Next in a new goroutine and waits up to a minute for it.
func next(t *testing.T, high, low chan string) (string, bool) {
	t.Helper()
	res := make(chan string, 1)
	go func() { res <- Next(high, low) }()
	select {
	case v := <-res:
		return v, true
	case <-time.After(time.Minute):
		return "", false
	}
}

func TestHighWinsWhenBothAreReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 50
		high, low := make(chan string, n), make(chan string, n)
		for i := range n {
			high <- fmt.Sprint("high ", i)
			low <- fmt.Sprint("low ", i)
		}
		for i := range n {
			v, ok := next(t, high, low)
			if !ok {
				t.Fatal("Next blocked with values ready on both channels")
			}
			if want := fmt.Sprint("high ", i); v != want {
				t.Fatalf("call %d: Next = %q with values ready on both channels, want %q: a value ready on high wins", i, v, want)
			}
		}
		for i := range n {
			v, ok := next(t, high, low)
			if !ok {
				t.Fatal("Next blocked with values ready on low")
			}
			if want := fmt.Sprint("low ", i); v != want {
				t.Fatalf("with high empty, Next = %q, want %q", v, want)
			}
		}
	})
}

func TestNextWaitsForWhicheverComesFirst(t *testing.T) {
	if hasLoop(t) {
		t.Fatal("Next has a loop, so this test can't run (a polling loop would spin for ever): look at high once, then block in one select")
	}
	synctest.Test(t, func(t *testing.T) {
		// Buffered so the sender never blocks, whatever Next does.
		high, low := make(chan string, 1), make(chan string, 1)
		sent := make(chan struct{})
		defer func() { <-sent }()
		go func() {
			defer close(sent)
			time.Sleep(2 * time.Second)
			low <- "low"
			time.Sleep(3 * time.Second)
			high <- "high"
		}()
		start := time.Now()
		v, ok := next(t, high, low)
		if !ok {
			t.Fatal("Next didn't return when a value arrived on low (high was empty)")
		}
		if v != "low" || time.Since(start) != 2*time.Second {
			t.Errorf("Next = %q after %v, want \"low\" after 2s, when it was sent", v, time.Since(start))
		}
		v, ok = next(t, high, low)
		if !ok {
			t.Error("Next didn't return when a value arrived on high: while waiting, wait on both channels")
			low <- "unblock"
			return
		}
		if v != "high" || time.Since(start) != 5*time.Second {
			t.Errorf("Next = %q after %v, want \"high\" after 5s, when it was sent", v, time.Since(start))
		}
	})
}

func TestNextChecksHighThenBlocks(t *testing.T) {
	selects := 0
	inspect(t, func(name string, n ast.Node) {
		if _, ok := n.(*ast.SelectStmt); ok {
			selects++
		}
	})
	if hasLoop(t) {
		t.Error("Next loops: look at high once without blocking, then block in one select on both")
	}
	if selects < 2 {
		t.Errorf("Next has %d select statements, want 2: a non-blocking one on high, then a blocking one on both", selects)
	}
}

func hasLoop(t *testing.T) bool {
	t.Helper()
	loop := false
	inspect(t, func(name string, n ast.Node) {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loop = true
		}
	})
	return loop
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
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "time" {
				t.Errorf("%s imports \"time\": block in a select instead of polling", e.Name())
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if n != nil {
				visit(e.Name(), n)
			}
			return true
		})
	}
}
