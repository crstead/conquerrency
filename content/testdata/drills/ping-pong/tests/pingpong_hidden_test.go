package pingpong

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// goid returns the id of the calling goroutine, from its stack header.
func goid() string {
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	return strings.Fields(string(buf))[1]
}

func TestPlayTakesTurns(t *testing.T) {
	const n = 50
	// No lock: the handover over unbuffered channels must be what orders
	// these appends (the race detector checks it).
	var got []string
	var pongIDs []string
	caller := goid()
	Play(n, func(r int) {
		if id := goid(); id != caller {
			t.Errorf("ping(%d) ran on another goroutine: ping should run on the goroutine that called Play", r)
		}
		got = append(got, "ping "+strconv.Itoa(r))
	}, func(r int) {
		pongIDs = append(pongIDs, goid())
		got = append(got, "pong "+strconv.Itoa(r))
	})
	var want []string
	for r := range n {
		want = append(want, "ping "+strconv.Itoa(r), "pong "+strconv.Itoa(r))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("calls were %v, want ping(0), pong(0), ping(1), pong(1), … up to pong(%d)", got, n-1)
	}
	for _, id := range pongIDs {
		if id == caller {
			t.Fatal("pong ran on the goroutine that called Play: it should run on a goroutine Play starts")
		}
		if id != pongIDs[0] {
			t.Fatal("pong ran on more than one goroutine: start one goroutine for pong and keep it for every round")
		}
	}
}

func TestPlayNeverOverlapsTurns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 4
		var active atomic.Int32
		var lastPongDone atomic.Bool
		turn := func(name string) func(int) {
			return func(r int) {
				if active.Add(1) > 1 {
					t.Errorf("%s(%d) started while the other player's turn was still running", name, r)
				}
				time.Sleep(time.Second)
				active.Add(-1)
				if name == "pong" && r == n-1 {
					lastPongDone.Store(true)
				}
			}
		}
		start := time.Now()
		Play(n, turn("ping"), turn("pong"))
		if !lastPongDone.Load() {
			t.Errorf("Play returned before pong(%d) had returned", n-1)
		}
		if d, want := time.Since(start), 2*n*time.Second; d != want {
			t.Errorf("%d rounds of two 1s turns took %v, want %v: each turn should start as soon as the previous one ends", n, d, want)
		}
	})
}

func TestPlayZeroRounds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		Play(0, func(r int) { t.Errorf("ping(%d) called with n = 0", r) },
			func(r int) { t.Errorf("pong(%d) called with n = 0", r) })
	})
}

func TestPlayUsesUnbufferedChannels(t *testing.T) {
	sawGo, sawChan := false, false
	for _, f := range parseOwnFiles(t) {
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync" || p == "sync/atomic" {
				t.Errorf("imports %q: hand the turn over with unbuffered channels alone", p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GoStmt:
				sawGo = true
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "make" && len(n.Args) > 0 {
					if _, ok := n.Args[0].(*ast.ChanType); ok {
						sawChan = true
						if len(n.Args) > 1 && !isZero(n.Args[1]) {
							t.Errorf("make(chan …, %s) is buffered: use unbuffered channels, so each send waits for the other player", types.ExprString(n.Args[1]))
						}
					}
				}
			}
			return true
		})
	}
	if !sawGo {
		t.Error("no go statement: pong should run on a goroutine that Play starts")
	}
	if !sawChan {
		t.Error("no make(chan …): hand the turn over with unbuffered channels")
	}
}

func isZero(e ast.Expr) bool {
	lit, ok := e.(*ast.BasicLit)
	return ok && lit.Value == "0"
}

// parseOwnFiles parses the package's own (non-test) Go files.
func parseOwnFiles(t *testing.T) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	var files []*ast.File
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		files = append(files, f)
	}
	return files
}
