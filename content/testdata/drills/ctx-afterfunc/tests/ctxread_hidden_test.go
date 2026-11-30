package ctxread

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// pipe returns the two ends of a net.Pipe, closed when the test ends.
func pipe(t *testing.T) (conn, peer net.Conn) {
	conn, peer = net.Pipe()
	t.Cleanup(func() {
		conn.Close()
		peer.Close()
	})
	return conn, peer
}

// writeAfter writes s to peer after d.
func writeAfter(peer net.Conn, d time.Duration, s string) {
	go func() {
		time.Sleep(d)
		peer.Write([]byte(s))
	}()
}

// read calls Read and checks what it returned, and when.
func read(t *testing.T, ctx context.Context, conn net.Conn, wantData string, wantErr error, wantAfter time.Duration, what string) {
	t.Helper()
	buf := make([]byte, 64)
	begin := time.Now()
	n, err := Read(ctx, conn, buf)
	if got := string(buf[:n]); got != wantData || !errors.Is(err, wantErr) {
		t.Errorf("%s: Read = %q, %v; want %q, %v", what, got, err, wantData, wantErr)
	}
	if d := time.Since(begin); d != wantAfter {
		t.Errorf("%s: Read returned after %v, want %v", what, d, wantAfter)
	}
}

// usable checks that conn can still read data written to peer, with no
// deadline left over on it.
func usable(t *testing.T, conn, peer net.Conn, hint string) {
	t.Helper()
	writeAfter(peer, time.Second, "next")
	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		t.Error("after Read returned, the next conn.Read failed at once with a deadline error: a read deadline was left on conn; " + hint)
		time.Sleep(time.Minute) // let the writer reach Write; closing the pipe at cleanup ends it
		return
	}
	if got := string(buf[:n]); got != "next" || err != nil {
		t.Errorf("after Read returned, the next conn.Read = %q, %v; want \"next\", nil", got, err)
	}
}

func TestDataArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := pipe(t)
		writeAfter(peer, time.Second, "hello")
		read(t, context.Background(), conn, "hello", nil, time.Second, "data written after 1s")
		usable(t, conn, peer, "only the AfterFunc should set a deadline")
	})
}

func TestCancelDuringRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := pipe(t)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(time.Second, cancel)
		read(t, ctx, conn, "", context.Canceled, time.Second, "ctx cancelled after 1s, no data")
		usable(t, conn, peer, "when the AfterFunc has run, wait for it to finish and then clear the deadline")
	})
}

func TestTimeoutDuringRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := pipe(t)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		read(t, ctx, conn, "", context.DeadlineExceeded, 2*time.Second, "ctx with a 2s timeout, no data")
		usable(t, conn, peer, "when the AfterFunc has run, wait for it to finish and then clear the deadline")
	})
}

func TestAlreadyCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := pipe(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		read(t, ctx, conn, "", context.Canceled, 0, "ctx already cancelled")
		usable(t, conn, peer, "when the AfterFunc has run, wait for it to finish and then clear the deadline")
	})
}

func TestCtxEndingLaterLeavesConnAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := pipe(t)
		ctx, cancel := context.WithCancel(context.Background())
		writeAfter(peer, time.Second, "hello")
		read(t, ctx, conn, "hello", nil, time.Second, "data written after 1s")
		cancel() // after Read has returned: must not touch conn
		synctest.Wait()
		usable(t, conn, peer, "ctx ended after Read had returned, so stop the AfterFunc once the read finishes")
	})
}

// sameMomentConn is a conn whose Read ends ctx and then returns data at
// once, as if both happened at the same moment, and whose non-zero read
// deadlines take a second to set.
type sameMomentConn struct {
	net.Conn
	cancel context.CancelFunc

	mu       sync.Mutex
	deadline time.Time
}

func (c *sameMomentConn) Read(b []byte) (int, error) {
	c.cancel()
	return copy(b, "hello"), nil
}

func (c *sameMomentConn) SetReadDeadline(d time.Time) error {
	if !d.IsZero() {
		time.Sleep(time.Second)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deadline = d
	return nil
}

func (c *sameMomentConn) readDeadline() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.deadline
}

func TestCtxEndsAsTheReadFinishes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		inner, _ := pipe(t)
		ctx, cancel := context.WithCancel(context.Background())
		conn := &sameMomentConn{Conn: inner, cancel: cancel}
		buf := make([]byte, 64)
		n, err := Read(ctx, conn, buf)
		if got := string(buf[:n]); got != "hello" || !errors.Is(err, context.Canceled) {
			t.Errorf("ctx ended just as the read returned \"hello\": Read = %q, %v; want \"hello\", %v", got, err, context.Canceled)
		}
		time.Sleep(time.Minute) // long enough for any AfterFunc to finish
		if d := conn.readDeadline(); !d.IsZero() {
			t.Error("ctx ended just as the read finished, and once everything had settled a read deadline was left on conn: " +
				"when stop reports the AfterFunc has started, wait until it has finished before clearing the deadline")
		}
	})
}

func TestReadErrorPassedThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn, peer := pipe(t)
		time.AfterFunc(time.Second, func() { peer.Close() })
		read(t, context.Background(), conn, "", io.EOF, time.Second, "the other end closed after 1s")
	})
}

func TestUsesAfterFunc(t *testing.T) {
	var afterFunc, goStmt bool
	var timers []string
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
			case *ast.GoStmt:
				goStmt = true
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok {
					switch {
					case id.Name == "context" && n.Sel.Name == "AfterFunc":
						afterFunc = true
					case id.Name == "time" && (n.Sel.Name == "After" || n.Sel.Name == "AfterFunc" || n.Sel.Name == "NewTimer" || n.Sel.Name == "Sleep"):
						timers = append(timers, "time."+n.Sel.Name)
					}
				}
			}
			return true
		})
	}
	if !afterFunc {
		t.Error("register the interruption with context.AfterFunc")
	}
	if goStmt {
		t.Error("no goroutines of your own: context.AfterFunc runs the interruption in its own goroutine")
	}
	for _, name := range timers {
		t.Errorf("don't use %s: ctx says when to interrupt", name)
	}
}
