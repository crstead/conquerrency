package resource

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// isClosed reports whether ch is closed (or has a value ready).
func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

func TestFirstCloseCleansUp(t *testing.T) {
	boom := errors.New("flush failed")
	var calls atomic.Int32
	r := New(func() error { calls.Add(1); return boom })
	done := r.Done()
	if done == nil {
		t.Fatal("Done returned nil: make the channel in New")
	}
	if r.Done() != done {
		t.Error("Done returned a different channel the second time: return the one made in New")
	}
	if isClosed(done) {
		t.Fatal("Done is closed before Close was called")
	}
	if c := calls.Load(); c != 0 {
		t.Fatal("New called cleanup: wait for Close")
	}
	if err := r.Close(); err != boom {
		t.Errorf("first Close = %v, want cleanup's error %v", err, boom)
	}
	if !isClosed(done) {
		t.Error("Done isn't closed after Close returned")
	}
	if c := calls.Load(); c != 1 {
		t.Errorf("cleanup was called %d times by the first Close, want once", c)
	}
}

func TestLaterClosesReturnErrClosed(t *testing.T) {
	var calls atomic.Int32
	r := New(func() error { calls.Add(1); return nil })
	if err := r.Close(); err != nil {
		t.Errorf("first Close = %v, want nil (cleanup returned nil)", err)
	}
	for i := range 3 {
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Fatalf("Close call %d panicked: %v; want it to return ErrClosed", i+2, p)
				}
			}()
			if err := r.Close(); err != ErrClosed {
				t.Errorf("Close call %d = %v, want ErrClosed", i+2, err)
			}
		}()
	}
	if c := calls.Load(); c != 1 {
		t.Errorf("4 Close calls called cleanup %d times, want once", c)
	}
}

// Not in a synctest bubble: goroutines waiting inside sync.Once block on a
// mutex, which synctest doesn't count as durably blocked; see parked.
func TestConcurrentClosesWaitForTheFirst(t *testing.T) {
	var calls atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	r := New(func() error {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-release
		return nil
	})
	var (
		wg       sync.WaitGroup
		returned atomic.Int32
		panics   atomic.Int32
		errs     = make([]error, 10)
	)
	closeAt := func(i int) {
		defer func() {
			if recover() != nil {
				panics.Add(1)
			}
		}()
		errs[i] = r.Close()
	}
	first := make(chan struct{})
	wg.Go(func() { closeAt(0); close(first) })
	select {
	case <-entered:
	case <-first:
		t.Fatal("the first Close returned without calling cleanup")
	}
	ids := make(chan string, len(errs))
	for i := 1; i < len(errs); i++ {
		wg.Go(func() { ids <- goid(); closeAt(i); returned.Add(1) })
	}
	// Let each of the other callers either return or settle into waiting
	// while cleanup is still blocked.
	for range len(errs) - 1 {
		parked(<-ids, func() bool { return false })
	}
	if n := returned.Load(); n != 0 {
		t.Errorf("%d Close calls returned while the first was still cleaning up: they should wait for it", n)
	}
	if isClosed(r.Done()) {
		t.Error("Done was closed before cleanup returned: call cleanup, then close Done")
	}
	close(release)
	wg.Wait()
	if p := panics.Load(); p != 0 {
		t.Fatalf("%d of %d concurrent Close calls panicked, want none", p, len(errs))
	}
	if c := calls.Load(); c != 1 {
		t.Errorf("%d concurrent Close calls called cleanup %d times, want once", len(errs), c)
	}
	if errs[0] != nil {
		t.Errorf("the first Close = %v, want cleanup's result (nil)", errs[0])
	}
	for i, err := range errs[1:] {
		if err != ErrClosed {
			t.Errorf("concurrent Close call %d = %v, want ErrClosed", i+1, err)
		}
	}
	if !isClosed(r.Done()) {
		t.Error("Done isn't closed after every Close returned")
	}
}

func TestCloseUsesOnce(t *testing.T) {
	var once, do bool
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
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync/atomic" {
				t.Errorf("%s imports sync/atomic: guard Close with a sync.Once", e.Name())
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Name == "sync" {
					switch n.Sel.Name {
					case "Once":
						once = true
					case "Mutex", "RWMutex":
						t.Errorf("%s uses sync.%s: let sync.Once do the locking", e.Name(), n.Sel.Name)
					}
				}
				if n.Sel.Name == "Do" {
					do = true
				}
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "recover" {
					t.Errorf("%s calls recover: the spec allows none", e.Name())
				}
			}
			return true
		})
	}
	if !once || !do {
		t.Error("found no sync.Once, or no call to Do: the spec asks Close to use them")
	}
}

// A goroutine waiting on a sync.Mutex (sync.Once and sync.OnceValues wait
// on one too) isn't durably blocked, so testing/synctest can't wait for it.
// Instead, parked watches the goroutine's state in a stack dump until it
// settles.

// goid returns the calling goroutine's id.
func goid() string {
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	return strings.Fields(string(buf))[1]
}

// goState returns goroutine id's state in a stack dump, or false if it
// has finished.
func goState(id string) (string, bool) {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	prefix := []byte("goroutine " + id + " [")
	for g := range bytes.SplitSeq(buf, []byte("\n\n")) {
		if !bytes.HasPrefix(g, prefix) {
			continue
		}
		state := string(g[len(prefix):])
		return state[:strings.IndexAny(state, ",]")], true
	}
	return "", false
}

// parked waits until happened reports true, or until goroutine id has
// finished or is parked waiting on a lock or channel. It reports whether
// happened was still false then.
func parked(id string, happened func() bool) bool {
	for {
		if happened() {
			return false
		}
		state, ok := goState(id)
		if !ok || waiting(state) {
			return !happened()
		}
		runtime.Gosched()
	}
}

// waiting reports whether a goroutine state is a wait on a lock or
// channel, as opposed to running, runnable or a brief stop for the runtime.
func waiting(state string) bool {
	for _, p := range []string{"sync.", "semacquire", "chan ", "select", "sleep"} {
		if strings.HasPrefix(state, p) {
			return true
		}
	}
	return false
}
