package settings

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNewIsLazy(t *testing.T) {
	New(func() ([]byte, error) {
		t.Error("New called read: wait for the first Settings call")
		return nil, nil
	})
}

// Not in a synctest bubble: goroutines waiting inside sync.Once block on a
// mutex, which synctest doesn't count as durably blocked; see parked.
func TestConcurrentCallersShareOneLoad(t *testing.T) {
	var reads atomic.Int32
	entered, release := make(chan struct{}), make(chan struct{})
	s := New(func() ([]byte, error) {
		if reads.Add(1) == 1 {
			close(entered)
		}
		<-release
		return []byte("region = eu\n\nzone=b\n"), nil
	})
	const n = 10
	maps := make([]map[string]string, n)
	errs := make([]error, n)
	var returned atomic.Int32
	var wg sync.WaitGroup
	first := make(chan struct{})
	wg.Go(func() {
		maps[0], errs[0] = s.Settings()
		close(first)
	})
	select {
	case <-entered:
	case <-first:
		t.Fatal("the first Settings call returned without calling read")
	}
	ids := make(chan string, n)
	for i := 1; i < n; i++ {
		wg.Go(func() {
			ids <- goid()
			maps[i], errs[i] = s.Settings()
			returned.Add(1)
		})
	}
	// Let each of the other callers either return or settle into waiting
	// while read is still blocked.
	for range n - 1 {
		parked(<-ids, func() bool { return false })
	}
	if r := returned.Load(); r != 0 {
		t.Errorf("%d Settings calls returned while the first read was still running: they should wait for it", r)
	}
	close(release)
	wg.Wait()
	if r := reads.Load(); r != 1 {
		t.Fatalf("%d overlapping Settings calls called read %d times, want once", n, r)
	}
	for i := range n {
		if errs[i] != nil {
			t.Fatalf("Settings call %d returned error %v, want nil", i, errs[i])
		}
		if maps[i]["region"] != "eu" || maps[i]["zone"] != "b" || len(maps[i]) != 2 {
			t.Fatalf("Settings call %d = %v, want the parsed settings map[region:eu zone:b]", i, maps[i])
		}
		if reflect.ValueOf(maps[i]).Pointer() != reflect.ValueOf(maps[0]).Pointer() {
			t.Fatalf("Settings calls 0 and %d returned different maps: every caller should get the same one", i)
		}
	}
	if m, _ := s.Settings(); reflect.ValueOf(m).Pointer() != reflect.ValueOf(maps[0]).Pointer() || reads.Load() != 1 {
		t.Errorf("a later Settings call returned a different map, or read was called again (%d calls in all); want the same map and read called once",
			reads.Load())
	}
}

func TestReadErrorIsCached(t *testing.T) {
	boom := errors.New("disk on fire")
	var reads atomic.Int32
	s := New(func() ([]byte, error) {
		if reads.Add(1) == 1 {
			return nil, boom
		}
		return []byte("a=1"), nil
	})
	for i := range 3 {
		m, err := s.Settings()
		if !errors.Is(err, boom) {
			t.Fatalf("Settings call %d = %v, %v; want read's error: a failed load stays failed", i, m, err)
		}
	}
	if r := reads.Load(); r != 1 {
		t.Errorf("read was called %d times after it failed, want once: the error is cached like a value", r)
	}
}

func TestParseErrorIsCached(t *testing.T) {
	var reads atomic.Int32
	s := New(func() ([]byte, error) {
		reads.Add(1)
		return []byte("a=1\nno equals sign\n"), nil
	})
	_, err1 := s.Settings()
	_, err2 := s.Settings()
	if err1 == nil || err2 == nil {
		t.Fatalf("Settings on bad input returned errors %v and %v, want parse's error both times", err1, err2)
	}
	if err1 != err2 {
		t.Errorf("two Settings calls returned different errors (%v, %v), want the same cached one", err1, err2)
	}
	if r := reads.Load(); r != 1 {
		t.Errorf("read was called %d times, want once", r)
	}
}

func TestPanicRepeatsOnEveryCall(t *testing.T) {
	var reads atomic.Int32
	s := New(func() ([]byte, error) {
		reads.Add(1)
		panic("read exploded")
	})
	for i := range 2 {
		func() {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("Settings call %d didn't panic after read panicked: every call should panic, as sync.OnceValues does", i)
				}
			}()
			s.Settings()
		}()
	}
	if r := reads.Load(); r != 1 {
		t.Errorf("read was called %d times, want once", r)
	}
}

func TestStoreUsesOnceValues(t *testing.T) {
	var onceValues bool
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
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "sync" {
					switch sel.Sel.Name {
					case "OnceValues":
						onceValues = true
					case "Once", "Mutex", "RWMutex":
						t.Errorf("%s uses sync.%s: let sync.OnceValues do it", e.Name(), sel.Sel.Name)
					}
				}
			}
			return true
		})
	}
	if !onceValues {
		t.Error("no sync.OnceValues: build the loader with it in New")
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
