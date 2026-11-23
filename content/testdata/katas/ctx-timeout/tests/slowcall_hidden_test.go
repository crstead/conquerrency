package slowcall

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestFastCallReturnsItsResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		v, err := Call(context.Background(), 2*time.Second, func() (int, error) {
			time.Sleep(time.Second)
			return 42, nil
		})
		if v != 42 || err != nil {
			t.Errorf("a 1s call with a 2s timeout: Call = %d, %v; want 42, nil", v, err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("Call returned after %v, want 1s (when slow returned)", d)
		}
	})
}

func TestFastCallReturnsItsError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		boom := errors.New("boom")
		v, err := Call(context.Background(), time.Second, func() (int, error) { return 7, boom })
		if v != 7 || err != boom {
			t.Errorf("Call = %d, %v; want slow's own result: 7, %v", v, err, boom)
		}
	})
}

func TestTimeoutGivesUpWithoutWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var finished atomic.Bool
		start := time.Now()
		v, err := Call(context.Background(), time.Second, func() (int, error) {
			time.Sleep(5 * time.Second)
			finished.Store(true)
			return 42, nil
		})
		if d := time.Since(start); d != time.Second {
			t.Errorf("with a 1s timeout and a 5s call, Call returned after %v, want 1s", d)
		}
		if v != 0 || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Call after the timeout = %d, %v; want 0, context.DeadlineExceeded (ctx.Err())", v, err)
		}

		// Let the abandoned call finish; its goroutine must then exit.
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if finished.Load() && stuckSending() {
			t.Error("after Call gave up and slow then returned, the goroutine running slow stayed blocked for good sending a result nobody receives, so it never exits")
		}
	})
}

func TestCallerCancelEndsTheCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(time.Second, cancel)
		start := time.Now()
		v, err := Call(ctx, time.Minute, func() (int, error) {
			time.Sleep(5 * time.Second)
			return 42, nil
		})
		if d := time.Since(start); d != time.Second {
			t.Errorf("the caller cancelled ctx after 1s, but Call returned after %v, want 1s", d)
		}
		if v != 0 || !errors.Is(err, context.Canceled) {
			t.Errorf("Call after the caller cancelled = %d, %v; want 0, context.Canceled (the caller's ctx ended the call before the 1m timeout)", v, err)
		}
		time.Sleep(5 * time.Second)
	})
}

// stuckSending reports whether some goroutine started by Call is blocked
// on a channel send.
func stuckSending() bool {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		if strings.Contains(g, "[chan send") && strings.Contains(g, ".Call.func") {
			return true
		}
	}
	return false
}

func TestCallUsesWithTimeout(t *testing.T) {
	var withTimeout, deferStmt, timer bool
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
			switch n := n.(type) {
			case *ast.DeferStmt:
				deferStmt = true
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok {
					switch {
					case id.Name == "context" && n.Sel.Name == "WithTimeout":
						withTimeout = true
					case id.Name == "time" && (n.Sel.Name == "After" || n.Sel.Name == "NewTimer" || n.Sel.Name == "AfterFunc"):
						timer = true
					}
				}
			}
			return true
		})
	}
	if !withTimeout {
		t.Error("make the deadline with context.WithTimeout")
	}
	if !deferStmt {
		t.Error("defer the cancel function that context.WithTimeout returns")
	}
	if timer {
		t.Error("use the context's deadline and Done channel, not a timer of your own")
	}
}
