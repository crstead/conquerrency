package sem

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestAtMostNHoldersAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(3)
		var inside, most atomic.Int32
		var wg sync.WaitGroup
		start := time.Now()
		for range 10 {
			wg.Go(func() {
				s.Acquire()
				n := inside.Add(1)
				for {
					m := most.Load()
					if n <= m || most.CompareAndSwap(m, n) {
						break
					}
				}
				time.Sleep(time.Second)
				inside.Add(-1)
				s.Release()
			})
		}
		wg.Wait()
		if m := most.Load(); m != 3 {
			t.Errorf("with New(3), at most %d holders were in at once, want 3", m)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("10 holders of 1s each through New(3) took %v, want 4s (3 at a time)", d)
		}
	})
}

func TestAcquireBlocksWhenFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(2)
		s.Acquire()
		s.Acquire()
		var got atomic.Bool
		go func() {
			s.Acquire()
			got.Store(true)
			s.Release()
		}()
		synctest.Wait()
		if got.Load() {
			t.Error("a third Acquire on New(2) didn't block while both slots were taken")
		}
		s.Release()
		synctest.Wait()
		if !got.Load() {
			t.Error("after a Release, the blocked Acquire still didn't get through")
		}
		s.Release()
	})
}

func TestReleaseLetsOneThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(2)
		s.Acquire()
		s.Acquire()
		var through atomic.Int32
		done := make(chan struct{})
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				s.Acquire()
				through.Add(1)
				<-done
				s.Release()
			})
		}
		synctest.Wait()
		if n := through.Load(); n != 0 {
			t.Errorf("%d Acquires got through while both slots were taken, want 0", n)
			s.Release()
		} else {
			s.Release()
			synctest.Wait()
			if n := through.Load(); n != 1 {
				t.Errorf("one Release let %d blocked Acquires through, want exactly 1", n)
			}
		}
		s.Release()
		close(done)
		wg.Wait()
	})
}

func TestReusableManyTimes(t *testing.T) {
	s := New(1)
	for range 1000 {
		s.Acquire()
		s.Release()
	}
}

func TestBuiltOnABufferedChannel(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	chans := false
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "sync" || p == "sync/atomic" {
				t.Errorf("%s imports %s: build the semaphore on a buffered channel alone", e.Name(), p)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if _, ok := n.(*ast.ChanType); ok {
				chans = true
			}
			return true
		})
	}
	if !chans {
		t.Error("no channel in the code: build the semaphore on a buffered channel")
	}
}
