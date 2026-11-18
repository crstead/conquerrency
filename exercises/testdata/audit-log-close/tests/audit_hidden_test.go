package audit

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func entries(n int) []string {
	var es []string
	for i := range n {
		es = append(es, fmt.Sprintf("entry %d", i))
	}
	return es
}

// Many goroutines adding at once, on the real scheduler: every entry must
// be written by the time Close returns.
func TestCloseUnderLoad(t *testing.T) {
	var written []string
	l := New(8, func(e string) { written = append(written, e) })
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 250 {
				l.Add(fmt.Sprintf("g%d/%d", g, i))
			}
		})
	}
	wg.Wait()
	l.Close()
	if len(written) != 2000 {
		t.Errorf("after Close, %d entries written, want 2000", len(written))
	}
}

// Each write takes one second of fake time. Close must not return until the
// last one has finished, and the caller then reads written without locking.
func TestCloseWaitsForEveryWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var written []string
		l := New(2, func(e string) {
			time.Sleep(time.Second)
			written = append(written, e)
		})
		start := time.Now()
		want := entries(5)
		for _, e := range want {
			l.Add(e)
		}
		l.Close()
		if !slices.Equal(written, want) {
			t.Errorf("after Close, written = %q, want %q", written, want)
		}
		// Five one-second writes, one at a time, take five seconds.
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Errorf("adding 5 entries and closing took %v, want 5s", elapsed)
		}
		time.Sleep(time.Minute) // let any write still running finish
	})
}

// While there is room in the queue, Add returns without waiting for writes.
func TestAddDoesNotWaitWhileThereIsRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := 0
		l := New(3, func(string) {
			time.Sleep(time.Second)
			n++
		})
		start := time.Now()
		for _, e := range entries(3) {
			l.Add(e)
		}
		if elapsed := time.Since(start); elapsed != 0 {
			t.Errorf("3 Adds with capacity 3 took %v while writes were slow, want no wait", elapsed)
		}
		l.Close()
		if n != 3 {
			t.Errorf("after Close, %d entries written, want 3", n)
		}
		time.Sleep(time.Minute)
	})
}

func TestCloseWithNothingAdded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(1, func(string) { t.Error("write called with nothing added") })
		l.Close()
	})
}
