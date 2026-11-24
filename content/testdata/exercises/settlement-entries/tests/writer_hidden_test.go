package ledger

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// db records the batches written; each write takes took.
type db struct {
	took    time.Duration
	mu      sync.Mutex
	batches [][]Entry
	busy    bool
	overlap bool
}

func (d *db) write(b []Entry) {
	d.mu.Lock()
	if d.busy {
		d.overlap = true
	}
	d.busy = true
	d.mu.Unlock()
	time.Sleep(d.took)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.busy = false
	d.batches = append(d.batches, slices.Clone(b))
}

func (d *db) entries() []int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []int64
	for _, b := range d.batches {
		for _, e := range b {
			out = append(out, e.Cents)
		}
	}
	return out
}

func (d *db) sizes() []int {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []int
	for _, b := range d.batches {
		out = append(out, len(b))
	}
	return out
}

func upTo(n int) []int64 {
	var out []int64
	for i := range n {
		out = append(out, int64(i))
	}
	return out
}

// Settlement files one after another: each one's entries are added, then
// flushed before the file is acknowledged.
func TestFlushWritesEverythingAddedBefore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &db{took: 20 * time.Millisecond}
		w := NewWriter(1000, time.Hour, d.write)
		defer w.Close()
		n := 0
		for file := 1; file <= 50; file++ {
			for range 10 {
				w.Add(Entry{"merchant-17", int64(n)})
				n++
			}
			w.Flush()
			if got := d.entries(); !slices.Equal(got, upTo(n)) {
				t.Fatalf("settlement file %d: %d entries added in all, but when Flush returned %d had been written; want all of them, in order", file, n, len(got))
			}
		}
	})
}

func TestFlushWithNothingWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &db{took: 20 * time.Millisecond}
		w := NewWriter(10, time.Hour, d.write)
		defer w.Close()
		start := time.Now()
		w.Flush()
		for range 10 {
			w.Add(Entry{})
		}
		synctest.Wait()
		time.Sleep(time.Second)
		w.Flush()
		if took := time.Since(start); took != time.Second {
			t.Errorf("Flush with nothing waiting should return at once: took %v in all, want 1s", took)
		}
		if got := d.sizes(); !slices.Equal(got, []int{10}) {
			t.Errorf("Flush, 10 entries in a batch of 10, Flush: wrote batches of %v, want [10] and no empty ones", got)
		}
	})
}

// A Flush during a write waits for that write and for the rest.
func TestFlushDuringAWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &db{took: time.Second}
		w := NewWriter(5, time.Hour, d.write)
		defer w.Close()
		start := time.Now()
		for i := range 7 {
			w.Add(Entry{"merchant-3", int64(i)})
		}
		w.Flush()
		if got := d.entries(); !slices.Equal(got, upTo(7)) {
			t.Errorf("7 entries, batches of 5, then Flush: when Flush returned, written %v; want %v", got, upTo(7))
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("Flush returned after %v, want 2s (two 1s writes)", took)
		}
	})
}

func TestAddDoesntWaitForAWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &db{took: time.Minute}
		w := NewWriter(1, time.Hour, d.write)
		defer w.Close()
		w.Add(Entry{})
		synctest.Wait() // its write is in progress
		start := time.Now()
		for range 50 {
			w.Add(Entry{})
		}
		if took := time.Since(start); took != 0 {
			t.Errorf("50 Adds during a slow write took %v, want no time", took)
		}
	})
}

func TestSizeAndMaxWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &db{took: 0}
		w := NewWriter(4, 10*time.Second, d.write)
		defer w.Close()
		for i := range 6 {
			w.Add(Entry{"merchant-9", int64(i)})
		}
		synctest.Wait()
		if got := d.sizes(); !slices.Equal(got, []int{4}) {
			t.Errorf("6 entries, batches of 4: at once wrote batches of %v, want [4]", got)
		}
		time.Sleep(10 * time.Second)
		synctest.Wait()
		if got := d.sizes(); !slices.Equal(got, []int{4, 2}) {
			t.Errorf("6 entries, batches of 4, maxWait 10s: after 10s wrote batches of %v, want [4 2]", got)
		}
	})
}

func TestCloseWritesTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := &db{took: 100 * time.Millisecond}
		w := NewWriter(10, time.Hour, d.write)
		for i := range 13 {
			w.Add(Entry{"merchant-1", int64(i)})
		}
		w.Close()
		if got := d.entries(); !slices.Equal(got, upTo(13)) {
			t.Errorf("13 entries, then Close: when Close returned, written %v; want %v", got, upTo(13))
		}
		if d.overlap {
			t.Error("write was called while another write was in progress")
		}
	})
}
