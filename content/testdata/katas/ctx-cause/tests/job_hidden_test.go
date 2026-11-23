package job

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errShutdown = errors.New("shutting down")
	errParent   = errors.New("parent gave up")
	errBoom     = errors.New("boom")
)

// untilDone is work that waits for its ctx to end and returns ctx.Err().
func untilDone(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// start calls Start, failing the test if it doesn't return at once.
func start(t *testing.T, parent context.Context, timeout time.Duration, work func(context.Context) error) *Job {
	t.Helper()
	begin := time.Now()
	j := Start(parent, timeout, work)
	if d := time.Since(begin); d != 0 {
		t.Fatalf("Start took %v to return: run work in a goroutine and return at once", d)
	}
	return j
}

// wait calls Wait and checks it returned want after d.
func wait(t *testing.T, j *Job, d time.Duration, want error, what string) {
	t.Helper()
	begin := time.Now()
	err := j.Wait()
	if !errors.Is(err, want) {
		t.Errorf("%s: Wait = %v, want %v", what, err, want)
	}
	if got := time.Since(begin); got != d {
		t.Errorf("%s: Wait returned after %v, want %v (when work returned)", what, got, d)
	}
}

func TestTimeoutCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var errAtEnd error
		j := start(t, context.Background(), 2*time.Second, func(ctx context.Context) error {
			<-ctx.Done()
			errAtEnd = ctx.Err()
			return ctx.Err()
		})
		wait(t, j, 2*time.Second, ErrTimeout, "after the 2s timeout")
		if !errors.Is(errAtEnd, context.DeadlineExceeded) {
			t.Errorf("when the timeout passed, work's ctx.Err() was %v, want context.DeadlineExceeded: use context.WithTimeoutCause", errAtEnd)
		}
	})
}

func TestStopCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := start(t, context.Background(), time.Minute, untilDone)
		time.AfterFunc(time.Second, func() { j.Stop(errShutdown) })
		wait(t, j, time.Second, errShutdown, "Stop(errShutdown) after 1s")
	})
}

func TestFirstStopWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := start(t, context.Background(), time.Minute, untilDone)
		j.Stop(errShutdown)
		j.Stop(errBoom)
		wait(t, j, 0, errShutdown, "Stop(errShutdown) then Stop(errBoom)")
	})
}

func TestParentCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancel := context.WithCancelCause(context.Background())
		j := start(t, parent, time.Minute, untilDone)
		time.AfterFunc(time.Second, func() { cancel(errParent) })
		wait(t, j, time.Second, errParent, "the parent cancelled with a cause after 1s")
	})
}

func TestParentCancelledWithoutCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancel := context.WithCancel(context.Background())
		j := start(t, parent, time.Minute, untilDone)
		time.AfterFunc(time.Second, cancel)
		wait(t, j, time.Second, context.Canceled, "the parent cancelled (no cause) after 1s")
	})
}

func TestWorkErrorAfterTimeoutBecomesCause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := start(t, context.Background(), time.Second, func(ctx context.Context) error {
			time.Sleep(3 * time.Second) // ignores ctx
			return errBoom
		})
		wait(t, j, 3*time.Second, ErrTimeout, "work failed at 3s, after the 1s timeout had ended its ctx")
	})
}

func TestOwnErrorKeptAndContextReleased(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var workCtx context.Context
		j := start(t, context.Background(), time.Minute, func(ctx context.Context) error {
			workCtx = ctx
			time.Sleep(time.Second)
			return errBoom
		})
		wait(t, j, time.Second, errBoom, "work failed on its own at 1s, before anything ended its ctx")
		if workCtx != nil && workCtx.Err() == nil {
			t.Error("after work returned, its ctx was still live: cancel both contexts once work returns, to free them")
		}
	})
}

func TestNilResultWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := start(t, context.Background(), time.Second, func(ctx context.Context) error {
			<-ctx.Done()
			return nil
		})
		wait(t, j, time.Second, nil, "work returned nil after its ctx timed out")
	})
}

func TestStopAfterWorkReturned(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := start(t, context.Background(), time.Minute, func(ctx context.Context) error {
			time.Sleep(time.Second)
			return nil
		})
		wait(t, j, time.Second, nil, "work returned nil at 1s")
		j.Stop(errShutdown)
		if err := j.Wait(); err != nil {
			t.Errorf("Stop after work had returned changed Wait's result to %v, want it still nil", err)
		}
	})
}

func TestWaitRepeats(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := start(t, context.Background(), time.Second, untilDone)
		wait(t, j, time.Second, ErrTimeout, "first Wait")
		wait(t, j, 0, ErrTimeout, "second Wait")
	})
}

func TestUsesCauseFunctions(t *testing.T) {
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
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok {
					calls[id.Name+"."+sel.Sel.Name] = true
				}
			}
			return true
		})
	}
	for _, want := range []string{"context.WithCancelCause", "context.WithTimeoutCause", "context.Cause"} {
		if !calls[want] {
			t.Errorf("use %s", want)
		}
	}
	for _, bad := range []string{"time.After", "time.AfterFunc", "time.NewTimer", "time.Sleep", "context.AfterFunc"} {
		if calls[bad] {
			t.Errorf("don't use %s: the timeout belongs in the context, via context.WithTimeoutCause", bad)
		}
	}
}
