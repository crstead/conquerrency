package keyed

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// A sync.Mutex wait isn't something testing/synctest can see, so these
// tests watch the goroutine's state in a stack dump instead, yielding with
// runtime.Gosched (no wall-clock time) between looks.

// locker is a goroutine that locks key, then holds it until released.
type locker struct {
	key     string
	id      string
	got     atomic.Bool
	release chan struct{}
	done    chan struct{}
}

func start(m *KeyedMutex, key string) *locker {
	l := &locker{key: key, release: make(chan struct{}), done: make(chan struct{})}
	ids := make(chan string)
	go func() {
		defer close(l.done)
		ids <- goid()
		m.Lock(key)
		l.got.Store(true)
		<-l.release
		m.Unlock(key)
	}()
	l.id = <-ids
	return l
}

// waitGot reports whether l comes to hold its key.
func (l *locker) waitGot() bool {
	for range 1_000_000 {
		if l.got.Load() {
			return true
		}
		runtime.Gosched()
	}
	return false
}

// waits reports whether l is stuck waiting in Lock, rather than getting
// the key.
func (l *locker) waits() bool {
	for range 10_000 {
		if l.got.Load() {
			return false
		}
		if blocked(l.id) && !l.got.Load() {
			return true
		}
		runtime.Gosched()
	}
	return !l.got.Load()
}

// unlock releases l's key and waits for its Unlock to return.
func (l *locker) unlock(t *testing.T) {
	t.Helper()
	close(l.release)
	for range 1_000_000 {
		select {
		case <-l.done:
			return
		default:
			runtime.Gosched()
		}
	}
	t.Fatalf("Unlock(%q) never returned", l.key)
}

func goid() string {
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	return strings.Fields(string(buf))[1]
}

// blocked reports whether goroutine id is parked, waiting on something.
func blocked(id string) bool {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	prefix := []byte("goroutine " + id + " [")
	for g := range bytes.SplitSeq(buf, []byte("\n\n")) {
		if !bytes.HasPrefix(g, prefix) {
			continue
		}
		state := string(g[len(prefix):])
		state = state[:strings.IndexAny(state, ",]")]
		return state != "running" && state != "runnable" && state != "syscall"
	}
	return false
}

func TestSameKeyTakesTurns(t *testing.T) {
	m := New()
	a := start(m, "a")
	if !a.waitGot() {
		t.Fatal(`Lock("a") on a new KeyedMutex never returned`)
	}
	b := start(m, "a")
	if !b.waits() {
		t.Fatal(`a second Lock("a") returned while another goroutine held "a": it must wait for Unlock("a")`)
	}
	a.unlock(t)
	if !b.waitGot() {
		t.Fatal(`Unlock("a") didn't let the goroutine waiting in Lock("a") through`)
	}
	b.unlock(t)
}

func TestDifferentKeysAtOnce(t *testing.T) {
	m := New()
	a := start(m, "a")
	if !a.waitGot() {
		t.Fatal(`Lock("a") on a new KeyedMutex never returned`)
	}
	waiter := start(m, "a")
	if !waiter.waits() {
		t.Fatal(`a second Lock("a") returned while another goroutine held "a"`)
	}
	b := start(m, "b")
	if b.waits() {
		t.Fatal(`Lock("b") waited while "a" was held and waited for: different keys must not block each other`)
	}
	b.unlock(t)
	a.unlock(t)
	if !waiter.waitGot() {
		t.Fatal(`Unlock("a") didn't let the goroutine waiting in Lock("a") through`)
	}
	waiter.unlock(t)
}

func TestWaiterKeepsTheEntry(t *testing.T) {
	m := New()
	a := start(m, "a")
	if !a.waitGot() {
		t.Fatal(`Lock("a") on a new KeyedMutex never returned`)
	}
	b := start(m, "a")
	if !b.waits() {
		t.Fatal(`a second Lock("a") returned while another goroutine held "a"`)
	}
	a.unlock(t)
	if !b.waitGot() {
		t.Fatal(`Unlock("a") didn't let the goroutine waiting in Lock("a") through`)
	}
	c := start(m, "a")
	if !c.waits() {
		t.Fatal(`a goroutine waited for "a" and got it after Unlock("a"), but then a new Lock("a") returned too, so two held "a" at once: ` +
			`don't delete the entry while another goroutine is still waiting on it`)
	}
	b.unlock(t)
	if !c.waitGot() {
		t.Fatal(`Unlock("a") didn't let the goroutine waiting in Lock("a") through`)
	}
	c.unlock(t)
}

func TestEntriesAreRemoved(t *testing.T) {
	m := New()
	if n := m.Len(); n != 0 {
		t.Fatalf("Len() of a new KeyedMutex = %d, want 0", n)
	}
	a := start(m, "a")
	a.waitGot()
	if n := m.Len(); n != 1 {
		t.Errorf(`Len() while "a" is held = %d, want 1`, n)
	}
	waiter := start(m, "a")
	waiter.waits()
	if n := m.Len(); n != 1 {
		t.Errorf(`Len() while "a" is held and waited for = %d, want 1`, n)
	}
	b := start(m, "b")
	b.waitGot()
	if n := m.Len(); n != 2 {
		t.Errorf(`Len() while "a" and "b" are held = %d, want 2`, n)
	}
	b.unlock(t)
	a.unlock(t)
	waiter.waitGot()
	if n := m.Len(); n != 1 {
		t.Errorf(`Len() once "b" is released and only "a" is held = %d, want 1`, n)
	}
	waiter.unlock(t)
	if n := m.Len(); n != 0 {
		t.Errorf("Len() once every key is released = %d, want 0: delete an entry when the last goroutine using it unlocks", n)
	}

	for i := range 1000 {
		key := fmt.Sprint("k", i)
		m.Lock(key)
		m.Unlock(key)
	}
	if n := m.Len(); n != 0 {
		t.Errorf("after locking and unlocking 1000 different keys, Len() = %d, want 0: entries must not pile up", n)
	}
}

func TestManyGoroutines(t *testing.T) {
	const workers, rounds = 8, 300
	keys := []string{"a", "b", "c"}
	m := New()
	counts := make([]int, len(keys)) // each guarded by its key alone
	var inside [3]atomic.Int32
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for r := range rounds {
				k := (w + r) % len(keys)
				m.Lock(keys[k])
				if n := inside[k].Add(1); n != 1 {
					t.Errorf("%d goroutines held %q at once", n, keys[k])
				}
				counts[k]++
				inside[k].Add(-1)
				m.Unlock(keys[k])
			}
		})
	}
	wg.Wait()
	total := 0
	for _, c := range counts {
		total += c
	}
	if total != workers*rounds {
		t.Errorf("%d increments made while holding their key add up to %d: some went missing", workers*rounds, total)
	}
	if n := m.Len(); n != 0 {
		t.Errorf("Len() after every goroutine has unlocked = %d, want 0", n)
	}
}
